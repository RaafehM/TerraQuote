package bundled

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Bundle represents a bundled pricing database with its metadata.
type Bundle struct {
	// DatabasePath is the path to the compressed SQLite database file.
	DatabasePath string

	// MetadataPath is the path to the metadata JSON file.
	MetadataPath string

	// Metadata contains the bundle metadata.
	Metadata *Metadata
}

// CreateBundle creates a bundled pricing database from an existing SQLite cache.
// It compresses the database, generates metadata, and writes both to the output directory.
//
// Parameters:
//   - sourceDBPath: Path to the source SQLite pricing cache database
//   - outputDir: Directory where the bundle files will be written
//   - version: Version identifier for the bundle (e.g., "2025-01-08")
//   - entryCounts: Map of provider names to entry counts
//
// Returns the created Bundle and any error encountered.
func CreateBundle(sourceDBPath, outputDir, version string, entryCounts map[string]int) (*Bundle, error) {
	// Read source database to get size and calculate checksum.
	sourceFile, err := os.Open(sourceDBPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open source database: %w", err)
	}
	defer sourceFile.Close()

	sourceInfo, err := sourceFile.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to stat source database: %w", err)
	}

	// Create output directory if it doesn't exist.
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	// Create compressed database file.
	compressedPath := filepath.Join(outputDir, "pricing.db.gz")
	compressedFile, err := os.Create(compressedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create compressed database file: %w", err)
	}

	// Create gzip writer.
	gzipWriter := gzip.NewWriter(compressedFile)

	// Copy and compress database.
	if _, err := io.Copy(gzipWriter, sourceFile); err != nil {
		gzipWriter.Close()
		return nil, fmt.Errorf("failed to compress database: %w", err)
	}

	// Close gzip writer to flush remaining data.
	if err := gzipWriter.Close(); err != nil {
		return nil, fmt.Errorf("failed to close gzip writer: %w", err)
	}

	// Close the file to ensure all data is written.
	if err := compressedFile.Close(); err != nil {
		return nil, fmt.Errorf("failed to close compressed file: %w", err)
	}

	// Get compressed file size.
	compressedInfo, err := os.Stat(compressedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat compressed file: %w", err)
	}

	// Calculate checksum of the final compressed file.
	compressedFileForChecksum, err := os.Open(compressedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open compressed file for checksum: %w", err)
	}
	defer compressedFileForChecksum.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, compressedFileForChecksum); err != nil {
		return nil, fmt.Errorf("failed to calculate checksum: %w", err)
	}
	checksum := hex.EncodeToString(hasher.Sum(nil))

	// Calculate total entries.
	totalEntries := 0
	for _, count := range entryCounts {
		totalEntries += count
	}

	// Create metadata.
	metadata := NewMetadata(version)
	metadata.EntryCounts = entryCounts
	metadata.TotalEntries = totalEntries
	metadata.Checksum = checksum
	metadata.DatabaseSize = sourceInfo.Size()
	metadata.CompressedSize = compressedInfo.Size()

	// Write metadata file.
	metadataPath := filepath.Join(outputDir, "metadata.json")
	metadataJSON, err := metadata.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("failed to marshal metadata: %w", err)
	}

	if err := os.WriteFile(metadataPath, metadataJSON, 0644); err != nil {
		return nil, fmt.Errorf("failed to write metadata file: %w", err)
	}

	return &Bundle{
		DatabasePath: compressedPath,
		MetadataPath: metadataPath,
		Metadata:     metadata,
	}, nil
}

// ValidateBundle validates a bundle by checking file existence and metadata integrity.
// It verifies that the compressed database file exists and matches the checksum in metadata.
func ValidateBundle(bundle *Bundle) error {
	// Check if database file exists.
	if _, err := os.Stat(bundle.DatabasePath); err != nil {
		return fmt.Errorf("compressed database file not found: %w", err)
	}

	// Check if metadata file exists.
	if _, err := os.Stat(bundle.MetadataPath); err != nil {
		return fmt.Errorf("metadata file not found: %w", err)
	}

	// Verify checksum if metadata has one.
	if bundle.Metadata.Checksum != "" {
		file, err := os.Open(bundle.DatabasePath)
		if err != nil {
			return fmt.Errorf("failed to open compressed database: %w", err)
		}
		defer file.Close()

		hasher := sha256.New()
		if _, err := io.Copy(hasher, file); err != nil {
			return fmt.Errorf("failed to calculate checksum: %w", err)
		}

		calculatedChecksum := hex.EncodeToString(hasher.Sum(nil))
		if calculatedChecksum != bundle.Metadata.Checksum {
			return fmt.Errorf("checksum mismatch: expected %s, got %s", bundle.Metadata.Checksum, calculatedChecksum)
		}
	}

	return nil
}

// LoadMetadata loads metadata from a JSON file.
func LoadMetadata(metadataPath string) (*Metadata, error) {
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read metadata file: %w", err)
	}

	var metadata Metadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	return &metadata, nil
}

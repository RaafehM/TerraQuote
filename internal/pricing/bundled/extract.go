package bundled

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Extractor handles extraction of bundled pricing data.
type Extractor struct {
	// DataDir is the directory containing embedded bundled data.
	DataDir string
}

// NewExtractor creates a new extractor for the given data directory.
func NewExtractor(dataDir string) *Extractor {
	return &Extractor{
		DataDir: dataDir,
	}
}

// Extract extracts the bundled pricing database to the target path.
// It decompresses the gzipped database and verifies integrity using the metadata checksum.
//
// Parameters:
//   - targetPath: Path where the extracted SQLite database should be written
//
// Returns any error encountered during extraction.
func (e *Extractor) Extract(targetPath string) error {
	// Load metadata to get checksum and verify bundle exists.
	metadataPath := filepath.Join(e.DataDir, "metadata.json")
	metadata, err := LoadMetadata(metadataPath)
	if err != nil {
		return fmt.Errorf("failed to load metadata: %w", err)
	}

	// Open compressed database file.
	compressedPath := filepath.Join(e.DataDir, "pricing.db.gz")
	compressedFile, err := os.Open(compressedPath)
	if err != nil {
		return fmt.Errorf("failed to open compressed database: %w", err)
	}
	defer compressedFile.Close()

	// Create gzip reader.
	gzipReader, err := gzip.NewReader(compressedFile)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzipReader.Close()

	// Create target directory if it doesn't exist.
	targetDir := filepath.Dir(targetPath)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	// Create target file.
	targetFile, err := os.Create(targetPath)
	if err != nil {
		return fmt.Errorf("failed to create target file: %w", err)
	}
	defer targetFile.Close()

	// Copy decompressed data to target file.
	//nolint:gosec // G110: Decompression is safe as data source is controlled (bundled with application)
	if _, err := io.Copy(targetFile, gzipReader); err != nil {
		return fmt.Errorf("failed to decompress database: %w", err)
	}

	// Verify checksum by reading the compressed file again and comparing.
	// We need to verify the compressed file's checksum matches metadata.
	if err := e.verifyChecksum(compressedPath, metadata.Checksum); err != nil {
		// If checksum verification fails, remove the extracted file.
		_ = os.Remove(targetPath)
		return fmt.Errorf("checksum verification failed: %w", err)
	}

	return nil
}

// verifyChecksum verifies that the compressed file matches the expected checksum.
func (e *Extractor) verifyChecksum(filePath, expectedChecksum string) error {
	if expectedChecksum == "" {
		// No checksum to verify.
		return nil
	}

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file for checksum verification: %w", err)
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return fmt.Errorf("failed to calculate checksum: %w", err)
	}

	calculatedChecksum := hex.EncodeToString(hasher.Sum(nil))
	if calculatedChecksum != expectedChecksum {
		return fmt.Errorf("checksum mismatch: expected %s, got %s", expectedChecksum, calculatedChecksum)
	}

	return nil
}

// HasBundledData checks if bundled data is available in the data directory.
func (e *Extractor) HasBundledData() bool {
	metadataPath := filepath.Join(e.DataDir, "metadata.json")
	compressedPath := filepath.Join(e.DataDir, "pricing.db.gz")

	// Check if both files exist.
	if _, err := os.Stat(metadataPath); err != nil {
		return false
	}
	if _, err := os.Stat(compressedPath); err != nil {
		return false
	}

	return true
}

// GetMetadata loads and returns the metadata for bundled data.
func (e *Extractor) GetMetadata() (*Metadata, error) {
	metadataPath := filepath.Join(e.DataDir, "metadata.json")
	return LoadMetadata(metadataPath)
}

package offline

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/raafeh/terraquote/internal/pricing/bundled"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// Importer handles import of pricing data from a file.
type Importer struct {
	// db is the pricing cache database where data will be imported.
	db *cache.DB
}

// NewImporter creates a new importer for the given database.
func NewImporter(db *cache.DB) *Importer {
	return &Importer{
		db: db,
	}
}

// ImportConfig holds configuration for importing pricing data.
type ImportConfig struct {
	// FilePath is the path to the file to import.
	FilePath string

	// MetadataPath is the optional path to the metadata file.
	// If empty, looks for <FilePath>.metadata.json
	MetadataPath string

	// Force indicates whether to overwrite existing data without backup.
	// If false, creates a backup before importing.
	Force bool
}

// Import imports pricing data from a file into the cache.
// The file can be a plain SQLite database or a gzipped database.
// Metadata is used to verify integrity if available.
func (i *Importer) Import(ctx context.Context, config ImportConfig) error {
	// Check if file exists.
	if _, err := os.Stat(config.FilePath); err != nil {
		return fmt.Errorf("import file not found: %w", err)
	}

	// Determine metadata path.
	metadataPath := config.MetadataPath
	if metadataPath == "" {
		metadataPath = config.FilePath + ".metadata.json"
	}

	// Load metadata if available.
	var metadata *bundled.Metadata
	if _, err := os.Stat(metadataPath); err == nil {
		loadedMetadata, err := bundled.LoadMetadata(metadataPath)
		if err != nil {
			return fmt.Errorf("failed to load metadata: %w", err)
		}
		metadata = loadedMetadata
	}

	// Verify checksum if metadata is available.
	if metadata != nil && metadata.Checksum != "" {
		if err := i.verifyChecksum(config.FilePath, metadata.Checksum); err != nil {
			return fmt.Errorf("checksum verification failed: %w", err)
		}
	}

	// Get target database path.
	targetPath := i.db.DBPath()
	if targetPath == ":memory:" {
		return fmt.Errorf("cannot import into in-memory database")
	}

	// Backup existing database if it exists and Force is false.
	if !config.Force {
		if _, err := os.Stat(targetPath); err == nil {
			backupPath := targetPath + ".backup." + time.Now().Format("20060102-150405")
			if err := i.copyFile(targetPath, backupPath); err != nil {
				return fmt.Errorf("failed to create backup: %w", err)
			}
		}
	}

	// Open import file.
	importFile, err := os.Open(config.FilePath)
	if err != nil {
		return fmt.Errorf("failed to open import file: %w", err)
	}
	defer importFile.Close()

	// Determine if file is compressed (check extension or magic bytes).
	isCompressed := filepath.Ext(config.FilePath) == ".gz"
	if !isCompressed {
		// Check magic bytes for gzip.
		magic := make([]byte, 2)
		if _, err := importFile.Read(magic); err == nil {
			isCompressed = magic[0] == 0x1f && magic[1] == 0x8b
			if _, err := importFile.Seek(0, 0); err != nil {
				return fmt.Errorf("failed to reset file pointer: %w", err)
			} // Reset file pointer
		}
	}

	// Create target file.
	targetFile, err := os.Create(targetPath)
	if err != nil {
		return fmt.Errorf("failed to create target file: %w", err)
	}
	defer targetFile.Close()

	// Copy data, decompressing if needed.
	var reader io.Reader = importFile
	if isCompressed {
		gzipReader, err := gzip.NewReader(importFile)
		if err != nil {
			return fmt.Errorf("failed to create gzip reader: %w", err)
		}
		defer gzipReader.Close()
		reader = gzipReader
	}

	if _, err := io.Copy(targetFile, reader); err != nil {
		return fmt.Errorf("failed to copy database: %w", err)
	}

	// Verify the imported database is valid by trying to open it.
	testDB, err := cache.NewDB(cache.Config{DBPath: targetPath})
	if err != nil {
		return fmt.Errorf("imported database is invalid: %w", err)
	}
	testDB.Close()

	return nil
}

// verifyChecksum verifies that a file matches the expected checksum.
func (i *Importer) verifyChecksum(filePath, expectedChecksum string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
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

// copyFile copies a file from source to destination.
func (i *Importer) copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

package bundled

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ExtractEmbedded extracts bundled pricing data from embedded bytes.
// This is used when the bundled data is embedded directly in the binary.
//
// Parameters:
//   - databaseData: The compressed (gzipped) SQLite database bytes
//   - metadataData: The metadata JSON bytes
//   - targetPath: Path where the extracted SQLite database should be written
//
// Returns any error encountered during extraction.
func ExtractEmbedded(databaseData, metadataData []byte, targetPath string) error {
	// Parse metadata.
	var metadata Metadata
	if err := json.Unmarshal(metadataData, &metadata); err != nil {
		return fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	// Verify checksum of embedded database data.
	if metadata.Checksum != "" {
		hasher := sha256.New()
		hasher.Write(databaseData)
		calculatedChecksum := hex.EncodeToString(hasher.Sum(nil))
		if calculatedChecksum != metadata.Checksum {
			return fmt.Errorf("checksum mismatch: expected %s, got %s", metadata.Checksum, calculatedChecksum)
		}
	}

	// Create gzip reader from embedded data.
	gzipReader, err := gzip.NewReader(bytes.NewReader(databaseData))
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
	//nolint:gosec // G110: Decompression is safe as data source is controlled (embedded in binary)
	if _, err := io.Copy(targetFile, gzipReader); err != nil {
		// If extraction fails, remove the partial file.
		_ = os.Remove(targetPath)
		return fmt.Errorf("failed to decompress database: %w", err)
	}

	return nil
}

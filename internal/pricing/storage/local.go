// Package storage provides artifact storage backends for pricing data snapshots.
package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// LocalConfig holds configuration for local filesystem storage.
// This is the simplest storage backend, storing artifacts as files on the local filesystem.
// Useful for development, testing, and single-machine deployments.
type LocalConfig struct {
	// BasePath is the base directory for storing artifacts.
	// All artifacts are stored under this directory with their metadata in .meta files.
	BasePath string
}

// LocalBackend implements StorageBackend using the local filesystem.
// Artifacts are stored as regular files with corresponding .meta files for metadata.
// This backend calculates SHA256 checksums automatically and stores them in metadata.
type LocalBackend struct {
	// basePath is the root directory where all artifacts are stored.
	basePath string
}

// NewLocalBackend creates a new local filesystem storage backend.
// The base directory is created automatically if it doesn't exist.
// Returns an error if the base path cannot be created or is invalid.
func NewLocalBackend(cfg LocalConfig) (*LocalBackend, error) {
	if cfg.BasePath == "" {
		return nil, ErrInvalidConfig{Message: "BasePath is required for local storage backend"}
	}

	// Create base directory if it doesn't exist.
	if err := os.MkdirAll(cfg.BasePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base directory: %w", err)
	}

	return &LocalBackend{
		basePath: cfg.BasePath,
	}, nil
}

// Upload uploads an artifact to the local filesystem.
func (b *LocalBackend) Upload(ctx context.Context, name string, reader io.Reader, metadata Metadata) (string, error) {
	// Construct file path.
	filePath := filepath.Join(b.basePath, name)

	// Create directory if needed.
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Create file.
	file, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy data and calculate SHA256 checksum in parallel.
	// Using MultiWriter allows us to write to both the file and the hash calculator.
	// simultaneously, avoiding the need to read the file twice.
	hasher := sha256.New()
	multiWriter := io.MultiWriter(file, hasher)

	written, err := io.Copy(multiWriter, reader)
	if err != nil {
		os.Remove(filePath) // Clean up on error
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	// Update metadata with actual size and checksum.
	metadata.Size = written
	metadata.Checksum = hex.EncodeToString(hasher.Sum(nil))

	// Write metadata file.
	metadataPath := filePath + ".meta"
	if err := b.writeMetadata(metadataPath, metadata); err != nil {
		os.Remove(filePath) // Clean up on error
		return "", fmt.Errorf("failed to write metadata: %w", err)
	}

	return name, nil
}

// Download downloads an artifact from the local filesystem.
func (b *LocalBackend) Download(ctx context.Context, path string) (io.ReadCloser, Metadata, error) {
	filePath := filepath.Join(b.basePath, path)

	// Check if file exists.
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, Metadata{}, fmt.Errorf("artifact not found: %s", path)
	}

	// Read metadata.
	metadataPath := filePath + ".meta"
	metadata, err := b.readMetadata(metadataPath)
	if err != nil {
		// If metadata doesn't exist, create basic metadata.
		info, statErr := os.Stat(filePath)
		if statErr != nil {
			return nil, Metadata{}, fmt.Errorf("failed to stat file: %w", statErr)
		}
		metadata = Metadata{
			Size: info.Size(),
			Date: info.ModTime(),
		}
	}

	// Open file.
	file, err := os.Open(filePath)
	if err != nil {
		return nil, Metadata{}, fmt.Errorf("failed to open file: %w", err)
	}

	return file, metadata, nil
}

// List lists all artifacts in the local filesystem matching the prefix.
// This recursively walks the base directory to find all artifacts that match the prefix.
// Metadata files (.meta) are read to populate artifact information.
//
// Returns a list of artifact information including path, metadata, and size.
// This is useful for finding the latest artifact or listing all available caches.
func (b *LocalBackend) List(ctx context.Context, prefix string) ([]ArtifactInfo, error) {
	var artifacts []ArtifactInfo

	searchPath := filepath.Join(b.basePath, prefix)

	err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and metadata files.
		if info.IsDir() || filepath.Ext(path) == ".meta" {
			return nil
		}

		// Get relative path.
		relPath, err := filepath.Rel(b.basePath, path)
		if err != nil {
			return err
		}

		// Read metadata.
		metadataPath := path + ".meta"
		metadata, err := b.readMetadata(metadataPath)
		if err != nil {
			// If metadata doesn't exist, create basic metadata.
			metadata = Metadata{
				Size: info.Size(),
				Date: info.ModTime(),
			}
		}

		artifacts = append(artifacts, ArtifactInfo{
			Path:     relPath,
			Metadata: metadata,
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	return artifacts, nil
}

// Delete deletes an artifact from the local filesystem.
// This permanently removes both the artifact file and its associated metadata file (.meta).
// Returns an error if the artifact doesn't exist or deletion fails.
func (b *LocalBackend) Delete(ctx context.Context, path string) error {
	filePath := filepath.Join(b.basePath, path)
	metadataPath := filePath + ".meta"

	// Delete metadata file if it exists.
	os.Remove(metadataPath)

	// Delete main file.
	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// Exists checks if an artifact exists in the local filesystem.
// This is a lightweight check that doesn't read the file contents,.
// just verifies the file exists at the given path.
func (b *LocalBackend) Exists(ctx context.Context, path string) (bool, error) {
	filePath := filepath.Join(b.basePath, path)
	_, err := os.Stat(filePath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// writeMetadata writes metadata to a file.
func (b *LocalBackend) writeMetadata(path string, metadata Metadata) error {
	// For now, we'll use a simple JSON-like format.
	// In production, you might want to use proper JSON encoding.
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// Write basic metadata (simplified for now).
	fmt.Fprintf(file, "Version: %s\n", metadata.Version)
	fmt.Fprintf(file, "Checksum: %s\n", metadata.Checksum)
	fmt.Fprintf(file, "Date: %s\n", metadata.Date.Format(time.RFC3339))
	fmt.Fprintf(file, "Size: %d\n", metadata.Size)
	fmt.Fprintf(file, "Provider: %s\n", metadata.Provider)

	return nil
}

// readMetadata reads metadata from a file.
func (b *LocalBackend) readMetadata(path string) (Metadata, error) {
	file, err := os.Open(path)
	if err != nil {
		return Metadata{}, err
	}
	defer file.Close()

	var metadata Metadata
	metadata.Extra = make(map[string]string)

	// Read basic metadata (simplified for now).
	var dateStr string
	_, err = fmt.Fscanf(file, "Version: %s\nChecksum: %s\nDate: %s\nSize: %d\nProvider: %s\n",
		&metadata.Version, &metadata.Checksum, &dateStr, &metadata.Size, &metadata.Provider)
	if err != nil {
		return Metadata{}, fmt.Errorf("failed to parse metadata: %w", err)
	}

	metadata.Date, err = time.Parse(time.RFC3339, dateStr)
	if err != nil {
		return Metadata{}, fmt.Errorf("failed to parse date: %w", err)
	}

	return metadata, nil
}

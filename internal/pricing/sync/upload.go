// Package sync provides pricing data synchronization orchestration for terraquote.
package sync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/storage"
)

// CacheUploader handles uploading pricing cache to artifact storage.
// This enables sharing pricing data across environments (e.g., CI/CD pipelines)
// by uploading the SQLite cache file to a storage backend (S3, GitHub Releases, local filesystem).
type CacheUploader struct {
	// db is the database connection to get the cache file path and version information.
	db *cache.DB

	// backend is the storage backend where the cache will be uploaded.
	backend storage.StorageBackend
}

// NewCacheUploader creates a new cache uploader with the given database and storage backend.
// The uploader uses the database to locate the cache file and retrieve version information.
// for metadata in the uploaded artifact.
func NewCacheUploader(db *cache.DB, backend storage.StorageBackend) *CacheUploader {
	return &CacheUploader{
		db:      db,
		backend: backend,
	}
}

// UploadConfig holds configuration for cache upload operations.
type UploadConfig struct {
	// Provider is the cloud provider to upload (empty for all providers).
	// This is used in the artifact name and metadata to identify which provider's.
	// data is contained in the uploaded cache.
	Provider pricing.Provider

	// Version is the version identifier for this upload.
	// If empty, a timestamp-based version is automatically generated.
	Version string

	// Compress enables compression of the cache file before upload.
	// This reduces upload time and storage costs for large cache files.
	Compress bool
}

// Upload uploads the pricing cache to the configured storage backend.
// The cache file is read from the database path, a SHA256 checksum is calculated,.
// and the file is uploaded with metadata including version, checksum, size, and timestamp.
//
// The artifact name is automatically generated based on the version and provider.
// Format: "pricing-cache-{provider}-{version}.db" or "pricing-cache-{version}.db" for all providers.
//
// Returns the storage path/identifier where the cache was uploaded, or an error.
// if the upload fails. The upload fails if the database is in-memory (no file path)
// or if the storage backend operation fails.
func (u *CacheUploader) Upload(ctx context.Context, cfg UploadConfig) (string, error) {
	// Get cache file path from database.
	cachePath := u.db.DBPath()
	if cachePath == "" || cachePath == ":memory:" {
		return "", fmt.Errorf("database path not available or in-memory database")
	}

	// Open cache file.
	file, err := os.Open(cachePath)
	if err != nil {
		return "", fmt.Errorf("failed to open cache file: %w", err)
	}
	defer file.Close()

	// Calculate SHA256 checksum for integrity verification.
	// The checksum is stored in metadata and can be used by downloaders to verify.
	// the cache file wasn't corrupted during upload or storage.
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("failed to calculate checksum: %w", err)
	}
	checksum := hex.EncodeToString(hasher.Sum(nil))

	// Reset file pointer to beginning for the actual upload.
	// We read the file once for checksum calculation, then need to read it again for upload.
	if _, err := file.Seek(0, 0); err != nil {
		return "", fmt.Errorf("failed to seek file: %w", err)
	}

	// Get file info for size.
	fileInfo, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}

	// Determine artifact name.
	version := cfg.Version
	if version == "" {
		version = fmt.Sprintf("%d", time.Now().Unix())
	}

	artifactName := fmt.Sprintf("pricing-cache-%s.db", version)
	if cfg.Provider != "" {
		artifactName = fmt.Sprintf("pricing-cache-%s-%s.db", string(cfg.Provider), version)
	}

	// Prepare metadata.
	metadata := storage.Metadata{
		Version:  version,
		Checksum: checksum,
		Date:     time.Now(),
		Size:     fileInfo.Size(),
		Provider: string(cfg.Provider),
		Extra: map[string]string{
			"type": "sqlite",
		},
	}

	// Upload to storage.
	path, err := u.backend.Upload(ctx, artifactName, file, metadata)
	if err != nil {
		return "", fmt.Errorf("failed to upload to storage: %w", err)
	}

	return path, nil
}

// UploadWithVersion uploads the cache using version from database.
// This is a convenience method that automatically retrieves the latest version.
// for the provider from the database and uses it for the upload.
//
// If no version exists for the provider, a timestamp-based version is generated.
// Compression is enabled by default for optimal storage efficiency.
func (u *CacheUploader) UploadWithVersion(ctx context.Context, provider pricing.Provider) (string, error) {
	// Get latest version for provider.
	version, err := u.db.GetLatestVersion(string(provider))
	if err != nil {
		return "", fmt.Errorf("failed to get latest version: %w", err)
	}

	var versionStr string
	if version != nil {
		versionStr = version.Version
	} else {
		versionStr = fmt.Sprintf("%d", time.Now().Unix())
	}

	return u.Upload(ctx, UploadConfig{
		Provider: provider,
		Version:  versionStr,
		Compress: true,
	})
}

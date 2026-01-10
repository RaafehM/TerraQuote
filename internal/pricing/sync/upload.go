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
type CacheUploader struct {
	db      *cache.DB
	backend storage.StorageBackend
}

// NewCacheUploader creates a new cache uploader.
func NewCacheUploader(db *cache.DB, backend storage.StorageBackend) *CacheUploader {
	return &CacheUploader{
		db:      db,
		backend: backend,
	}
}

// UploadConfig holds configuration for cache upload.
type UploadConfig struct {
	// Provider is the cloud provider to upload (empty for all providers).
	Provider pricing.Provider

	// Version is the version identifier for this upload.
	Version string

	// Compress enables compression of the cache file.
	Compress bool
}

// Upload uploads the pricing cache to the configured storage backend.
func (u *CacheUploader) Upload(ctx context.Context, cfg UploadConfig) (string, error) {
	// Get cache file path from database
	cachePath := u.db.DBPath()
	if cachePath == "" || cachePath == ":memory:" {
		return "", fmt.Errorf("database path not available or in-memory database")
	}

	// Open cache file
	file, err := os.Open(cachePath)
	if err != nil {
		return "", fmt.Errorf("failed to open cache file: %w", err)
	}
	defer file.Close()

	// Calculate checksum
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("failed to calculate checksum: %w", err)
	}
	checksum := hex.EncodeToString(hasher.Sum(nil))

	// Reset file pointer
	if _, err := file.Seek(0, 0); err != nil {
		return "", fmt.Errorf("failed to seek file: %w", err)
	}

	// Get file info for size
	fileInfo, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}

	// Determine artifact name
	version := cfg.Version
	if version == "" {
		version = fmt.Sprintf("%d", time.Now().Unix())
	}

	artifactName := fmt.Sprintf("pricing-cache-%s.db", version)
	if cfg.Provider != "" {
		artifactName = fmt.Sprintf("pricing-cache-%s-%s.db", string(cfg.Provider), version)
	}

	// Prepare metadata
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

	// Upload to storage
	path, err := u.backend.Upload(ctx, artifactName, file, metadata)
	if err != nil {
		return "", fmt.Errorf("failed to upload to storage: %w", err)
	}

	return path, nil
}

// UploadWithVersion uploads the cache using version from database.
func (u *CacheUploader) UploadWithVersion(ctx context.Context, provider pricing.Provider) (string, error) {
	// Get latest version for provider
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

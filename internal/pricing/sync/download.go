// Package sync provides pricing data synchronization orchestration for terraquote.
package sync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/storage"
)

// CacheDownloader handles downloading pricing cache from artifact storage.
// This enables CI/CD pipelines and other environments to quickly obtain.
// a pre-synced pricing cache without running a full sync operation.
type CacheDownloader struct {
	// backend is the storage backend where the cache will be downloaded from.
	backend storage.StorageBackend
}

// NewCacheDownloader creates a new cache downloader with the given storage backend.
// The downloader can download specific versions or the latest available cache.
func NewCacheDownloader(backend storage.StorageBackend) *CacheDownloader {
	return &CacheDownloader{
		backend: backend,
	}
}

// DownloadConfig holds configuration for cache download operations.
type DownloadConfig struct {
	// Path is the artifact path to download from storage.
	// This is the direct path/identifier in the storage backend.
	Path string

	// Version is the version to download (alternative to Path).
	// If specified, the artifact name is constructed as "pricing-cache-{provider}-{version}.db".
	Version string

	// Provider is the cloud provider to download (used with Version).
	// This is used to construct the artifact name when Version is specified.
	Provider pricing.Provider

	// TargetPath is the local path to save the cache file.
	// If empty, uses a default cache location in the system temp directory.
	TargetPath string

	// VerifyChecksum verifies the SHA256 checksum after download.
	// If enabled, the downloaded file's checksum is calculated and compared.
	// against the checksum stored in metadata. Download fails if they don't match.
	VerifyChecksum bool
}

// Download downloads the pricing cache from storage.
// The cache file is downloaded to the target path, with optional checksum verification.
// to ensure data integrity. The file size is also verified against metadata if available.
//
// If verification fails (checksum mismatch or size mismatch), the downloaded file.
// is automatically cleaned up and an error is returned.
//
// Returns the path where the cache file was saved, or an error if the download fails.
func (d *CacheDownloader) Download(ctx context.Context, cfg DownloadConfig) (string, error) {
	// Determine artifact path.
	path := cfg.Path
	if path == "" && cfg.Version != "" {
		artifactName := fmt.Sprintf("pricing-cache-%s.db", cfg.Version)
		if cfg.Provider != "" {
			artifactName = fmt.Sprintf("pricing-cache-%s-%s.db", string(cfg.Provider), cfg.Version)
		}
		path = artifactName
	}

	if path == "" {
		return "", fmt.Errorf("path or version must be specified")
	}

	// Download from storage.
	reader, metadata, err := d.backend.Download(ctx, path)
	if err != nil {
		return "", fmt.Errorf("failed to download from storage: %w", err)
	}
	defer reader.Close()

	// Determine target path.
	targetPath := cfg.TargetPath
	if targetPath == "" {
		// Use default cache location.
		cacheDir := filepath.Join(os.TempDir(), "terraquote-cache")
		if err := os.MkdirAll(cacheDir, 0755); err != nil {
			return "", fmt.Errorf("failed to create cache directory: %w", err)
		}
		targetPath = filepath.Join(cacheDir, filepath.Base(path))
	}

	// Create target directory if needed.
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create target directory: %w", err)
	}

	// Create target file.
	file, err := os.Create(targetPath)
	if err != nil {
		return "", fmt.Errorf("failed to create target file: %w", err)
	}
	defer file.Close()

	// Copy data from storage to local file, calculating checksum in parallel if verification is enabled.
	// Using MultiWriter allows us to write to both the file and the hash calculator simultaneously,.
	// avoiding the need to read the file twice (once for download, once for checksum).
	var hasher hash.Hash
	if cfg.VerifyChecksum && metadata.Checksum != "" {
		hasher = sha256.New()
	}

	var writer io.Writer = file
	if hasher != nil {
		writer = io.MultiWriter(file, hasher)
	}

	written, err := io.Copy(writer, reader)
	if err != nil {
		os.Remove(targetPath) // Clean up on error
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	// Verify checksum if requested and available in metadata.
	// Checksum verification ensures the file wasn't corrupted during download or storage.
	if cfg.VerifyChecksum && metadata.Checksum != "" {
		calculatedChecksum := hex.EncodeToString(hasher.Sum(nil))
		if calculatedChecksum != metadata.Checksum {
			os.Remove(targetPath) // Clean up corrupted file
			return "", fmt.Errorf("checksum mismatch: expected %s, got %s", metadata.Checksum, calculatedChecksum)
		}
	}

	// Verify file size matches metadata if available.
	// Size verification provides an additional integrity check and helps catch.
	// incomplete downloads or truncation issues.
	if metadata.Size > 0 && written != metadata.Size {
		os.Remove(targetPath) // Clean up incomplete file
		return "", fmt.Errorf("size mismatch: expected %d, got %d", metadata.Size, written)
	}

	return targetPath, nil
}

// DownloadLatest downloads the latest cache for a provider.
// This is a convenience method that lists available artifacts, finds the one.
// with the most recent date, and downloads it.
//
// The provider parameter is used to filter artifacts by provider-specific prefix.
// If empty, downloads the latest cache for all providers.
//
// Checksum verification is enabled by default to ensure data integrity.
func (d *CacheDownloader) DownloadLatest(ctx context.Context, provider pricing.Provider, targetPath string) (string, error) {
	// List artifacts to find latest.
	prefix := ""
	if provider != "" {
		prefix = fmt.Sprintf("pricing-cache-%s-", string(provider))
	} else {
		prefix = "pricing-cache-"
	}

	artifacts, err := d.backend.List(ctx, prefix)
	if err != nil {
		return "", fmt.Errorf("failed to list artifacts: %w", err)
	}

	if len(artifacts) == 0 {
		return "", fmt.Errorf("no artifacts found")
	}

	// Find the artifact with the most recent date.
	// This assumes artifacts are named with timestamps or have date metadata.
	// The latest artifact represents the most up-to-date pricing cache.
	var latest storage.ArtifactInfo
	for _, artifact := range artifacts {
		if latest.Metadata.Date.IsZero() || artifact.Metadata.Date.After(latest.Metadata.Date) {
			latest = artifact
		}
	}

	// Download latest.
	return d.Download(ctx, DownloadConfig{
		Path:           latest.Path,
		TargetPath:     targetPath,
		VerifyChecksum: true,
	})
}

// LoadCache loads a downloaded cache file into a database instance.
// This opens an existing SQLite database file and returns a DB instance.
// that can be used to query the cached pricing data.
//
// The cache file must already exist at the given path. This function does not
// create a new database - it opens an existing one that was downloaded from storage.
//
// This is useful in CI/CD scenarios where a cache is downloaded and then used.
// for cost estimation without needing to run a full sync.
func LoadCache(cachePath string) (*cache.DB, error) {
	// Verify file exists.
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("cache file does not exist: %s", cachePath)
	}

	// Create database instance pointing to the existing cache file.
	// The database file must already exist at this path (downloaded from storage).
	// We open it directly rather than creating a new one, so all the cached data.
	// is immediately available for queries.
	db, err := cache.NewDB(cache.Config{
		DBPath: cachePath,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open cache: %w", err)
	}

	return db, nil
}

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
type CacheDownloader struct {
	backend storage.StorageBackend
}

// NewCacheDownloader creates a new cache downloader.
func NewCacheDownloader(backend storage.StorageBackend) *CacheDownloader {
	return &CacheDownloader{
		backend: backend,
	}
}

// DownloadConfig holds configuration for cache download.
type DownloadConfig struct {
	// Path is the artifact path to download.
	Path string

	// Version is the version to download (alternative to Path).
	Version string

	// Provider is the cloud provider to download (used with Version).
	Provider pricing.Provider

	// TargetPath is the local path to save the cache file.
	// If empty, uses default cache location.
	TargetPath string

	// VerifyChecksum verifies the checksum after download.
	VerifyChecksum bool
}

// Download downloads the pricing cache from storage.
func (d *CacheDownloader) Download(ctx context.Context, cfg DownloadConfig) (string, error) {
	// Determine artifact path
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

	// Download from storage
	reader, metadata, err := d.backend.Download(ctx, path)
	if err != nil {
		return "", fmt.Errorf("failed to download from storage: %w", err)
	}
	defer reader.Close()

	// Determine target path
	targetPath := cfg.TargetPath
	if targetPath == "" {
		// Use default cache location
		cacheDir := filepath.Join(os.TempDir(), "terraquote-cache")
		if err := os.MkdirAll(cacheDir, 0755); err != nil {
			return "", fmt.Errorf("failed to create cache directory: %w", err)
		}
		targetPath = filepath.Join(cacheDir, filepath.Base(path))
	}

	// Create target directory if needed
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create target directory: %w", err)
	}

	// Create target file
	file, err := os.Create(targetPath)
	if err != nil {
		return "", fmt.Errorf("failed to create target file: %w", err)
	}
	defer file.Close()

	// Copy data and calculate checksum if verification is enabled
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

	// Verify checksum if requested
	if cfg.VerifyChecksum && metadata.Checksum != "" {
		calculatedChecksum := hex.EncodeToString(hasher.Sum(nil))
		if calculatedChecksum != metadata.Checksum {
			os.Remove(targetPath) // Clean up on error
			return "", fmt.Errorf("checksum mismatch: expected %s, got %s", metadata.Checksum, calculatedChecksum)
		}
	}

	// Verify size if available
	if metadata.Size > 0 && written != metadata.Size {
		os.Remove(targetPath) // Clean up on error
		return "", fmt.Errorf("size mismatch: expected %d, got %d", metadata.Size, written)
	}

	return targetPath, nil
}

// DownloadLatest downloads the latest cache for a provider.
func (d *CacheDownloader) DownloadLatest(ctx context.Context, provider pricing.Provider, targetPath string) (string, error) {
	// List artifacts to find latest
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

	// Find latest by date
	var latest storage.ArtifactInfo
	for _, artifact := range artifacts {
		if latest.Metadata.Date.IsZero() || artifact.Metadata.Date.After(latest.Metadata.Date) {
			latest = artifact
		}
	}

	// Download latest
	return d.Download(ctx, DownloadConfig{
		Path:          latest.Path,
		TargetPath:    targetPath,
		VerifyChecksum: true,
	})
}

// LoadCache loads a downloaded cache file into a database instance.
func LoadCache(cachePath string) (*cache.DB, error) {
	// Verify file exists
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("cache file does not exist: %s", cachePath)
	}

	// Create database instance pointing to the cache file
	// Note: The database must already exist at this path
	// We open it directly rather than creating a new one
	db, err := cache.NewDB(cache.Config{
		DBPath: cachePath,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open cache: %w", err)
	}

	return db, nil
}

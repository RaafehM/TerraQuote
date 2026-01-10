// Package storage provides artifact storage backends for pricing data snapshots.
package storage

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/google/go-github/v60/github"
	"golang.org/x/oauth2"
)

// GitHubConfig holds configuration for GitHub Releases storage.
type GitHubConfig struct {
	// Owner is the GitHub repository owner (username or organization).
	Owner string

	// Repo is the GitHub repository name.
	Repo string

	// Token is the GitHub personal access token.
	// Required for private repositories or to create releases.
	Token string

	// Compress enables gzip compression for uploads.
	Compress bool
}

// GitHubBackend implements StorageBackend using GitHub Releases.
type GitHubBackend struct {
	client   *github.Client
	owner    string
	repo     string
	compress bool
}

// NewGitHubBackend creates a new GitHub Releases storage backend.
func NewGitHubBackend(cfg GitHubConfig) (*GitHubBackend, error) {
	if cfg.Owner == "" {
		return nil, ErrInvalidConfig{Message: "Owner is required for GitHub storage backend"}
	}
	if cfg.Repo == "" {
		return nil, ErrInvalidConfig{Message: "Repo is required for GitHub storage backend"}
	}

	// Create GitHub client
	var client *github.Client
	if cfg.Token != "" {
		ctx := context.Background()
		ts := oauth2.StaticTokenSource(
			&oauth2.Token{AccessToken: cfg.Token},
		)
		tc := oauth2.NewClient(ctx, ts)
		client = github.NewClient(tc)
	} else {
		// Unauthenticated client (limited API access)
		client = github.NewClient(nil)
	}

	return &GitHubBackend{
		client:   client,
		owner:    cfg.Owner,
		repo:     cfg.Repo,
		compress: cfg.Compress,
	}, nil
}

// Upload uploads an artifact to GitHub Releases.
// The artifact is uploaded as a release asset to a release tagged with the version.
func (b *GitHubBackend) Upload(ctx context.Context, name string, reader io.Reader, metadata Metadata) (string, error) {
	if metadata.Version == "" {
		return "", fmt.Errorf("version is required for GitHub Releases upload")
	}

	// Read all data first to calculate checksum and optionally compress
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read data: %w", err)
	}

	// Calculate checksum
	hasher := sha256.New()
	hasher.Write(data)
	checksum := hex.EncodeToString(hasher.Sum(nil))

	// Compress if enabled
	var body io.Reader = bytes.NewReader(data)
	var bodySize int64 = int64(len(data))
	assetName := name
	if b.compress {
		var compressed bytes.Buffer
		gzWriter := gzip.NewWriter(&compressed)
		if _, err := gzWriter.Write(data); err != nil {
			return "", fmt.Errorf("failed to compress data: %w", err)
		}
		if err := gzWriter.Close(); err != nil {
			return "", fmt.Errorf("failed to close gzip writer: %w", err)
		}
		body = bytes.NewReader(compressed.Bytes())
		bodySize = int64(compressed.Len())
		assetName = name + ".gz"
	}

	// Update metadata
	metadata.Checksum = checksum
	metadata.Size = bodySize

	// Get or create release
	release, err := b.getOrCreateRelease(ctx, metadata.Version, metadata)
	if err != nil {
		return "", fmt.Errorf("failed to get or create release: %w", err)
	}

	// Upload asset
	// GitHub API requires *os.File, so we write to a temp file first
	tmpFile, err := os.CreateTemp("", "github-upload-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := io.Copy(tmpFile, body); err != nil {
		return "", fmt.Errorf("failed to write to temp file: %w", err)
	}

	if _, err := tmpFile.Seek(0, 0); err != nil {
		return "", fmt.Errorf("failed to seek temp file: %w", err)
	}

	opts := &github.UploadOptions{
		Name: assetName,
	}
	asset, _, err := b.client.Repositories.UploadReleaseAsset(ctx, b.owner, b.repo, *release.ID, opts, tmpFile)
	if err != nil {
		return "", fmt.Errorf("failed to upload asset: %w", err)
	}

	return *asset.BrowserDownloadURL, nil
}

// Download downloads an artifact from GitHub Releases.
func (b *GitHubBackend) Download(ctx context.Context, path string) (io.ReadCloser, Metadata, error) {
	// Parse path to extract version and asset name
	// Path format: https://github.com/owner/repo/releases/download/v1.0.0/asset.gz
	// Or: v1.0.0/asset.gz
	parts := strings.Split(path, "/")
	var version, assetName string
	if strings.Contains(path, "releases/download/") {
		// Full URL format
		idx := -1
		for i, part := range parts {
			if part == "download" && i+1 < len(parts) {
				idx = i + 1
				break
			}
		}
		if idx > 0 && idx < len(parts) {
			version = parts[idx]
			if idx+1 < len(parts) {
				assetName = parts[idx+1]
			}
		}
	} else {
		// Simple format: version/asset
		if len(parts) >= 2 {
			version = parts[0]
			assetName = parts[1]
		} else {
			return nil, Metadata{}, fmt.Errorf("invalid path format: %s", path)
		}
	}

	if version == "" || assetName == "" {
		return nil, Metadata{}, fmt.Errorf("invalid path format: %s", path)
	}

	// Get release
	release, _, err := b.client.Repositories.GetReleaseByTag(ctx, b.owner, b.repo, version)
	if err != nil {
		return nil, Metadata{}, fmt.Errorf("failed to get release: %w", err)
	}

	// Find asset
	var asset *github.ReleaseAsset
	for _, a := range release.Assets {
		if *a.Name == assetName {
			asset = a
			break
		}
	}

	if asset == nil {
		return nil, Metadata{}, fmt.Errorf("asset not found: %s", assetName)
	}

	// Download asset
	reader, _, err := b.client.Repositories.DownloadReleaseAsset(ctx, b.owner, b.repo, *asset.ID, nil)
	if err != nil {
		return nil, Metadata{}, fmt.Errorf("failed to download asset: %w", err)
	}

	// Extract metadata from release
	metadata := Metadata{
		Version:  version,
		Size:     int64(*asset.Size),
		Date:     asset.CreatedAt.Time,
		Extra:    make(map[string]string),
	}

	// Decompress if needed
	if strings.HasSuffix(assetName, ".gz") {
		gzReader, err := gzip.NewReader(reader)
		if err != nil {
			reader.Close()
			return nil, Metadata{}, fmt.Errorf("failed to create gzip reader: %w", err)
		}
		reader = &gzipReadCloser{
			gz:   gzReader,
			body: reader,
		}
	}

	return reader, metadata, nil
}

// List lists all artifacts in GitHub Releases matching the prefix.
func (b *GitHubBackend) List(ctx context.Context, prefix string) ([]ArtifactInfo, error) {
	// List all releases
	releases, _, err := b.client.Repositories.ListReleases(ctx, b.owner, b.repo, &github.ListOptions{
		PerPage: 100,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list releases: %w", err)
	}

	var artifacts []ArtifactInfo
	for _, release := range releases {
		version := *release.TagName

		// List assets for this release
		for _, asset := range release.Assets {
			assetName := *asset.Name

			// Check prefix match
			if prefix != "" && !strings.HasPrefix(assetName, prefix) {
				continue
			}

			// Remove .gz suffix if present for display
			displayName := assetName
			if strings.HasSuffix(assetName, ".gz") {
				displayName = strings.TrimSuffix(assetName, ".gz")
			}

			path := version + "/" + displayName

			metadata := Metadata{
				Version: version,
				Size:    int64(*asset.Size),
				Date:    asset.CreatedAt.Time,
				Extra:   make(map[string]string),
			}

			artifacts = append(artifacts, ArtifactInfo{
				Path:     path,
				Metadata: metadata,
			})
		}
	}

	return artifacts, nil
}

// Delete deletes an artifact from GitHub Releases.
func (b *GitHubBackend) Delete(ctx context.Context, path string) error {
	// Parse path to extract version and asset ID
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return fmt.Errorf("invalid path format: %s", path)
	}

	version := parts[0]
	assetName := parts[1]

	// Get release
	release, _, err := b.client.Repositories.GetReleaseByTag(ctx, b.owner, b.repo, version)
	if err != nil {
		return fmt.Errorf("failed to get release: %w", err)
	}

	// Find and delete asset
	for _, asset := range release.Assets {
		if *asset.Name == assetName || *asset.Name == assetName+".gz" {
			_, err := b.client.Repositories.DeleteReleaseAsset(ctx, b.owner, b.repo, *asset.ID)
			if err != nil {
				return fmt.Errorf("failed to delete asset: %w", err)
			}
			return nil
		}
	}

	return fmt.Errorf("asset not found: %s", assetName)
}

// Exists checks if an artifact exists in GitHub Releases.
func (b *GitHubBackend) Exists(ctx context.Context, path string) (bool, error) {
	// Parse path
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return false, nil
	}

	version := parts[0]
	assetName := parts[1]

	// Get release
	release, _, err := b.client.Repositories.GetReleaseByTag(ctx, b.owner, b.repo, version)
	if err != nil {
		return false, nil // Release doesn't exist
	}

	// Check if asset exists
	for _, asset := range release.Assets {
		if *asset.Name == assetName || *asset.Name == assetName+".gz" {
			return true, nil
		}
	}

	return false, nil
}

// getOrCreateRelease gets an existing release or creates a new one.
func (b *GitHubBackend) getOrCreateRelease(ctx context.Context, version string, metadata Metadata) (*github.RepositoryRelease, error) {
	// Try to get existing release
	release, _, err := b.client.Repositories.GetReleaseByTag(ctx, b.owner, b.repo, version)
	if err == nil {
		return release, nil
	}

	// Create new release
	releaseName := fmt.Sprintf("Pricing Data %s", version)
	releaseBody := fmt.Sprintf("Pricing data snapshot\n\nProvider: %s\nDate: %s\nChecksum: %s",
		metadata.Provider, metadata.Date.Format(time.RFC3339), metadata.Checksum)

	newRelease := &github.RepositoryRelease{
		TagName: github.String(version),
		Name:    github.String(releaseName),
		Body:    github.String(releaseBody),
	}

	release, _, err = b.client.Repositories.CreateRelease(ctx, b.owner, b.repo, newRelease)
	if err != nil {
		return nil, fmt.Errorf("failed to create release: %w", err)
	}

	return release, nil
}


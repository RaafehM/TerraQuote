// Package storage provides artifact storage backends for pricing data snapshots.
package storage

import (
	"context"
	"io"
	"time"
)

// Metadata contains metadata about a stored artifact.
type Metadata struct {
	// Version is the version identifier for the artifact.
	Version string

	// Checksum is the checksum (SHA256) of the artifact.
	Checksum string

	// Date is the timestamp when the artifact was created.
	Date time.Time

	// Size is the size of the artifact in bytes.
	Size int64

	// Provider is the cloud provider this artifact contains data for.
	// Empty string means all providers.
	Provider string

	// Additional metadata as key-value pairs.
	Extra map[string]string
}

// StorageBackend is the interface for artifact storage backends.
// This provides a pluggable storage system that supports multiple backends.
// (local filesystem, S3, GitHub Releases) with a common interface.
// Implementations handle backend-specific details like authentication, compression,.
// and metadata storage.
type StorageBackend interface {
	// Upload uploads an artifact to the storage backend.
	// The artifact is read from the provided reader and stored with the given name.
	// Metadata is stored alongside the artifact for retrieval and verification.
	// Returns the artifact path/identifier where it was stored, or an error.
	Upload(ctx context.Context, name string, reader io.Reader, metadata Metadata) (string, error)

	// Download downloads an artifact from the storage backend.
	// The artifact is identified by its path/identifier.
	// Returns a reader for the artifact content (caller must close it), the metadata,.
	// and any error encountered during download.
	Download(ctx context.Context, path string) (io.ReadCloser, Metadata, error)

	// List lists all artifacts matching the given prefix/filter.
	// This is useful for finding the latest artifact or listing all available caches.
	// Returns a list of artifact paths and their metadata, or an error.
	List(ctx context.Context, prefix string) ([]ArtifactInfo, error)

	// Delete deletes an artifact from the storage backend.
	// This permanently removes the artifact and its metadata.
	// Returns an error if the artifact doesn't exist or deletion fails.
	Delete(ctx context.Context, path string) error

	// Exists checks if an artifact exists at the given path.
	// This is a lightweight check that doesn't download the artifact.
	// Returns true if the artifact exists, false otherwise, and any error.
	Exists(ctx context.Context, path string) (bool, error)
}

// ArtifactInfo contains information about an artifact in storage.
type ArtifactInfo struct {
	// Path is the path/identifier of the artifact.
	Path string

	// Metadata contains the artifact metadata.
	Metadata Metadata
}

// Config holds configuration for storage backends.
type Config struct {
	// Type is the storage backend type (e.g., "s3", "github", "local").
	Type string

	// S3Config is the S3 storage configuration (if Type is "s3").
	// Defined in s3.go
	S3Config interface{}

	// GitHubConfig is the GitHub storage configuration (if Type is "github").
	// Defined in github.go
	GitHubConfig interface{}

	// LocalConfig is the local filesystem storage configuration (if Type is "local").
	// Defined in local.go
	LocalConfig interface{}
}

// NewStorageBackend creates a new storage backend based on the configuration.
// This is a factory function that instantiates the appropriate backend implementation.
// (S3, GitHub, or Local) based on the Type field in the configuration.
//
// The configuration must include the appropriate config struct (S3Config, GitHubConfig, or LocalConfig).
// matching the Type. Returns an error if the configuration is invalid or incomplete.
func NewStorageBackend(cfg Config) (StorageBackend, error) {
	switch cfg.Type {
	case "s3":
		if cfg.S3Config == nil {
			return nil, ErrInvalidConfig{Message: "S3Config is required for S3 storage backend"}
		}
		s3Config, ok := cfg.S3Config.(S3Config)
		if !ok {
			return nil, ErrInvalidConfig{Message: "S3Config has invalid type"}
		}
		return NewS3Backend(s3Config)
	case "github":
		if cfg.GitHubConfig == nil {
			return nil, ErrInvalidConfig{Message: "GitHubConfig is required for GitHub storage backend"}
		}
		githubConfig, ok := cfg.GitHubConfig.(GitHubConfig)
		if !ok {
			return nil, ErrInvalidConfig{Message: "GitHubConfig has invalid type"}
		}
		return NewGitHubBackend(githubConfig)
	case "local":
		if cfg.LocalConfig == nil {
			return nil, ErrInvalidConfig{Message: "LocalConfig is required for local storage backend"}
		}
		localConfig, ok := cfg.LocalConfig.(LocalConfig)
		if !ok {
			return nil, ErrInvalidConfig{Message: "LocalConfig has invalid type"}
		}
		return NewLocalBackend(localConfig)
	default:
		return nil, ErrInvalidConfig{Message: "unknown storage backend type: " + cfg.Type}
	}
}

// ErrInvalidConfig is returned when storage configuration is invalid.
type ErrInvalidConfig struct {
	Message string
}

func (e ErrInvalidConfig) Error() string {
	return "invalid storage config: " + e.Message
}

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
type StorageBackend interface {
	// Upload uploads an artifact to the storage backend.
	// Returns the artifact path/identifier and metadata.
	Upload(ctx context.Context, name string, reader io.Reader, metadata Metadata) (string, error)

	// Download downloads an artifact from the storage backend.
	// Returns a reader for the artifact content and metadata.
	Download(ctx context.Context, path string) (io.ReadCloser, Metadata, error)

	// List lists all artifacts matching the given prefix/filter.
	// Returns a list of artifact paths and their metadata.
	List(ctx context.Context, prefix string) ([]ArtifactInfo, error)

	// Delete deletes an artifact from the storage backend.
	Delete(ctx context.Context, path string) error

	// Exists checks if an artifact exists at the given path.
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

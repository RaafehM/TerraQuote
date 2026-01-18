//go:build unit
// +build unit

package pricing_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/pricing/storage"
)

func TestNewStorageBackend_InvalidType(t *testing.T) {
	cfg := storage.Config{
		Type: "invalid",
	}

	_, err := storage.NewStorageBackend(cfg)
	if err == nil {
		t.Error("storage.NewStorageBackend() error = nil, want error for invalid type")
	}

	var invalidErr storage.ErrInvalidConfig
	if !errors.As(err, &invalidErr) {
		t.Errorf("storage.NewStorageBackend() error type = %T, want storage.ErrInvalidConfig", err)
	}
}

func TestNewStorageBackend_S3_MissingConfig(t *testing.T) {
	cfg := storage.Config{
		Type: "s3",
	}

	_, err := storage.NewStorageBackend(cfg)
	if err == nil {
		t.Error("storage.NewStorageBackend() error = nil, want error for missing S3Config")
	}

	var invalidErr storage.ErrInvalidConfig
	if !errors.As(err, &invalidErr) {
		t.Errorf("storage.NewStorageBackend() error type = %T, want storage.ErrInvalidConfig", err)
	}
}

func TestNewStorageBackend_GitHub_MissingConfig(t *testing.T) {
	cfg := storage.Config{
		Type: "github",
	}

	_, err := storage.NewStorageBackend(cfg)
	if err == nil {
		t.Error("storage.NewStorageBackend() error = nil, want error for missing GitHubConfig")
	}

	var invalidErr storage.ErrInvalidConfig
	if !errors.As(err, &invalidErr) {
		t.Errorf("storage.NewStorageBackend() error type = %T, want storage.ErrInvalidConfig", err)
	}
}

func TestNewStorageBackend_Local_MissingConfig(t *testing.T) {
	cfg := storage.Config{
		Type: "local",
	}

	_, err := storage.NewStorageBackend(cfg)
	if err == nil {
		t.Error("storage.NewStorageBackend() error = nil, want error for missing LocalConfig")
	}

	var invalidErr storage.ErrInvalidConfig
	if !errors.As(err, &invalidErr) {
		t.Errorf("storage.NewStorageBackend() error type = %T, want storage.ErrInvalidConfig", err)
	}
}

func TestErrInvalidConfig_Error(t *testing.T) {
	err := storage.ErrInvalidConfig{Message: "test error"}
	errorMsg := err.Error()

	if errorMsg == "" {
		t.Error("storage.ErrInvalidConfig.Error() returned empty string")
	}

	if !strings.Contains(errorMsg, "test error") {
		t.Errorf("storage.ErrInvalidConfig.Error() = %q, want to contain 'test error'", errorMsg)
	}
}

func TestMetadata(t *testing.T) {
	metadata := storage.Metadata{
		Version:  "v1.0.0",
		Checksum: "abc123",
		Date:     time.Now(),
		Size:     1024,
		Provider: "aws",
		Extra:    map[string]string{"key": "value"},
	}

	if metadata.Version != "v1.0.0" {
		t.Errorf("storage.Metadata.Version = %q, want 'v1.0.0'", metadata.Version)
	}

	if metadata.Checksum != "abc123" {
		t.Errorf("storage.Metadata.Checksum = %q, want 'abc123'", metadata.Checksum)
	}

	if metadata.Size != 1024 {
		t.Errorf("storage.Metadata.Size = %d, want 1024", metadata.Size)
	}

	if metadata.Provider != "aws" {
		t.Errorf("storage.Metadata.Provider = %q, want 'aws'", metadata.Provider)
	}

	if metadata.Extra["key"] != "value" {
		t.Errorf("storage.Metadata.Extra['key'] = %q, want 'value'", metadata.Extra["key"])
	}
}

func TestArtifactInfo(t *testing.T) {
	info := storage.ArtifactInfo{
		Path: "path/to/artifact",
		Metadata: storage.Metadata{
			Version: "v1.0.0",
			Date:    time.Now(),
		},
	}

	if info.Path != "path/to/artifact" {
		t.Errorf("storage.ArtifactInfo.Path = %q, want 'path/to/artifact'", info.Path)
	}

	if info.Metadata.Version != "v1.0.0" {
		t.Errorf("storage.ArtifactInfo.storage.Metadata.Version = %q, want 'v1.0.0'", info.Metadata.Version)
	}
}

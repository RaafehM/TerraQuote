package storage

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewStorageBackend_InvalidType(t *testing.T) {
	cfg := Config{
		Type: "invalid",
	}

	_, err := NewStorageBackend(cfg)
	if err == nil {
		t.Error("NewStorageBackend() error = nil, want error for invalid type")
	}

	var invalidErr ErrInvalidConfig
	if !errors.As(err, &invalidErr) {
		t.Errorf("NewStorageBackend() error type = %T, want ErrInvalidConfig", err)
	}
}

func TestNewStorageBackend_S3_MissingConfig(t *testing.T) {
	cfg := Config{
		Type: "s3",
	}

	_, err := NewStorageBackend(cfg)
	if err == nil {
		t.Error("NewStorageBackend() error = nil, want error for missing S3Config")
	}

	var invalidErr ErrInvalidConfig
	if !errors.As(err, &invalidErr) {
		t.Errorf("NewStorageBackend() error type = %T, want ErrInvalidConfig", err)
	}
}

func TestNewStorageBackend_GitHub_MissingConfig(t *testing.T) {
	cfg := Config{
		Type: "github",
	}

	_, err := NewStorageBackend(cfg)
	if err == nil {
		t.Error("NewStorageBackend() error = nil, want error for missing GitHubConfig")
	}

	var invalidErr ErrInvalidConfig
	if !errors.As(err, &invalidErr) {
		t.Errorf("NewStorageBackend() error type = %T, want ErrInvalidConfig", err)
	}
}

func TestNewStorageBackend_Local_MissingConfig(t *testing.T) {
	cfg := Config{
		Type: "local",
	}

	_, err := NewStorageBackend(cfg)
	if err == nil {
		t.Error("NewStorageBackend() error = nil, want error for missing LocalConfig")
	}

	var invalidErr ErrInvalidConfig
	if !errors.As(err, &invalidErr) {
		t.Errorf("NewStorageBackend() error type = %T, want ErrInvalidConfig", err)
	}
}

func TestErrInvalidConfig_Error(t *testing.T) {
	err := ErrInvalidConfig{Message: "test error"}
	errorMsg := err.Error()

	if errorMsg == "" {
		t.Error("ErrInvalidConfig.Error() returned empty string")
	}

	if !strings.Contains(errorMsg, "test error") {
		t.Errorf("ErrInvalidConfig.Error() = %q, want to contain 'test error'", errorMsg)
	}
}

func TestMetadata(t *testing.T) {
	metadata := Metadata{
		Version:  "v1.0.0",
		Checksum: "abc123",
		Date:     time.Now(),
		Size:     1024,
		Provider: "aws",
		Extra:    map[string]string{"key": "value"},
	}

	if metadata.Version != "v1.0.0" {
		t.Errorf("Metadata.Version = %q, want 'v1.0.0'", metadata.Version)
	}

	if metadata.Checksum != "abc123" {
		t.Errorf("Metadata.Checksum = %q, want 'abc123'", metadata.Checksum)
	}

	if metadata.Size != 1024 {
		t.Errorf("Metadata.Size = %d, want 1024", metadata.Size)
	}

	if metadata.Provider != "aws" {
		t.Errorf("Metadata.Provider = %q, want 'aws'", metadata.Provider)
	}

	if metadata.Extra["key"] != "value" {
		t.Errorf("Metadata.Extra['key'] = %q, want 'value'", metadata.Extra["key"])
	}
}

func TestArtifactInfo(t *testing.T) {
	info := ArtifactInfo{
		Path: "path/to/artifact",
		Metadata: Metadata{
			Version: "v1.0.0",
			Date:    time.Now(),
		},
	}

	if info.Path != "path/to/artifact" {
		t.Errorf("ArtifactInfo.Path = %q, want 'path/to/artifact'", info.Path)
	}

	if info.Metadata.Version != "v1.0.0" {
		t.Errorf("ArtifactInfo.Metadata.Version = %q, want 'v1.0.0'", info.Metadata.Version)
	}
}

//go:build unit
// +build unit

package pricing_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/pricing/storage"
)

func TestNewLocalBackend_MissingBasePath(t *testing.T) {
	cfg := storage.LocalConfig{}

	_, err := storage.NewLocalBackend(cfg)
	if err == nil {
		t.Error("storage.NewLocalBackend() error = nil, want error for missing BasePath")
	}
}

func TestNewLocalBackend_Valid(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := storage.LocalConfig{
		BasePath: tmpDir,
	}

	backend, err := storage.NewLocalBackend(cfg)
	if err != nil {
		t.Fatalf("storage.NewLocalBackend() error = %v", err)
	}

	if backend == nil {
		t.Fatal("storage.NewLocalBackend() returned nil backend")
	}
}

func TestLocalBackend_Upload(t *testing.T) {
	tmpDir := t.TempDir()

	backend, err := storage.NewLocalBackend(storage.LocalConfig{BasePath: tmpDir})
	if err != nil {
		t.Fatalf("storage.NewLocalBackend() error = %v", err)
	}

	ctx := context.Background()
	reader := strings.NewReader("test content")
	metadata := storage.Metadata{
		Version:  "v1.0.0",
		Date:     time.Now(),
		Provider: "aws",
	}

	path, err := backend.Upload(ctx, "test/artifact", reader, metadata)
	if err != nil {
		t.Fatalf("Upload() error = %v", err)
	}

	if path != "test/artifact" {
		t.Errorf("Upload() path = %q, want 'test/artifact'", path)
	}

	// Verify file exists.
	filePath := filepath.Join(tmpDir, "test/artifact")
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Error("Upload() file does not exist")
	}
}

func TestLocalBackend_Download(t *testing.T) {
	tmpDir := t.TempDir()

	backend, err := storage.NewLocalBackend(storage.LocalConfig{BasePath: tmpDir})
	if err != nil {
		t.Fatalf("storage.NewLocalBackend() error = %v", err)
	}

	ctx := context.Background()

	// Upload first.
	content := "test content"
	reader := strings.NewReader(content)
	metadata := storage.Metadata{
		Version:  "v1.0.0",
		Date:     time.Now(),
		Provider: "aws",
	}

	_, err = backend.Upload(ctx, "test/artifact", reader, metadata)
	if err != nil {
		t.Fatalf("Upload() error = %v", err)
	}

	// Download.
	downloadReader, downloadMetadata, err := backend.Download(ctx, "test/artifact")
	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	defer downloadReader.Close()

	// Read content.
	downloadedContent, err := io.ReadAll(downloadReader)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}

	if string(downloadedContent) != content {
		t.Errorf("Download() content = %q, want %q", string(downloadedContent), content)
	}

	if downloadMetadata.Version != "v1.0.0" {
		t.Errorf("Download() metadata.Version = %q, want 'v1.0.0'", downloadMetadata.Version)
	}
}

func TestLocalBackend_Download_NotFound(t *testing.T) {
	tmpDir := t.TempDir()

	backend, err := storage.NewLocalBackend(storage.LocalConfig{BasePath: tmpDir})
	if err != nil {
		t.Fatalf("storage.NewLocalBackend() error = %v", err)
	}

	ctx := context.Background()

	_, _, err = backend.Download(ctx, "nonexistent")
	if err == nil {
		t.Error("Download() error = nil, want error for nonexistent file")
	}
}

func TestLocalBackend_List(t *testing.T) {
	tmpDir := t.TempDir()

	backend, err := storage.NewLocalBackend(storage.LocalConfig{BasePath: tmpDir})
	if err != nil {
		t.Fatalf("storage.NewLocalBackend() error = %v", err)
	}

	ctx := context.Background()

	// Upload multiple artifacts.
	artifacts := []string{"test/artifact1", "test/artifact2", "other/artifact3"}
	for _, artifact := range artifacts {
		reader := strings.NewReader("content")
		metadata := storage.Metadata{
			Version: "v1.0.0",
			Date:    time.Now(),
		}
		_, err := backend.Upload(ctx, artifact, reader, metadata)
		if err != nil {
			t.Fatalf("Upload() error = %v", err)
		}
	}

	// List with prefix.
	list, err := backend.List(ctx, "test")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(list) != 2 {
		t.Errorf("List() returned %d artifacts, want 2", len(list))
	}
}

func TestLocalBackend_Delete(t *testing.T) {
	tmpDir := t.TempDir()

	backend, err := storage.NewLocalBackend(storage.LocalConfig{BasePath: tmpDir})
	if err != nil {
		t.Fatalf("storage.NewLocalBackend() error = %v", err)
	}

	ctx := context.Background()

	// Upload first.
	reader := strings.NewReader("content")
	metadata := storage.Metadata{
		Version: "v1.0.0",
		Date:    time.Now(),
	}

	_, err = backend.Upload(ctx, "test/artifact", reader, metadata)
	if err != nil {
		t.Fatalf("Upload() error = %v", err)
	}

	// Delete.
	err = backend.Delete(ctx, "test/artifact")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify file doesn't exist.
	filePath := filepath.Join(tmpDir, "test/artifact")
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Error("Delete() file still exists")
	}
}

func TestLocalBackend_Exists(t *testing.T) {
	tmpDir := t.TempDir()

	backend, err := storage.NewLocalBackend(storage.LocalConfig{BasePath: tmpDir})
	if err != nil {
		t.Fatalf("storage.NewLocalBackend() error = %v", err)
	}

	ctx := context.Background()

	// Upload first.
	reader := strings.NewReader("content")
	metadata := storage.Metadata{
		Version: "v1.0.0",
		Date:    time.Now(),
	}

	_, err = backend.Upload(ctx, "test/artifact", reader, metadata)
	if err != nil {
		t.Fatalf("Upload() error = %v", err)
	}

	// Check exists.
	exists, err := backend.Exists(ctx, "test/artifact")
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}
	if !exists {
		t.Error("Exists() = false, want true")
	}

	// Check nonexistent.
	exists, err = backend.Exists(ctx, "nonexistent")
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}
	if exists {
		t.Error("Exists() = true, want false for nonexistent file")
	}
}

func TestNewStorageBackend_Local(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := storage.Config{
		Type:        "local",
		LocalConfig: storage.LocalConfig{BasePath: tmpDir},
	}

	backend, err := storage.NewStorageBackend(cfg)
	if err != nil {
		t.Fatalf("storage.NewStorageBackend() error = %v", err)
	}

	if backend == nil {
		t.Fatal("storage.NewStorageBackend() returned nil backend")
	}
}

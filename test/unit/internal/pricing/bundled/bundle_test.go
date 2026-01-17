//go:build unit
// +build unit

package pricing_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing/bundled"
)

func TestCreateBundle(t *testing.T) {
	// Create a temporary source database file
	tmpDir := t.TempDir()
	sourceDB := filepath.Join(tmpDir, "source.db")

	// Create a minimal SQLite database file
	file, err := os.Create(sourceDB)
	if err != nil {
		t.Fatalf("Failed to create source database: %v", err)
	}
	file.WriteString("SQLite format 3")
	file.Close()

	// Create output directory
	outputDir := filepath.Join(tmpDir, "output")

	// Create bundle
	entryCounts := map[string]int{
		"aws":   100,
		"azure": 50,
		"gcp":   25,
	}

	bundle, err := bundled.CreateBundle(sourceDB, outputDir, "2025-01-08", entryCounts)
	if err != nil {
		t.Fatalf("Failed to create bundle: %v", err)
	}

	// Verify bundle files exist
	if _, err := os.Stat(bundle.DatabasePath); err != nil {
		t.Errorf("Compressed database file not found: %v", err)
	}

	if _, err := os.Stat(bundle.MetadataPath); err != nil {
		t.Errorf("Metadata file not found: %v", err)
	}

	// Verify metadata
	if bundle.Metadata == nil {
		t.Fatal("Metadata is nil")
	}

	if bundle.Metadata.Version != "2025-01-08" {
		t.Errorf("Expected version 2025-01-08, got %s", bundle.Metadata.Version)
	}

	if bundle.Metadata.TotalEntries != 175 {
		t.Errorf("Expected total entries 175, got %d", bundle.Metadata.TotalEntries)
	}

	if bundle.Metadata.Checksum == "" {
		t.Error("Expected checksum to be set")
	}
}

func TestValidateBundle(t *testing.T) {
	// Create a test bundle
	tmpDir := t.TempDir()
	sourceDB := filepath.Join(tmpDir, "source.db")

	file, err := os.Create(sourceDB)
	if err != nil {
		t.Fatalf("Failed to create source database: %v", err)
	}
	file.WriteString("SQLite format 3")
	file.Close()

	outputDir := filepath.Join(tmpDir, "output")
	entryCounts := map[string]int{"aws": 100}

	bundle, err := bundled.CreateBundle(sourceDB, outputDir, "2025-01-08", entryCounts)
	if err != nil {
		t.Fatalf("Failed to create bundle: %v", err)
	}

	// Validate bundle
	if err := bundled.ValidateBundle(bundle); err != nil {
		t.Errorf("Bundle validation failed: %v", err)
	}
}

func TestLoadMetadata(t *testing.T) {
	// Create a test bundle first
	tmpDir := t.TempDir()
	sourceDB := filepath.Join(tmpDir, "source.db")

	file, err := os.Create(sourceDB)
	if err != nil {
		t.Fatalf("Failed to create source database: %v", err)
	}
	file.WriteString("SQLite format 3")
	file.Close()

	outputDir := filepath.Join(tmpDir, "output")
	entryCounts := map[string]int{"aws": 100}

	bundle, err := bundled.CreateBundle(sourceDB, outputDir, "2025-01-08", entryCounts)
	if err != nil {
		t.Fatalf("Failed to create bundle: %v", err)
	}

	// Load metadata
	loaded, err := bundled.LoadMetadata(bundle.MetadataPath)
	if err != nil {
		t.Fatalf("Failed to load metadata: %v", err)
	}

	if loaded.Version != bundle.Metadata.Version {
		t.Errorf("Version mismatch: expected %s, got %s", bundle.Metadata.Version, loaded.Version)
	}
}

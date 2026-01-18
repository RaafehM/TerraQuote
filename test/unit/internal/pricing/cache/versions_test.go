//go:build unit
// +build unit

package pricing_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// TestCreateVersion tests creating a version record.
func TestCreateVersion(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	err = db.CreateVersion("v1.0.0", "aws", 100)
	if err != nil {
		t.Fatalf("Failed to create version: %v", err)
	}

	// Verify version was created.
	version, err := db.GetVersion("aws", "v1.0.0")
	if err != nil {
		t.Fatalf("Failed to get version: %v", err)
	}

	if version == nil {
		t.Fatal("Expected version to be found, got nil")
	}

	if version.Version != "v1.0.0" {
		t.Errorf("Expected version 'v1.0.0', got '%s'", version.Version)
	}
	if version.Provider != "aws" {
		t.Errorf("Expected provider 'aws', got '%s'", version.Provider)
	}
	if version.EntryCount != 100 {
		t.Errorf("Expected entry count 100, got %d", version.EntryCount)
	}
	if version.SyncedAt == 0 {
		t.Error("Expected synced_at to be set, got 0")
	}
}

// TestCreateVersionDuplicate tests that duplicate versions are not allowed.
func TestCreateVersionDuplicate(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	err = db.CreateVersion("v1.0.0", "aws", 100)
	if err != nil {
		t.Fatalf("Failed to create version: %v", err)
	}

	// Attempt to create duplicate - should fail.
	err = db.CreateVersion("v1.0.0", "aws", 200)
	if err == nil {
		t.Error("Expected error when creating duplicate version, got nil")
	}
}

// TestGetLatestVersion tests retrieving the latest version.
func TestGetLatestVersion(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Create multiple versions with delays to ensure different timestamps.
	err = db.CreateVersion("v1.0.0", "aws", 100)
	if err != nil {
		t.Fatalf("Failed to create version: %v", err)
	}

	time.Sleep(50 * time.Millisecond) // Longer delay to ensure different timestamps

	err = db.CreateVersion("v1.1.0", "aws", 150)
	if err != nil {
		t.Fatalf("Failed to create version: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	err = db.CreateVersion("v1.2.0", "aws", 200)
	if err != nil {
		t.Fatalf("Failed to create version: %v", err)
	}

	// Get latest version.
	latest, err := db.GetLatestVersion("aws")
	if err != nil {
		t.Fatalf("Failed to get latest version: %v", err)
	}

	if latest == nil {
		t.Fatal("Expected latest version to be found, got nil")
	}

	if latest.Version != "v1.2.0" {
		t.Errorf("Expected latest version 'v1.2.0', got '%s'", latest.Version)
	}
	if latest.EntryCount != 200 {
		t.Errorf("Expected entry count 200, got %d", latest.EntryCount)
	}
}

// TestGetLatestVersionNotFound tests getting latest version when none exists.
func TestGetLatestVersionNotFound(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	version, err := db.GetLatestVersion("aws")
	if err != nil {
		t.Fatalf("Failed to get latest version: %v", err)
	}

	if version != nil {
		t.Errorf("Expected nil for non-existent version, got %+v", version)
	}
}

// TestListVersions tests listing all versions for a provider.
func TestListVersions(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Create multiple versions with delays to ensure different timestamps.
	err = db.CreateVersion("v1.0.0", "aws", 100)
	if err != nil {
		t.Fatalf("Failed to create version: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	err = db.CreateVersion("v1.1.0", "aws", 150)
	if err != nil {
		t.Fatalf("Failed to create version: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	err = db.CreateVersion("v1.2.0", "aws", 200)
	if err != nil {
		t.Fatalf("Failed to create version: %v", err)
	}

	// List versions.
	list, err := db.ListVersions("aws")
	if err != nil {
		t.Fatalf("Failed to list versions: %v", err)
	}

	if len(list) != 3 {
		t.Errorf("Expected 3 versions, got %d", len(list))
	}

	// Verify order (newest first).
	if list[0].Version != "v1.2.0" {
		t.Errorf("Expected first version to be 'v1.2.0', got '%s'", list[0].Version)
	}
	if list[2].Version != "v1.0.0" {
		t.Errorf("Expected last version to be 'v1.0.0', got '%s'", list[2].Version)
	}
}

// TestListVersionsEmpty tests listing versions when none exist.
func TestListVersionsEmpty(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	list, err := db.ListVersions("aws")
	if err != nil {
		t.Fatalf("Failed to list versions: %v", err)
	}

	if len(list) != 0 {
		t.Errorf("Expected empty list, got %d versions", len(list))
	}
}

// TestGetVersion tests retrieving a specific version.
func TestGetVersion(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	err = db.CreateVersion("v1.0.0", "aws", 100)
	if err != nil {
		t.Fatalf("Failed to create version: %v", err)
	}

	version, err := db.GetVersion("aws", "v1.0.0")
	if err != nil {
		t.Fatalf("Failed to get version: %v", err)
	}

	if version == nil {
		t.Fatal("Expected version to be found, got nil")
	}

	if version.Version != "v1.0.0" {
		t.Errorf("Expected version 'v1.0.0', got '%s'", version.Version)
	}
}

// TestGetVersionNotFound tests getting a non-existent version.
func TestGetVersionNotFound(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	version, err := db.GetVersion("aws", "v1.0.0")
	if err != nil {
		t.Fatalf("Failed to get version: %v", err)
	}

	if version != nil {
		t.Errorf("Expected nil for non-existent version, got %+v", version)
	}
}

// TestCountVersions tests counting versions.
func TestCountVersions(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Create multiple versions.
	for i := 0; i < 5; i++ {
		err = db.CreateVersion(fmt.Sprintf("v1.%d.0", i), "aws", 100+i)
		if err != nil {
			t.Fatalf("Failed to create version: %v", err)
		}
		time.Sleep(50 * time.Millisecond) // Longer delay to ensure different timestamps
	}

	count, err := db.CountVersions("aws")
	if err != nil {
		t.Fatalf("Failed to count versions: %v", err)
	}

	if count != 5 {
		t.Errorf("Expected 5 versions, got %d", count)
	}
}

// TestCountVersionsEmpty tests counting versions when none exist.
func TestCountVersionsEmpty(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	count, err := db.CountVersions("aws")
	if err != nil {
		t.Fatalf("Failed to count versions: %v", err)
	}

	if count != 0 {
		t.Errorf("Expected 0 versions, got %d", count)
	}
}

// TestVersionMultipleProviders tests version tracking for multiple providers.
func TestVersionMultipleProviders(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Create versions for different providers.
	err = db.CreateVersion("v1.0.0", "aws", 100)
	if err != nil {
		t.Fatalf("Failed to create AWS version: %v", err)
	}

	err = db.CreateVersion("v1.0.0", "azure", 150)
	if err != nil {
		t.Fatalf("Failed to create Azure version: %v", err)
	}

	err = db.CreateVersion("v1.0.0", "gcp", 200)
	if err != nil {
		t.Fatalf("Failed to create GCP version: %v", err)
	}

	// Verify each provider has its own version.
	awsVersion, err := db.GetVersion("aws", "v1.0.0")
	if err != nil {
		t.Fatalf("Failed to get AWS version: %v", err)
	}
	if awsVersion == nil || awsVersion.EntryCount != 100 {
		t.Errorf("AWS version not found or incorrect")
	}

	azureVersion, err := db.GetVersion("azure", "v1.0.0")
	if err != nil {
		t.Fatalf("Failed to get Azure version: %v", err)
	}
	if azureVersion == nil || azureVersion.EntryCount != 150 {
		t.Errorf("Azure version not found or incorrect")
	}

	gcpVersion, err := db.GetVersion("gcp", "v1.0.0")
	if err != nil {
		t.Fatalf("Failed to get GCP version: %v", err)
	}
	if gcpVersion == nil || gcpVersion.EntryCount != 200 {
		t.Errorf("GCP version not found or incorrect")
	}
}

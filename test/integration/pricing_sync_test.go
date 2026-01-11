//go:build integration
// +build integration

package integration

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/ondemand"
	"github.com/raafeh/terraquote/internal/pricing/storage"
	"github.com/raafeh/terraquote/internal/pricing/sync"
)

// TestPricingSyncWorkflow tests the full pricing sync workflow.
func TestPricingSyncWorkflow(t *testing.T) {
	// Initialize database.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create coordinator (without actual clients - would require credentials).
	coordinator, err := sync.NewCoordinator(sync.Config{
		DB: db,
	})
	if err != nil {
		t.Fatalf("Failed to create coordinator: %v", err)
	}

	// Test that coordinator is created.
	if coordinator == nil {
		t.Fatal("Coordinator is nil")
	}

	// Test progress tracking.
	progress := coordinator.GetProgress()
	if progress == nil {
		t.Fatal("Progress tracker is nil")
	}
}

// TestCacheUploadDownload tests cache upload and download workflow.
func TestCacheUploadDownload(t *testing.T) {
	ctx := context.Background()

	// Initialize database with a real file path.
	tmpDB := t.TempDir() + "/test.db"
	db, err := cache.NewDB(cache.Config{DBPath: tmpDB})
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Add some test entries.
	testEntries := []pricing.Price{
		{Provider: "aws", Service: "ec2", SKU: "t3.medium", Region: "us-east-1", Amount: 0.0416, Unit: "per hour"},
		{Provider: "aws", Service: "ec2", SKU: "t3.large", Region: "us-east-1", Amount: 0.0832, Unit: "per hour"},
	}
	err = db.InsertPricingEntriesBatch(testEntries)
	if err != nil {
		t.Fatalf("Failed to insert test entries: %v", err)
	}

	// Create local storage backend.
	tmpDir := t.TempDir()
	backend, err := storage.NewLocalBackend(storage.LocalConfig{BasePath: tmpDir})
	if err != nil {
		t.Fatalf("Failed to create storage backend: %v", err)
	}

	// Test upload.
	uploader := sync.NewCacheUploader(db, backend)
	path, err := uploader.Upload(ctx, sync.UploadConfig{
		Provider: pricing.ProviderAWS,
		Version:  "test-v1",
		Compress: false,
	})
	if err != nil {
		t.Fatalf("Upload failed: %v", err)
	}

	if path == "" {
		t.Error("Upload returned empty path")
	}

	// Test download.
	downloader := sync.NewCacheDownloader(backend)
	downloadPath, err := downloader.Download(ctx, sync.DownloadConfig{
		Path:           path,
		VerifyChecksum: true,
	})
	if err != nil {
		t.Fatalf("Download failed: %v", err)
	}

	if downloadPath == "" {
		t.Error("Download returned empty path")
	}
}

// TestOnDemandQueryFallback tests on-demand query fallback.
func TestOnDemandQueryFallback(t *testing.T) {
	ctx := context.Background()

	// Initialize database.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create cache backend.
	cacheBackend := ondemand.NewCacheBackend(db)

	// Create query engine with empty backends (would require actual API clients).
	engine := ondemand.NewQueryEngine([]ondemand.QueryBackend{}, cacheBackend)
	if engine == nil {
		t.Fatal("Query engine is nil")
	}

	// Test query with unsupported provider.
	req := ondemand.QueryRequest{
		Provider: pricing.ProviderAWS,
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
	}

	_, err = engine.Query(ctx, req)
	if err == nil {
		t.Error("Query() error = nil, want error for unsupported provider")
	}
}

// TestSyncProgressTracking tests progress tracking during sync.
func TestSyncProgressTracking(t *testing.T) {
	// Initialize database.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create coordinator.
	coordinator, err := sync.NewCoordinator(sync.Config{
		DB: db,
	})
	if err != nil {
		t.Fatalf("Failed to create coordinator: %v", err)
	}

	// Test progress tracking.
	progress := coordinator.GetProgress()
	progress.StartProvider(pricing.ProviderAWS)

	providerProgress := progress.GetProviderProgress(pricing.ProviderAWS)
	if providerProgress == nil {
		t.Fatal("Provider progress is nil")
	}

	if !providerProgress.Started {
		t.Error("Provider progress not marked as started")
	}

	progress.CompleteProvider(pricing.ProviderAWS)
	providerProgress = progress.GetProviderProgress(pricing.ProviderAWS)
	if !providerProgress.Completed {
		t.Error("Provider progress not marked as completed")
	}
}

// TestDataValidation tests data validation during sync.
func TestDataValidation(t *testing.T) {
	// Test valid price.
	validPrice := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	errors := sync.ValidatePrice(validPrice)
	if len(errors) != 0 {
		t.Errorf("ValidatePrice() returned %d errors for valid price: %v", len(errors), errors)
	}

	// Test invalid price (missing provider).
	invalidPrice := pricing.Price{
		Service: "ec2",
		SKU:     "t3.medium",
		Region:  "us-east-1",
		Amount:  0.0416,
		Unit:    "per hour",
	}

	errors = sync.ValidatePrice(invalidPrice)
	if len(errors) == 0 {
		t.Error("ValidatePrice() returned no errors for invalid price")
	}
}

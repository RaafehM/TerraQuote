//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewStorageObjectHandler(t *testing.T) {
	handler := gcp.NewStorageObjectHandler()

	if handler == nil {
		t.Fatal("NewStorageObjectHandler() returned nil")
	}

	if handler.ResourceType() != "google_storage_bucket_object" {
		t.Errorf("ResourceType() = %v, want google_storage_bucket_object", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"bucket", "location"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb", "operations"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestStorageObjectHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for STANDARD storage class.
	testPrice := pricing.Price{
		Provider: "gcp",
		Service:  "storage",
		SKU:      "STANDARD",
		Region:   "us-central1",
		Amount:   0.023, // $0.023 per GB per month
		Unit:     "GiBy-mo",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := gcp.NewStorageObjectHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid object with bucket",
			resourceConfig: map[string]interface{}{
				"bucket":   "my-bucket",
				"location": "us-central1",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceUnknown, // Usage-based, so unknown without usage data
		},
		{
			name: "object with storage class",
			resourceConfig: map[string]interface{}{
				"bucket":        "my-bucket",
				"location":      "us-central1",
				"storage_class": "STANDARD",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "missing bucket",
			resourceConfig: map[string]interface{}{
				"location": "us-central1",
			},
			wantFound:      false,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "object with default location",
			resourceConfig: map[string]interface{}{
				"bucket": "my-bucket",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate == nil {
				t.Fatal("EstimateCost() returned nil")
			}

			if (estimate.Source != lookup.SourceUnknown) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", estimate.Source != lookup.SourceUnknown, tt.wantFound)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			// Storage objects are usage-based, so cost should be 0 without usage data
			if estimate.Cost != 0 {
				t.Errorf("EstimateCost() Cost = %v, want 0 (usage-based)", estimate.Cost)
			}
		})
	}
}

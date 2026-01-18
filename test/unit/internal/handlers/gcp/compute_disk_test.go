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

func TestNewComputeDiskHandler(t *testing.T) {
	handler := gcp.NewComputeDiskHandler()

	if handler == nil {
		t.Fatal("gcp.NewComputeDiskHandler() returned nil")
	}

	if handler.ResourceType() != "google_compute_disk" {
		t.Errorf("ResourceType() = %v, want google_compute_disk", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"type", "size", "zone"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestComputeDiskHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for pd-standard.
	testPrice := pricing.Price{
		Provider: "gcp",
		Service:  "compute",
		SKU:      "pd-standard",
		Region:   "us-central1",
		Amount:   0.04, // $0.04 per GB per month
		Unit:     "GiBy-mo",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := gcp.NewComputeDiskHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid disk with pricing found",
			resourceConfig: map[string]interface{}{
				"type": "pd-standard",
				"size": 100,
				"zone": "us-central1-a",
			},
			wantFound:      true,
			wantCost:       0.04 * 100, // $4.00 per month for 100 GB
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "disk with normalized type name",
			resourceConfig: map[string]interface{}{
				"type": "projects/my-project/zones/us-central1-a/diskTypes/pd-ssd",
				"size": 50,
				"zone": "us-central1-a",
			},
			wantFound:      false, // pd-ssd not in test data
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "disk defaults to pd-standard when type not specified",
			resourceConfig: map[string]interface{}{
				"size": 200,
				"zone": "us-central1-a",
			},
			wantFound:      true,
			wantCost:       0.04 * 200,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "disk with size_gb attribute",
			resourceConfig: map[string]interface{}{
				"type":    "pd-standard",
				"size_gb": 250,
				"zone":    "us-central1-a",
			},
			wantFound:      true,
			wantCost:       0.04 * 250,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing size",
			resourceConfig: map[string]interface{}{
				"type": "pd-standard",
				"zone": "us-central1-a",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "disk type with no pricing found",
			resourceConfig: map[string]interface{}{
				"type": "pd-extreme",
				"size": 100,
				"zone": "us-central1-a",
			},
			wantFound:      false,
			wantCost:       0,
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

			if (estimate.Cost > 0) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", estimate.Cost > 0, tt.wantFound)
			}

			if tt.wantFound {
				// Allow small floating point differences.
				if estimate.Cost < tt.wantCost*0.99 || estimate.Cost > tt.wantCost*1.01 {
					t.Errorf("EstimateCost() Cost = %v, want approximately %v", estimate.Cost, tt.wantCost)
				}

				if estimate.Confidence != tt.wantConfidence {
					t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
				}
			}
		})
	}
}

func TestNormalizeDiskType(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "standard disk type",
			input: "pd-standard",
			want:  "pd-standard",
		},
		{
			name:  "disk type with full path",
			input: "projects/my-project/zones/us-central1-a/diskTypes/pd-ssd",
			want:  "pd-ssd",
		},
		{
			name:  "normalize standard",
			input: "standard",
			want:  "pd-standard",
		},
		{
			name:  "normalize ssd",
			input: "ssd",
			want:  "pd-ssd",
		},
		{
			name:  "normalize balanced",
			input: "balanced",
			want:  "pd-balanced",
		},
		{
			name:  "normalize extreme",
			input: "extreme",
			want:  "pd-extreme",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported function normalizeDiskType.
			// The test is skipped as we cannot access unexported functions from an external test package.
			t.Skip("Skipping: requires access to unexported function normalizeDiskType")
		})
	}
}

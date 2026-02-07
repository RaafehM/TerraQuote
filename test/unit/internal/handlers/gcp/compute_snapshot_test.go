//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/pricing"
)

func TestNewComputeSnapshotHandler(t *testing.T) {
	handler := gcp.NewComputeSnapshotHandler()

	if handler == nil {
		t.Fatal("gcp.NewComputeSnapshotHandler() returned nil")
	}

	if handler.ResourceType() != "google_compute_snapshot" {
		t.Errorf("ResourceType() = %v, want google_compute_snapshot", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"location"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestComputeSnapshotHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Test pricing data.

	// Insert test pricing data for snapshots.
	testPrice := pricing.Price{
		Provider: "gcp",
		Service:  "compute",
		SKU:      "Snapshot",
		Region:   "us-central1",
		Amount:   0.026, // $0.026 per GB per month
		Unit:     "GiBy-mo",
	}

	// Create test lookup engine with mock pricing.
	lookupEngine, err := NewGCPTestLookupEngine(testPrice)
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := gcp.NewComputeSnapshotHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid snapshot with size and pricing found",
			resourceConfig: map[string]interface{}{
				"size":     100,
				"location": "us-central1",
			},
			wantFound:      true,
			wantCost:       0.026 * 100, // $2.60 per month for 100 GB
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "snapshot with size_gb attribute",
			resourceConfig: map[string]interface{}{
				"size_gb":  250,
				"location": "us-central1",
			},
			wantFound:      true,
			wantCost:       0.026 * 250,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "snapshot with source_disk_size",
			resourceConfig: map[string]interface{}{
				"source_disk_size": 500,
				"location":         "us-central1",
			},
			wantFound:      true,
			wantCost:       0.026 * 500,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "snapshot with storage_locations",
			resourceConfig: map[string]interface{}{
				"size": 150,
				"storage_locations": []interface{}{
					"us-central1",
				},
			},
			wantFound:      true,
			wantCost:       0.026 * 150,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing size",
			resourceConfig: map[string]interface{}{
				"location": "us-central1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "snapshot with no pricing found",
			resourceConfig: map[string]interface{}{
				"size":     100,
				"location": "europe-west1",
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

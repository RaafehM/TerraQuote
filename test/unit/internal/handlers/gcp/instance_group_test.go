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

func TestNewInstanceGroupHandler(t *testing.T) {
	handler := gcp.NewInstanceGroupHandler()

	if handler == nil {
		t.Fatal("gcp.NewInstanceGroupHandler() returned nil")
	}

	if handler.ResourceType() != "google_compute_instance_group_manager" {
		t.Errorf("ResourceType() = %v, want google_compute_instance_group_manager", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"machine_type", "zone", "target_size"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestInstanceGroupHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data.
	testPrice := pricing.Price{
		Provider: "gcp",
		Service:  "compute",
		SKU:      "e2-medium",
		Region:   "us-central1",
		Amount:   0.0335, // $0.0335 per hour
		Unit:     "h",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := gcp.NewInstanceGroupHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid instance group with direct machine_type and target_size",
			resourceConfig: map[string]interface{}{
				"machine_type": "e2-medium",
				"target_size":  3,
				"zone":         "us-central1-a",
			},
			wantFound:      true,
			wantCost:       0.0335 * 730 * 3, // $73.365 per month for 3 instances
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "instance group with autoscaling max_replicas",
			resourceConfig: map[string]interface{}{
				"machine_type": "e2-medium",
				"autoscaling": map[string]interface{}{
					"max_replicas": 5,
				},
				"zone": "us-central1-a",
			},
			wantFound:      true,
			wantCost:       0.0335 * 730 * 5,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "default to 1 instance when count not specified",
			resourceConfig: map[string]interface{}{
				"machine_type": "e2-medium",
				"zone":         "us-central1-a",
			},
			wantFound:      true,
			wantCost:       0.0335 * 730, // Default to 1 instance
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing machine_type",
			resourceConfig: map[string]interface{}{
				"target_size": 2,
				"zone":        "us-central1-a",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "machine_type with no pricing found",
			resourceConfig: map[string]interface{}{
				"machine_type": "n1-standard-8",
				"target_size":  2,
				"zone":         "us-central1-a",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "machine_type from version properties",
			resourceConfig: map[string]interface{}{
				"version": []interface{}{
					map[string]interface{}{
						"properties": map[string]interface{}{
							"machine_type": "e2-medium",
						},
					},
				},
				"target_size": 2,
				"zone":        "us-central1-a",
			},
			wantFound:      true,
			wantCost:       0.0335 * 730 * 2,
			wantConfidence: handlers.ConfidenceExact,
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

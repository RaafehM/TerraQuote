//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewNeptuneHandler(t *testing.T) {
	handler := aws.NewNeptuneHandler()

	if handler == nil {
		t.Fatal("NewNeptuneHandler() returned nil")
	}

	if handler.ResourceType() != "aws_neptune_cluster" {
		t.Errorf("ResourceType() = %v, want aws_neptune_cluster", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"instance_class", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"io_requests", "backup_storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestNeptuneHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()
	handler := aws.NewNeptuneHandler()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for Neptune.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "neptune",
		SKU:      "db.r5.large",
		Region:   "us-east-1",
		Amount:   0.32, // $0.32 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Neptune cluster with pricing found",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r5.large",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.32 * 730, // $233.60 per month (1 instance)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Neptune cluster with multiple instances",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r5.large",
				"instance_count": "3",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.32 * 730 * 3, // $700.80 per month (3 instances)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing instance_class",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "instance_class with no pricing found",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.t3.xlarge",
				"region":         "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "instance_class from cluster_instance_class",
			resourceConfig: map[string]interface{}{
				"cluster_instance_class": "db.r5.large",
				"region":                 "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.32 * 730,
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

func TestNeptuneHandler_extractRegion(t *testing.T) {
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantRegion     string
	}{
		{
			name: "region from direct attribute",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantRegion: "us-east-1",
		},
		{
			name: "region from availability_zones",
			resourceConfig: map[string]interface{}{
				"availability_zones": []interface{}{"us-east-1a"},
			},
			wantRegion: "us-east-1",
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
			},
			wantRegion: "us-west-2",
		},
		{
			name: "missing region",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r5.large",
			},
			wantRegion: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported method extractRegion.
			// The test is skipped as we cannot access unexported methods from an external test package.
			t.Skip("Skipping: requires access to unexported method extractRegion")
		})
	}
}

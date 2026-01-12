package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewLightsailDatabaseHandler(t *testing.T) {
	handler := NewLightsailDatabaseHandler()

	if handler == nil {
		t.Fatal("NewLightsailDatabaseHandler() returned nil")
	}

	if handler.ResourceType() != "aws_lightsail_database" {
		t.Errorf("ResourceType() = %v, want aws_lightsail_database", handler.ResourceType())
	}
}

func TestLightsailDatabaseHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test Lightsail database pricing data.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "lightsail",
		SKU:      "database-nano_2_0",
		Region:   "us-east-1",
		Amount:   15.00, // $15.00 per month
		Unit:     "Mo",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewLightsailDatabaseHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Lightsail database",
			resourceConfig: map[string]interface{}{
				"bundle_id": "nano_2_0",
				"region":    "us-east-1",
			},
			wantFound:      true,
			wantCost:       15.00,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing bundle_id",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "bundle_id with no pricing found",
			resourceConfig: map[string]interface{}{
				"bundle_id": "micro_2_0",
				"region":    "us-east-1",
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

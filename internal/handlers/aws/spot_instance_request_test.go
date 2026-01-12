package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewSpotInstanceRequestHandler(t *testing.T) {
	handler := NewSpotInstanceRequestHandler()

	if handler == nil {
		t.Fatal("NewSpotInstanceRequestHandler() returned nil")
	}

	if handler.ResourceType() != "aws_spot_instance_request" {
		t.Errorf("ResourceType() = %v, want aws_spot_instance_request", handler.ResourceType())
	}
}

func TestSpotInstanceRequestHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.micro",
		Region:   "us-east-1",
		Amount:   0.0104, // $0.0104 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewSpotInstanceRequestHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "spot instance with spot price specified",
			resourceConfig: map[string]interface{}{
				"instance_type": "t3.micro",
				"region":        "us-east-1",
				"spot_price":    "0.005",
			},
			wantFound:      true,
			wantCost:       0.005 * 730, // $3.65 per month
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "spot instance without spot price (uses on-demand as estimate)",
			resourceConfig: map[string]interface{}{
				"instance_type": "t3.micro",
				"region":        "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.0104 * 730, // Uses on-demand pricing as estimate
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing instance_type",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "instance_type with no pricing found",
			resourceConfig: map[string]interface{}{
				"instance_type": "t3.xlarge",
				"region":        "us-east-1",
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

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

func TestNewNATGatewayHandler(t *testing.T) {
	handler := aws.NewNATGatewayHandler()

	if handler == nil {
		t.Fatal("NewNATGatewayHandler() returned nil")
	}

	if handler.ResourceType() != "aws_nat_gateway" {
		t.Errorf("ResourceType() = %v, want aws_nat_gateway", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"data_processed_gb"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	for i, key := range keys {
		if key != expectedKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedKeys[i])
		}
	}
}

func TestNATGatewayHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "natgateway",
		SKU:      "nat-gateway",
		Region:   "us-east-1",
		Amount:   0.045, // $0.045 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := aws.NewNATGatewayHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid NAT Gateway with pricing found",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.045 * 730, // $32.85 per month
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "NAT Gateway with region from provider",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
			},
			wantFound:      false,
			wantCost:       32.85, // Estimated cost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name:           "NAT Gateway with no region",
			resourceConfig: map[string]interface{}{},
			wantFound:      true,
			wantCost:       0.045 * 730, // Defaults to us-east-1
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
				t.Fatal("EstimateCost() returned nil estimate")
			}

			// Check if pricing was found (for test cases that expect it).
			if tt.wantFound && estimate.Source == lookup.SourceUnknown {
				t.Errorf("EstimateCost() expected pricing to be found, but got SourceUnknown")
			}

			// Allow small floating point differences.
			if abs(estimate.Cost-tt.wantCost) > 0.01 {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

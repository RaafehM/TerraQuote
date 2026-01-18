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

func TestNewDirectConnectHandler(t *testing.T) {
	handler := aws.NewDirectConnectHandler()

	if handler == nil {
		t.Fatal("aws.NewDirectConnectHandler() returned nil")
	}

	if handler.ResourceType() != "aws_dx_connection" {
		t.Errorf("ResourceType() = %v, want aws_dx_connection", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"data_transfer_gb"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestDirectConnectHandler_EstimateCost(t *testing.T) {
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
		Service:  "directconnect",
		SKU:      "1Gbps",
		Region:   "us-east-1",
		Amount:   300, // $300 per month
		Unit:     "Month",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := aws.NewDirectConnectHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Direct Connect with pricing found",
			resourceConfig: map[string]interface{}{
				"bandwidth": "1Gbps",
				"region":    "us-east-1",
			},
			wantFound:      true,
			wantCost:       300, // $300 per month
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Direct Connect with no pricing found (10Gbps)",
			resourceConfig: map[string]interface{}{
				"bandwidth": "10Gbps",
				"region":    "us-west-2",
			},
			wantFound:      false,
			wantCost:       3000, // Estimated: 10 * 300
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name:           "Direct Connect with no bandwidth (defaults to 1Gbps)",
			resourceConfig: map[string]interface{}{"region": "us-east-1"},
			wantFound:      true,
			wantCost:       300,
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

			if abs(estimate.Cost-tt.wantCost) > 1.0 { // Allow $1 difference for estimates
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

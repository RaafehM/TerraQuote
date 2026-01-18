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

func TestNewVPNHandler(t *testing.T) {
	handler := aws.NewVPNHandler()

	if handler == nil {
		t.Fatal("NewVPNHandler() returned nil")
	}

	if handler.ResourceType() != "aws_vpn_connection" {
		t.Errorf("ResourceType() = %v, want aws_vpn_connection", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"data_transfer_gb"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestVPNHandler_EstimateCost(t *testing.T) {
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
		Service:  "vpn",
		SKU:      "ipsec.1",
		Region:   "us-east-1",
		Amount:   0.05, // $0.05 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := aws.NewVPNHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid VPN connection with pricing found",
			resourceConfig: map[string]interface{}{
				"type":   "ipsec.1",
				"region": "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.05 * 730, // $36.50 per month
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "VPN connection with no pricing found",
			resourceConfig: map[string]interface{}{
				"type":   "ipsec.1",
				"region": "us-west-2",
			},
			wantFound:      false,
			wantCost:       36.50, // Estimated cost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name:           "VPN connection with no type (defaults to ipsec.1)",
			resourceConfig: map[string]interface{}{"region": "us-east-1"},
			wantFound:      true,
			wantCost:       0.05 * 730,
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

			if abs(estimate.Cost-tt.wantCost) > 0.01 {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

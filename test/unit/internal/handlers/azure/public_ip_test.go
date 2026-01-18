//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewPublicIPHandler(t *testing.T) {
	handler := azure.NewPublicIPHandler()

	if handler == nil {
		t.Fatal("NewPublicIPHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_public_ip" {
		t.Errorf("ResourceType() = %v, want azurerm_public_ip", handler.ResourceType())
	}

	usageKeys := handler.UsageKeys()
	if len(usageKeys) != 2 {
		t.Errorf("UsageKeys() length = %v, want 2", len(usageKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	if len(usageCostKeys) != 1 {
		t.Errorf("UsageCostKeys() length = %v, want 1", len(usageCostKeys))
	}
	if usageCostKeys[0] != "data_transfer_gb" {
		t.Errorf("UsageCostKeys()[0] = %v, want data_transfer_gb", usageCostKeys[0])
	}
}

func TestPublicIPHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Standard Static Public IP.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "public-ip",
		SKU:      "Standard-Static",
		Region:   "eastus",
		Amount:   0.005, // $0.005 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewPublicIPHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Basic SKU Public IP (free)",
			resourceConfig: map[string]interface{}{
				"sku":               "Basic",
				"allocation_method": "Static",
				"location":          "eastus",
			},
			wantFound:      true,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Standard Static Public IP",
			resourceConfig: map[string]interface{}{
				"sku":               "Standard",
				"allocation_method": "Static",
				"location":          "eastus",
			},
			wantFound:      true,
			wantCost:       3.65, // $0.005/hour * 730 hours/month
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Standard Dynamic Public IP",
			resourceConfig: map[string]interface{}{
				"sku":               "Standard",
				"allocation_method": "Dynamic",
				"location":          "eastus",
			},
			wantFound:      true,
			wantCost:       3.65, // $0.005/hour * 730 hours/month (conservative estimate)
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Default SKU (Basic - free)",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Missing location (uses default)",
			resourceConfig: map[string]interface{}{
				"sku":               "Standard",
				"allocation_method": "Static",
			},
			wantFound:      true,
			wantCost:       3.65,
			wantConfidence: handlers.ConfidenceEstimate,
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

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			// Allow small floating point differences.
			if estimate.Cost < tt.wantCost-0.01 || estimate.Cost > tt.wantCost+0.01 {
				t.Errorf("Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}
		})
	}
}

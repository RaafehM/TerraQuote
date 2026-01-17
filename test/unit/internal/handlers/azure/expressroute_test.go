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

func TestNewExpressRouteHandler(t *testing.T) {
	handler := azure.NewExpressRouteHandler()

	if handler == nil {
		t.Fatal("NewExpressRouteHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_express_route_circuit" {
		t.Errorf("ResourceType() = %v, want azurerm_express_route_circuit", handler.ResourceType())
	}

	usageKeys := handler.UsageKeys()
	if len(usageKeys) != 4 {
		t.Errorf("UsageKeys() length = %v, want 4", len(usageKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	if len(usageCostKeys) != 1 {
		t.Errorf("UsageCostKeys() length = %v, want 1", len(usageCostKeys))
	}
	if usageCostKeys[0] != "data_transfer_gb" {
		t.Errorf("UsageCostKeys()[0] = %v, want data_transfer_gb", usageCostKeys[0])
	}
}

func TestExpressRouteHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for ExpressRoute.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "ExpressRoute",
		SKU:      "Standard-MeteredData-50Mbps",
		Region:   "eastus",
		Amount:   100.0, // $100 per month
		Unit:     "1 Month",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewExpressRouteHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "ExpressRoute with SKU array format",
			resourceConfig: map[string]interface{}{
				"sku": []interface{}{
					map[string]interface{}{
						"tier":   "Standard",
						"family": "MeteredData",
					},
				},
				"bandwidth_in_mbps": 50,
				"location":          "eastus",
			},
			wantFound:      true,
			wantCost:       100.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "ExpressRoute with SKU object format",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier":   "Standard",
					"family": "MeteredData",
				},
				"bandwidth_in_mbps": 50,
				"location":          "eastus",
			},
			wantFound:      true,
			wantCost:       100.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Missing tier",
			resourceConfig: map[string]interface{}{
				"bandwidth_in_mbps": 50,
				"location":          "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Missing family",
			resourceConfig: map[string]interface{}{
				"sku": []interface{}{
					map[string]interface{}{
						"tier": "Standard",
					},
				},
				"bandwidth_in_mbps": 50,
				"location":          "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Missing bandwidth",
			resourceConfig: map[string]interface{}{
				"sku": []interface{}{
					map[string]interface{}{
						"tier":   "Standard",
						"family": "MeteredData",
					},
				},
				"location": "eastus",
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

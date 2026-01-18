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

func TestNewApplicationGatewayHandler(t *testing.T) {
	handler := azure.NewApplicationGatewayHandler()

	if handler == nil {
		t.Fatal("azure.NewApplicationGatewayHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_application_gateway" {
		t.Errorf("ResourceType() = %v, want azurerm_application_gateway", handler.ResourceType())
	}

	usageKeys := handler.UsageKeys()
	if len(usageKeys) != 2 {
		t.Errorf("UsageKeys() length = %v, want 2", len(usageKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	if len(usageCostKeys) != 1 {
		t.Errorf("UsageCostKeys() length = %v, want 1", len(usageCostKeys))
	}
	if usageCostKeys[0] != "capacity_units" {
		t.Errorf("UsageCostKeys()[0] = %v, want capacity_units", usageCostKeys[0])
	}
}

func TestApplicationGatewayHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Application Gateway.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "Application Gateway",
		SKU:      "Standard_v2",
		Region:   "eastus",
		Amount:   0.125, // $0.125 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewApplicationGatewayHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Application Gateway with SKU array format",
			resourceConfig: map[string]interface{}{
				"sku": []interface{}{
					map[string]interface{}{
						"name":     "Standard_v2",
						"capacity": 2,
					},
				},
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       182.5, // $0.125/hour * 730 hours/month * 2 instances
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Application Gateway with SKU object format",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"name":     "Standard_v2",
					"capacity": 1,
				},
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       91.25, // $0.125/hour * 730 hours/month * 1 instance
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Application Gateway without capacity (defaults to 1)",
			resourceConfig: map[string]interface{}{
				"sku": []interface{}{
					map[string]interface{}{
						"name": "Standard_v2",
					},
				},
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       91.25, // $0.125/hour * 730 hours/month * 1 instance (default)
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Missing SKU name",
			resourceConfig: map[string]interface{}{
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

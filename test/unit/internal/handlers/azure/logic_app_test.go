//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewLogicAppHandler(t *testing.T) {
	handler := azure.NewLogicAppHandler()

	if handler == nil {
		t.Fatal("NewLogicAppHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_logic_app_workflow" {
		t.Errorf("ResourceType() = %v, want azurerm_logic_app_workflow", handler.ResourceType())
	}
}

func TestLogicAppHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Logic App Standard.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "logic-apps",
		SKU:      "Standard",
		Region:   "eastus",
		Amount:   0.20, // $0.20 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewLogicAppHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Logic App with Consumption Plan",
			resourceConfig: map[string]interface{}{
				"sku_name": "Consumption",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Consumption Plan: cost depends on actions executed (usage-based). Use --usage-profile for accurate estimation.",
		},
		{
			name: "Logic App with Consumption Plan (lowercase)",
			resourceConfig: map[string]interface{}{
				"sku_name": "consumption",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Consumption Plan: cost depends on actions executed (usage-based). Use --usage-profile for accurate estimation.",
		},
		{
			name: "Logic App with Standard Plan",
			resourceConfig: map[string]interface{}{
				"sku_name": "Standard",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.20 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Logic App: Standard, Location: eastus",
		},
		{
			name: "Logic App without SKU (defaults to Consumption)",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Consumption Plan: cost depends on actions executed (usage-based). Use --usage-profile for accurate estimation.",
		},
		{
			name: "Logic App with pricing not found",
			resourceConfig: map[string]interface{}{
				"sku_name": "Premium",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "pricing not found for Logic App SKU Premium in location eastus",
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
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

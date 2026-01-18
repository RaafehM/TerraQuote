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

func TestNewWindowsVMHandler(t *testing.T) {
	handler := azure.NewWindowsVMHandler()

	if handler == nil {
		t.Fatal("NewWindowsVMHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_windows_virtual_machine" {
		t.Errorf("ResourceType() = %v, want azurerm_windows_virtual_machine", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"size", "location"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestWindowsVMHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data (Windows VM pricing includes license).
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "vm",
		SKU:      "Standard_B1s",
		Region:   "eastus",
		Amount:   0.0182, // $0.0182 per hour (includes Windows license)
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewWindowsVMHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Windows VM with pricing found",
			resourceConfig: map[string]interface{}{
				"size":     "Standard_B1s",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.0182 * 730, // $13.286 per month (includes Windows license)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing size",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "size with no pricing found",
			resourceConfig: map[string]interface{}{
				"size":     "Standard_D16s_v3",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "default location when not specified",
			resourceConfig: map[string]interface{}{
				"size": "Standard_B1s",
			},
			wantFound:      true,
			wantCost:       0.0182 * 730,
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

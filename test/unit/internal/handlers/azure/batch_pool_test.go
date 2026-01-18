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

func TestNewBatchPoolHandler(t *testing.T) {
	handler := azure.NewBatchPoolHandler()

	if handler == nil {
		t.Fatal("azure.NewBatchPoolHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_batch_pool" {
		t.Errorf("ResourceType() = %v, want azurerm_batch_pool", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"vm_size", "location", "node_count"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestBatchPoolHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "vm",
		SKU:      "Standard_D2s_v3",
		Region:   "eastus",
		Amount:   0.096, // $0.096 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewBatchPoolHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid batch pool with fixed scale configuration",
			resourceConfig: map[string]interface{}{
				"vm_configuration": map[string]interface{}{
					"image_reference": map[string]interface{}{
						"vm_size": "Standard_D2s_v3",
					},
				},
				"fixed_scale_configuration": map[string]interface{}{
					"target_dedicated_nodes": 5,
				},
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.096 * 730 * 5, // $350.40 per month for 5 nodes
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "batch pool with low priority nodes",
			resourceConfig: map[string]interface{}{
				"vm_configuration": map[string]interface{}{
					"image_reference": map[string]interface{}{
						"vm_size": "Standard_D2s_v3",
					},
				},
				"fixed_scale_configuration": map[string]interface{}{
					"target_low_priority_nodes": 3,
				},
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.096 * 730 * 3, // $210.24 per month for 3 nodes
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing vm_size",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "default node count when not specified",
			resourceConfig: map[string]interface{}{
				"vm_configuration": map[string]interface{}{
					"image_reference": map[string]interface{}{
						"vm_size": "Standard_D2s_v3",
					},
				},
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.096 * 730, // Default to 1 node
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "vm_size with no pricing found",
			resourceConfig: map[string]interface{}{
				"vm_configuration": map[string]interface{}{
					"image_reference": map[string]interface{}{
						"vm_size": "Standard_D16s_v3",
					},
				},
				"fixed_scale_configuration": map[string]interface{}{
					"target_dedicated_nodes": 2,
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

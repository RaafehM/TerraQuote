//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/pricing"
)

func TestNewContainerGroupHandler(t *testing.T) {
	handler := azure.NewContainerGroupHandler()

	if handler == nil {
		t.Fatal("azure.NewContainerGroupHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_container_group" {
		t.Errorf("ResourceType() = %v, want azurerm_container_group", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"location"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"vcpu_hours", "memory_gb_hours"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestContainerGroupHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Test pricing data for ACI.
	cpuPrice := pricing.Price{
		Provider: "azure",
		Service:  "container-instances",
		SKU:      "vCPU",
		Region:   "eastus",
		Amount:   0.000012, // $0.000012 per second per vCPU
		Unit:     "1 Second",
	}
	memoryPrice := pricing.Price{
		Provider: "azure",
		Service:  "container-instances",
		SKU:      "Memory",
		Region:   "eastus",
		Amount:   0.0000015, // $0.0000015 per second per GB
		Unit:     "1 Second",
	}

	// Create test lookup engine with mock pricing.
	lookupEngine, err := NewAzureTestLookupEngine(cpuPrice, memoryPrice)
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewContainerGroupHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid container group with pricing found",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"container": []interface{}{
					map[string]interface{}{
						"name": "test-container",
						"resources": map[string]interface{}{
							"cpu":    "1.0",
							"memory": "1.5",
						},
					},
				},
			},
			wantFound:      true,
			wantCost:       (0.000012*2592000)*1.0 + (0.0000015*2592000)*1.5, // CPU + Memory monthly
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing container",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "container without resources",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"container": []interface{}{
					map[string]interface{}{
						"name": "test-container",
					},
				},
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "multiple containers",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"container": []interface{}{
					map[string]interface{}{
						"name": "container-1",
						"resources": map[string]interface{}{
							"cpu":    2.0,
							"memory": 2.0,
						},
					},
					map[string]interface{}{
						"name": "container-2",
						"resources": map[string]interface{}{
							"cpu":    1.0,
							"memory": 1.0,
						},
					},
				},
			},
			wantFound:      true,
			wantCost:       (0.000012*2592000)*3.0 + (0.0000015*2592000)*3.0, // Total CPU + Total Memory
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

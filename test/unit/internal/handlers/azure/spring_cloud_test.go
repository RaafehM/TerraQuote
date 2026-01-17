//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewSpringCloudHandler(t *testing.T) {
	handler := azure.NewSpringCloudHandler()

	if handler == nil {
		t.Fatal("NewSpringCloudHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_spring_cloud_service" {
		t.Errorf("ResourceType() = %v, want azurerm_spring_cloud_service", handler.ResourceType())
	}
}

func TestSpringCloudHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewSpringCloudHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Spring Cloud without SKU name",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "missing required attribute: sku_name",
		},
		{
			name: "Spring Cloud without location",
			resourceConfig: map[string]interface{}{
				"sku_name": "Standard",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "pricing not found",
		},
		{
			name: "Spring Cloud with Basic SKU",
			resourceConfig: map[string]interface{}{
				"sku_name": "Basic",
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "pricing not found",
		},
		{
			name: "Spring Cloud with Standard SKU",
			resourceConfig: map[string]interface{}{
				"sku_name": "Standard",
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "pricing not found",
		},
		{
			name: "Spring Cloud with Enterprise SKU",
			resourceConfig: map[string]interface{}{
				"sku_name": "Enterprise",
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "pricing not found",
		},
		{
			name: "Spring Cloud with lowercase SKU",
			resourceConfig: map[string]interface{}{
				"sku_name": "standard",
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "pricing not found",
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

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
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

func TestSpringCloudHandler_UsageKeys(t *testing.T) {
	handler := azure.NewSpringCloudHandler()
	usageKeys := handler.UsageKeys()

	expectedKeys := []string{"sku_name", "location"}
	if len(usageKeys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(usageKeys), len(expectedKeys))
	}

	for i, key := range expectedKeys {
		if i >= len(usageKeys) || usageKeys[i] != key {
			t.Errorf("UsageKeys()[%d] = %v, want %v", i, usageKeys[i], key)
		}
	}
}

func TestSpringCloudHandler_UsageCostKeys(t *testing.T) {
	handler := azure.NewSpringCloudHandler()
	usageCostKeys := handler.UsageCostKeys()

	expectedKeys := []string{"app_instances"}
	if len(usageCostKeys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedKeys))
	}

	for i, key := range expectedKeys {
		if i >= len(usageCostKeys) || usageCostKeys[i] != key {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, usageCostKeys[i], key)
		}
	}
}

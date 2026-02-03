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

func TestNewAppServicePlanHandler(t *testing.T) {
	handler := azure.NewAppServicePlanHandler()

	if handler == nil {
		t.Fatal("azure.NewAppServicePlanHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_app_service_plan" {
		t.Errorf("ResourceType() = %v, want azurerm_app_service_plan", handler.ResourceType())
	}
}

func TestNewAppServiceHandler(t *testing.T) {
	handler := azure.NewAppServiceHandler()

	if handler == nil {
		t.Fatal("azure.NewAppServiceHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_app_service" {
		t.Errorf("ResourceType() = %v, want azurerm_app_service", handler.ResourceType())
	}
}

func TestAppServicePlanHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Test pricing data.

	// Insert test pricing data for App Service Plan.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "appservice",
		SKU:      "Standard-S1",
		Region:   "eastus",
		Amount:   0.10, // $0.10 per hour
		Unit:     "1 Hour",
	}

	// Create test lookup engine with mock pricing.
	lookupEngine, err := NewAzureTestLookupEngine(testPrice)
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewAppServicePlanHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "App Service Plan with SKU",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier": "Standard",
					"size": "S1",
				},
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.10 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "App Service Plan with lowercase tier",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier": "standard",
					"size": "S1",
				},
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.10 * 730,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "App Service Plan without SKU",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "App Service Plan without tier",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"size": "S1",
				},
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "App Service Plan without size",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier": "Standard",
				},
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "App Service Plan with pricing not found",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier": "Premium",
					"size": "P1",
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
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestAppServiceHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create empty lookup engine since App Service costs come from the plan.
	lookupEngine, err := NewEmptyTestLookupEngine()
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewAppServiceHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "App Service with plan ID",
			resourceConfig: map[string]interface{}{
				"app_service_plan_id": "/subscriptions/.../plans/myplan",
				"location":            "eastus",
			},
			wantFound:      false, // Returns placeholder
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "App Service without plan ID",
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
				t.Fatal("EstimateCost() returned nil")
			}

			if (estimate.Cost > 0) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", estimate.Cost > 0, tt.wantFound)
			}

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestAppServicePlanHandler_extractSKU(t *testing.T) {
	// Note: This test requires access to unexported method extractSKU.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractSKU")
}

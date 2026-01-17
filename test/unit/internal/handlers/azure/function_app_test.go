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

func TestNewFunctionAppHandler(t *testing.T) {
	handler := azure.NewFunctionAppHandler()

	if handler == nil {
		t.Fatal("NewFunctionAppHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_function_app" {
		t.Errorf("ResourceType() = %v, want azurerm_function_app", handler.ResourceType())
	}
}

func TestFunctionAppHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewFunctionAppHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Function App with Consumption Plan (no plan ID)",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Consumption Plan: cost depends on executions and execution time (usage-based). Use --usage-profile for accurate estimation.",
		},
		{
			name: "Function App with App Service Plan",
			resourceConfig: map[string]interface{}{
				"app_service_plan_id": "/subscriptions/123/resourceGroups/rg/providers/Microsoft.Web/serverfarms/myplan",
				"location":            "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "App Service Plan: cost depends on App Service Plan (/subscriptions/123/resourceGroups/rg/providers/Microsoft.Web/serverfarms/myplan). Estimate the plan separately.",
		},
		{
			name: "Function App without location",
			resourceConfig: map[string]interface{}{
				"app_service_plan_id": "/subscriptions/123/resourceGroups/rg/providers/Microsoft.Web/serverfarms/myplan",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "App Service Plan: cost depends on App Service Plan (/subscriptions/123/resourceGroups/rg/providers/Microsoft.Web/serverfarms/myplan). Estimate the plan separately.",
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

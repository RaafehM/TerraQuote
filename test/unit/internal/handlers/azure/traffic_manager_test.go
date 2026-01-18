//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewTrafficManagerHandler(t *testing.T) {
	handler := azure.NewTrafficManagerHandler()

	if handler == nil {
		t.Fatal("NewTrafficManagerHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_traffic_manager_profile" {
		t.Errorf("ResourceType() = %v, want azurerm_traffic_manager_profile", handler.ResourceType())
	}

	usageKeys := handler.UsageKeys()
	if len(usageKeys) != 1 {
		t.Errorf("UsageKeys() length = %v, want 1", len(usageKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	if len(usageCostKeys) != 1 {
		t.Errorf("UsageCostKeys() length = %v, want 1", len(usageCostKeys))
	}
	if usageCostKeys[0] != "queries" {
		t.Errorf("UsageCostKeys()[0] = %v, want queries", usageCostKeys[0])
	}
}

func TestTrafficManagerHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewTrafficManagerHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Traffic Manager with location",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name:           "Missing location (uses default)",
			resourceConfig: map[string]interface{}{},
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

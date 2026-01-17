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

func TestNewStorageShareHandler(t *testing.T) {
	handler := azure.NewStorageShareHandler()

	if handler == nil {
		t.Fatal("NewStorageShareHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_storage_share" {
		t.Errorf("ResourceType() = %v, want azurerm_storage_share", handler.ResourceType())
	}

	// Test UsageKeys
	usageKeys := handler.UsageKeys()
	expectedUsageKeys := []string{"storage_account_name", "location"}
	if len(usageKeys) != len(expectedUsageKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(usageKeys), len(expectedUsageKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb", "operations"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestStorageShareHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewStorageShareHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
	}{
		{
			name: "Storage share with location",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Storage share with account name and quota",
			resourceConfig: map[string]interface{}{
				"location":             "eastus",
				"storage_account_name": "mystorageaccount",
				"account_tier":         "Standard",
				"quota":                100,
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name:           "Storage share without location",
			resourceConfig: map[string]interface{}{},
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

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			// Azure Storage Share costs are 0 in MVP (requires usage-based modeling).
			if estimate.Cost != 0 {
				t.Errorf("EstimateCost() Cost = %v, want 0 (MVP placeholder)", estimate.Cost)
			}
		})
	}
}

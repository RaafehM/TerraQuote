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

func TestNewStorageHandler(t *testing.T) {
	handler := azure.NewStorageHandler()

	if handler == nil {
		t.Fatal("NewStorageHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_storage_account" {
		t.Errorf("ResourceType() = %v, want azurerm_storage_account", handler.ResourceType())
	}
}

func TestStorageHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewStorageHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
	}{
		{
			name: "Storage account with location",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Storage account with tier and replication",
			resourceConfig: map[string]interface{}{
				"location":                 "eastus",
				"account_tier":             "Standard",
				"account_replication_type": "LRS",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name:           "Storage account without location",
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

			// Azure Storage costs are 0 in MVP (requires usage-based modeling).
			if estimate.Cost != 0 {
				t.Errorf("EstimateCost() Cost = %v, want 0 (MVP placeholder)", estimate.Cost)
			}
		})
	}
}

func TestStorageHandler_extractAccountTier(t *testing.T) {
	// Note: This test requires access to unexported method extractAccountTier.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractAccountTier")
}

func TestStorageHandler_extractReplicationType(t *testing.T) {
	// Note: This test requires access to unexported method extractReplicationType.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractReplicationType")
}

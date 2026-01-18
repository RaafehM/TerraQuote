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

func TestNewKeyVaultCertificateHandler(t *testing.T) {
	handler := azure.NewKeyVaultCertificateHandler()

	if handler == nil {
		t.Fatal("NewKeyVaultCertificateHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_key_vault_certificate" {
		t.Errorf("ResourceType() = %v, want azurerm_key_vault_certificate", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	if len(keys) != 0 {
		t.Errorf("UsageKeys() length = %v, want 0 (certificates have no direct cost)", len(keys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"operations"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
	for i, key := range expectedUsageCostKeys {
		if usageCostKeys[i] != key {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, usageCostKeys[i], key)
		}
	}
}

func TestKeyVaultCertificateHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewKeyVaultCertificateHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Key Vault Certificate with vault reference",
			resourceConfig: map[string]interface{}{
				"key_vault_id": "/subscriptions/.../keyVaults/test-vault",
				"name":         "my-certificate",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Key Vault Certificate has no direct cost. Operations are charged at the vault level. Provide usage profile with 'operations' key to estimate operation costs.",
		},
		{
			name:           "Key Vault Certificate with empty config",
			resourceConfig: map[string]interface{}{},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Key Vault Certificate has no direct cost. Operations are charged at the vault level. Provide usage profile with 'operations' key to estimate operation costs.",
		},
		{
			name: "Key Vault Certificate with name only",
			resourceConfig: map[string]interface{}{
				"name": "my-certificate",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Key Vault Certificate has no direct cost. Operations are charged at the vault level. Provide usage profile with 'operations' key to estimate operation costs.",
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

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if estimate.Details != tt.wantDetails {
				t.Errorf("EstimateCost() details = %v, want %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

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

func TestNewKeyVaultHandler(t *testing.T) {
	handler := azure.NewKeyVaultHandler()

	if handler == nil {
		t.Fatal("NewKeyVaultHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_key_vault" {
		t.Errorf("ResourceType() = %v, want azurerm_key_vault", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"sku_name", "location"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
	for i, key := range expectedKeys {
		if keys[i] != key {
			t.Errorf("UsageKeys()[%d] = %v, want %v", i, keys[i], key)
		}
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"operations", "secrets_stored"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
	for i, key := range expectedUsageCostKeys {
		if usageCostKeys[i] != key {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, usageCostKeys[i], key)
		}
	}
}

func TestKeyVaultHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Standard tier.
	testPriceStandard := pricing.Price{
		Provider: "azure",
		Service:  "key-vault",
		SKU:      "standard",
		Region:   "eastus",
		Amount:   0.03, // $0.03 per month
		Unit:     "1 Month",
	}
	if err := db.InsertPricingEntry(testPriceStandard); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	// Insert test pricing data for Premium tier.
	testPricePremium := pricing.Price{
		Provider: "azure",
		Service:  "key-vault",
		SKU:      "premium",
		Region:   "eastus",
		Amount:   0.15, // $0.15 per month
		Unit:     "1 Month",
	}
	if err := db.InsertPricingEntry(testPricePremium); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewKeyVaultHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Key Vault Standard with pricing found",
			resourceConfig: map[string]interface{}{
				"sku_name": "standard",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.03, // $0.03 per month
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "valid Key Vault Premium with pricing found",
			resourceConfig: map[string]interface{}{
				"sku_name": "premium",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.15, // $0.15 per month
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "default SKU to standard when not specified",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.03, // Defaults to Standard
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "default location when not specified",
			resourceConfig: map[string]interface{}{
				"sku_name": "standard",
			},
			wantFound:      true,
			wantCost:       0.03, // Defaults to eastus
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "case insensitive SKU name",
			resourceConfig: map[string]interface{}{
				"sku_name": "STANDARD",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.03,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "SKU with no pricing found",
			resourceConfig: map[string]interface{}{
				"sku_name": "premium",
				"location": "westus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name:           "empty resource config",
			resourceConfig: map[string]interface{}{},
			wantFound:      true,
			wantCost:       0.03, // Defaults to standard/eastus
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
				t.Fatal("EstimateCost() returned nil estimate")
			}

			if (estimate.Cost > 0) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v (cost = %v)", estimate.Cost > 0, tt.wantFound, estimate.Cost)
			}

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestKeyVaultHandler_EstimateCost_HourlyPricing(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data with hourly unit.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "key-vault",
		SKU:      "standard",
		Region:   "eastus",
		Amount:   0.000041, // $0.000041 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewKeyVaultHandler()

	resourceConfig := map[string]interface{}{
		"sku_name": "standard",
		"location": "eastus",
	}

	estimate, err := handler.EstimateCost(ctx, resourceConfig, lookupEngine)
	if err != nil {
		t.Fatalf("EstimateCost() error = %v", err)
	}

	// Should convert hourly to monthly: 0.000041 * 730 = 0.02993
	expectedCost := 0.000041 * 730
	// Use tolerance for floating point comparison
	tolerance := 0.00001
	diff := estimate.Cost - expectedCost
	if diff < 0 {
		diff = -diff
	}
	if diff > tolerance {
		t.Errorf("EstimateCost() cost = %v, want %v (hourly converted to monthly, tolerance: %v)", estimate.Cost, expectedCost, tolerance)
	}
}

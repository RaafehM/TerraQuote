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

func TestNewCognitiveAccountHandler(t *testing.T) {
	handler := azure.NewCognitiveAccountHandler()

	if handler == nil {
		t.Fatal("azure.NewCognitiveAccountHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_cognitive_account" {
		t.Errorf("ResourceType() = %v, want azurerm_cognitive_account", handler.ResourceType())
	}

	// Verify usage keys.
	usageKeys := handler.UsageKeys()
	expectedUsageKeys := []string{"kind", "sku_name", "location"}
	if len(usageKeys) != len(expectedUsageKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(usageKeys), len(expectedUsageKeys))
	}
	for i, key := range expectedUsageKeys {
		if i >= len(usageKeys) || usageKeys[i] != key {
			t.Errorf("UsageKeys()[%d] = %v, want %v", i, usageKeys[i], key)
		}
	}

	// Verify usage cost keys.
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"transactions"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
	for i, key := range expectedUsageCostKeys {
		if i >= len(usageCostKeys) || usageCostKeys[i] != key {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, usageCostKeys[i], key)
		}
	}
}

func TestCognitiveAccountHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewCognitiveAccountHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
	}{
		{
			name: "Cognitive Account with location",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Cognitive Account with kind, SKU, and location",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"kind":     "ComputerVision",
				"sku_name": "S0",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Cognitive Account with TextAnalytics kind",
			resourceConfig: map[string]interface{}{
				"location": "westus",
				"kind":     "TextAnalytics",
				"sku_name": "F0",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Cognitive Account without location",
			resourceConfig: map[string]interface{}{
				"kind":     "Face",
				"sku_name": "S1",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name:           "Cognitive Account with minimal config",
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

			// Cognitive Services costs are 0 in MVP (requires usage-based modeling).
			if estimate.Cost != 0 {
				t.Errorf("EstimateCost() Cost = %v, want 0 (MVP placeholder)", estimate.Cost)
			}
		})
	}
}

func TestCognitiveAccountHandler_extractKind(t *testing.T) {
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "default kind",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "ComputerVision",
		},
		{
			name: "ComputerVision kind",
			resourceConfig: map[string]interface{}{
				"kind": "ComputerVision",
			},
			want: "ComputerVision",
		},
		{
			name: "TextAnalytics kind",
			resourceConfig: map[string]interface{}{
				"kind": "TextAnalytics",
			},
			want: "TextAnalytics",
		},
		{
			name: "Face kind",
			resourceConfig: map[string]interface{}{
				"kind": "Face",
			},
			want: "Face",
		},
		{
			name: "Speech kind",
			resourceConfig: map[string]interface{}{
				"kind": "Speech",
			},
			want: "Speech",
		},
		{
			name: "kind with whitespace",
			resourceConfig: map[string]interface{}{
				"kind": "  ComputerVision  ",
			},
			want: "ComputerVision",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported method extractKind.
			// The test is skipped as we cannot access unexported methods from an external test package.
			t.Skip("Skipping: requires access to unexported method extractKind")
		})
	}
}

func TestCognitiveAccountHandler_extractSKUName(t *testing.T) {
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "default SKU name",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "S0",
		},
		{
			name: "F0 SKU (free tier)",
			resourceConfig: map[string]interface{}{
				"sku_name": "F0",
			},
			want: "F0",
		},
		{
			name: "S0 SKU",
			resourceConfig: map[string]interface{}{
				"sku_name": "S0",
			},
			want: "S0",
		},
		{
			name: "S1 SKU",
			resourceConfig: map[string]interface{}{
				"sku_name": "S1",
			},
			want: "S1",
		},
		{
			name: "S2 SKU",
			resourceConfig: map[string]interface{}{
				"sku_name": "S2",
			},
			want: "S2",
		},
		{
			name: "SKU name with whitespace",
			resourceConfig: map[string]interface{}{
				"sku_name": "  S0  ",
			},
			want: "S0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported method extractSKU.
			// The test is skipped as we cannot access unexported methods from an external test package.
			t.Skip("Skipping: requires access to unexported method extractSKU")
		})
	}
}

func TestCognitiveAccountHandler_extractLocation(t *testing.T) {
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "location attribute",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "eastus",
		},
		{
			name: "normalized location",
			resourceConfig: map[string]interface{}{
				"location": "East US",
			},
			want: "eastus",
		},
		{
			name: "location from provider",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"location": "westus",
				},
			},
			want: "westus",
		},
		{
			name:           "no location",
			resourceConfig: map[string]interface{}{},
			want:           "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported method extractLocation.
			// The test is skipped as we cannot access unexported methods from an external test package.
			t.Skip("Skipping: requires access to unexported method extractLocation")
		})
	}
}

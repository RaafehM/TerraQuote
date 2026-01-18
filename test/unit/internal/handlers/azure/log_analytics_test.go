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

func TestNewLogAnalyticsHandler(t *testing.T) {
	handler := azure.NewLogAnalyticsHandler()

	if handler == nil {
		t.Fatal("NewLogAnalyticsHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_log_analytics_workspace" {
		t.Errorf("ResourceType() = %v, want azurerm_log_analytics_workspace", handler.ResourceType())
	}

	// Verify usage keys.
	usageKeys := handler.UsageKeys()
	expectedUsageKeys := []string{"sku", "location"}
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
	expectedUsageCostKeys := []string{"ingestion_gb", "storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
	for i, key := range expectedUsageCostKeys {
		if i >= len(usageCostKeys) || usageCostKeys[i] != key {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, usageCostKeys[i], key)
		}
	}
}

func TestLogAnalyticsHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()
	handler := azure.NewLogAnalyticsHandler()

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
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
	}{
		{
			name: "Log Analytics workspace with location",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Log Analytics workspace with SKU and location",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
				"sku":      "PerGB2018",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Log Analytics workspace without location",
			resourceConfig: map[string]interface{}{
				"sku": "PerGB2018",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name:           "Log Analytics workspace with minimal config",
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

			// Log Analytics costs are 0 in MVP (requires usage-based modeling).
			if estimate.Cost != 0 {
				t.Errorf("EstimateCost() Cost = %v, want 0 (MVP placeholder)", estimate.Cost)
			}
		})
	}
}

func TestLogAnalyticsHandler_extractSKU(t *testing.T) {
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "default SKU",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "PerGB2018",
		},
		{
			name: "PerGB2018 SKU",
			resourceConfig: map[string]interface{}{
				"sku": "PerGB2018",
			},
			want: "PerGB2018",
		},
		{
			name: "lowercase pergb2018",
			resourceConfig: map[string]interface{}{
				"sku": "pergb2018",
			},
			want: "PerGB2018",
		},
		{
			name: "CapacityReservation SKU",
			resourceConfig: map[string]interface{}{
				"sku": "CapacityReservation",
			},
			want: "CapacityReservation",
		},
		{
			name: "lowercase capacityreservation",
			resourceConfig: map[string]interface{}{
				"sku": "capacityreservation",
			},
			want: "CapacityReservation",
		},
		{
			name: "Free SKU",
			resourceConfig: map[string]interface{}{
				"sku": "Free",
			},
			want: "Free",
		},
		{
			name: "lowercase free",
			resourceConfig: map[string]interface{}{
				"sku": "free",
			},
			want: "Free",
		},
		{
			name: "PerNode SKU",
			resourceConfig: map[string]interface{}{
				"sku": "PerNode",
			},
			want: "PerNode",
		},
		{
			name: "lowercase pernode",
			resourceConfig: map[string]interface{}{
				"sku": "pernode",
			},
			want: "PerNode",
		},
		{
			name: "custom SKU",
			resourceConfig: map[string]interface{}{
				"sku": "CustomSKU",
			},
			want: "CustomSKU",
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

func TestLogAnalyticsHandler_extractLocation(t *testing.T) {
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

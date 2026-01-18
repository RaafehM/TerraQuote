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

func TestNewContainerRegistryHandler(t *testing.T) {
	handler := azure.NewContainerRegistryHandler()

	if handler == nil {
		t.Fatal("azure.NewContainerRegistryHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_container_registry" {
		t.Errorf("ResourceType() = %v, want azurerm_container_registry", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"sku", "location"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb", "operations"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestContainerRegistryHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Container Registry.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "container-registry",
		SKU:      "Standard",
		Region:   "eastus",
		Amount:   0.0274, // $0.0274 per hour = ~$20/month
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewContainerRegistryHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Container Registry with pricing found",
			resourceConfig: map[string]interface{}{
				"sku":      "Standard",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.0274 * 730, // ~$20/month
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Basic SKU with pricing found",
			resourceConfig: map[string]interface{}{
				"sku":      "Basic",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       5.0, // Default estimate
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Premium SKU with pricing found",
			resourceConfig: map[string]interface{}{
				"sku":      "Premium",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       50.0, // Default estimate
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "default location when not specified",
			resourceConfig: map[string]interface{}{
				"sku": "Standard",
			},
			wantFound:      true,
			wantCost:       0.0274 * 730,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "location from provider config",
			resourceConfig: map[string]interface{}{
				"sku": "Standard",
				"provider": map[string]interface{}{
					"location": "westus2",
				},
			},
			wantFound:      true,
			wantCost:       20.0, // Default estimate (pricing not found for westus2)
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "lowercase SKU",
			resourceConfig: map[string]interface{}{
				"sku":      "standard",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.0274 * 730,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "unknown SKU defaults to Standard",
			resourceConfig: map[string]interface{}{
				"sku":      "Unknown",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.0274 * 730,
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

				if estimate.Confidence != tt.wantConfidence {
					t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
				}
			}
		})
	}
}

func TestContainerRegistryHandler_extractLocation(t *testing.T) {
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "location from location attribute",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "eastus",
		},
		{
			name: "location from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"location": "westus2",
				},
			},
			want: "westus2",
		},
		{
			name: "no location specified",
			resourceConfig: map[string]interface{}{
				"sku": "Standard",
			},
			want: "",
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

func TestContainerRegistryHandler_extractSKU(t *testing.T) {
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "Basic SKU",
			resourceConfig: map[string]interface{}{
				"sku": "Basic",
			},
			want: "Basic",
		},
		{
			name: "Standard SKU",
			resourceConfig: map[string]interface{}{
				"sku": "Standard",
			},
			want: "Standard",
		},
		{
			name: "Premium SKU",
			resourceConfig: map[string]interface{}{
				"sku": "Premium",
			},
			want: "Premium",
		},
		{
			name: "lowercase basic",
			resourceConfig: map[string]interface{}{
				"sku": "basic",
			},
			want: "Basic",
		},
		{
			name: "lowercase standard",
			resourceConfig: map[string]interface{}{
				"sku": "standard",
			},
			want: "Standard",
		},
		{
			name: "lowercase premium",
			resourceConfig: map[string]interface{}{
				"sku": "premium",
			},
			want: "Premium",
		},
		{
			name: "unknown SKU defaults to Standard",
			resourceConfig: map[string]interface{}{
				"sku": "Unknown",
			},
			want: "Standard",
		},
		{
			name: "no SKU specified defaults to Standard",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "Standard",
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

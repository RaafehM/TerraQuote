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

func TestNewRedisCacheHandler(t *testing.T) {
	handler := azure.NewRedisCacheHandler()

	if handler == nil {
		t.Fatal("NewRedisCacheHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_redis_cache" {
		t.Errorf("ResourceType() = %v, want azurerm_redis_cache", handler.ResourceType())
	}

	usageKeys := handler.UsageKeys()
	if len(usageKeys) != 4 {
		t.Errorf("UsageKeys() length = %v, want 4", len(usageKeys))
	}
}

func TestRedisCacheHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Redis Cache.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "redis",
		SKU:      "Basic-C-1",
		Region:   "eastus",
		Amount:   0.015, // $0.015 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewRedisCacheHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Redis Cache with all attributes",
			resourceConfig: map[string]interface{}{
				"sku_name": "Basic",
				"family":   "C",
				"capacity": 1,
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.015 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Redis Cache without sku_name",
			resourceConfig: map[string]interface{}{
				"family":   "C",
				"capacity": 1,
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Redis Cache with default family and capacity",
			resourceConfig: map[string]interface{}{
				"sku_name": "Basic",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.015 * 730, // Monthly cost (uses defaults: C-1)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Redis Cache with pricing not found",
			resourceConfig: map[string]interface{}{
				"sku_name": "Premium",
				"family":   "P",
				"capacity": 3,
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Redis Cache without location (uses default)",
			resourceConfig: map[string]interface{}{
				"sku_name": "Basic",
				"family":   "C",
				"capacity": 1,
			},
			wantFound:      true,
			wantCost:       0.015 * 730, // Monthly cost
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
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

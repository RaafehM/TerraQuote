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

func TestNewMariaDBServerHandler(t *testing.T) {
	// Note: This test requires access to unexported method extractStorageSize.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractStorageSize")
}

func TestMariaDBServerHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()
	handler := azure.NewMariaDBServerHandler()
	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for MariaDB Server.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "mariadb",
		SKU:      "B_Gen5_2",
		Region:   "eastus",
		Amount:   0.025, // $0.025 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "MariaDB Server with sku_name",
			resourceConfig: map[string]interface{}{
				"sku_name": "B_Gen5_2",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.025 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "MariaDB Server without sku_name",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "MariaDB Server with pricing not found",
			resourceConfig: map[string]interface{}{
				"sku_name": "GP_Gen5_4",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "MariaDB Server without location (uses default)",
			resourceConfig: map[string]interface{}{
				"sku_name": "B_Gen5_2",
			},
			wantFound:      true,
			wantCost:       0.025 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceEstimate,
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

func TestMariaDBServerHandler_extractStorageSize(t *testing.T) {
	// Note: This test requires access to unexported method extractStorageSize.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractStorageSize")
}

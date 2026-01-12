package azure

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewCosmosDBSQLDatabaseHandler(t *testing.T) {
	handler := NewCosmosDBSQLDatabaseHandler()

	if handler == nil {
		t.Fatal("NewCosmosDBSQLDatabaseHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_cosmosdb_sql_database" {
		t.Errorf("ResourceType() = %v, want azurerm_cosmosdb_sql_database", handler.ResourceType())
	}

	usageKeys := handler.UsageKeys()
	if len(usageKeys) != 2 {
		t.Errorf("UsageKeys() length = %v, want 2", len(usageKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	if len(usageCostKeys) != 2 {
		t.Errorf("UsageCostKeys() length = %v, want 2", len(usageCostKeys))
	}
}

func TestCosmosDBSQLDatabaseHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Cosmos DB.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "cosmosdb",
		SKU:      "sql",
		Region:   "eastus",
		Amount:   0.0001, // Base cost per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewCosmosDBSQLDatabaseHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Cosmos DB SQL Database with account name",
			resourceConfig: map[string]interface{}{
				"account_name": "test-account",
				"location":     "eastus",
			},
			wantFound:      true,
			wantCost:       0.0001 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Cosmos DB SQL Database with throughput",
			resourceConfig: map[string]interface{}{
				"account_name": "test-account",
				"location":     "eastus",
				"throughput":   400,
			},
			wantFound:      true,
			wantCost:       0.0001 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Cosmos DB SQL Database with autoscale settings",
			resourceConfig: map[string]interface{}{
				"account_name": "test-account",
				"location":     "eastus",
				"autoscale_settings": map[string]interface{}{
					"max_throughput": 4000,
				},
			},
			wantFound:      true,
			wantCost:       0.0001 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Cosmos DB SQL Database without location (uses default)",
			resourceConfig: map[string]interface{}{
				"account_name": "test-account",
			},
			wantFound:      true,
			wantCost:       0.0001 * 730, // Monthly cost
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

func TestCosmosDBSQLDatabaseHandler_extractThroughput(t *testing.T) {
	handler := NewCosmosDBSQLDatabaseHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
	}{
		{
			name: "Throughput from throughput attribute",
			resourceConfig: map[string]interface{}{
				"throughput": 400,
			},
			want: 400,
		},
		{
			name: "Throughput from autoscale_settings.max_throughput",
			resourceConfig: map[string]interface{}{
				"autoscale_settings": map[string]interface{}{
					"max_throughput": 4000,
				},
			},
			want: 4000,
		},
		{
			name: "No throughput",
			resourceConfig: map[string]interface{}{
				"account_name": "test-account",
			},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractThroughput(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractThroughput() = %v, want %v", got, tt.want)
			}
		})
	}
}

package azure

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewMSSQLDatabaseHandler(t *testing.T) {
	handler := NewMSSQLDatabaseHandler()

	if handler == nil {
		t.Fatal("NewMSSQLDatabaseHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_mssql_database" {
		t.Errorf("ResourceType() = %v, want azurerm_mssql_database", handler.ResourceType())
	}
}

func TestNewSQLDatabaseHandler(t *testing.T) {
	handler := NewSQLDatabaseHandler()

	if handler == nil {
		t.Fatal("NewSQLDatabaseHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_sql_database" {
		t.Errorf("ResourceType() = %v, want azurerm_sql_database", handler.ResourceType())
	}
}

func TestSQLDatabaseHandler_EstimateCost_MSSQL(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for SQL Database.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "sql",
		SKU:      "S0",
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

	handler := NewMSSQLDatabaseHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "MSSQL Database with sku_name",
			resourceConfig: map[string]interface{}{
				"sku_name": "S0",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.015 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "MSSQL Database without sku_name",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "MSSQL Database with pricing not found",
			resourceConfig: map[string]interface{}{
				"sku_name": "P1",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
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

func TestSQLDatabaseHandler_EstimateCost_Legacy(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for SQL Database.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "sql",
		SKU:      "Standard S0",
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

	handler := NewSQLDatabaseHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "SQL Database with edition and service objective",
			resourceConfig: map[string]interface{}{
				"edition":                          "Standard",
				"requested_service_objective_name": "S0",
				"location":                         "eastus",
			},
			wantFound:      true,
			wantCost:       0.015 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "SQL Database with only edition",
			resourceConfig: map[string]interface{}{
				"edition":  "Standard",
				"location": "eastus",
			},
			wantFound:      false, // Will try to look up "Standard" but not found
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "SQL Database without edition or service objective",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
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

func TestSQLDatabaseHandler_extractServiceTier(t *testing.T) {
	tests := []struct {
		name           string
		handler        *SQLDatabaseHandler
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name:    "MSSQL Database with sku_name",
			handler: NewMSSQLDatabaseHandler(),
			resourceConfig: map[string]interface{}{
				"sku_name": "S0",
			},
			want: "S0",
		},
		{
			name:    "MSSQL Database without sku_name",
			handler: NewMSSQLDatabaseHandler(),
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "",
		},
		{
			name:    "Legacy SQL Database with edition and service objective",
			handler: NewSQLDatabaseHandler(),
			resourceConfig: map[string]interface{}{
				"edition":                          "Standard",
				"requested_service_objective_name": "S0",
			},
			want: "Standard S0",
		},
		{
			name:    "Legacy SQL Database with only edition",
			handler: NewSQLDatabaseHandler(),
			resourceConfig: map[string]interface{}{
				"edition": "Standard",
			},
			want: "Standard",
		},
		{
			name:    "Legacy SQL Database without tier info",
			handler: NewSQLDatabaseHandler(),
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.handler.extractServiceTier(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractServiceTier() = %v, want %v", got, tt.want)
			}
		})
	}
}

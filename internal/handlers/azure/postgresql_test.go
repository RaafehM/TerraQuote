package azure

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewPostgreSQLServerHandler(t *testing.T) {
	handler := NewPostgreSQLServerHandler()

	if handler == nil {
		t.Fatal("NewPostgreSQLServerHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_postgresql_server" {
		t.Errorf("ResourceType() = %v, want azurerm_postgresql_server", handler.ResourceType())
	}

	usageKeys := handler.UsageKeys()
	if len(usageKeys) != 2 {
		t.Errorf("UsageKeys() length = %v, want 2", len(usageKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	if len(usageCostKeys) != 1 {
		t.Errorf("UsageCostKeys() length = %v, want 1", len(usageCostKeys))
	}
	if usageCostKeys[0] != "storage_gb" {
		t.Errorf("UsageCostKeys()[0] = %v, want storage_gb", usageCostKeys[0])
	}
}

func TestPostgreSQLServerHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for PostgreSQL Server.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "postgresql",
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

	handler := NewPostgreSQLServerHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "PostgreSQL Server with sku_name",
			resourceConfig: map[string]interface{}{
				"sku_name": "B_Gen5_2",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.025 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "PostgreSQL Server without sku_name",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "PostgreSQL Server with pricing not found",
			resourceConfig: map[string]interface{}{
				"sku_name": "GP_Gen5_4",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "PostgreSQL Server without location (uses default)",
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

func TestPostgreSQLServerHandler_extractStorageSize(t *testing.T) {
	handler := NewPostgreSQLServerHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
		wantOk         bool
	}{
		{
			name: "Storage size from storage_mb",
			resourceConfig: map[string]interface{}{
				"storage_mb": 51200, // 50 GB
			},
			want:   50,
			wantOk: true,
		},
		{
			name: "Storage size from storage_profile.storage_mb",
			resourceConfig: map[string]interface{}{
				"storage_profile": map[string]interface{}{
					"storage_mb": 102400, // 100 GB
				},
			},
			want:   100,
			wantOk: true,
		},
		{
			name: "Storage size from storage_mb as string",
			resourceConfig: map[string]interface{}{
				"storage_mb": "25600", // 25 GB
			},
			want:   25,
			wantOk: true,
		},
		{
			name: "No storage size",
			resourceConfig: map[string]interface{}{
				"sku_name": "B_Gen5_2",
			},
			want:   0,
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotOk := handler.extractStorageSize(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractStorageSize() = %v, want %v", got, tt.want)
			}
			if gotOk != tt.wantOk {
				t.Errorf("extractStorageSize() ok = %v, want %v", gotOk, tt.wantOk)
			}
		})
	}
}

func TestNewPostgreSQLDatabaseHandler(t *testing.T) {
	handler := NewPostgreSQLDatabaseHandler()

	if handler == nil {
		t.Fatal("NewPostgreSQLDatabaseHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_postgresql_database" {
		t.Errorf("ResourceType() = %v, want azurerm_postgresql_database", handler.ResourceType())
	}

	usageKeys := handler.UsageKeys()
	if len(usageKeys) != 0 {
		t.Errorf("UsageKeys() length = %v, want 0", len(usageKeys))
	}
}

func TestPostgreSQLDatabaseHandler_EstimateCost(t *testing.T) {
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

	handler := NewPostgreSQLDatabaseHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantSource     lookup.Source
		wantDetails    string
	}{
		{
			name: "PostgreSQL Database with server reference",
			resourceConfig: map[string]interface{}{
				"server_name": "myserver",
				"name":        "mydb",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantSource:     lookup.SourceBundled,
			wantDetails:    "PostgreSQL Database is included with server - no additional cost",
		},
		{
			name:           "PostgreSQL Database without server reference",
			resourceConfig: map[string]interface{}{},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantSource:     lookup.SourceBundled,
			wantDetails:    "PostgreSQL Database is included with server - no additional cost",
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

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if estimate.Source != tt.wantSource {
				t.Errorf("EstimateCost() Source = %v, want %v", estimate.Source, tt.wantSource)
			}

			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

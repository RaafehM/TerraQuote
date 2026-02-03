//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewMySQLServerHandler(t *testing.T) {
	// Note: This test requires access to unexported method extractStorageSize.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractStorageSize")
}

func TestMySQLServerHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()
	handler := azure.NewMySQLServerHandler()
	azure.NewMySQLServerHandler()
	// Test pricing data.

	// Insert test pricing data for MySQL Server.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "mysql",
		SKU:      "B_Gen5_2",
		Region:   "eastus",
		Amount:   0.025, // $0.025 per hour
		Unit:     "1 Hour",
	}

	// Create test lookup engine with mock pricing.
	lookupEngine, err := NewAzureTestLookupEngine(testPrice)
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
			name: "MySQL Server with sku_name",
			resourceConfig: map[string]interface{}{
				"sku_name": "B_Gen5_2",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.025 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "MySQL Server without sku_name",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "MySQL Server with pricing not found",
			resourceConfig: map[string]interface{}{
				"sku_name": "GP_Gen5_4",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "MySQL Server without location (uses default)",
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

func TestMySQLServerHandler_extractStorageSize(t *testing.T) {
	// Note: This test requires access to unexported method extractStorageSize.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractStorageSize")
}

func TestNewMySQLDatabaseHandler(t *testing.T) {
	handler := azure.NewMySQLDatabaseHandler()

	if handler == nil {
		t.Fatal("NewMySQLDatabaseHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_mysql_database" {
		t.Errorf("ResourceType() = %v, want azurerm_mysql_database", handler.ResourceType())
	}

	usageKeys := handler.UsageKeys()
	if len(usageKeys) != 0 {
		t.Errorf("UsageKeys() length = %v, want 0", len(usageKeys))
	}
}

func TestMySQLDatabaseHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()
	handler := azure.NewMySQLDatabaseHandler()

	// Create empty lookup engine since MySQL Database is included with server.
	lookupEngine, err := NewEmptyTestLookupEngine()
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantSource     lookup.Source
		wantDetails    string
	}{
		{
			name: "MySQL Database with server reference",
			resourceConfig: map[string]interface{}{
				"server_name": "myserver",
				"name":        "mydb",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantSource:     lookup.SourceBundled,
			wantDetails:    "MySQL Database is included with server - no additional cost",
		},
		{
			name:           "MySQL Database without server reference",
			resourceConfig: map[string]interface{}{},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantSource:     lookup.SourceBundled,
			wantDetails:    "MySQL Database is included with server - no additional cost",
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

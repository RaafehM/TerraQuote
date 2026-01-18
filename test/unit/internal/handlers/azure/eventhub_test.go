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
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewEventHubNamespaceHandler(t *testing.T) {
	handler := azure.NewEventHubNamespaceHandler()

	if handler == nil {
		t.Fatal("NewEventHubNamespaceHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_eventhub_namespace" {
		t.Errorf("ResourceType() = %v, want azurerm_eventhub_namespace", handler.ResourceType())
	}
}

func TestNewEventHubHandler(t *testing.T) {
	handler := azure.NewEventHubHandler()

	if handler == nil {
		t.Fatal("NewEventHubHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_eventhub" {
		t.Errorf("ResourceType() = %v, want azurerm_eventhub", handler.ResourceType())
	}
}

func TestEventHubNamespaceHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Event Hub Namespace.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "event-hub",
		SKU:      "Standard-1",
		Region:   "eastus",
		Amount:   0.05, // $0.05 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := azure.NewEventHubNamespaceHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Event Hub Namespace with Standard SKU and capacity",
			resourceConfig: map[string]interface{}{
				"sku":      "Standard",
				"capacity": 1,
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.05 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Event Hub Namespace: Standard, Throughput Units: 1, Location: eastus",
		},
		{
			name: "Event Hub Namespace with Basic SKU",
			resourceConfig: map[string]interface{}{
				"sku":      "Basic",
				"capacity": 1,
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Event Hub Namespace: cost depends on throughput units (1) and data transfer (usage-based). Use --usage-profile for accurate estimation. Location: eastus",
		},
		{
			name: "Event Hub Namespace without capacity (defaults to 1)",
			resourceConfig: map[string]interface{}{
				"sku":      "Standard",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.05 * 730,
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Event Hub Namespace: Standard, Throughput Units: 1, Location: eastus",
		},
		{
			name: "Event Hub Namespace without SKU",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "missing required attribute: sku",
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

			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

func TestEventHubHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewEventHubHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Event Hub with namespace and partition count",
			resourceConfig: map[string]interface{}{
				"namespace_name":  "mynamespace",
				"partition_count": 4,
				"location":        "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Event Hub: costs come from namespace (mynamespace). Partition Count: 4. Location: eastus",
		},
		{
			name: "Event Hub without namespace",
			resourceConfig: map[string]interface{}{
				"partition_count": 2,
				"location":        "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Event Hub: costs come from namespace. Partition Count: 2. Location: eastus",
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

			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

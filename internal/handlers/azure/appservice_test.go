package azure

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewAppServicePlanHandler(t *testing.T) {
	handler := NewAppServicePlanHandler()

	if handler == nil {
		t.Fatal("NewAppServicePlanHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_app_service_plan" {
		t.Errorf("ResourceType() = %v, want azurerm_app_service_plan", handler.ResourceType())
	}
}

func TestNewAppServiceHandler(t *testing.T) {
	handler := NewAppServiceHandler()

	if handler == nil {
		t.Fatal("NewAppServiceHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_app_service" {
		t.Errorf("ResourceType() = %v, want azurerm_app_service", handler.ResourceType())
	}
}

func TestAppServicePlanHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for App Service Plan.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "appservice",
		SKU:      "Standard-S1",
		Region:   "eastus",
		Amount:   0.10, // $0.10 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewAppServicePlanHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "App Service Plan with SKU",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier": "Standard",
					"size": "S1",
				},
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.10 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "App Service Plan with lowercase tier",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier": "standard",
					"size": "S1",
				},
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.10 * 730,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "App Service Plan without SKU",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "App Service Plan without tier",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"size": "S1",
				},
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "App Service Plan without size",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier": "Standard",
				},
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "App Service Plan with pricing not found",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier": "Premium",
					"size": "P1",
				},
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

func TestAppServiceHandler_EstimateCost(t *testing.T) {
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

	handler := NewAppServiceHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "App Service with plan ID",
			resourceConfig: map[string]interface{}{
				"app_service_plan_id": "/subscriptions/.../plans/myplan",
				"location":            "eastus",
			},
			wantFound:      false, // Returns placeholder
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "App Service without plan ID",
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

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestAppServicePlanHandler_extractSKU(t *testing.T) {
	handler := NewAppServicePlanHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantTier       string
		wantSize       string
	}{
		{
			name: "SKU with tier and size",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier": "Standard",
					"size": "S1",
				},
			},
			wantTier: "Standard",
			wantSize: "S1",
		},
		{
			name: "SKU with lowercase tier",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"tier": "premium",
					"size": "P1",
				},
			},
			wantTier: "Premium",
			wantSize: "P1",
		},
		{
			name: "SKU without tier",
			resourceConfig: map[string]interface{}{
				"sku": map[string]interface{}{
					"size": "S1",
				},
			},
			wantTier: "",
			wantSize: "S1",
		},
		{
			name: "No SKU block",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantTier: "",
			wantSize: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tier, size := handler.extractSKU(tt.resourceConfig)
			if tier != tt.wantTier {
				t.Errorf("extractSKU() tier = %v, want %v", tier, tt.wantTier)
			}
			if size != tt.wantSize {
				t.Errorf("extractSKU() size = %v, want %v", size, tt.wantSize)
			}
		})
	}
}

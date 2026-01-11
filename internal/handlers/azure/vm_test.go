package azure

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewVMHandler(t *testing.T) {
	handler := NewVMHandler()

	if handler == nil {
		t.Fatal("NewVMHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_virtual_machine" {
		t.Errorf("ResourceType() = %v, want azurerm_virtual_machine", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"vm_size", "location"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestVMHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data.
	testPrice := pricing.Price{
		Provider: "azure",
		Service:  "vm",
		SKU:      "Standard_B1s",
		Region:   "eastus",
		Amount:   0.0104, // $0.0104 per hour
		Unit:     "1 Hour",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewVMHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Azure VM with pricing found",
			resourceConfig: map[string]interface{}{
				"vm_size":  "Standard_B1s",
				"location": "eastus",
			},
			wantFound:      true,
			wantCost:       0.0104 * 730, // $7.592 per month
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing vm_size",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "vm_size with no pricing found",
			resourceConfig: map[string]interface{}{
				"vm_size":  "Standard_D16s_v3",
				"location": "eastus",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "default location when not specified",
			resourceConfig: map[string]interface{}{
				"vm_size": "Standard_B1s",
			},
			wantFound:      true,
			wantCost:       0.0104 * 730,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "location from provider config",
			resourceConfig: map[string]interface{}{
				"vm_size": "Standard_B1s",
				"provider": map[string]interface{}{
					"location": "westus2",
				},
			},
			wantFound:      false, // Pricing not found for westus2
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

				if estimate.Confidence != tt.wantConfidence {
					t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
				}
			}
		})
	}
}

func TestVMHandler_extractLocation(t *testing.T) {
	handler := NewVMHandler()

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
				"vm_size": "Standard_B1s",
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractLocation(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractLocation() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVMHandler_calculateMonthlyCost(t *testing.T) {
	handler := NewVMHandler()

	tests := []struct {
		name        string
		amount      float64
		unit        string
		want        float64
		description string
	}{
		{
			name:        "hourly pricing",
			amount:      0.0104,
			unit:        "1 Hour",
			want:        0.0104 * 730,
			description: "Azure VM hourly pricing",
		},
		{
			name:        "monthly pricing",
			amount:      10.0,
			unit:        "1 Month",
			want:        10.0,
			description: "Monthly pricing",
		},
		{
			name:        "per-second pricing",
			amount:      0.000001,
			unit:        "1 Second",
			want:        0.000001 * 2592000,
			description: "Per-second pricing",
		},
		{
			name:        "unknown unit defaults to hourly",
			amount:      0.05,
			unit:        "Unknown",
			want:        0.05 * 730,
			description: "Unknown unit defaults to hourly",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.calculateMonthlyCost(tt.amount, tt.unit)
			// Allow small floating point differences.
			if got < tt.want*0.99 || got > tt.want*1.01 {
				t.Errorf("calculateMonthlyCost(%v, %v) = %v, want approximately %v", tt.amount, tt.unit, got, tt.want)
			}
		})
	}
}

func TestNormalizeLocation(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "standard location code",
			input: "eastus",
			want:  "eastus",
		},
		{
			name:  "location description",
			input: "US East",
			want:  "eastus",
		},
		{
			name:  "uppercase location code",
			input: "WESTUS2",
			want:  "westus2",
		},
		{
			name:  "location with spaces",
			input: "West Europe",
			want:  "westeurope",
		},
		{
			name:  "unknown location",
			input: "unknown-location",
			want:  "unknown-location",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeLocation(tt.input)
			if got != tt.want {
				t.Errorf("normalizeLocation(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewLightsailDatabaseHandler(t *testing.T) {
	handler := NewLightsailDatabaseHandler()

	if handler == nil {
		t.Fatal("NewLightsailDatabaseHandler() returned nil")
	}

	if handler.ResourceType() != "aws_lightsail_database" {
		t.Errorf("ResourceType() = %v, want aws_lightsail_database", handler.ResourceType())
	}
}

func TestLightsailDatabaseHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test Lightsail database pricing data.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "lightsail",
		SKU:      "database-nano_2_0",
		Region:   "us-east-1",
		Amount:   15.00, // $15.00 per month
		Unit:     "Mo",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewLightsailDatabaseHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Lightsail database",
			resourceConfig: map[string]interface{}{
				"bundle_id": "nano_2_0",
				"region":    "us-east-1",
			},
			wantFound:      true,
			wantCost:       15.00,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing bundle_id",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "bundle_id with no pricing found",
			resourceConfig: map[string]interface{}{
				"bundle_id": "micro_2_0",
				"region":    "us-east-1",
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

				if estimate.Confidence != tt.wantConfidence {
					t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
				}
			}
		})
	}
}

func TestLightsailDatabaseHandler_extractRegion(t *testing.T) {
	handler := NewLightsailDatabaseHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantRegion     string
	}{
		{
			name: "region from direct attribute",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantRegion: "us-east-1",
		},
		{
			name: "region from availability zone",
			resourceConfig: map[string]interface{}{
				"availability_zone": "us-east-1a",
			},
			wantRegion: "us-east-1",
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
			},
			wantRegion: "us-west-2",
		},
		{
			name: "region from direct attribute takes precedence",
			resourceConfig: map[string]interface{}{
				"region":            "us-east-1",
				"availability_zone": "us-west-2a",
			},
			wantRegion: "us-east-1",
		},
		{
			name: "missing region",
			resourceConfig: map[string]interface{}{
				"bundle_id": "nano_2_0",
			},
			wantRegion: "",
		},
		{
			name: "region normalization",
			resourceConfig: map[string]interface{}{
				"region": "US-EAST-1",
			},
			wantRegion: "us-east-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractRegion(tt.resourceConfig)
			if got != tt.wantRegion {
				t.Errorf("extractRegion() = %v, want %v", got, tt.wantRegion)
			}
		})
	}
}

func TestLightsailDatabaseHandler_calculateMonthlyCost(t *testing.T) {
	handler := NewLightsailDatabaseHandler()

	tests := []struct {
		name   string
		amount float64
		unit   string
		want   float64
	}{
		{
			name:   "monthly unit (Mo)",
			amount: 15.00,
			unit:   "Mo",
			want:   15.00,
		},
		{
			name:   "monthly unit (Month)",
			amount: 20.00,
			unit:   "Month",
			want:   20.00,
		},
		{
			name:   "hourly unit (Hr)",
			amount: 0.02,
			unit:   "Hr",
			want:   0.02 * 730,
		},
		{
			name:   "default unit (assumes monthly)",
			amount: 25.00,
			unit:   "Unknown",
			want:   25.00,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.calculateMonthlyCost(tt.amount, tt.unit)
			// Allow small floating point differences
			if got < tt.want*0.999 || got > tt.want*1.001 {
				t.Errorf("calculateMonthlyCost() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLightsailDatabaseHandler_EstimateCost_EdgeCases(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data without prefix.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "lightsail",
		SKU:      "micro_2_0",
		Region:   "us-east-1",
		Amount:   20.00,
		Unit:     "Mo",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewLightsailDatabaseHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantConfidence handlers.Confidence
	}{
		{
			name: "bundle_id without prefix (fallback)",
			resourceConfig: map[string]interface{}{
				"bundle_id": "micro_2_0",
				"region":    "us-east-1",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"bundle_id": "micro_2_0",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "region from availability zone",
			resourceConfig: map[string]interface{}{
				"bundle_id":         "micro_2_0",
				"availability_zone": "us-east-1a",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"bundle_id": "micro_2_0",
				"provider": map[string]interface{}{
					"region": "us-east-1",
				},
			},
			wantFound:      true,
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

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

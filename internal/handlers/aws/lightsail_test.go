package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewLightsailHandler(t *testing.T) {
	handler := NewLightsailHandler()

	if handler == nil {
		t.Fatal("NewLightsailHandler() returned nil")
	}

	if handler.ResourceType() != "aws_lightsail_instance" {
		t.Errorf("ResourceType() = %v, want aws_lightsail_instance", handler.ResourceType())
	}
}

func TestLightsailHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test Lightsail pricing data.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "lightsail",
		SKU:      "nano_2_0",
		Region:   "us-east-1",
		Amount:   3.50, // $3.50 per month
		Unit:     "Mo",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewLightsailHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Lightsail instance",
			resourceConfig: map[string]interface{}{
				"bundle_id": "nano_2_0",
				"region":    "us-east-1",
			},
			wantFound:      true,
			wantCost:       3.50,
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

func TestLightsailHandler_extractRegion(t *testing.T) {
	handler := NewLightsailHandler()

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
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
			},
			wantRegion: "us-west-2",
		},
		{
			name: "region from availability zone",
			resourceConfig: map[string]interface{}{
				"availability_zone": "us-east-1a",
			},
			wantRegion: "us-east-1",
		},
		{
			name: "region from availability zone with number",
			resourceConfig: map[string]interface{}{
				"availability_zone": "us-west-2a",
			},
			wantRegion: "us-west-2",
		},
		{
			name: "region from availability zone format",
			resourceConfig: map[string]interface{}{
				"availability_zone": "ap-southeast-1a",
			},
			wantRegion: "ap-southeast-1",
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

func TestLightsailHandler_calculateMonthlyCost(t *testing.T) {
	handler := NewLightsailHandler()

	tests := []struct {
		name   string
		amount float64
		unit   string
		want   float64
	}{
		{
			name:   "monthly unit (Mo)",
			amount: 3.50,
			unit:   "Mo",
			want:   3.50,
		},
		{
			name:   "monthly unit (Month)",
			amount: 5.00,
			unit:   "Month",
			want:   5.00,
		},
		{
			name:   "monthly unit (month)",
			amount: 7.00,
			unit:   "month",
			want:   7.00,
		},
		{
			name:   "hourly unit (Hr)",
			amount: 0.005,
			unit:   "Hr",
			want:   0.005 * 730,
		},
		{
			name:   "hourly unit (hour)",
			amount: 0.01,
			unit:   "hour",
			want:   0.01 * 730,
		},
		{
			name:   "default unit (assumes monthly)",
			amount: 10.00,
			unit:   "Unknown",
			want:   10.00,
		},
		{
			name:   "empty unit (assumes monthly)",
			amount: 12.00,
			unit:   "",
			want:   12.00,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.calculateMonthlyCost(tt.amount, tt.unit)
			if got != tt.want {
				t.Errorf("calculateMonthlyCost() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLightsailHandler_EstimateCost_EdgeCases(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewLightsailHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
		wantCost       float64
	}{
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"bundle_id": "nano_2_0",
			},
			wantConfidence: handlers.ConfidenceUnknown,
			wantCost:       0.0,
		},
		{
			name: "empty bundle_id",
			resourceConfig: map[string]interface{}{
				"bundle_id": "",
				"region":    "us-east-1",
			},
			wantConfidence: handlers.ConfidenceUnknown,
			wantCost:       0.0,
		},
		{
			name: "region from availability zone",
			resourceConfig: map[string]interface{}{
				"bundle_id":         "nano_2_0",
				"availability_zone": "us-east-1a",
			},
			wantConfidence: handlers.ConfidenceUnknown,
			wantCost:       0.0,
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"bundle_id": "nano_2_0",
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
			},
			wantConfidence: handlers.ConfidenceUnknown,
			wantCost:       0.0,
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

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}
		})
	}
}

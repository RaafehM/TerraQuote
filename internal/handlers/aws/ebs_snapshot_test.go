package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewEBSSnapshotHandler(t *testing.T) {
	handler := NewEBSSnapshotHandler()

	if handler == nil {
		t.Fatal("NewEBSSnapshotHandler() returned nil")
	}

	if handler.ResourceType() != "aws_ebs_snapshot" {
		t.Errorf("ResourceType() = %v, want aws_ebs_snapshot", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestEBSSnapshotHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for EBS snapshot storage.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "ebs",
		SKU:      "snapshot-storage",
		Region:   "us-east-1",
		Amount:   0.05, // $0.05 per GB-month
		Unit:     "GB-Mo",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewEBSSnapshotHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid EBS snapshot with pricing found",
			resourceConfig: map[string]interface{}{
				"volume_size": 100,
				"region":      "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.05 * 100, // $5.00 per month for 100 GB
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "EBS snapshot with size attribute",
			resourceConfig: map[string]interface{}{
				"size":   50,
				"region": "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.05 * 50, // $2.50 per month for 50 GB
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "EBS snapshot with string volume_size",
			resourceConfig: map[string]interface{}{
				"volume_size": "200",
				"region":      "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.05 * 200, // $10.00 per month for 200 GB
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing size",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "snapshot with no pricing found",
			resourceConfig: map[string]interface{}{
				"volume_size": 100,
				"region":      "us-west-2",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"volume_size": 100,
				"provider": map[string]interface{}{
					"region": "us-east-1",
				},
			},
			wantFound:      true,
			wantCost:       0.05 * 100,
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

func TestEBSSnapshotHandler_extractSize(t *testing.T) {
	handler := NewEBSSnapshotHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
		wantOk         bool
	}{
		{
			name: "volume_size as string",
			resourceConfig: map[string]interface{}{
				"volume_size": "100",
			},
			want:   100,
			wantOk: true,
		},
		{
			name: "volume_size as integer",
			resourceConfig: map[string]interface{}{
				"volume_size": 100,
			},
			want:   100,
			wantOk: true,
		},
		{
			name: "size as integer",
			resourceConfig: map[string]interface{}{
				"size": 100,
			},
			want:   100,
			wantOk: true,
		},
		{
			name: "size as float64",
			resourceConfig: map[string]interface{}{
				"size": 100.0,
			},
			want:   100,
			wantOk: true,
		},
		{
			name: "missing size",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want:   0,
			wantOk: false,
		},
		{
			name: "invalid size (zero)",
			resourceConfig: map[string]interface{}{
				"volume_size": 0,
			},
			want:   0,
			wantOk: false,
		},
		{
			name: "invalid size (negative)",
			resourceConfig: map[string]interface{}{
				"volume_size": -10,
			},
			want:   0,
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := handler.extractSize(tt.resourceConfig)
			if ok != tt.wantOk {
				t.Errorf("extractSize() ok = %v, want %v", ok, tt.wantOk)
			}
			if got != tt.want {
				t.Errorf("extractSize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEBSSnapshotHandler_extractRegion(t *testing.T) {
	handler := NewEBSSnapshotHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "region from region attribute",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want: "us-east-1",
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "eu-west-1",
				},
			},
			want: "eu-west-1",
		},
		{
			name: "no region specified",
			resourceConfig: map[string]interface{}{
				"volume_size": 100,
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractRegion(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEBSSnapshotHandler_calculateMonthlyCost(t *testing.T) {
	handler := NewEBSSnapshotHandler()

	tests := []struct {
		name        string
		amount      float64
		unit        string
		size        int
		want        float64
		description string
	}{
		{
			name:        "per GB-month pricing",
			amount:      0.05,
			unit:        "GB-Mo",
			size:        100,
			want:        0.05 * 100, // $5.00
			description: "Standard EBS snapshot pricing per GB-month",
		},
		{
			name:        "per GB-hour pricing",
			amount:      0.000068,
			unit:        "GB-Hr",
			size:        100,
			want:        0.000068 * 100 * 730, // Convert hourly to monthly
			description: "EBS snapshot pricing per GB-hour",
		},
		{
			name:        "unknown unit defaults to per GB-month",
			amount:      0.05,
			unit:        "Unknown",
			size:        100,
			want:        0.05 * 100,
			description: "Unknown unit defaults to per GB-month",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.calculateMonthlyCost(tt.amount, tt.unit, tt.size)
			// Allow small floating point differences.
			if got < tt.want*0.99 || got > tt.want*1.01 {
				t.Errorf("calculateMonthlyCost(%v, %v, %v) = %v, want approximately %v", tt.amount, tt.unit, tt.size, got, tt.want)
			}
		})
	}
}

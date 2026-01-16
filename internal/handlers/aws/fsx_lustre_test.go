package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewFSxLustreHandler(t *testing.T) {
	handler := NewFSxLustreHandler()

	if handler == nil {
		t.Fatal("NewFSxLustreHandler() returned nil")
	}

	if handler.ResourceType() != "aws_fsx_lustre_file_system" {
		t.Errorf("ResourceType() = %v, want aws_fsx_lustre_file_system", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"deployment_type", "storage_capacity", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb", "throughput_mbps"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestFSxLustreHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for FSx Lustre PERSISTENT_1.
	storagePrice := pricing.Price{
		Provider: "aws",
		Service:  "fsx",
		SKU:      "fsx-lustre-persistent-1",
		Region:   "us-east-1",
		Amount:   0.148, // $0.148 per GB-month
		Unit:     "GB-Mo",
	}
	if err := db.InsertPricingEntry(storagePrice); err != nil {
		t.Fatalf("failed to insert storage price: %v", err)
	}

	// Insert test pricing data for throughput.
	throughputPrice := pricing.Price{
		Provider: "aws",
		Service:  "fsx",
		SKU:      "fsx-lustre-throughput-persistent-1",
		Region:   "us-east-1",
		Amount:   0.0001, // $0.0001 per MB/s-month
		Unit:     "MBps-Mo",
	}
	if err := db.InsertPricingEntry(throughputPrice); err != nil {
		t.Fatalf("failed to insert throughput price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewFSxLustreHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "FSx Lustre PERSISTENT_1 with storage only",
			resourceConfig: map[string]interface{}{
				"deployment_type":  "PERSISTENT_1",
				"storage_capacity": 1200,
				"region":           "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.148 * 1200, // $177.60 per month
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "FSx Lustre PERSISTENT_1 with throughput",
			resourceConfig: map[string]interface{}{
				"deployment_type":             "PERSISTENT_1",
				"storage_capacity":            1200,
				"per_unit_storage_throughput": 200,
				"region":                      "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.148*1200 + 0.0001*240, // Storage + throughput (200 * 1200 / 1000 = 240 MB/s)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "FSx Lustre SCRATCH_1",
			resourceConfig: map[string]interface{}{
				"deployment_type":  "SCRATCH_1",
				"storage_capacity": 1200,
				"region":           "us-east-1",
			},
			wantFound:      false, // Pricing not found for SCRATCH_1
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "missing storage capacity",
			resourceConfig: map[string]interface{}{
				"deployment_type": "PERSISTENT_1",
				"region":          "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "default deployment type",
			resourceConfig: map[string]interface{}{
				"storage_capacity": 1200,
				"region":           "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.148 * 1200, // Defaults to PERSISTENT_1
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

func TestFSxLustreHandler_extractDeploymentType(t *testing.T) {
	handler := NewFSxLustreHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "PERSISTENT_1",
			resourceConfig: map[string]interface{}{
				"deployment_type": "PERSISTENT_1",
			},
			want: "PERSISTENT_1",
		},
		{
			name: "PERSISTENT_2",
			resourceConfig: map[string]interface{}{
				"deployment_type": "PERSISTENT_2",
			},
			want: "PERSISTENT_2",
		},
		{
			name: "SCRATCH_1",
			resourceConfig: map[string]interface{}{
				"deployment_type": "SCRATCH_1",
			},
			want: "SCRATCH_1",
		},
		{
			name: "default when not specified",
			resourceConfig: map[string]interface{}{
				"storage_capacity": 1200,
			},
			want: "PERSISTENT_1",
		},
		{
			name: "case insensitive",
			resourceConfig: map[string]interface{}{
				"deployment_type": "persistent_1",
			},
			want: "PERSISTENT_1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractDeploymentType(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractDeploymentType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFSxLustreHandler_extractStorageCapacity(t *testing.T) {
	handler := NewFSxLustreHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
		wantOk         bool
	}{
		{
			name: "storage_capacity as string",
			resourceConfig: map[string]interface{}{
				"storage_capacity": "1200",
			},
			want:   1200,
			wantOk: true,
		},
		{
			name: "storage_capacity as integer",
			resourceConfig: map[string]interface{}{
				"storage_capacity": 1200,
			},
			want:   1200,
			wantOk: true,
		},
		{
			name: "storage_capacity as float64",
			resourceConfig: map[string]interface{}{
				"storage_capacity": 1200.0,
			},
			want:   1200,
			wantOk: true,
		},
		{
			name: "missing storage_capacity",
			resourceConfig: map[string]interface{}{
				"deployment_type": "PERSISTENT_1",
			},
			want:   0,
			wantOk: false,
		},
		{
			name: "invalid storage_capacity (zero)",
			resourceConfig: map[string]interface{}{
				"storage_capacity": 0,
			},
			want:   0,
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := handler.extractStorageCapacity(tt.resourceConfig)
			if ok != tt.wantOk {
				t.Errorf("extractStorageCapacity() ok = %v, want %v", ok, tt.wantOk)
			}
			if got != tt.want {
				t.Errorf("extractStorageCapacity() = %v, want %v", got, tt.want)
			}
		})
	}
}

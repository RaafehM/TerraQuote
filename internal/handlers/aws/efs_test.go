package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewEFSHandler(t *testing.T) {
	handler := NewEFSHandler()

	if handler == nil {
		t.Fatal("NewEFSHandler() returned nil")
	}

	if handler.ResourceType() != "aws_efs_file_system" {
		t.Errorf("ResourceType() = %v, want aws_efs_file_system", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"performance_mode", "throughput_mode", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb", "throughput_mibps"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestEFSHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for EFS storage.
	storagePrice := pricing.Price{
		Provider: "aws",
		Service:  "efs",
		SKU:      "efs-storage-generalpurpose-bursting",
		Region:   "us-east-1",
		Amount:   0.30, // $0.30 per GB-month
		Unit:     "GB-Mo",
	}
	if err := db.InsertPricingEntry(storagePrice); err != nil {
		t.Fatalf("failed to insert storage price: %v", err)
	}

	// Insert test pricing data for provisioned throughput.
	throughputPrice := pricing.Price{
		Provider: "aws",
		Service:  "efs",
		SKU:      "provisioned-throughput",
		Region:   "us-east-1",
		Amount:   0.05, // $0.05 per MiB/s-month
		Unit:     "MiBps-Mo",
	}
	if err := db.InsertPricingEntry(throughputPrice); err != nil {
		t.Fatalf("failed to insert throughput price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewEFSHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "EFS with generalPurpose and bursting",
			resourceConfig: map[string]interface{}{
				"performance_mode": "generalPurpose",
				"throughput_mode":  "bursting",
				"region":           "us-east-1",
			},
			wantFound:      true,
			wantCost:       0, // Storage cost requires usage data
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "EFS with provisioned throughput",
			resourceConfig: map[string]interface{}{
				"performance_mode":                "generalPurpose",
				"throughput_mode":                 "provisioned",
				"provisioned_throughput_in_mibps": 100,
				"region":                          "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.05 * 100, // $5.00 per month for 100 MiB/s
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "EFS with maxIO performance mode",
			resourceConfig: map[string]interface{}{
				"performance_mode": "maxIO",
				"throughput_mode":  "bursting",
				"region":           "us-east-1",
			},
			wantFound:      false, // Pricing not found for maxIO
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "EFS with default values",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantFound:      true,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "EFS with region from availability zones",
			resourceConfig: map[string]interface{}{
				"performance_mode":   "generalPurpose",
				"throughput_mode":    "bursting",
				"availability_zones": []interface{}{"us-east-1a", "us-east-1b"},
			},
			wantFound:      true,
			wantCost:       0,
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

			// For EFS, pricing found means confidence is not unknown (even if cost is 0 for storage-only)
			found := estimate.Confidence != handlers.ConfidenceUnknown
			if found != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", found, tt.wantFound)
			}

			if tt.wantFound {
				// Allow small floating point differences.
				if tt.wantCost > 0 {
					if estimate.Cost < tt.wantCost*0.99 || estimate.Cost > tt.wantCost*1.01 {
						t.Errorf("EstimateCost() Cost = %v, want approximately %v", estimate.Cost, tt.wantCost)
					}
				}

				if estimate.Confidence != tt.wantConfidence {
					t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
				}
			}
		})
	}
}

func TestEFSHandler_extractPerformanceMode(t *testing.T) {
	handler := NewEFSHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "generalPurpose mode",
			resourceConfig: map[string]interface{}{
				"performance_mode": "generalPurpose",
			},
			want: "generalPurpose",
		},
		{
			name: "maxIO mode",
			resourceConfig: map[string]interface{}{
				"performance_mode": "maxIO",
			},
			want: "maxIO",
		},
		{
			name: "default when not specified",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want: "generalPurpose",
		},
		{
			name: "case insensitive",
			resourceConfig: map[string]interface{}{
				"performance_mode": "GENERALPURPOSE",
			},
			want: "generalPurpose",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractPerformanceMode(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractPerformanceMode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEFSHandler_extractThroughputMode(t *testing.T) {
	handler := NewEFSHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "bursting mode",
			resourceConfig: map[string]interface{}{
				"throughput_mode": "bursting",
			},
			want: "bursting",
		},
		{
			name: "provisioned mode",
			resourceConfig: map[string]interface{}{
				"throughput_mode": "provisioned",
			},
			want: "provisioned",
		},
		{
			name: "default when not specified",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want: "bursting",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractThroughputMode(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractThroughputMode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEFSHandler_extractProvisionedThroughput(t *testing.T) {
	handler := NewEFSHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
	}{
		{
			name: "provisioned throughput as string",
			resourceConfig: map[string]interface{}{
				"provisioned_throughput_in_mibps": "100",
			},
			want: 100,
		},
		{
			name: "provisioned throughput as integer",
			resourceConfig: map[string]interface{}{
				"provisioned_throughput_in_mibps": 100,
			},
			want: 100,
		},
		{
			name: "provisioned throughput as float64",
			resourceConfig: map[string]interface{}{
				"provisioned_throughput_in_mibps": 100.0,
			},
			want: 100,
		},
		{
			name: "missing provisioned throughput",
			resourceConfig: map[string]interface{}{
				"throughput_mode": "bursting",
			},
			want: 0,
		},
		{
			name: "zero provisioned throughput",
			resourceConfig: map[string]interface{}{
				"provisioned_throughput_in_mibps": 0,
			},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractProvisionedThroughput(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractProvisionedThroughput() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEFSHandler_buildEFSSKU(t *testing.T) {
	handler := NewEFSHandler()

	tests := []struct {
		name            string
		performanceMode string
		throughputMode  string
		want            string
	}{
		{
			name:            "generalPurpose bursting",
			performanceMode: "generalPurpose",
			throughputMode:  "bursting",
			want:            "efs-storage-generalpurpose-bursting",
		},
		{
			name:            "generalPurpose provisioned",
			performanceMode: "generalPurpose",
			throughputMode:  "provisioned",
			want:            "efs-storage-generalpurpose-provisioned",
		},
		{
			name:            "maxIO bursting",
			performanceMode: "maxIO",
			throughputMode:  "bursting",
			want:            "efs-storage-maxio-bursting",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.buildEFSSKU(tt.performanceMode, tt.throughputMode)
			if got != tt.want {
				t.Errorf("buildEFSSKU(%v, %v) = %v, want %v", tt.performanceMode, tt.throughputMode, got, tt.want)
			}
		})
	}
}

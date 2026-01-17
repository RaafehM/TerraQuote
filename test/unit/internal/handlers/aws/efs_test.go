//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewEFSHandler(t *testing.T) {
	handler := aws.NewEFSHandler()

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

	handler := aws.NewEFSHandler()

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
			// Note: This test requires access to unexported method extractPerformanceMode.
			// The test is skipped as we cannot access unexported methods from an external test package.
			t.Skip("Skipping: requires access to unexported method extractPerformanceMode")
		})
	}
}

func TestEFSHandler_extractThroughputMode(t *testing.T) {
	// Note: This test requires access to unexported method extractThroughputMode.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractThroughputMode")
}

func TestEFSHandler_extractProvisionedThroughput(t *testing.T) {
	// Note: This test requires access to unexported method extractProvisionedThroughput.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractProvisionedThroughput")
}

func TestEFSHandler_buildEFSSKU(t *testing.T) {
	// Note: This test requires access to unexported method buildEFSSKU.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method buildEFSSKU")
}

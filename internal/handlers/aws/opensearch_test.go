package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewOpenSearchHandler(t *testing.T) {
	handler := NewOpenSearchHandler()

	if handler == nil {
		t.Fatal("NewOpenSearchHandler() returned nil")
	}

	if handler.ResourceType() != "aws_opensearch_domain" {
		t.Errorf("ResourceType() = %v, want aws_opensearch_domain", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"instance_type", "instance_count", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestOpenSearchHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for OpenSearch.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "opensearch",
		SKU:      "t3.small.search",
		Region:   "us-east-1",
		Amount:   0.036, // $0.036 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	// Insert EBS storage pricing.
	storagePrice := pricing.Price{
		Provider: "aws",
		Service:  "ebs",
		SKU:      "gp3",
		Region:   "us-east-1",
		Amount:   0.08, // $0.08 per GB-month
		Unit:     "GB-Mo",
	}
	if err := db.InsertPricingEntry(storagePrice); err != nil {
		t.Fatalf("failed to insert storage price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewOpenSearchHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid OpenSearch domain with pricing found",
			resourceConfig: map[string]interface{}{
				"cluster_config": map[string]interface{}{
					"instance_type":  "t3.small.search",
					"instance_count": 2,
				},
				"region": "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.036 * 730 * 2, // $52.56 per month (2 instances)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "OpenSearch domain with storage",
			resourceConfig: map[string]interface{}{
				"cluster_config": map[string]interface{}{
					"instance_type":  "t3.small.search",
					"instance_count": 2,
				},
				"ebs_options": map[string]interface{}{
					"ebs_enabled": true,
					"volume_size":  100,
					"volume_type":  "gp3",
				},
				"region": "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.036*730*2 + 0.08*100, // Instance cost + storage cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "OpenSearch domain with EBS disabled",
			resourceConfig: map[string]interface{}{
				"cluster_config": map[string]interface{}{
					"instance_type":  "t3.small.search",
					"instance_count": 2,
				},
				"ebs_options": map[string]interface{}{
					"ebs_enabled": false,
				},
				"region": "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.036 * 730 * 2, // No storage cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing instance_type",
			resourceConfig: map[string]interface{}{
				"cluster_config": map[string]interface{}{
					"instance_count": 2,
				},
				"region": "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "instance_type with no pricing found",
			resourceConfig: map[string]interface{}{
				"cluster_config": map[string]interface{}{
					"instance_type":  "r6g.2xlarge.search",
					"instance_count": 2,
				},
				"region": "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "default to 1 instance if not specified",
			resourceConfig: map[string]interface{}{
				"cluster_config": map[string]interface{}{
					"instance_type": "t3.small.search",
				},
				"region": "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.036 * 730, // Defaults to 1 instance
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

func TestOpenSearchHandler_extractInstanceTypeAndCount(t *testing.T) {
	handler := NewOpenSearchHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantType       string
		wantCount      int
	}{
		{
			name: "instance_type and count from cluster_config",
			resourceConfig: map[string]interface{}{
				"cluster_config": map[string]interface{}{
					"instance_type":  "t3.small.search",
					"instance_count": 3,
				},
			},
			wantType:  "t3.small.search",
			wantCount: 3,
		},
		{
			name: "instance_type from direct attribute",
			resourceConfig: map[string]interface{}{
				"instance_type":  "t3.small.search",
				"instance_count": "2",
			},
			wantType:  "t3.small.search",
			wantCount: 2,
		},
		{
			name: "missing instance_type",
			resourceConfig: map[string]interface{}{
				"cluster_config": map[string]interface{}{
					"instance_count": 2,
				},
			},
			wantType:  "",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotType, gotCount := handler.extractInstanceTypeAndCount(tt.resourceConfig)
			if gotType != tt.wantType {
				t.Errorf("extractInstanceTypeAndCount() type = %v, want %v", gotType, tt.wantType)
			}
			if gotCount != tt.wantCount {
				t.Errorf("extractInstanceTypeAndCount() count = %v, want %v", gotCount, tt.wantCount)
			}
		})
	}
}

func TestOpenSearchHandler_extractStorageGB(t *testing.T) {
	handler := NewOpenSearchHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
	}{
		{
			name: "storage from ebs_options",
			resourceConfig: map[string]interface{}{
				"ebs_options": map[string]interface{}{
					"ebs_enabled": true,
					"volume_size":  100,
				},
			},
			want: 100,
		},
		{
			name: "EBS disabled",
			resourceConfig: map[string]interface{}{
				"ebs_options": map[string]interface{}{
					"ebs_enabled": false,
					"volume_size":  100,
				},
			},
			want: 0,
		},
		{
			name: "missing ebs_options",
			resourceConfig: map[string]interface{}{
				"cluster_config": map[string]interface{}{
					"instance_type": "t3.small.search",
				},
			},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractStorageGB(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractStorageGB() = %v, want %v", got, tt.want)
			}
		})
	}
}

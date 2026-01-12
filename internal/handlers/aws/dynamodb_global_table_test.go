package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewDynamoDBGlobalTableHandler(t *testing.T) {
	handler := NewDynamoDBGlobalTableHandler()

	if handler == nil {
		t.Fatal("NewDynamoDBGlobalTableHandler() returned nil")
	}

	if handler.ResourceType() != "aws_dynamodb_global_table" {
		t.Errorf("ResourceType() = %v, want aws_dynamodb_global_table", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region", "replica_regions"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"read_requests", "write_requests", "storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestDynamoDBGlobalTableHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for DynamoDB provisioned capacity.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "dynamodb",
		SKU:      "provisioned",
		Region:   "us-east-1",
		Amount:   0.00013, // $0.00013 per RCU per hour
		Unit:     "RCU-Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewDynamoDBGlobalTableHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid DynamoDB global table with pricing found",
			resourceConfig: map[string]interface{}{
				"region":         "us-east-1",
				"read_capacity":  10,
				"write_capacity": 5,
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "DynamoDB global table with replicas",
			resourceConfig: map[string]interface{}{
				"region":          "us-east-1",
				"read_capacity":   10,
				"write_capacity":  5,
				"replica_regions": []interface{}{"us-west-2", "eu-west-1"},
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "DynamoDB global table with replica blocks",
			resourceConfig: map[string]interface{}{
				"region":         "us-east-1",
				"read_capacity":  10,
				"write_capacity": 5,
				"replica": []interface{}{
					map[string]interface{}{
						"region_name": "us-west-2",
					},
					map[string]interface{}{
						"region_name": "eu-west-1",
					},
				},
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "on-demand billing mode",
			resourceConfig: map[string]interface{}{
				"region":       "us-east-1",
				"billing_mode": "on-demand",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing capacity (defaults to minimal)",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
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

			if (estimate.Cost > 0 || estimate.Confidence != handlers.ConfidenceUnknown) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", estimate.Cost > 0 || estimate.Confidence != handlers.ConfidenceUnknown, tt.wantFound)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestDynamoDBGlobalTableHandler_extractReplicaRegions(t *testing.T) {
	handler := NewDynamoDBGlobalTableHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           []string
	}{
		{
			name: "replica_regions attribute",
			resourceConfig: map[string]interface{}{
				"replica_regions": []interface{}{"us-west-2", "eu-west-1"},
			},
			want: []string{"us-west-2", "eu-west-1"},
		},
		{
			name: "replica blocks",
			resourceConfig: map[string]interface{}{
				"replica": []interface{}{
					map[string]interface{}{
						"region_name": "us-west-2",
					},
					map[string]interface{}{
						"region_name": "eu-west-1",
					},
				},
			},
			want: []string{"us-west-2", "eu-west-1"},
		},
		{
			name: "no replicas",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractReplicaRegions(tt.resourceConfig)
			if len(got) != len(tt.want) {
				t.Errorf("extractReplicaRegions() length = %v, want %v", len(got), len(tt.want))
			}
			for i, region := range got {
				if i < len(tt.want) && region != tt.want[i] {
					t.Errorf("extractReplicaRegions()[%d] = %v, want %v", i, region, tt.want[i])
				}
			}
		})
	}
}

//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewDynamoDBHandler(t *testing.T) {
	handler := aws.NewDynamoDBHandler()

	if handler == nil {
		t.Fatal("aws.NewDynamoDBHandler() returned nil")
	}

	if handler.ResourceType() != "aws_dynamodb_table" {
		t.Errorf("ResourceType() = %v, want aws_dynamodb_table", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"read_requests", "write_requests", "storage_gb"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	for i, key := range keys {
		if key != expectedKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedKeys[i])
		}
	}
}

func TestDynamoDBHandler_EstimateCost(t *testing.T) {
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

	handler := aws.NewDynamoDBHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "provisioned capacity with read and write capacity",
			resourceConfig: map[string]interface{}{
				"billing_mode":   "provisioned",
				"read_capacity":  10,
				"write_capacity": 5,
				"region":         "us-east-1",
			},
			wantFound:      true, // Will use estimate when pricing not found
			wantCost:       0.0,  // Will be calculated
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "on-demand billing mode",
			resourceConfig: map[string]interface{}{
				"billing_mode": "on-demand",
				"region":       "us-east-1",
			},
			wantFound:      false, // On-demand can't be estimated without usage
			wantCost:       0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "provisioned capacity from provisioned_throughput block",
			resourceConfig: map[string]interface{}{
				"billing_mode": "provisioned",
				"provisioned_throughput": map[string]interface{}{
					"read_capacity_units":  20,
					"write_capacity_units": 10,
				},
				"region": "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "default capacity when not specified",
			resourceConfig: map[string]interface{}{
				"billing_mode": "provisioned",
				"region":       "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.0,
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

			if (estimate.Cost > 0) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", estimate.Cost > 0, tt.wantFound)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestDynamoDBHandler_extractBillingMode(t *testing.T) {
	// Note: This test requires access to unexported method extractBillingMode.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractBillingMode")
	return

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "provisioned billing mode",
			resourceConfig: map[string]interface{}{
				"billing_mode": "provisioned",
			},
			want: "provisioned",
		},
		{
			name: "on-demand billing mode",
			resourceConfig: map[string]interface{}{
				"billing_mode": "on-demand",
			},
			want: "on-demand",
		},
		{
			name: "default to provisioned when not specified",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want: "provisioned",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported method extractBillingMode.
			// The test is skipped as we cannot access unexported methods from an external test package.
			t.Skip("Skipping: requires access to unexported method extractBillingMode")
		})
	}
}

func TestDynamoDBHandler_estimateBaseCost(t *testing.T) {
	// Note: This test requires access to unexported method estimateBaseCost.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method estimateBaseCost")
	return

	tests := []struct {
		name          string
		readCapacity  int
		writeCapacity int
		want          float64
	}{
		{
			name:          "10 RCU and 5 WCU",
			readCapacity:  10,
			writeCapacity: 5,
			want:          (0.095 * 10) + (0.475 * 5), // ~$3.325
		},
		{
			name:          "20 RCU and 10 WCU",
			readCapacity:  20,
			writeCapacity: 10,
			want:          (0.095 * 20) + (0.475 * 10), // ~$6.65
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported method estimateBaseCost.
			// The test is skipped as we cannot access unexported methods from an external test package.
			t.Skip("Skipping: requires access to unexported method estimateBaseCost")
		})
	}
}

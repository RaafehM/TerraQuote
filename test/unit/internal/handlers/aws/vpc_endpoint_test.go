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

func TestNewVPCEndpointHandler(t *testing.T) {
	handler := aws.NewVPCEndpointHandler()

	if handler == nil {
		t.Fatal("NewVPCEndpointHandler() returned nil")
	}

	if handler.ResourceType() != "aws_vpc_endpoint" {
		t.Errorf("ResourceType() = %v, want aws_vpc_endpoint", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"data_processed_gb"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestVPCEndpointHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := aws.NewVPCEndpointHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Gateway endpoint for S3 (free)",
			resourceConfig: map[string]interface{}{
				"vpc_endpoint_type": "Gateway",
				"service_name":      "com.amazonaws.us-east-1.s3",
				"region":            "us-east-1",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Gateway endpoint for DynamoDB (free)",
			resourceConfig: map[string]interface{}{
				"vpc_endpoint_type": "Gateway",
				"service_name":      "com.amazonaws.us-east-1.dynamodb",
				"region":            "us-east-1",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Gateway endpoint for other service (paid)",
			resourceConfig: map[string]interface{}{
				"vpc_endpoint_type": "Gateway",
				"service_name":      "com.amazonaws.us-east-1.ec2",
				"region":            "us-east-1",
			},
			wantCost:       7.20, // Default Gateway endpoint cost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Interface endpoint (paid)",
			resourceConfig: map[string]interface{}{
				"vpc_endpoint_type": "Interface",
				"service_name":      "com.amazonaws.us-east-1.ec2",
				"region":            "us-east-1",
			},
			wantCost:       7.20, // Default Interface endpoint cost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Interface endpoint with pricing found",
			resourceConfig: map[string]interface{}{
				"vpc_endpoint_type": "Interface",
				"service_name":      "com.amazonaws.us-east-1.ec2",
				"region":            "us-east-1",
			},
			wantCost:       0.01 * 730, // $7.30 per month
			wantConfidence: handlers.ConfidenceExact,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Insert pricing for Interface endpoint test if needed.
			if tt.name == "Interface endpoint with pricing found" {
				testPrice := pricing.Price{
					Provider: "aws",
					Service:  "vpc",
					SKU:      "vpc-endpoint-interface",
					Region:   "us-east-1",
					Amount:   0.01, // $0.01 per hour
					Unit:     "Hrs",
				}
				if err := db.InsertPricingEntry(testPrice); err != nil {
					t.Fatalf("failed to insert test price: %v", err)
				}
			}

			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate == nil {
				t.Fatal("EstimateCost() returned nil estimate")
			}

			if abs(estimate.Cost-tt.wantCost) > 0.01 {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

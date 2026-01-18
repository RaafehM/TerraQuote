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

func TestNewBatchComputeEnvironmentHandler(t *testing.T) {
	handler := aws.NewBatchComputeEnvironmentHandler()

	if handler == nil {
		t.Fatal("aws.NewBatchComputeEnvironmentHandler() returned nil")
	}

	if handler.ResourceType() != "aws_batch_compute_environment" {
		t.Errorf("ResourceType() = %v, want aws_batch_compute_environment", handler.ResourceType())
	}
}

func TestBatchComputeEnvironmentHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.micro",
		Region:   "us-east-1",
		Amount:   0.0104, // $0.0104 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := aws.NewBatchComputeEnvironmentHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Batch compute environment with EC2",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"compute_resources": map[string]interface{}{
					"instance_types": []interface{}{"t3.micro"},
					"min_vcpus":      2,
					"max_vcpus":      10,
					"desired_vcpus":  4,
				},
			},
			wantFound:      true,
			wantCost:       0.0104 * 730 * 2, // Estimated 2 instances
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Batch compute environment with Fargate",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"compute_resources": map[string]interface{}{
					"fargate_configuration": map[string]interface{}{
						"platform_version": "LATEST",
					},
				},
			},
			wantFound:      true, // Handler returns estimate (even if $0)
			wantCost:       0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing compute_resources",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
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

			// For free resources (cost = 0), we still consider them "found" if confidence is not Unknown.
			found := estimate.Confidence != handlers.ConfidenceUnknown
			if found != tt.wantFound {
				t.Errorf("EstimateCost() found = %v (confidence = %v), want found = %v", found, estimate.Confidence, tt.wantFound)
			}

			if tt.wantFound {
				// Allow small floating point differences.
				if tt.wantCost > 0 && (estimate.Cost < tt.wantCost*0.99 || estimate.Cost > tt.wantCost*1.01) {
					t.Errorf("EstimateCost() Cost = %v, want approximately %v", estimate.Cost, tt.wantCost)
				}

				if estimate.Confidence != tt.wantConfidence {
					t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
				}
			}
		})
	}
}

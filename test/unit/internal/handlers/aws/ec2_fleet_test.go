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

func TestNewEC2FleetHandler(t *testing.T) {
	handler := aws.NewEC2FleetHandler()

	if handler == nil {
		t.Fatal("NewEC2FleetHandler() returned nil")
	}

	if handler.ResourceType() != "aws_ec2_fleet" {
		t.Errorf("ResourceType() = %v, want aws_ec2_fleet", handler.ResourceType())
	}
}

func TestEC2FleetHandler_EstimateCost(t *testing.T) {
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

	handler := aws.NewEC2FleetHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid EC2 fleet with single instance type",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"target_capacity_specification": map[string]interface{}{
					"total_target_capacity": 2,
				},
				"launch_template_config": []interface{}{
					map[string]interface{}{
						"launch_template_specification": map[string]interface{}{
							"launch_template_id": "lt-123456",
						},
						"overrides": []interface{}{
							map[string]interface{}{
								"instance_type": "t3.micro",
							},
						},
					},
				},
			},
			wantFound:      true,
			wantCost:       0.0104 * 730 * 2, // 2 instances
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing target_capacity_specification",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "missing launch_template_config",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"target_capacity_specification": map[string]interface{}{
					"total_target_capacity": 2,
				},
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

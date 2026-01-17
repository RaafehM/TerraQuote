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

func TestNewECSTaskDefinitionHandler(t *testing.T) {
	handler := aws.NewECSTaskDefinitionHandler()

	if handler == nil {
		t.Fatal("NewECSTaskDefinitionHandler() returned nil")
	}

	if handler.ResourceType() != "aws_ecs_task_definition" {
		t.Errorf("ResourceType() = %v, want aws_ecs_task_definition", handler.ResourceType())
	}
}

func TestECSTaskDefinitionHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test Fargate pricing data.
	vCPUPrice := pricing.Price{
		Provider: "aws",
		Service:  "ecs",
		SKU:      "Fargate-vCPU",
		Region:   "us-east-1",
		Amount:   0.04048, // $0.04048 per vCPU per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(vCPUPrice); err != nil {
		t.Fatalf("failed to insert vCPU price: %v", err)
	}

	memoryPrice := pricing.Price{
		Provider: "aws",
		Service:  "ecs",
		SKU:      "Fargate-Memory",
		Region:   "us-east-1",
		Amount:   0.004445, // $0.004445 per GB per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(memoryPrice); err != nil {
		t.Fatalf("failed to insert memory price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := aws.NewECSTaskDefinitionHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "ECS task definition with Fargate",
			resourceConfig: map[string]interface{}{
				"requires_compatibilities": []interface{}{"FARGATE"},
				"cpu":                      "512",  // 0.5 vCPU
				"memory":                   "1024", // 1 GB
				"region":                   "us-east-1",
			},
			wantFound:      true,
			wantCost:       (0.04048*0.5 + 0.004445*1) * 730,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "ECS task definition with EC2 (free)",
			resourceConfig: map[string]interface{}{
				"requires_compatibilities": []interface{}{"EC2"},
			},
			wantFound:      true,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing CPU and memory for Fargate",
			resourceConfig: map[string]interface{}{
				"requires_compatibilities": []interface{}{"FARGATE"},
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

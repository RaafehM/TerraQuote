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

func TestNewBatchJobQueueHandler(t *testing.T) {
	handler := aws.NewBatchJobQueueHandler()

	if handler == nil {
		t.Fatal("aws.NewBatchJobQueueHandler() returned nil")
	}

	if handler.ResourceType() != "aws_batch_job_queue" {
		t.Errorf("ResourceType() = %v, want aws_batch_job_queue", handler.ResourceType())
	}
}

func TestBatchJobQueueHandler_EstimateCost(t *testing.T) {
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

	handler := aws.NewBatchJobQueueHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Batch job queue is free",
			resourceConfig: map[string]interface{}{
				"name":                "test-queue",
				"compute_environment": "arn:aws:batch:us-east-1:123456789012:compute-environment/test-env",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name:           "Batch job queue with minimal config",
			resourceConfig: map[string]interface{}{},
			wantCost:       0,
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

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

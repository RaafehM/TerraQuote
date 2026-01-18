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

func TestNewECRLifecyclePolicyHandler(t *testing.T) {
	handler := aws.NewECRLifecyclePolicyHandler()

	if handler == nil {
		t.Fatal("NewECRLifecyclePolicyHandler() returned nil")
	}

	if handler.ResourceType() != "aws_ecr_lifecycle_policy" {
		t.Errorf("ResourceType() = %v, want aws_ecr_lifecycle_policy", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	if len(keys) != 0 {
		t.Errorf("UsageKeys() length = %v, want 0 (free resource)", len(keys))
	}
}

func TestECRLifecyclePolicyHandler_EstimateCost(t *testing.T) {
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

	handler := aws.NewECRLifecyclePolicyHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid lifecycle policy",
			resourceConfig: map[string]interface{}{
				"repository": "my-repo",
				"policy":     `{"rules":[...]}`,
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name:           "empty config",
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
				t.Fatal("EstimateCost() returned nil estimate")
			}

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			// Verify details mention it's a free resource
			if estimate.Details == "" {
				t.Error("EstimateCost() Details should not be empty")
			}
		})
	}
}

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

func TestNewVPCHandler(t *testing.T) {
	handler := aws.NewVPCHandler()

	if handler == nil {
		t.Fatal("NewVPCHandler() returned nil")
	}

	if handler.ResourceType() != "aws_vpc" {
		t.Errorf("ResourceType() = %v, want aws_vpc", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	if len(keys) != 0 {
		t.Errorf("UsageKeys() length = %v, want 0", len(keys))
	}
}

func TestVPCHandler_EstimateCost(t *testing.T) {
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

	handler := aws.NewVPCHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantSource     lookup.Source
	}{
		{
			name: "VPC returns zero cost",
			resourceConfig: map[string]interface{}{
				"cidr_block": "10.0.0.0/16",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantSource:     lookup.SourceBundled,
		},
		{
			name:           "VPC with empty config returns zero cost",
			resourceConfig: map[string]interface{}{},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantSource:     lookup.SourceBundled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if estimate.Source != tt.wantSource {
				t.Errorf("EstimateCost() Source = %v, want %v", estimate.Source, tt.wantSource)
			}

			if estimate.Details == "" {
				t.Error("EstimateCost() Details should not be empty")
			}
		})
	}
}

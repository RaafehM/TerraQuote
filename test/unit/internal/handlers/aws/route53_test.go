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

func TestNewRoute53ZoneHandler(t *testing.T) {
	handler := aws.NewRoute53ZoneHandler()

	if handler == nil {
		t.Fatal("NewRoute53ZoneHandler() returned nil")
	}

	if handler.ResourceType() != "aws_route53_zone" {
		t.Errorf("ResourceType() = %v, want aws_route53_zone", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"queries"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestRoute53ZoneHandler_EstimateCost(t *testing.T) {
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

	handler := aws.NewRoute53ZoneHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Public hosted zone",
			resourceConfig: map[string]interface{}{
				"name": "example.com",
			},
			wantCost:       0.50,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Private hosted zone",
			resourceConfig: map[string]interface{}{
				"name":   "example.local",
				"vpc_id": "vpc-12345678",
			},
			wantCost:       0.50,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Private hosted zone with vpc block",
			resourceConfig: map[string]interface{}{
				"name": "example.local",
				"vpc": []interface{}{
					map[string]interface{}{
						"vpc_id": "vpc-12345678",
					},
				},
			},
			wantCost:       0.50,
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
		})
	}
}

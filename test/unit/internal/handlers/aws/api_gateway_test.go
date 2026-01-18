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

func TestNewAPIGatewayHandler(t *testing.T) {
	handler := aws.NewAPIGatewayHandler()

	if handler == nil {
		t.Fatal("aws.NewAPIGatewayHandler() returned nil")
	}

	if handler.ResourceType() != "aws_api_gateway_rest_api" {
		t.Errorf("ResourceType() = %v, want aws_api_gateway_rest_api", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"requests", "cache_size_gb"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestAPIGatewayHandler_EstimateCost(t *testing.T) {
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

	handler := aws.NewAPIGatewayHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "API Gateway without cache",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantCost:       0, // Base cost is $0
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "API Gateway with cache enabled",
			resourceConfig: map[string]interface{}{
				"region":                "us-east-1",
				"cache_cluster_enabled": "true",
				"cache_cluster_size":    "1.6",
			},
			wantCost:       1.6 * 14.60, // Cache cost estimate
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "API Gateway with cache in endpoint configuration",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"endpoint_configuration": map[string]interface{}{
					"cache_cluster_enabled": "true",
				},
			},
			wantCost:       0.5 * 14.60, // Default cache size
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
				t.Fatal("EstimateCost() returned nil estimate")
			}

			if abs(estimate.Cost-tt.wantCost) > 0.10 { // Allow small difference for cache estimates
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

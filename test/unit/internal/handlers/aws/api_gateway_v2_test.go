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

func TestNewAPIGatewayV2Handler(t *testing.T) {
	handler := aws.NewAPIGatewayV2Handler()

	if handler == nil {
		t.Fatal("aws.NewAPIGatewayV2Handler() returned nil")
	}

	if handler.ResourceType() != "aws_apigatewayv2_api" {
		t.Errorf("ResourceType() = %v, want aws_apigatewayv2_api", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"requests", "messages"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}
}

func TestAPIGatewayV2Handler_EstimateCost(t *testing.T) {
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

	handler := aws.NewAPIGatewayV2Handler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "HTTP API",
			resourceConfig: map[string]interface{}{
				"protocol_type": "HTTP",
				"region":        "us-east-1",
			},
			wantCost:       0, // Base cost is $0
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "WebSocket API",
			resourceConfig: map[string]interface{}{
				"protocol_type": "WEBSOCKET",
				"region":        "us-east-1",
			},
			wantCost:       0, // Base cost is $0
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "HTTP API with no protocol type (defaults to HTTP)",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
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
		})
	}
}

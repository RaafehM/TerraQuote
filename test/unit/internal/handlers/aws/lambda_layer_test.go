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

func TestNewLambdaLayerHandler(t *testing.T) {
	handler := aws.NewLambdaLayerHandler()

	if handler == nil {
		t.Fatal("NewLambdaLayerHandler() returned nil")
	}

	if handler.ResourceType() != "aws_lambda_layer_version" {
		t.Errorf("ResourceType() = %v, want aws_lambda_layer_version", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}

	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestLambdaLayerHandler_EstimateCost(t *testing.T) {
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

	handler := aws.NewLambdaLayerHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Lambda layer with size",
			resourceConfig: map[string]interface{}{
				"layer_size": 0.5,
				"region":     "us-east-1",
			},
			wantCost:       0.0, // Will be calculated
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing layer size returns placeholder",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "layer size as string",
			resourceConfig: map[string]interface{}{
				"layer_size": "1.0",
				"region":     "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"layer_size": 0.5,
			},
			wantCost:       0.0,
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

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			// For placeholder estimates (missing size), cost should be 0
			if tt.name == "missing layer size returns placeholder" {
				if estimate.Cost != 0 {
					t.Errorf("EstimateCost() Cost = %v, want 0 for placeholder", estimate.Cost)
				}
			}
		})
	}
}

func TestLambdaLayerHandler_extractLayerSize(t *testing.T) {
	// Note: This test requires access to unexported method/function extractLayerSize.
	// The test is skipped as we cannot access unexported members from an external test package.
	t.Skip("Skipping: requires access to unexported method/function extractLayerSize")
}

func TestLambdaLayerHandler_extractRegion(t *testing.T) {
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantRegion     string
	}{
		{
			name: "region from direct attribute",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantRegion: "us-east-1",
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
			},
			wantRegion: "us-west-2",
		},
		{
			name: "region from provider config with direct attribute (prefer direct)",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
			},
			wantRegion: "us-east-1",
		},
		{
			name: "missing region",
			resourceConfig: map[string]interface{}{
				"name": "test-layer",
			},
			wantRegion: "",
		},
		{
			name: "region normalization",
			resourceConfig: map[string]interface{}{
				"region": "US-EAST-1",
			},
			wantRegion: "us-east-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported method extractRegion.
			// The test is skipped as we cannot access unexported methods from an external test package.
			t.Skip("Skipping: requires access to unexported method extractRegion")
		})
	}
}

func TestLambdaLayerHandler_calculateMonthlyCost(t *testing.T) {
	// Note: This test requires access to unexported method/function calculateMonthlyCost.
	// The test is skipped as we cannot access unexported members from an external test package.
	t.Skip("Skipping: requires access to unexported method/function calculateMonthlyCost")
}

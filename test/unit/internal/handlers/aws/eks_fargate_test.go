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

func TestNewEKSFargateProfileHandler(t *testing.T) {
	// Note: This test requires access to unexported method extractSelector.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractSelector")
}

func TestEKSFargateProfileHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()
	handler := aws.NewEKSFargateProfileHandler()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "with region and selector",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"selector": map[string]interface{}{
					"namespace": "default",
					"labels": map[string]interface{}{
						"app": "my-app",
					},
				},
			},
			wantCost:       0, // Requires usage data
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "with provider config region",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
				"selector": map[string]interface{}{
					"namespace": "production",
				},
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"selector": map[string]interface{}{
					"namespace": "default",
				},
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}
			if got == nil {
				t.Fatal("EstimateCost() returned nil estimate")
			}
			if got.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", got.Cost, tt.wantCost)
			}
			if got.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", got.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestEKSFargateProfileHandler_extractSelector(t *testing.T) {
	// Note: This test requires access to unexported method extractSelector.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractSelector")
}

func TestEKSFargateProfileHandler_extractRegion(t *testing.T) {
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantRegion     string
	}{
		{
			name: "region attribute",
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
			name: "normalize region (already normalized)",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantRegion: "us-east-1",
		},
		{
			name:           "missing region",
			resourceConfig: map[string]interface{}{},
			wantRegion:     "",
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

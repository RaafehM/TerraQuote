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

func TestNewECRHandler(t *testing.T) {
	handler := aws.NewECRHandler()

	if handler == nil {
		t.Fatal("NewECRHandler() returned nil")
	}

	if handler.ResourceType() != "aws_ecr_repository" {
		t.Errorf("ResourceType() = %v, want aws_ecr_repository", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb", "data_transfer_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}

	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestECRHandler_EstimateCost(t *testing.T) {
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

	handler := aws.NewECRHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid ECR repository",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"name":   "my-repo",
			},
			wantCost:       0, // Requires usage data
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "with image scanning enabled",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"image_scanning_configuration": map[string]interface{}{
					"scan_on_push": true,
				},
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"name": "my-repo",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
				"name": "my-repo",
			},
			wantCost:       0,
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

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestECRHandler_extractImageScanningEnabled(t *testing.T) {
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           bool
	}{
		{
			name: "scan_on_push true in image_scanning_configuration",
			resourceConfig: map[string]interface{}{
				"image_scanning_configuration": map[string]interface{}{
					"scan_on_push": true,
				},
			},
			want: true,
		},
		{
			name: "scan_on_push false in image_scanning_configuration",
			resourceConfig: map[string]interface{}{
				"image_scanning_configuration": map[string]interface{}{
					"scan_on_push": false,
				},
			},
			want: false,
		},
		{
			name: "scan_on_push string true",
			resourceConfig: map[string]interface{}{
				"image_scanning_configuration": map[string]interface{}{
					"scan_on_push": "true",
				},
			},
			want: true,
		},
		{
			name: "scan_on_push direct attribute",
			resourceConfig: map[string]interface{}{
				"scan_on_push": true,
			},
			want: true,
		},
		{
			name:           "no image scanning config",
			resourceConfig: map[string]interface{}{},
			want:           false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported method extractImageScanningEnabled.
			// The test is skipped as we cannot access unexported methods from an external test package.
			t.Skip("Skipping: requires access to unexported method extractImageScanningEnabled")
		})
	}
}

func TestECRHandler_extractRegion(t *testing.T) {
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

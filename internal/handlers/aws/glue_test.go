package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewGlueHandler(t *testing.T) {
	handler := NewGlueHandler()

	if handler == nil {
		t.Fatal("NewGlueHandler() returned nil")
	}

	if handler.ResourceType() != "aws_glue_job" {
		t.Errorf("ResourceType() = %v, want aws_glue_job", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"dpu_hours"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}

	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestGlueHandler_EstimateCost(t *testing.T) {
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

	handler := NewGlueHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Glue job with allocated_capacity",
			resourceConfig: map[string]interface{}{
				"allocated_capacity": 2,
				"region":             "us-east-1",
			},
			wantCost:       0.0, // Will be calculated (should be > 0)
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "valid Glue job with max_capacity",
			resourceConfig: map[string]interface{}{
				"max_capacity": 4,
				"region":       "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing DPU count returns placeholder",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"allocated_capacity": 2,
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

			// For tests with DPU count, cost should be > 0
			if tt.name == "valid Glue job with allocated_capacity" || tt.name == "valid Glue job with max_capacity" {
				if estimate.Cost <= 0 {
					t.Errorf("EstimateCost() Cost = %v, want > 0", estimate.Cost)
				}
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestGlueHandler_extractDPUCount(t *testing.T) {
	handler := NewGlueHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCount      int
		wantOk         bool
	}{
		{
			name: "allocated_capacity as int",
			resourceConfig: map[string]interface{}{
				"allocated_capacity": 2,
			},
			wantCount: 2,
			wantOk:    true,
		},
		{
			name: "allocated_capacity as int64",
			resourceConfig: map[string]interface{}{
				"allocated_capacity": int64(3),
			},
			wantCount: 3,
			wantOk:    true,
		},
		{
			name: "allocated_capacity as float64",
			resourceConfig: map[string]interface{}{
				"allocated_capacity": 4.0,
			},
			wantCount: 4,
			wantOk:    true,
		},
		{
			name: "allocated_capacity as string",
			resourceConfig: map[string]interface{}{
				"allocated_capacity": "5",
			},
			wantCount: 5,
			wantOk:    true,
		},
		{
			name: "max_capacity as int",
			resourceConfig: map[string]interface{}{
				"max_capacity": 6,
			},
			wantCount: 6,
			wantOk:    true,
		},
		{
			name: "max_capacity as string",
			resourceConfig: map[string]interface{}{
				"max_capacity": "7",
			},
			wantCount: 7,
			wantOk:    true,
		},
		{
			name: "missing DPU count",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantCount: 0,
			wantOk:    false,
		},
		{
			name: "zero DPU count",
			resourceConfig: map[string]interface{}{
				"allocated_capacity": 0,
			},
			wantCount: 0,
			wantOk:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := handler.extractDPUCount(tt.resourceConfig)
			if got != tt.wantCount || ok != tt.wantOk {
				t.Errorf("extractDPUCount() = (%v, %v), want (%v, %v)", got, ok, tt.wantCount, tt.wantOk)
			}
		})
	}
}

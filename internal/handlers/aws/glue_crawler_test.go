package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewGlueCrawlerHandler(t *testing.T) {
	handler := NewGlueCrawlerHandler()

	if handler == nil {
		t.Fatal("NewGlueCrawlerHandler() returned nil")
	}

	if handler.ResourceType() != "aws_glue_crawler" {
		t.Errorf("ResourceType() = %v, want aws_glue_crawler", handler.ResourceType())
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

func TestGlueCrawlerHandler_EstimateCost(t *testing.T) {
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

	handler := NewGlueCrawlerHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Glue crawler with classifiers",
			resourceConfig: map[string]interface{}{
				"classifiers": []interface{}{"classifier1"},
				"region":      "us-east-1",
			},
			wantCost:       0.0, // Will be calculated (should be > 0)
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "valid Glue crawler with schema_change_policy",
			resourceConfig: map[string]interface{}{
				"schema_change_policy": map[string]interface{}{},
				"region":               "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "valid Glue crawler with explicit dpu_count",
			resourceConfig: map[string]interface{}{
				"dpu_count": 3,
				"region":    "us-east-1",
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
				"classifiers": []interface{}{"classifier1"},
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
			if tt.name != "missing DPU count returns placeholder" {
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

func TestGlueCrawlerHandler_extractDPUCount(t *testing.T) {
	handler := NewGlueCrawlerHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCount      int
		wantOk         bool
	}{
		{
			name: "dpu_count as int",
			resourceConfig: map[string]interface{}{
				"dpu_count": 2,
			},
			wantCount: 2,
			wantOk:    true,
		},
		{
			name: "dpu_count as string",
			resourceConfig: map[string]interface{}{
				"dpu_count": "3",
			},
			wantCount: 3,
			wantOk:    true,
		},
		{
			name: "allocated_capacity as int",
			resourceConfig: map[string]interface{}{
				"allocated_capacity": 4,
			},
			wantCount: 4,
			wantOk:    true,
		},
		{
			name: "classifiers present",
			resourceConfig: map[string]interface{}{
				"classifiers": []interface{}{"classifier1", "classifier2"},
			},
			wantCount: 2,
			wantOk:    true,
		},
		{
			name: "schema_change_policy present",
			resourceConfig: map[string]interface{}{
				"schema_change_policy": map[string]interface{}{},
			},
			wantCount: 2,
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

package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewKinesisAnalyticsV2Handler(t *testing.T) {
	handler := NewKinesisAnalyticsV2Handler()

	if handler == nil {
		t.Fatal("NewKinesisAnalyticsV2Handler() returned nil")
	}

	if handler.ResourceType() != "aws_kinesisanalyticsv2_application" {
		t.Errorf("ResourceType() = %v, want aws_kinesisanalyticsv2_application", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"kpu_hours"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}

	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestKinesisAnalyticsV2Handler_EstimateCost(t *testing.T) {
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

	handler := NewKinesisAnalyticsV2Handler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Kinesis Analytics V2 with parallelism",
			resourceConfig: map[string]interface{}{
				"parallelism": 2,
				"region":      "us-east-1",
			},
			wantCost:       0.0, // Will be calculated (should be > 0)
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "valid Kinesis Analytics V2 with parallelism_config",
			resourceConfig: map[string]interface{}{
				"parallelism_config": map[string]interface{}{
					"parallelism": 3,
				},
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "valid Kinesis Analytics V2 with kpu_count",
			resourceConfig: map[string]interface{}{
				"kpu_count": 4,
				"region":    "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "valid Kinesis Analytics V2 with compute_configuration",
			resourceConfig: map[string]interface{}{
				"compute_configuration": map[string]interface{}{
					"parallelism": 2,
				},
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing KPU count returns placeholder",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"parallelism": 2,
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

			// For tests with KPU count, cost should be > 0
			if tt.name != "missing KPU count returns placeholder" {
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

func TestKinesisAnalyticsV2Handler_extractKPUCount(t *testing.T) {
	handler := NewKinesisAnalyticsV2Handler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCount      int
		wantOk         bool
	}{
		{
			name: "parallelism as int",
			resourceConfig: map[string]interface{}{
				"parallelism": 2,
			},
			wantCount: 2,
			wantOk:    true,
		},
		{
			name: "parallelism as string",
			resourceConfig: map[string]interface{}{
				"parallelism": "3",
			},
			wantCount: 3,
			wantOk:    true,
		},
		{
			name: "parallelism from parallelism_config",
			resourceConfig: map[string]interface{}{
				"parallelism_config": map[string]interface{}{
					"parallelism": 4,
				},
			},
			wantCount: 4,
			wantOk:    true,
		},
		{
			name: "count from parallelism_config",
			resourceConfig: map[string]interface{}{
				"parallelism_config": map[string]interface{}{
					"count": 5,
				},
			},
			wantCount: 5,
			wantOk:    true,
		},
		{
			name: "kpu_count as int",
			resourceConfig: map[string]interface{}{
				"kpu_count": 6,
			},
			wantCount: 6,
			wantOk:    true,
		},
		{
			name: "parallelism from compute_configuration",
			resourceConfig: map[string]interface{}{
				"compute_configuration": map[string]interface{}{
					"parallelism": 7,
				},
			},
			wantCount: 7,
			wantOk:    true,
		},
		{
			name: "missing KPU count",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantCount: 0,
			wantOk:    false,
		},
		{
			name: "zero KPU count",
			resourceConfig: map[string]interface{}{
				"parallelism": 0,
			},
			wantCount: 0,
			wantOk:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := handler.extractKPUCount(tt.resourceConfig)
			if got != tt.wantCount || ok != tt.wantOk {
				t.Errorf("extractKPUCount() = (%v, %v), want (%v, %v)", got, ok, tt.wantCount, tt.wantOk)
			}
		})
	}
}

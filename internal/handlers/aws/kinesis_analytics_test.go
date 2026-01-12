package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewKinesisAnalyticsHandler(t *testing.T) {
	handler := NewKinesisAnalyticsHandler()

	if handler == nil {
		t.Fatal("NewKinesisAnalyticsHandler() returned nil")
	}

	if handler.ResourceType() != "aws_kinesis_analytics_application" {
		t.Errorf("ResourceType() = %v, want aws_kinesis_analytics_application", handler.ResourceType())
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

func TestKinesisAnalyticsHandler_EstimateCost(t *testing.T) {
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

	handler := NewKinesisAnalyticsHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Kinesis Analytics with KPU count",
			resourceConfig: map[string]interface{}{
				"kpu_count": 2,
				"region":    "us-east-1",
			},
			wantCost:       0.0, // Will be calculated (should be > 0)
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
			name: "KPU count from compute_configuration",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"compute_configuration": map[string]interface{}{
					"kpu_count": 3,
				},
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"kpu_count": 2,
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
			if tt.name == "valid Kinesis Analytics with KPU count" || tt.name == "KPU count from compute_configuration" {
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

func TestKinesisAnalyticsHandler_extractKPUCount(t *testing.T) {
	handler := NewKinesisAnalyticsHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCount      int
		wantOk         bool
	}{
		{
			name: "kpu_count as int",
			resourceConfig: map[string]interface{}{
				"kpu_count": 2,
			},
			wantCount: 2,
			wantOk:    true,
		},
		{
			name: "kpu_count as int64",
			resourceConfig: map[string]interface{}{
				"kpu_count": int64(3),
			},
			wantCount: 3,
			wantOk:    true,
		},
		{
			name: "kpu_count as float64",
			resourceConfig: map[string]interface{}{
				"kpu_count": 4.0,
			},
			wantCount: 4,
			wantOk:    true,
		},
		{
			name: "kpu_count as string",
			resourceConfig: map[string]interface{}{
				"kpu_count": "5",
			},
			wantCount: 5,
			wantOk:    true,
		},
		{
			name: "kinesis_processing_units as string",
			resourceConfig: map[string]interface{}{
				"kinesis_processing_units": "6",
			},
			wantCount: 6,
			wantOk:    true,
		},
		{
			name: "kpu_count from compute_configuration",
			resourceConfig: map[string]interface{}{
				"compute_configuration": map[string]interface{}{
					"kpu_count": 3,
				},
			},
			wantCount: 3,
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
				"kpu_count": 0,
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

func TestKinesisAnalyticsHandler_extractRegion(t *testing.T) {
	handler := NewKinesisAnalyticsHandler()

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
			name: "missing region",
			resourceConfig: map[string]interface{}{
				"kpu_count": 2,
			},
			wantRegion: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractRegion(tt.resourceConfig)
			if got != tt.wantRegion {
				t.Errorf("extractRegion() = %v, want %v", got, tt.wantRegion)
			}
		})
	}
}

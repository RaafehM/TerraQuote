package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewKinesisHandler(t *testing.T) {
	handler := NewKinesisHandler()

	if handler == nil {
		t.Fatal("NewKinesisHandler() returned nil")
	}

	if handler.ResourceType() != "aws_kinesis_stream" {
		t.Errorf("ResourceType() = %v, want aws_kinesis_stream", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region", "shard_count"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"data_ingested_gb", "data_retrieval_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}

	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestKinesisHandler_EstimateCost(t *testing.T) {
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

	handler := NewKinesisHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Kinesis stream with shard count",
			resourceConfig: map[string]interface{}{
				"shard_count": 2,
				"region":      "us-east-1",
			},
			wantCost:       0.0, // Will be calculated (should be > 0)
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing shard count defaults to 1",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantCost:       0.0, // Will be calculated
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "shard count as string",
			resourceConfig: map[string]interface{}{
				"shard_count": "3",
				"region":      "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"shard_count": 2,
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

			// Cost should be > 0 for shard costs
			if estimate.Cost <= 0 {
				t.Errorf("EstimateCost() Cost = %v, want > 0", estimate.Cost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestKinesisHandler_extractShardCount(t *testing.T) {
	handler := NewKinesisHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCount      int
		wantOk         bool
	}{
		{
			name: "shard_count as int",
			resourceConfig: map[string]interface{}{
				"shard_count": 2,
			},
			wantCount: 2,
			wantOk:    true,
		},
		{
			name: "shard_count as int64",
			resourceConfig: map[string]interface{}{
				"shard_count": int64(3),
			},
			wantCount: 3,
			wantOk:    true,
		},
		{
			name: "shard_count as float64",
			resourceConfig: map[string]interface{}{
				"shard_count": 4.0,
			},
			wantCount: 4,
			wantOk:    true,
		},
		{
			name: "shard_count as string",
			resourceConfig: map[string]interface{}{
				"shard_count": "5",
			},
			wantCount: 5,
			wantOk:    true,
		},
		{
			name: "missing shard_count",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantCount: 0,
			wantOk:    false,
		},
		{
			name: "zero shard_count",
			resourceConfig: map[string]interface{}{
				"shard_count": 0,
			},
			wantCount: 0,
			wantOk:    false,
		},
		{
			name: "negative shard_count",
			resourceConfig: map[string]interface{}{
				"shard_count": -1,
			},
			wantCount: 0,
			wantOk:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := handler.extractShardCount(tt.resourceConfig)
			if got != tt.wantCount || ok != tt.wantOk {
				t.Errorf("extractShardCount() = (%v, %v), want (%v, %v)", got, ok, tt.wantCount, tt.wantOk)
			}
		})
	}
}

func TestKinesisHandler_extractRegion(t *testing.T) {
	handler := NewKinesisHandler()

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
			name: "region from direct attribute takes precedence",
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
				"shard_count": 2,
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
			got := handler.extractRegion(tt.resourceConfig)
			if got != tt.wantRegion {
				t.Errorf("extractRegion() = %v, want %v", got, tt.wantRegion)
			}
		})
	}
}

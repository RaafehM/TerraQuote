package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewSQSHandler(t *testing.T) {
	handler := NewSQSHandler()

	if handler == nil {
		t.Fatal("NewSQSHandler() returned nil")
	}

	if handler.ResourceType() != "aws_sqs_queue" {
		t.Errorf("ResourceType() = %v, want aws_sqs_queue", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region", "fifo_queue"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"requests"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}

	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestSQSHandler_EstimateCost(t *testing.T) {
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

	handler := NewSQSHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "standard queue",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"name":   "test-queue",
			},
			wantCost:       0.0, // Placeholder - requires usage data
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "FIFO queue by attribute",
			resourceConfig: map[string]interface{}{
				"region":     "us-east-1",
				"fifo_queue": true,
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "FIFO queue by name",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
				"name":   "test-queue.fifo",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"name": "test-queue",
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

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestSQSHandler_extractFIFOQueue(t *testing.T) {
	handler := NewSQSHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           bool
	}{
		{
			name: "fifo_queue as boolean true",
			resourceConfig: map[string]interface{}{
				"fifo_queue": true,
			},
			want: true,
		},
		{
			name: "fifo_queue as boolean false",
			resourceConfig: map[string]interface{}{
				"fifo_queue": false,
			},
			want: false,
		},
		{
			name: "fifo_queue as string true",
			resourceConfig: map[string]interface{}{
				"fifo_queue": "true",
			},
			want: true,
		},
		{
			name: "fifo_queue as string True",
			resourceConfig: map[string]interface{}{
				"fifo_queue": "True",
			},
			want: true,
		},
		{
			name: "fifo_queue as string false",
			resourceConfig: map[string]interface{}{
				"fifo_queue": "false",
			},
			want: false,
		},
		{
			name: "FIFO queue by name ending with .fifo",
			resourceConfig: map[string]interface{}{
				"name": "test-queue.fifo",
			},
			want: true,
		},
		{
			name: "standard queue by name",
			resourceConfig: map[string]interface{}{
				"name": "test-queue",
			},
			want: false,
		},
		{
			name: "standard queue with no fifo indicators",
			resourceConfig: map[string]interface{}{
				"name": "my-queue",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractFIFOQueue(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractFIFOQueue() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSQSHandler_extractRegion(t *testing.T) {
	handler := NewSQSHandler()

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
				"name": "test-queue",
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

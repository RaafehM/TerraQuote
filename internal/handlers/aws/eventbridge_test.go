package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewEventBridgeHandler(t *testing.T) {
	handler := NewEventBridgeHandler()

	if handler == nil {
		t.Fatal("NewEventBridgeHandler() returned nil")
	}

	if handler.ResourceType() != "aws_cloudwatch_event_rule" {
		t.Errorf("ResourceType() = %v, want aws_cloudwatch_event_rule", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region", "event_bus_name"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"custom_events"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}

	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestEventBridgeHandler_EstimateCost(t *testing.T) {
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

	handler := NewEventBridgeHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "default event bus",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantCost:       0.0, // Placeholder - requires usage data
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "custom event bus",
			resourceConfig: map[string]interface{}{
				"region":         "us-east-1",
				"event_bus_name": "custom-bus",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"name": "test-rule",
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

func TestEventBridgeHandler_extractEventBusName(t *testing.T) {
	handler := NewEventBridgeHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "event_bus_name attribute",
			resourceConfig: map[string]interface{}{
				"event_bus_name": "custom-bus",
			},
			want: "custom-bus",
		},
		{
			name: "eventbus_name attribute (alternative)",
			resourceConfig: map[string]interface{}{
				"eventbus_name": "another-bus",
			},
			want: "another-bus",
		},
		{
			name: "missing event bus name",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want: "",
		},
		{
			name: "empty event bus name",
			resourceConfig: map[string]interface{}{
				"event_bus_name": "",
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractEventBusName(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractEventBusName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEventBridgeHandler_extractRegion(t *testing.T) {
	handler := NewEventBridgeHandler()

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
				"name": "test-rule",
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

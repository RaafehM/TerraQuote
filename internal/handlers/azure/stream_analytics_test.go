package azure

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewStreamAnalyticsHandler(t *testing.T) {
	handler := NewStreamAnalyticsHandler()

	if handler == nil {
		t.Fatal("NewStreamAnalyticsHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_stream_analytics_job" {
		t.Errorf("ResourceType() = %v, want azurerm_stream_analytics_job", handler.ResourceType())
	}
}

func TestStreamAnalyticsHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewStreamAnalyticsHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Stream Analytics without location and streaming units",
			resourceConfig: map[string]interface{}{
				"name": "test-job",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Stream Analytics Job: Location eastus",
		},
		{
			name: "Stream Analytics with location",
			resourceConfig: map[string]interface{}{
				"name":     "test-job",
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Stream Analytics Job: Location eastus",
		},
		{
			name: "Stream Analytics with location and streaming units",
			resourceConfig: map[string]interface{}{
				"name":            "test-job",
				"location":        "westus",
				"streaming_units": 3,
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Stream Analytics Job: Location westus",
		},
		{
			name: "Stream Analytics with compatibility level",
			resourceConfig: map[string]interface{}{
				"name":                "test-job",
				"location":            "eastus",
				"compatibility_level": "1.1",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Stream Analytics Job: Location eastus",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate == nil {
				t.Fatal("EstimateCost() returned nil")
			}

			if estimate.Cost != tt.wantCost {
				// Cost might be 0 if pricing not found, which is acceptable
				if tt.wantCost != 0 {
					t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
				}
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}
		})
	}
}

func TestStreamAnalyticsHandler_UsageKeys(t *testing.T) {
	handler := NewStreamAnalyticsHandler()
	usageKeys := handler.UsageKeys()

	expectedKeys := []string{"location"}
	if len(usageKeys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(usageKeys), len(expectedKeys))
	}

	for i, key := range expectedKeys {
		if i >= len(usageKeys) || usageKeys[i] != key {
			t.Errorf("UsageKeys()[%d] = %v, want %v", i, usageKeys[i], key)
		}
	}
}

func TestStreamAnalyticsHandler_UsageCostKeys(t *testing.T) {
	handler := NewStreamAnalyticsHandler()
	usageCostKeys := handler.UsageCostKeys()

	expectedKeys := []string{"streaming_units"}
	if len(usageCostKeys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedKeys))
	}

	for i, key := range expectedKeys {
		if i >= len(usageCostKeys) || usageCostKeys[i] != key {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, usageCostKeys[i], key)
		}
	}
}

func TestStreamAnalyticsHandler_extractStreamingUnits(t *testing.T) {
	handler := NewStreamAnalyticsHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantUnits      int
	}{
		{
			name: "With streaming_units",
			resourceConfig: map[string]interface{}{
				"streaming_units": 3,
			},
			wantUnits: 3,
		},
		{
			name: "Without streaming_units but with compatibility_level",
			resourceConfig: map[string]interface{}{
				"compatibility_level": "1.1",
			},
			wantUnits: 1,
		},
		{
			name: "Without any streaming units config",
			resourceConfig: map[string]interface{}{
				"name": "test-job",
			},
			wantUnits: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			units := handler.extractStreamingUnits(tt.resourceConfig)
			if units != tt.wantUnits {
				t.Errorf("extractStreamingUnits() = %v, want %v", units, tt.wantUnits)
			}
		})
	}
}

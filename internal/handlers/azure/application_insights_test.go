package azure

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewApplicationInsightsHandler(t *testing.T) {
	handler := NewApplicationInsightsHandler()

	if handler == nil {
		t.Fatal("NewApplicationInsightsHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_application_insights" {
		t.Errorf("ResourceType() = %v, want azurerm_application_insights", handler.ResourceType())
	}

	// Verify usage keys.
	usageKeys := handler.UsageKeys()
	expectedUsageKeys := []string{"application_type", "location"}
	if len(usageKeys) != len(expectedUsageKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(usageKeys), len(expectedUsageKeys))
	}
	for i, key := range expectedUsageKeys {
		if i >= len(usageKeys) || usageKeys[i] != key {
			t.Errorf("UsageKeys()[%d] = %v, want %v", i, usageKeys[i], key)
		}
	}

	// Verify usage cost keys.
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"ingestion_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
	for i, key := range expectedUsageCostKeys {
		if i >= len(usageCostKeys) || usageCostKeys[i] != key {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, usageCostKeys[i], key)
		}
	}
}

func TestApplicationInsightsHandler_EstimateCost(t *testing.T) {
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

	handler := NewApplicationInsightsHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
	}{
		{
			name: "Application Insights with location",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Application Insights with application type and location",
			resourceConfig: map[string]interface{}{
				"location":         "eastus",
				"application_type": "web",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Application Insights without location",
			resourceConfig: map[string]interface{}{
				"application_type": "other",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name:           "Application Insights with minimal config",
			resourceConfig: map[string]interface{}{},
			wantConfidence:  handlers.ConfidenceUnknown,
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

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			// Application Insights costs are 0 in MVP (requires usage-based modeling).
			if estimate.Cost != 0 {
				t.Errorf("EstimateCost() Cost = %v, want 0 (MVP placeholder)", estimate.Cost)
			}
		})
	}
}

func TestApplicationInsightsHandler_extractApplicationType(t *testing.T) {
	handler := NewApplicationInsightsHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "default application type",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "other",
		},
		{
			name: "web application type",
			resourceConfig: map[string]interface{}{
				"application_type": "web",
			},
			want: "web",
		},
		{
			name: "uppercase web",
			resourceConfig: map[string]interface{}{
				"application_type": "WEB",
			},
			want: "web",
		},
		{
			name: "other application type",
			resourceConfig: map[string]interface{}{
				"application_type": "other",
			},
			want: "other",
		},
		{
			name: "uppercase other",
			resourceConfig: map[string]interface{}{
				"application_type": "OTHER",
			},
			want: "other",
		},
		{
			name: "invalid application type defaults to other",
			resourceConfig: map[string]interface{}{
				"application_type": "invalid",
			},
			want: "other",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractApplicationType(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractApplicationType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestApplicationInsightsHandler_extractLocation(t *testing.T) {
	handler := NewApplicationInsightsHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "location attribute",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			want: "eastus",
		},
		{
			name: "normalized location",
			resourceConfig: map[string]interface{}{
				"location": "East US",
			},
			want: "eastus",
		},
		{
			name: "location from provider",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"location": "westus",
				},
			},
			want: "westus",
		},
		{
			name:           "no location",
			resourceConfig: map[string]interface{}{},
			want:           "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractLocation(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractLocation() = %v, want %v", got, tt.want)
			}
		})
	}
}

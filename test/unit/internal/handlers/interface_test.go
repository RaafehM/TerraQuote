//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// mockHandler is a test implementation of ResourceHandler.
type mockHandler struct {
	*handlers.BaseHandler
	estimateCostFunc func(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error)
}

func (m *mockHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
	if m.estimateCostFunc != nil {
		return m.estimateCostFunc(ctx, resourceConfig, lookupEngine)
	}
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     lookup.SourceUnknown,
	}, nil
}

func TestBaseHandler(t *testing.T) {
	tests := []struct {
		name          string
		resourceType  string
		usageKeys     []string
		usageCostKeys []string
	}{
		{
			name:          "EC2 handler",
			resourceType:  "aws_instance",
			usageKeys:     []string{"instance_type", "region"},
			usageCostKeys: []string{},
		},
		{
			name:          "handler with no usage keys",
			resourceType:  "aws_s3_bucket",
			usageKeys:     []string{},
			usageCostKeys: []string{},
		},
		{
			name:          "handler with usage cost keys",
			resourceType:  "aws_s3_bucket",
			usageKeys:     []string{"region"},
			usageCostKeys: []string{"storage_gb", "put_requests"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var handler *handlers.BaseHandler
			if len(tt.usageCostKeys) > 0 {
				handler = handlers.NewBaseHandlerWithUsageCostKeys(tt.resourceType, tt.usageKeys, tt.usageCostKeys)
			} else {
				handler = handlers.NewBaseHandler(tt.resourceType, tt.usageKeys)
			}

			if handler.ResourceType() != tt.resourceType {
				t.Errorf("ResourceType() = %v, want %v", handler.ResourceType(), tt.resourceType)
			}

			keys := handler.UsageKeys()
			if len(keys) != len(tt.usageKeys) {
				t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(tt.usageKeys))
			}

			for i, key := range keys {
				if key != tt.usageKeys[i] {
					t.Errorf("UsageKeys()[%d] = %v, want %v", i, key, tt.usageKeys[i])
				}
			}

			usageCostKeys := handler.UsageCostKeys()
			if len(usageCostKeys) != len(tt.usageCostKeys) {
				t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(tt.usageCostKeys))
			}

			for i, key := range usageCostKeys {
				if key != tt.usageCostKeys[i] {
					t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, tt.usageCostKeys[i])
				}
			}
		})
	}
}

func TestResourceHandlerInterface(t *testing.T) {
	ctx := context.Background()

	handler := &mockHandler{
		BaseHandler: handlers.NewBaseHandler("aws_instance", []string{"instance_type", "region"}),
		estimateCostFunc: func(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
			return &handlers.Estimate{
				Cost:       43.80,
				Confidence: handlers.ConfidenceExact,
				Source:     lookup.SourceCache,
				Details:    "t3.micro instance in us-east-1",
			}, nil
		},
	}

	// Test ResourceType.
	if handler.ResourceType() != "aws_instance" {
		t.Errorf("ResourceType() = %v, want aws_instance", handler.ResourceType())
	}

	// Test UsageKeys.
	keys := handler.UsageKeys()
	if len(keys) != 2 {
		t.Errorf("UsageKeys() length = %v, want 2", len(keys))
	}

	// Test UsageCostKeys (should return empty slice for mock handler).
	usageCostKeys := handler.UsageCostKeys()
	if len(usageCostKeys) != 0 {
		t.Errorf("UsageCostKeys() length = %v, want 0 (mock handler has no usage cost keys)", len(usageCostKeys))
	}

	// Test EstimateCost.
	resourceConfig := map[string]interface{}{
		"instance_type": "t3.micro",
		"region":        "us-east-1",
	}

	// Create a mock lookup engine for testing
	db, _ := cache.NewDB(cache.Config{})
	lookupEngine, _ := lookup.NewEngine(lookup.Config{DB: db})
	estimate, err := handler.EstimateCost(ctx, resourceConfig, lookupEngine)
	if err != nil {
		t.Fatalf("EstimateCost() error = %v", err)
	}

	if estimate == nil {
		t.Fatal("EstimateCost() returned nil")
	}

	if estimate.Cost != 43.80 {
		t.Errorf("EstimateCost() Cost = %v, want 43.80", estimate.Cost)
	}

	if estimate.Confidence != handlers.ConfidenceExact {
		t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, handlers.ConfidenceExact)
	}

	if estimate.Source != lookup.SourceCache {
		t.Errorf("EstimateCost() Source = %v, want %v", estimate.Source, lookup.SourceCache)
	}
}

func TestConfidenceConstants(t *testing.T) {
	tests := []struct {
		name       string
		confidence handlers.Confidence
		want       string
	}{
		{
			name:       "exact confidence",
			confidence: handlers.ConfidenceExact,
			want:       "exact",
		},
		{
			name:       "estimate confidence",
			confidence: handlers.ConfidenceEstimate,
			want:       "estimate",
		},
		{
			name:       "unknown confidence",
			confidence: handlers.ConfidenceUnknown,
			want:       "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.confidence) != tt.want {
				t.Errorf("Confidence = %v, want %v", tt.confidence, tt.want)
			}
		})
	}
}

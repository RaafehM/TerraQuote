package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewQuickSightHandler(t *testing.T) {
	handler := NewQuickSightHandler()

	if handler == nil {
		t.Fatal("NewQuickSightHandler() returned nil")
	}

	if handler.ResourceType() != "aws_quicksight_account_subscription" {
		t.Errorf("ResourceType() = %v, want aws_quicksight_account_subscription", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region", "edition"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"users", "sessions"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}

	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestQuickSightHandler_EstimateCost(t *testing.T) {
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

	handler := NewQuickSightHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid QuickSight with Standard edition",
			resourceConfig: map[string]interface{}{
				"edition": "Standard",
				"region":  "us-east-1",
			},
			wantCost:       0.0, // QuickSight requires usage data
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "valid QuickSight with Enterprise edition",
			resourceConfig: map[string]interface{}{
				"edition": "Enterprise",
				"region":  "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "valid QuickSight with account_subscription block",
			resourceConfig: map[string]interface{}{
				"account_subscription": map[string]interface{}{
					"edition": "Standard",
				},
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing edition defaults to Standard",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"edition": "Standard",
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

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestQuickSightHandler_extractEdition(t *testing.T) {
	handler := NewQuickSightHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantEdition    string
	}{
		{
			name: "edition as direct attribute",
			resourceConfig: map[string]interface{}{
				"edition": "Standard",
			},
			wantEdition: "Standard",
		},
		{
			name: "edition from account_subscription",
			resourceConfig: map[string]interface{}{
				"account_subscription": map[string]interface{}{
					"edition": "Enterprise",
				},
			},
			wantEdition: "Enterprise",
		},
		{
			name: "edition normalization - lowercase",
			resourceConfig: map[string]interface{}{
				"edition": "enterprise",
			},
			wantEdition: "Enterprise",
		},
		{
			name: "edition normalization - enterprise-q",
			resourceConfig: map[string]interface{}{
				"edition": "enterprise-q",
			},
			wantEdition: "Enterprise-Q",
		},
		{
			name: "missing edition defaults to Standard",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantEdition: "Standard",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractEdition(tt.resourceConfig)
			if got != tt.wantEdition {
				t.Errorf("extractEdition() = %v, want %v", got, tt.wantEdition)
			}
		})
	}
}

func TestQuickSightHandler_extractAuthenticationType(t *testing.T) {
	handler := NewQuickSightHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantAuth       string
	}{
		{
			name: "authentication_method IAM",
			resourceConfig: map[string]interface{}{
				"authentication_method": "IAM",
			},
			wantAuth: "per-user",
		},
		{
			name: "authentication_method from account_subscription",
			resourceConfig: map[string]interface{}{
				"account_subscription": map[string]interface{}{
					"authentication_method": "IAM_AND_QUICKSIGHT",
				},
			},
			wantAuth: "per-user",
		},
		{
			name: "missing authentication_method defaults to per-user",
			resourceConfig: map[string]interface{}{
				"edition": "Standard",
			},
			wantAuth: "per-user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractAuthenticationType(tt.resourceConfig)
			if got != tt.wantAuth {
				t.Errorf("extractAuthenticationType() = %v, want %v", got, tt.wantAuth)
			}
		})
	}
}

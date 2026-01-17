//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewUnknownHandler(t *testing.T) {
	handler := handlers.NewUnknownHandler()

	if handler == nil {
		t.Fatal("NewUnknownHandler() returned nil")
	}

	if handler.ResourceType() != "unknown" {
		t.Errorf("ResourceType() = %v, want unknown", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	if len(keys) != 0 {
		t.Errorf("UsageKeys() length = %v, want 0", len(keys))
	}
}

func TestUnknownHandler_EstimateCost(t *testing.T) {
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

	handler := handlers.NewUnknownHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantSource     lookup.Source
		wantDetails    string
	}{
		{
			name:           "resource type in config",
			resourceConfig: map[string]interface{}{"resource_type": "aws_custom_resource"},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantSource:     lookup.SourceUnknown,
			wantDetails:    "aws_custom_resource",
		},
		{
			name:           "no resource type in config",
			resourceConfig: map[string]interface{}{"some_attr": "value"},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantSource:     lookup.SourceUnknown,
			wantDetails:    "unknown",
		},
		{
			name:           "empty resource config",
			resourceConfig: map[string]interface{}{},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantSource:     lookup.SourceUnknown,
			wantDetails:    "unknown",
		},
		{
			name:           "resource type is empty string",
			resourceConfig: map[string]interface{}{"resource_type": ""},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantSource:     lookup.SourceUnknown,
			wantDetails:    "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v, want nil", err)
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

			if estimate.Source != tt.wantSource {
				t.Errorf("EstimateCost() Source = %v, want %v", estimate.Source, tt.wantSource)
			}

			// Check that details contains the resource type.
			if !strings.Contains(estimate.Details, tt.wantDetails) {
				t.Errorf("EstimateCost() Details = %v, want to contain %v", estimate.Details, tt.wantDetails)
			}

			// Check that details contains contribution link.
			if !strings.Contains(estimate.Details, handlers.ContributionURL) {
				t.Errorf("EstimateCost() Details = %v, want to contain contribution URL %v", estimate.Details, handlers.ContributionURL)
			}

			// Check that details contains helpful message.
			if !strings.Contains(estimate.Details, "No handler available") {
				t.Errorf("EstimateCost() Details = %v, want to contain 'No handler available'", estimate.Details)
			}
		})
	}
}

func TestUnknownHandler_EstimateCost_ContributionLink(t *testing.T) {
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

	handler := handlers.NewUnknownHandler()
	resourceConfig := map[string]interface{}{"resource_type": "aws_custom_resource"}

	estimate, err := handler.EstimateCost(ctx, resourceConfig, lookupEngine)
	if err != nil {
		t.Fatalf("EstimateCost() error = %v, want nil", err)
	}

	// Verify contribution link is present and correct.
	if !strings.Contains(estimate.Details, handlers.ContributionURL) {
		t.Errorf("EstimateCost() Details = %v, want to contain contribution URL %v", estimate.Details, handlers.ContributionURL)
	}

	// Verify the contribution URL is the expected GitHub URL.
	expectedURL := "https://github.com/raafeh/terraquote"
	if handlers.ContributionURL != expectedURL {
		t.Errorf("ContributionURL = %v, want %v", handlers.ContributionURL, expectedURL)
	}
}

func TestUnknownHandler_EstimateCost_ContinuesProcessing(t *testing.T) {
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

	handler := handlers.NewUnknownHandler()
	resourceConfig := map[string]interface{}{"resource_type": "aws_custom_resource"}

	// Call EstimateCost multiple times to ensure it doesn't fail.
	for i := 0; i < 10; i++ {
		estimate, err := handler.EstimateCost(ctx, resourceConfig, lookupEngine)
		if err != nil {
			t.Fatalf("EstimateCost() error = %v on iteration %d, want nil", err, i)
		}

		if estimate == nil {
			t.Fatalf("EstimateCost() returned nil estimate on iteration %d", i)
		}

		// Verify it always returns unknown confidence and zero cost.
		if estimate.Confidence != handlers.ConfidenceUnknown {
			t.Errorf("EstimateCost() Confidence = %v on iteration %d, want %v", estimate.Confidence, i, handlers.ConfidenceUnknown)
		}

		if estimate.Cost != 0 {
			t.Errorf("EstimateCost() Cost = %v on iteration %d, want 0", estimate.Cost, i)
		}
	}
}

func TestUnknownHandler_UsageKeys(t *testing.T) {
	handler := handlers.NewUnknownHandler()
	keys := handler.UsageKeys()

	if len(keys) != 0 {
		t.Errorf("UsageKeys() length = %v, want 0", len(keys))
	}
}

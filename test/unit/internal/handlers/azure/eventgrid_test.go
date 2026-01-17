//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/azure"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewEventGridTopicHandler(t *testing.T) {
	handler := azure.NewEventGridTopicHandler()

	if handler == nil {
		t.Fatal("NewEventGridTopicHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_eventgrid_topic" {
		t.Errorf("ResourceType() = %v, want azurerm_eventgrid_topic", handler.ResourceType())
	}
}

func TestNewEventGridSubscriptionHandler(t *testing.T) {
	handler := azure.NewEventGridSubscriptionHandler()

	if handler == nil {
		t.Fatal("NewEventGridSubscriptionHandler() returned nil")
	}

	if handler.ResourceType() != "azurerm_eventgrid_event_subscription" {
		t.Errorf("ResourceType() = %v, want azurerm_eventgrid_event_subscription", handler.ResourceType())
	}
}

func TestEventGridTopicHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewEventGridTopicHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Event Grid Topic with location",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Event Grid Topic: cost depends on events published (usage-based). First 100K operations/month are free. Use --usage-profile for accurate estimation. Location: eastus",
		},
		{
			name: "Event Grid Topic without location",
			resourceConfig: map[string]interface{}{
				"name": "mytopic",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
			wantDetails:    "Event Grid Topic: cost depends on events published (usage-based). First 100K operations/month are free. Use --usage-profile for accurate estimation. Location: eastus",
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
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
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

func TestEventGridSubscriptionHandler_EstimateCost(t *testing.T) {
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

	handler := azure.NewEventGridSubscriptionHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
		wantConfidence handlers.Confidence
		wantDetails    string
	}{
		{
			name: "Event Grid Subscription",
			resourceConfig: map[string]interface{}{
				"topic_name": "mytopic",
				"location":   "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Event Grid Subscription: no additional cost. Costs come from the topic (events published).",
		},
		{
			name: "Event Grid Subscription without topic",
			resourceConfig: map[string]interface{}{
				"location": "eastus",
			},
			wantCost:       0,
			wantConfidence: handlers.ConfidenceExact,
			wantDetails:    "Event Grid Subscription: no additional cost. Costs come from the topic (events published).",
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
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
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

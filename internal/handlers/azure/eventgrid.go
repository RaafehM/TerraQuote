// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// EventGridTopicHandler handles cost estimation for Azure Event Grid Topics.
// Event Grid pricing is based on operations (events published).
// First 100K operations/month are free.
type EventGridTopicHandler struct {
	*handlers.BaseHandler
}

// NewEventGridTopicHandler creates a new Event Grid Topic handler.
func NewEventGridTopicHandler() *EventGridTopicHandler {
	return &EventGridTopicHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_eventgrid_topic",
			[]string{"location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Event Grid Topic.
// Event Grid charges per million operations, with first 100K operations/month free.
// This is primarily usage-based, so we return a placeholder for fixed costs.
func (h *EventGridTopicHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Event Grid pricing is primarily usage-based (per million operations).
	// First 100K operations/month are free.
	// For fixed cost estimation, we return a placeholder.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     lookup.SourceUnknown,
		Details:    fmt.Sprintf("Event Grid Topic: cost depends on events published (usage-based). First 100K operations/month are free. Use --usage-profile for accurate estimation. Location: %s", location),
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *EventGridTopicHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}

// EventGridSubscriptionHandler handles cost estimation for Azure Event Grid Subscriptions.
// Subscriptions have no additional cost - costs come from the topic (events).
type EventGridSubscriptionHandler struct {
	*handlers.BaseHandler
}

// NewEventGridSubscriptionHandler creates a new Event Grid Subscription handler.
func NewEventGridSubscriptionHandler() *EventGridSubscriptionHandler {
	return &EventGridSubscriptionHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_eventgrid_event_subscription",
			[]string{"topic_name", "location"},
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Event Grid Subscription.
// Costs come from the topic (events), not the subscription itself.
func (h *EventGridSubscriptionHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Event Grid Subscription: no additional cost. Costs come from the topic (events published).",
	}, nil
}

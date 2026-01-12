// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// EventBridgeHandler handles cost estimation for AWS EventBridge rules.
// EventBridge charges per custom event. Default bus is free for AWS events,
// $1.00 per million custom events. Custom buses charge $1.00 per million events.
type EventBridgeHandler struct {
	*handlers.BaseHandler
}

// NewEventBridgeHandler creates a new EventBridge handler.
func NewEventBridgeHandler() *EventBridgeHandler {
	return &EventBridgeHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_cloudwatch_event_rule",
			[]string{"region", "event_bus_name"},
			[]string{"custom_events"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS EventBridge rule.
// It extracts the event bus name and region from the resource configuration.
// Note: Actual costs depend on custom_events from usage profile.
func (h *EventBridgeHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Extract event bus name (default vs custom).
	eventBusName := h.extractEventBusName(resourceConfig)
	isDefaultBus := eventBusName == "" || eventBusName == "default"

	// Build lookup request for EventBridge pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "events",
		SKU:      "custom-event",
		Region:   region,
	}

	// Look up pricing.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	// Build details message.
	var details string
	if isDefaultBus {
		details = fmt.Sprintf("EventBridge Rule - Default Bus, Region: %s. Free for AWS events. $1.00 per million custom events. Provide a usage profile with custom_events to estimate costs", region)
	} else {
		details = fmt.Sprintf("EventBridge Rule - Custom Bus: %s, Region: %s. $1.00 per million events. Provide a usage profile with custom_events to estimate costs", eventBusName, region)
	}

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0, // Placeholder - requires usage data
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceEstimate,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractEventBusName extracts the event bus name from the resource configuration.
func (h *EventBridgeHandler) extractEventBusName(resourceConfig map[string]interface{}) string {
	// Try "event_bus_name" attribute first.
	if busName, ok := getStringValue(resourceConfig, "event_bus_name"); ok && busName != "" {
		return busName
	}

	// Try "eventbus_name" (alternative naming).
	if busName, ok := getStringValue(resourceConfig, "eventbus_name"); ok && busName != "" {
		return busName
	}

	return ""
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *EventBridgeHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

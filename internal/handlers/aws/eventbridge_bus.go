// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// EventBridgeBusHandler handles cost estimation for AWS EventBridge event buses.
// EventBridge buses charge per custom event. Default bus is free for AWS events,
// $1.00 per million custom events. Custom buses charge $1.00 per million events.
type EventBridgeBusHandler struct {
	*handlers.BaseHandler
}

// NewEventBridgeBusHandler creates a new EventBridge Bus handler.
func NewEventBridgeBusHandler() *EventBridgeBusHandler {
	return &EventBridgeBusHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_cloudwatch_event_bus",
			[]string{"region", "name"},
			[]string{"custom_events"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS EventBridge event bus.
// It extracts the bus name and region from the resource configuration.
// Note: Actual costs depend on custom_events from usage profile.
func (h *EventBridgeBusHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Extract bus name (default vs custom).
	busName := h.extractBusName(resourceConfig)
	isDefaultBus := busName == "" || busName == "default"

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
		details = fmt.Sprintf("EventBridge Event Bus - Default Bus, Region: %s. Free for AWS events. $1.00 per million custom events. Provide a usage profile with custom_events to estimate costs", region)
	} else {
		details = fmt.Sprintf("EventBridge Event Bus - Custom Bus: %s, Region: %s. $1.00 per million events. Provide a usage profile with custom_events to estimate costs", busName, region)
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

// extractBusName extracts the event bus name from the resource configuration.
func (h *EventBridgeBusHandler) extractBusName(resourceConfig map[string]interface{}) string {
	// Try "name" attribute first.
	if busName, ok := getStringValue(resourceConfig, "name"); ok && busName != "" {
		return busName
	}

	return ""
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *EventBridgeBusHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

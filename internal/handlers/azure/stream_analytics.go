// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// StreamAnalyticsHandler handles cost estimation for Azure Stream Analytics Jobs.
// Stream Analytics uses streaming units (SU) pricing which is usage-based.
type StreamAnalyticsHandler struct {
	*handlers.BaseHandler
}

// NewStreamAnalyticsHandler creates a new Stream Analytics Job handler.
func NewStreamAnalyticsHandler() *StreamAnalyticsHandler {
	return &StreamAnalyticsHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_stream_analytics_job",
			[]string{"location"},
		),
	}
}

// UsageCostKeys returns the usage cost keys for Stream Analytics.
// Stream Analytics supports streaming_units as a usage-based cost component.
func (h *StreamAnalyticsHandler) UsageCostKeys() []string {
	return []string{"streaming_units"}
}

// EstimateCost estimates the monthly cost for an Azure Stream Analytics Job.
// Stream Analytics pricing is based on streaming units (SU) and location.
func (h *StreamAnalyticsHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract streaming units.
	streamingUnits := h.extractStreamingUnits(resourceConfig)

	// Build lookup request.
	// Azure Stream Analytics pricing uses service="Stream Analytics", SKU="Streaming Unit", Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Stream Analytics",
		SKU:      "Streaming Unit",
		Region:   location,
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

	if !result.Found {
		// Stream Analytics is usage-based, so return a placeholder.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Stream Analytics Job: Location %s, Streaming Units: %d. Cost is usage-based (per streaming unit per hour). Use --usage-profile with streaming_units for accurate estimation.", location, streamingUnits),
		}, nil
	}

	// Calculate monthly cost.
	// If streaming units are specified, multiply by the number of units.
	// Otherwise, assume 1 streaming unit.
	if streamingUnits == 0 {
		streamingUnits = 1
	}

	// Calculate cost per streaming unit per month.
	monthlyCostPerSU := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
	// Total cost = cost per SU × number of SUs.
	monthlyCost := monthlyCostPerSU * float64(streamingUnits)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Stream Analytics Job: Location %s, Streaming Units: %d", location, streamingUnits)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *StreamAnalyticsHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// extractStreamingUnits extracts the streaming units from the resource configuration.
func (h *StreamAnalyticsHandler) extractStreamingUnits(resourceConfig map[string]interface{}) int {
	// Try streaming_units first.
	if units, ok := getIntValue(resourceConfig, "streaming_units"); ok && units > 0 {
		return units
	}

	// Try compatibility_level to infer streaming units (legacy approach).
	// Modern Stream Analytics uses streaming_units directly.
	if _, ok := getStringValue(resourceConfig, "compatibility_level"); ok {
		// Compatibility level 1.0 uses 1 SU by default, 1.1+ can use more.
		// For simplicity, default to 1 if not specified.
		return 1
	}

	// Default to 1 streaming unit if not specified.
	return 1
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *StreamAnalyticsHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	return calculateMonthlyCost(amount, unit)
}

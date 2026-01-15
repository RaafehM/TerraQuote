// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// PubsubSubscriptionHandler handles cost estimation for Pub/Sub Subscription.
type PubsubSubscriptionHandler struct {
	*handlers.BaseHandler
}

// NewPubsubSubscriptionHandler creates a new Pub/Sub Subscription handler.
func NewPubsubSubscriptionHandler() *PubsubSubscriptionHandler {
	return &PubsubSubscriptionHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_pubsub_subscription",
			[]string{"topic"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Pub/Sub Subscription.
func (h *PubsubSubscriptionHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-central1" // Default region
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "pubsub",
		SKU:      "Subscription",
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

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Pub/Sub Subscription pricing requires usage-based modeling. Region: %s. Provide a usage profile with --usage-profile or --usage-file", region),
		}, nil
	}

	// Return a placeholder estimate noting that costs are usage-based.
	details := fmt.Sprintf("Pub/Sub Subscription - Region: %s. Note: Costs are usage-based. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", region)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *PubsubSubscriptionHandler) UsageCostKeys() []string {
	return []string{"messages"}
}

// extractRegion extracts the GCP region from the resource configuration.
func (h *PubsubSubscriptionHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try location attribute.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeRegion(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeRegion(location)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *PubsubSubscriptionHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle per-second pricing first.
	if strings.Contains(unit, "/s") || strings.Contains(unit, "sec") || strings.Contains(unit, "second") {
		if !strings.Contains(unit, "request") {
			return amount * 2592000
		}
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle hourly pricing.
	if strings.Contains(unit, "h") && !strings.Contains(unit, "/s") && !strings.Contains(unit, "month") && !strings.Contains(unit, "mo") {
		return amount * 730
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}

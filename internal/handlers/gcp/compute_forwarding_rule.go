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

// ComputeForwardingRuleHandler handles cost estimation for GCP Compute Engine forwarding rules.
// Forwarding rules are part of load balancer infrastructure and have per-hour costs.
type ComputeForwardingRuleHandler struct {
	*handlers.BaseHandler
}

// NewComputeForwardingRuleHandler creates a new Compute Forwarding Rule handler.
func NewComputeForwardingRuleHandler() *ComputeForwardingRuleHandler {
	return &ComputeForwardingRuleHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_forwarding_rule",
			[]string{"load_balancing_scheme", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Compute Engine forwarding rule.
func (h *ComputeForwardingRuleHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract load balancing scheme.
	loadBalancingScheme, ok := getStringValue(resourceConfig, "load_balancing_scheme")
	if !ok || loadBalancingScheme == "" {
		loadBalancingScheme = "EXTERNAL" // Default
	}
	loadBalancingScheme = strings.ToUpper(loadBalancingScheme)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-central1" // Default region
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "compute",
		SKU:      "Forwarding Rule",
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
			Details:    fmt.Sprintf("pricing not found for Forwarding Rule in region %s", region),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Forwarding Rule - Scheme: %s, Region: %s", loadBalancingScheme, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the GCP region from the resource configuration.
func (h *ComputeForwardingRuleHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *ComputeForwardingRuleHandler) calculateMonthlyCost(amount float64, unit string) float64 {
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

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

// ComputeTargetHttpProxyHandler handles cost estimation for Global HTTP Proxy.
type ComputeTargetHttpProxyHandler struct {
	*handlers.BaseHandler
}

// NewComputeTargetHttpProxyHandler creates a new Global HTTP Proxy handler.
func NewComputeTargetHttpProxyHandler() *ComputeTargetHttpProxyHandler {
	return &ComputeTargetHttpProxyHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_target_http_proxy",
			[]string{"region"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Global HTTP Proxy.
func (h *ComputeTargetHttpProxyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
	// Extract region (may be global).
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Global resources may not have a region, use global
		region = "global"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "compute",
		SKU:      "Global HTTP Proxy",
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
			Details:    fmt.Sprintf("pricing not found for Global HTTP Proxy in region %s", region),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Global HTTP Proxy - Region: %s", region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the GCP region from the resource configuration.
func (h *ComputeTargetHttpProxyHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *ComputeTargetHttpProxyHandler) calculateMonthlyCost(amount float64, unit string) float64 {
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

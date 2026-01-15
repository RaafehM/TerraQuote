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

// ComputeAddressHandler handles cost estimation for GCP Compute Engine addresses (static IPs).
// External static IPs: $0.004/hour when not in use, free when attached.
// Internal IPs: Free.
type ComputeAddressHandler struct {
	*handlers.BaseHandler
}

// NewComputeAddressHandler creates a new Compute Address handler.
func NewComputeAddressHandler() *ComputeAddressHandler {
	return &ComputeAddressHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_address",
			[]string{"address_type", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Compute Engine address.
// External static IPs cost $0.004/hour when not in use, free when attached.
// Internal IPs are free.
func (h *ComputeAddressHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract address type (EXTERNAL, INTERNAL).
	addressType, ok := getStringValue(resourceConfig, "address_type")
	if !ok || addressType == "" {
		addressType = "EXTERNAL" // Default
	}
	addressType = strings.ToUpper(addressType)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-central1" // Default region
	}

	// Internal IPs are free.
	if addressType == "INTERNAL" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceExact,
			Source:     lookup.SourceBundled,
			Details:    "Internal IP addresses are free",
		}, nil
	}

	// External static IPs: $0.004/hour when not in use, free when attached.
	// For estimation, we assume they might be unused (worst case).
	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "compute",
		SKU:      "Static IP",
		Region:   region,
	}

	// Look up pricing.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		// If pricing not found, use default: $0.004/hour = ~$2.92/month
		defaultCost := 0.004 * 730 // $0.004/hour × 730 hours/month
		return &handlers.Estimate{
			Cost:       defaultCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceBundled,
			Details:    fmt.Sprintf("External static IP - Region: %s. Note: Cost is $0.004/hour when not attached to a VM (free when attached). Estimated for unattached IP", region),
		}, nil
	}

	if !result.Found {
		// Use default pricing if not found.
		defaultCost := 0.004 * 730
		return &handlers.Estimate{
			Cost:       defaultCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceBundled,
			Details:    fmt.Sprintf("External static IP - Region: %s. Note: Cost is $0.004/hour when not attached (free when attached)", region),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("External static IP - Region: %s. Note: Cost is $0.004/hour when not attached to a VM (free when attached)", region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *ComputeAddressHandler) UsageCostKeys() []string {
	return []string{"unused_ip_hours"}
}

// extractRegion extracts the GCP region from the resource configuration.
func (h *ComputeAddressHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *ComputeAddressHandler) calculateMonthlyCost(amount float64, unit string) float64 {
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

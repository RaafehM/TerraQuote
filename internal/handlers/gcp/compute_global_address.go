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

// ComputeGlobalAddressHandler handles cost estimation for GCP Compute Engine global addresses (static IPs).
// Global static IPs: typically free when attached to a global forwarding rule, may have costs when unused.
type ComputeGlobalAddressHandler struct {
	*handlers.BaseHandler
}

// NewComputeGlobalAddressHandler creates a new Compute Global Address handler.
func NewComputeGlobalAddressHandler() *ComputeGlobalAddressHandler {
	return &ComputeGlobalAddressHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_global_address",
			[]string{"address_type"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Compute Engine global address.
// Global static IPs are typically free when attached to a global forwarding rule.
// For estimation, we assume they might be unused (worst case).
func (h *ComputeGlobalAddressHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
	// Extract address type (EXTERNAL, INTERNAL) - global addresses are typically EXTERNAL.
	addressType, ok := getStringValue(resourceConfig, "address_type")
	if !ok || addressType == "" {
		addressType = "EXTERNAL" // Default for global addresses
	}
	addressType = strings.ToUpper(addressType)

	// Global addresses are typically global (no region).
	region := "global"

	// Internal IPs are free.
	if addressType == "INTERNAL" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceExact,
			Source:     lookup.SourceBundled,
			Details:    "Internal global IP addresses are free",
		}, nil
	}

	// Global external static IPs: typically free when attached, may have costs when unused.
	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "compute",
		SKU:      "Global Static IP",
		Region:   region,
	}

	// Look up pricing.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		// If pricing not found, assume free (global addresses are typically free when attached).
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceBundled,
			Details:    "Global static IP - typically free when attached to a global forwarding rule. Estimated as free",
		}, nil
	}

	if !result.Found {
		// Use default pricing if not found - assume free.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceBundled,
			Details:    "Global static IP - typically free when attached to a global forwarding rule",
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Global static IP - typically free when attached to a global forwarding rule")

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *ComputeGlobalAddressHandler) UsageCostKeys() []string {
	return []string{"unused_ip_hours"}
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *ComputeGlobalAddressHandler) calculateMonthlyCost(amount float64, unit string) float64 {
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

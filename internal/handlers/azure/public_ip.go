// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// PublicIPHandler handles cost estimation for Azure Public IP addresses.
// Public IPs have different pricing based on SKU (Basic vs Standard) and allocation method (Static vs Dynamic).
type PublicIPHandler struct {
	*handlers.BaseHandler
}

// NewPublicIPHandler creates a new Public IP handler.
func NewPublicIPHandler() *PublicIPHandler {
	return &PublicIPHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_public_ip",
			[]string{"sku", "location"},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Public IP address.
// Static IPs: $0.005/hour for Standard SKU, free for Basic.
// Dynamic IPs: Free when in use, $0.005/hour when unused (Standard SKU).
func (h *PublicIPHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU (Basic or Standard).
	sku := h.extractSKU(resourceConfig)

	// Extract allocation method (Static or Dynamic).
	allocationMethod := h.extractAllocationMethod(resourceConfig)

	// Basic SKU is always free.
	if strings.EqualFold(sku, "Basic") {
		details := fmt.Sprintf("Public IP - SKU: Basic, Allocation: %s, Location: %s. Basic SKU is free", allocationMethod, location)
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceExact,
			Source:     lookup.SourceBundled,
			Details:    details,
		}, nil
	}

	// Standard SKU pricing.
	// Static IPs: $0.005/hour
	// Dynamic IPs: Free when in use, but we'll estimate as if always allocated ($0.005/hour)
	// In practice, dynamic IPs are free when attached to a resource, but cost when idle.
	// For estimation purposes, we'll use the static IP pricing as a conservative estimate.

	// Build lookup request for Public IP pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "public-ip",
		SKU:      fmt.Sprintf("Standard-%s", allocationMethod),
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
		// Fallback to known pricing: $0.005/hour for Standard SKU
		hourlyRate := 0.005
		monthlyCost := calculateMonthlyCost(hourlyRate, "1 Hour")

		details := fmt.Sprintf("Public IP - SKU: Standard, Allocation: %s, Location: %s. Using fallback pricing: $0.005/hour. Note: Dynamic IPs are free when attached to resources", allocationMethod, location)
		return &handlers.Estimate{
			Cost:       monthlyCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceBundled,
			Details:    details,
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	details := fmt.Sprintf("Public IP - SKU: Standard, Allocation: %s, Location: %s. Note: Dynamic IPs are free when attached to resources", allocationMethod, location)

	confidence := handlers.ConfidenceEstimate
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *PublicIPHandler) extractLocation(resourceConfig map[string]interface{}) string {
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}
	return ""
}

// extractSKU extracts the SKU from the resource configuration.
// Defaults to "Basic" if not specified.
func (h *PublicIPHandler) extractSKU(resourceConfig map[string]interface{}) string {
	if sku, ok := getStringValue(resourceConfig, "sku"); ok && sku != "" {
		sku = cases.Title(language.English).String(strings.ToLower(sku))
		if sku == "Standard" || sku == "Basic" {
			return sku
		}
	}

	// Default to Basic.
	return "Basic"
}

// extractAllocationMethod extracts the allocation method from the resource configuration.
// Defaults to "Dynamic" if not specified.
func (h *PublicIPHandler) extractAllocationMethod(resourceConfig map[string]interface{}) string {
	if method, ok := getStringValue(resourceConfig, "allocation_method"); ok && method != "" {
		method = cases.Title(language.English).String(strings.ToLower(method))
		if method == "Static" || method == "Dynamic" {
			return method
		}
	}

	// Default to Dynamic.
	return "Dynamic"
}

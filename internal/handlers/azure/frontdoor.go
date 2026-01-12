// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// FrontDoorHandler handles cost estimation for Azure Front Door.
// Front Door pricing is primarily usage-based (requests and data transfer).
// First 5M requests/month are free for Standard tier.
type FrontDoorHandler struct {
	*handlers.BaseHandler
}

// NewFrontDoorHandler creates a new Front Door handler.
func NewFrontDoorHandler() *FrontDoorHandler {
	return &FrontDoorHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_frontdoor",
			[]string{"location"},
			[]string{"requests", "data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for Azure Front Door.
// Cost is primarily usage-based (requests and data transfer).
// First 5M requests/month are free for Standard tier.
func (h *FrontDoorHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU (Standard or Premium).
	sku := h.extractSKU(resourceConfig)

	// Build lookup request for Front Door pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Front Door",
		SKU:      sku,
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
		// Front Door is primarily usage-based, return estimate with usage requirements.
		details := fmt.Sprintf("Front Door - SKU: %s, Location: %s. Cost is primarily usage-based (requests and data_transfer_gb). First 5M requests/month are free for Standard tier. Provide a usage profile with --usage-profile or --usage-file", sku, location)
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// Front Door has minimal fixed costs, most costs are usage-based.
	// Return base cost if available, but note that usage costs require usage profile.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	details := fmt.Sprintf("Front Door - SKU: %s, Location: %s. Base cost only - requests and data_transfer_gb require usage-based modeling. First 5M requests/month are free for Standard tier. Provide a usage profile with --usage-profile or --usage-file", sku, location)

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
func (h *FrontDoorHandler) extractLocation(resourceConfig map[string]interface{}) string {
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}
	return ""
}

// extractSKU extracts the SKU from the resource configuration.
// Defaults to "Standard" if not specified.
func (h *FrontDoorHandler) extractSKU(resourceConfig map[string]interface{}) string {
	if sku, ok := getStringValue(resourceConfig, "sku_name"); ok && sku != "" {
		return sku
	}
	// Default to Standard.
	return "Standard"
}

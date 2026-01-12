// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// CDNProfileHandler handles cost estimation for Azure CDN Profiles.
// CDN pricing is primarily usage-based (data transfer).
type CDNProfileHandler struct {
	*handlers.BaseHandler
}

// NewCDNProfileHandler creates a new CDN Profile handler.
func NewCDNProfileHandler() *CDNProfileHandler {
	return &CDNProfileHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_cdn_profile",
			[]string{"sku", "location"},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure CDN Profile.
// CDN pricing is primarily usage-based (data transfer).
func (h *CDNProfileHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU.
	sku := h.extractSKU(resourceConfig)
	if sku == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: sku",
		}, nil
	}

	// Build lookup request for CDN pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Content Delivery Network",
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
		// CDN is primarily usage-based, return estimate with usage requirements.
		details := fmt.Sprintf("CDN Profile - SKU: %s, Location: %s. Cost is primarily usage-based (data_transfer_gb). Provide a usage profile with --usage-profile or --usage-file", sku, location)
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// CDN has minimal fixed costs, most costs are usage-based.
	// Return base cost if available, but note that usage costs require usage profile.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	details := fmt.Sprintf("CDN Profile - SKU: %s, Location: %s. Base cost only - data_transfer_gb requires usage-based modeling. Provide a usage profile with --usage-profile or --usage-file", sku, location)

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
func (h *CDNProfileHandler) extractLocation(resourceConfig map[string]interface{}) string {
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}
	return ""
}

// extractSKU extracts the SKU from the resource configuration.
func (h *CDNProfileHandler) extractSKU(resourceConfig map[string]interface{}) string {
	if sku, ok := getStringValue(resourceConfig, "sku"); ok && sku != "" {
		return sku
	}
	return ""
}

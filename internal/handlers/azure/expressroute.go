// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ExpressRouteHandler handles cost estimation for Azure ExpressRoute Circuits.
// ExpressRoute pricing varies by tier (Local, Standard, Premium), family (MeteredData, UnlimitedData), and bandwidth.
type ExpressRouteHandler struct {
	*handlers.BaseHandler
}

// NewExpressRouteHandler creates a new ExpressRoute Circuit handler.
func NewExpressRouteHandler() *ExpressRouteHandler {
	return &ExpressRouteHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_express_route_circuit",
			[]string{"sku.0.tier", "sku.0.family", "bandwidth_in_mbps", "location"},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure ExpressRoute Circuit.
// Cost is based on tier, family, bandwidth, and data transfer (for MeteredData).
func (h *ExpressRouteHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU tier.
	tier := h.extractSKUTier(resourceConfig)
	if tier == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: sku.tier",
		}, nil
	}

	// Extract SKU family.
	family := h.extractSKUFamily(resourceConfig)
	if family == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: sku.family",
		}, nil
	}

	// Extract bandwidth.
	bandwidth := h.extractBandwidth(resourceConfig)
	if bandwidth == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: bandwidth_in_mbps",
		}, nil
	}

	// Build SKU string for lookup: tier-family-bandwidth
	sku := fmt.Sprintf("%s-%s-%dMbps", tier, family, bandwidth)

	// Build lookup request for ExpressRoute pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "ExpressRoute",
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
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for ExpressRoute SKU %s in location %s", sku, location),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Add note about data transfer for MeteredData family.
	dataTransferNote := ""
	if family == "MeteredData" {
		dataTransferNote = " Data transfer costs require usage-based modeling (data_transfer_gb). Provide a usage profile with --usage-profile or --usage-file."
	}

	details := fmt.Sprintf("ExpressRoute Circuit - Tier: %s, Family: %s, Bandwidth: %d Mbps, Location: %s. Base cost only.%s", tier, family, bandwidth, location, dataTransferNote)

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
func (h *ExpressRouteHandler) extractLocation(resourceConfig map[string]interface{}) string {
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}
	return ""
}

// extractSKUTier extracts the SKU tier from the resource configuration.
// Supports nested structure: sku[0].tier or sku.tier
func (h *ExpressRouteHandler) extractSKUTier(resourceConfig map[string]interface{}) string {
	// Try sku[0].tier (array format)
	if skuArray, ok := resourceConfig["sku"].([]interface{}); ok && len(skuArray) > 0 {
		if skuMap, ok := skuArray[0].(map[string]interface{}); ok {
			if tier, ok := getStringValue(skuMap, "tier"); ok && tier != "" {
				return tier
			}
		}
	}

	// Try sku.tier (object format)
	if skuMap, ok := resourceConfig["sku"].(map[string]interface{}); ok {
		if tier, ok := getStringValue(skuMap, "tier"); ok && tier != "" {
			return tier
		}
	}

	return ""
}

// extractSKUFamily extracts the SKU family from the resource configuration.
// Supports nested structure: sku[0].family or sku.family
func (h *ExpressRouteHandler) extractSKUFamily(resourceConfig map[string]interface{}) string {
	// Try sku[0].family (array format)
	if skuArray, ok := resourceConfig["sku"].([]interface{}); ok && len(skuArray) > 0 {
		if skuMap, ok := skuArray[0].(map[string]interface{}); ok {
			if family, ok := getStringValue(skuMap, "family"); ok && family != "" {
				return family
			}
		}
	}

	// Try sku.family (object format)
	if skuMap, ok := resourceConfig["sku"].(map[string]interface{}); ok {
		if family, ok := getStringValue(skuMap, "family"); ok && family != "" {
			return family
		}
	}

	return ""
}

// extractBandwidth extracts the bandwidth from the resource configuration.
func (h *ExpressRouteHandler) extractBandwidth(resourceConfig map[string]interface{}) int {
	if bandwidth, ok := getIntValue(resourceConfig, "bandwidth_in_mbps"); ok && bandwidth > 0 {
		return bandwidth
	}
	return 0
}

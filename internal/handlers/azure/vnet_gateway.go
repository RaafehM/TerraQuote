// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VirtualNetworkGatewayHandler handles cost estimation for Azure Virtual Network Gateways (VPN Gateways).
// VPN Gateway pricing varies by SKU (Basic, VpnGw1, VpnGw2, VpnGw3, etc.) and includes data transfer costs.
type VirtualNetworkGatewayHandler struct {
	*handlers.BaseHandler
}

// NewVirtualNetworkGatewayHandler creates a new Virtual Network Gateway handler.
func NewVirtualNetworkGatewayHandler() *VirtualNetworkGatewayHandler {
	return &VirtualNetworkGatewayHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_virtual_network_gateway",
			[]string{"sku", "location"},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Virtual Network Gateway.
// Cost is based on SKU and includes data transfer costs.
func (h *VirtualNetworkGatewayHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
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

	// Build lookup request for VPN Gateway pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "VPN Gateway",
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
			Details:    fmt.Sprintf("pricing not found for VPN Gateway SKU %s in location %s", sku, location),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	details := fmt.Sprintf("Virtual Network Gateway - SKU: %s, Location: %s. Base cost only - data_transfer_gb requires usage-based modeling. Provide a usage profile with --usage-profile or --usage-file", sku, location)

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
func (h *VirtualNetworkGatewayHandler) extractLocation(resourceConfig map[string]interface{}) string {
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}
	return ""
}

// extractSKU extracts the SKU from the resource configuration.
func (h *VirtualNetworkGatewayHandler) extractSKU(resourceConfig map[string]interface{}) string {
	if sku, ok := getStringValue(resourceConfig, "sku"); ok && sku != "" {
		return sku
	}
	return ""
}

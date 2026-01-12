// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// NATGatewayHandler handles cost estimation for Azure NAT Gateways.
// NAT Gateway pricing includes hourly rate + data processed.
type NATGatewayHandler struct {
	*handlers.BaseHandler
}

// NewNATGatewayHandler creates a new NAT Gateway handler.
func NewNATGatewayHandler() *NATGatewayHandler {
	return &NATGatewayHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_nat_gateway",
			[]string{"location"},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure NAT Gateway.
// Cost includes hourly rate + data processed.
func (h *NATGatewayHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Build lookup request for NAT Gateway pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "NAT Gateway",
		SKU:      "Gateway",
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
		// Fallback to known pricing: approximately $0.045/hour for NAT Gateway
		hourlyRate := 0.045
		monthlyCost := calculateMonthlyCost(hourlyRate, "1 Hour")

		details := fmt.Sprintf("NAT Gateway - Location: %s. Using fallback pricing: $0.045/hour. Data processed costs require usage-based modeling (data_transfer_gb). Provide a usage profile with --usage-profile or --usage-file", location)
		return &handlers.Estimate{
			Cost:       monthlyCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceBundled,
			Details:    details,
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	details := fmt.Sprintf("NAT Gateway - Location: %s. Base cost only - data_transfer_gb requires usage-based modeling. Provide a usage profile with --usage-profile or --usage-file", location)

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
func (h *NATGatewayHandler) extractLocation(resourceConfig map[string]interface{}) string {
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}
	return ""
}

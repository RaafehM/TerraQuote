// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// TrafficManagerHandler handles cost estimation for Azure Traffic Manager.
// Traffic Manager pricing includes profile cost + queries (first 1M queries/month are free).
type TrafficManagerHandler struct {
	*handlers.BaseHandler
}

// NewTrafficManagerHandler creates a new Traffic Manager handler.
func NewTrafficManagerHandler() *TrafficManagerHandler {
	return &TrafficManagerHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_traffic_manager_profile",
			[]string{"location"},
			[]string{"queries"},
		),
	}
}

// EstimateCost estimates the monthly cost for Azure Traffic Manager.
// Cost includes profile cost + queries (first 1M queries/month are free).
func (h *TrafficManagerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Build lookup request for Traffic Manager pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Traffic Manager",
		SKU:      "Profile",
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
		// Traffic Manager has minimal fixed costs, most costs are usage-based (queries).
		details := fmt.Sprintf("Traffic Manager - Location: %s. Base cost only - queries require usage-based modeling. First 1M queries/month are free. Provide a usage profile with --usage-profile or --usage-file", location)
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	details := fmt.Sprintf("Traffic Manager - Location: %s. Base cost only - queries require usage-based modeling. First 1M queries/month are free. Provide a usage profile with --usage-profile or --usage-file", location)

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
func (h *TrafficManagerHandler) extractLocation(resourceConfig map[string]interface{}) string {
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}
	return ""
}

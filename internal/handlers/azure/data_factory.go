// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// DataFactoryHandler handles cost estimation for Azure Data Factory.
// Data Factory is primarily usage-based with per-activity-run pricing.
type DataFactoryHandler struct {
	*handlers.BaseHandler
}

// NewDataFactoryHandler creates a new Data Factory handler.
func NewDataFactoryHandler() *DataFactoryHandler {
	return &DataFactoryHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_data_factory",
			[]string{"location"},
		),
	}
}

// UsageCostKeys returns the usage cost keys for Data Factory.
// Data Factory supports activity_runs as a usage-based cost component.
func (h *DataFactoryHandler) UsageCostKeys() []string {
	return []string{"activity_runs"}
}

// EstimateCost estimates the monthly cost for an Azure Data Factory.
// Data Factory costs are primarily usage-based (per-activity-run).
// The base service itself has minimal fixed costs.
func (h *DataFactoryHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Build lookup request.
	// Azure Data Factory pricing uses service="Data Factory", SKU="Activity", Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Data Factory",
		SKU:      "Activity",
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
		// Data Factory is primarily usage-based, so return a placeholder.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Data Factory: Location %s. Cost is primarily usage-based (per-activity-run). Use --usage-profile with activity_runs for accurate estimation.", location),
		}, nil
	}

	// If pricing is found, calculate monthly cost.
	// Note: This is typically per-activity-run pricing, so base cost is minimal.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Data Factory: Location %s. Base service cost. Additional costs apply per activity run (usage-based). Use --usage-profile with activity_runs for accurate estimation.", location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *DataFactoryHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *DataFactoryHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	return calculateMonthlyCost(amount, unit)
}

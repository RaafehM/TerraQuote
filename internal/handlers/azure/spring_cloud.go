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

// SpringCloudHandler handles cost estimation for Azure Spring Cloud Services.
// Spring Cloud has tier-based pricing (Basic, Standard, Enterprise) with per-app-instance costs.
type SpringCloudHandler struct {
	*handlers.BaseHandler
}

// NewSpringCloudHandler creates a new Spring Cloud Service handler.
func NewSpringCloudHandler() *SpringCloudHandler {
	return &SpringCloudHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_spring_cloud_service",
			[]string{"sku_name", "location"},
		),
	}
}

// UsageCostKeys returns the usage cost keys for Spring Cloud.
// Spring Cloud supports app_instances as a usage-based cost component.
func (h *SpringCloudHandler) UsageCostKeys() []string {
	return []string{"app_instances"}
}

// EstimateCost estimates the monthly cost for an Azure Spring Cloud Service.
// The cost is determined by the SKU tier and number of app instances.
func (h *SpringCloudHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU name.
	skuName, ok := getStringValue(resourceConfig, "sku_name")
	if !ok || skuName == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: sku_name",
		}, nil
	}

	// Normalize SKU name (Basic, Standard, Enterprise).
	skuName = cases.Title(language.English).String(strings.ToLower(skuName))

	// Build lookup request.
	// Azure Spring Cloud pricing uses service="Azure Spring Cloud", SKU=skuName, Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Azure Spring Cloud",
		SKU:      skuName,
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
			Details:    fmt.Sprintf("pricing not found for Spring Cloud SKU %s in location %s", skuName, location),
		}, nil
	}

	// Calculate monthly cost for the base service.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Spring Cloud Service: SKU %s, Location: %s. Base service cost. Additional costs apply per app instance (usage-based).", skuName, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *SpringCloudHandler) extractLocation(resourceConfig map[string]interface{}) string {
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
func (h *SpringCloudHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	return calculateMonthlyCost(amount, unit)
}

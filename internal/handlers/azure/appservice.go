// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// AppServicePlanHandler handles cost estimation for Azure App Service Plans.
// The App Service Plan determines the pricing tier for App Services.
type AppServicePlanHandler struct {
	*handlers.BaseHandler
}

// NewAppServicePlanHandler creates a new App Service Plan handler.
func NewAppServicePlanHandler() *AppServicePlanHandler {
	return &AppServicePlanHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_app_service_plan",
			[]string{"sku", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure App Service Plan.
// The cost is determined by the SKU tier and size.
func (h *AppServicePlanHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU tier and size.
	tier, size := h.extractSKU(resourceConfig)
	if tier == "" || size == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required SKU configuration (tier and size)",
		}, nil
	}

	// Build SKU string for lookup: {tier}-{size}
	sku := fmt.Sprintf("%s-%s", tier, size)

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "appservice",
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
			Details:    fmt.Sprintf("pricing not found for App Service Plan SKU %s in location %s", sku, location),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("App Service Plan: %s, Location: %s", sku, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// AppServiceHandler handles cost estimation for Azure App Services.
// App Services reference an App Service Plan which determines the pricing.
type AppServiceHandler struct {
	*handlers.BaseHandler
}

// NewAppServiceHandler creates a new App Service handler.
func NewAppServiceHandler() *AppServiceHandler {
	return &AppServiceHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_app_service",
			[]string{"app_service_plan_id", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure App Service.
// The cost is determined by the referenced App Service Plan.
// For MVP, we return a placeholder since we'd need to resolve the plan reference.
func (h *AppServiceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Check if app_service_plan_id is present.
	planID, ok := getStringValue(resourceConfig, "app_service_plan_id")
	if !ok || planID == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing app_service_plan_id - cannot determine pricing without plan reference",
		}, nil
	}

	// For MVP, we note that the cost depends on the App Service Plan.
	// In a full implementation, we would resolve the plan reference and look up its pricing.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     lookup.SourceUnknown,
		Details:    fmt.Sprintf("App Service cost depends on App Service Plan (%s). Estimate the plan separately.", planID),
	}, nil
}

// extractSKU extracts the tier and size from the SKU block.
func (h *AppServicePlanHandler) extractSKU(resourceConfig map[string]interface{}) (tier, size string) {
	// Try sku block.
	if sku, ok := resourceConfig["sku"].(map[string]interface{}); ok {
		if tierVal, ok := getStringValue(sku, "tier"); ok {
			tier = tierVal
		}
		if sizeVal, ok := getStringValue(sku, "size"); ok {
			size = sizeVal
		}
	}

	// Normalize tier (Standard, Premium, Free, etc.)
	if tier != "" {
		tier = strings.Title(strings.ToLower(tier))
	}

	return tier, size
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *AppServicePlanHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// extractLocation extracts the Azure location from the resource configuration.
func (h *AppServiceHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *AppServicePlanHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing.
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730 // Convert hourly to monthly
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle per-second pricing.
	if (strings.Contains(unit, "sec") || strings.Contains(unit, "second")) && !strings.Contains(unit, "request") {
		return amount * 2592000
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}

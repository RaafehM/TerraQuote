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

// LogicAppHandler handles cost estimation for Azure Logic Apps.
// Logic Apps have Consumption (pay-per-action) and Standard (fixed) pricing.
type LogicAppHandler struct {
	*handlers.BaseHandler
}

// NewLogicAppHandler creates a new Logic App handler.
func NewLogicAppHandler() *LogicAppHandler {
	return &LogicAppHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_logic_app_workflow",
			[]string{"location", "sku_name"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Logic App.
// The cost depends on the SKU:
// - Consumption: Pay-per-action execution (usage-based)
// - Standard: Fixed monthly price
func (h *LogicAppHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU name.
	skuName, ok := getStringValue(resourceConfig, "sku_name")
	if !ok || skuName == "" {
		// Default to Consumption if SKU not specified.
		skuName = "Consumption"
	}

	// Normalize SKU name.
	skuName = cases.Title(language.English).String(strings.ToLower(skuName))

	// Consumption plan is usage-based.
	if skuName == "Consumption" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "Consumption Plan: cost depends on actions executed (usage-based). Use --usage-profile for accurate estimation.",
		}, nil
	}

	// Standard plan has fixed pricing.
	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "logic-apps",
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
			Details:    fmt.Sprintf("pricing not found for Logic App SKU %s in location %s", skuName, location),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Logic App: %s, Location: %s", skuName, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *LogicAppHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

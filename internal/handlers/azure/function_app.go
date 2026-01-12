// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// FunctionAppHandler handles cost estimation for Azure Function Apps.
// Function Apps can use Consumption Plan (pay-per-execution) or App Service Plan (fixed cost).
type FunctionAppHandler struct {
	*handlers.BaseHandler
}

// NewFunctionAppHandler creates a new Function App handler.
func NewFunctionAppHandler() *FunctionAppHandler {
	return &FunctionAppHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_function_app",
			[]string{"app_service_plan_id", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Function App.
// The cost depends on the plan type:
// - Consumption Plan: Pay-per-execution (usage-based)
// - App Service Plan: Cost from the referenced plan
func (h *FunctionAppHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract app_service_plan_id to determine plan type.
	planID, ok := getStringValue(resourceConfig, "app_service_plan_id")
	if !ok || planID == "" {
		// No plan ID means Consumption Plan (default for Function Apps).
		// Consumption Plan is usage-based, so we return a placeholder.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "Consumption Plan: cost depends on executions and execution time (usage-based). Use --usage-profile for accurate estimation.",
		}, nil
	}

	// If plan ID is present, the Function App uses an App Service Plan.
	// The cost comes from the plan itself, not the Function App.
	// For MVP, we note that the cost depends on the App Service Plan.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     lookup.SourceUnknown,
		Details:    fmt.Sprintf("App Service Plan: cost depends on App Service Plan (%s). Estimate the plan separately.", planID),
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *FunctionAppHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

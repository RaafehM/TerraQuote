// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// WindowsWebAppHandler handles cost estimation for Azure Windows Web Apps.
// Windows Web Apps reference an App Service Plan which determines the pricing.
type WindowsWebAppHandler struct {
	*handlers.BaseHandler
}

// NewWindowsWebAppHandler creates a new Windows Web App handler.
func NewWindowsWebAppHandler() *WindowsWebAppHandler {
	return &WindowsWebAppHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_windows_web_app",
			[]string{"app_service_plan_id", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Windows Web App.
// The cost is determined by the referenced App Service Plan.
// For MVP, we return a placeholder since we'd need to resolve the plan reference.
func (h *WindowsWebAppHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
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

	// The cost depends on the App Service Plan.
	// In a full implementation, we would resolve the plan reference and look up its pricing.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     lookup.SourceUnknown,
		Details:    fmt.Sprintf("Windows Web App cost depends on App Service Plan (%s). Estimate the plan separately.", planID),
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *WindowsWebAppHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

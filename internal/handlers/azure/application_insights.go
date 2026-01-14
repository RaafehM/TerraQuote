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

// ApplicationInsightsHandler handles cost estimation for Azure Application Insights.
// Application Insights pricing is primarily based on data ingestion.
// The first 5 GB ingestion per month is free.
type ApplicationInsightsHandler struct {
	*handlers.BaseHandler
}

// NewApplicationInsightsHandler creates a new Application Insights handler.
func NewApplicationInsightsHandler() *ApplicationInsightsHandler {
	return &ApplicationInsightsHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_application_insights",
			[]string{"application_type", "location"},
			[]string{"ingestion_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Application Insights resource.
// It extracts the application type and location from the resource configuration.
// Actual costs depend on data ingestion, which requires usage-based modeling.
func (h *ApplicationInsightsHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Extract application type (web, other).
	applicationType := h.extractApplicationType(resourceConfig)

	// Build lookup request for Azure Application Insights pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Application Insights",
		SKU:      "Ingestion",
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
		// Application Insights pricing not found - return unknown estimate.
		// Actual cost calculation requires usage data (ingestion).
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Azure Application Insights pricing requires usage-based modeling. Application Type: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file. Note: First 5 GB ingestion/month is free", applicationType, location),
		}, nil
	}

	// Return a placeholder estimate.
	// Actual cost calculation requires ingestion volume via usage profile.
	details := fmt.Sprintf("Azure Application Insights - Application Type: %s, Region: %s. Note: Actual costs depend on data ingestion (GB/month). First 5 GB ingestion/month is free. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", applicationType, location)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *ApplicationInsightsHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try provider config (nested structure).
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}

// extractApplicationType extracts the Application Insights application type from the resource configuration.
// Defaults to "other" if not specified.
func (h *ApplicationInsightsHandler) extractApplicationType(resourceConfig map[string]interface{}) string {
	if appType, ok := getStringValue(resourceConfig, "application_type"); ok && appType != "" {
		// Normalize application type.
		appType = strings.ToLower(strings.TrimSpace(appType))
		// Valid types: web, other
		if appType == "web" {
			return "web"
		}
		return "other"
	}

	// Default to "other".
	return "other"
}

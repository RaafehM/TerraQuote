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

// DatabricksHandler handles cost estimation for Azure Databricks Workspaces.
// Databricks uses DBU (Databricks Unit) pricing which is complex and usage-based.
type DatabricksHandler struct {
	*handlers.BaseHandler
}

// NewDatabricksHandler creates a new Databricks Workspace handler.
func NewDatabricksHandler() *DatabricksHandler {
	return &DatabricksHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_databricks_workspace",
			[]string{"sku", "location"},
		),
	}
}

// UsageCostKeys returns the usage cost keys for Databricks.
// Databricks supports dbus (Databricks Units) as a usage-based cost component.
func (h *DatabricksHandler) UsageCostKeys() []string {
	return []string{"dbus"}
}

// EstimateCost estimates the monthly cost for an Azure Databricks Workspace.
// Databricks pricing is based on SKU (standard, premium) and DBU consumption.
func (h *DatabricksHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU (standard, premium).
	sku, ok := getStringValue(resourceConfig, "sku")
	if !ok || sku == "" {
		sku = "standard" // Default SKU
	}

	// Normalize SKU name.
	sku = strings.ToLower(strings.TrimSpace(sku))

	// Build lookup request.
	// Azure Databricks pricing uses service="Azure Databricks", SKU=sku, Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Azure Databricks",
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
		// Databricks is primarily usage-based (DBU pricing), so return a placeholder.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Databricks Workspace: SKU %s, Location %s. Cost is primarily usage-based (DBU pricing). Use --usage-profile with dbus for accurate estimation.", sku, location),
		}, nil
	}

	// If pricing is found, calculate monthly cost.
	// Note: This is typically per-DBU pricing, so base cost is minimal.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Databricks Workspace: SKU %s, Location %s. Base service cost. Additional costs apply per DBU (usage-based). Use --usage-profile with dbus for accurate estimation.", sku, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *DatabricksHandler) extractLocation(resourceConfig map[string]interface{}) string {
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
func (h *DatabricksHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	return calculateMonthlyCost(amount, unit)
}

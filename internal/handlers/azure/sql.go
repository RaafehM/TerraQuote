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

// SQLDatabaseHandler handles cost estimation for Azure SQL Databases.
// This handler supports both azurerm_mssql_database and azurerm_sql_database resources.
type SQLDatabaseHandler struct {
	*handlers.BaseHandler
}

// NewMSSQLDatabaseHandler creates a new SQL Database handler for azurerm_mssql_database.
func NewMSSQLDatabaseHandler() *SQLDatabaseHandler {
	return &SQLDatabaseHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_mssql_database",
			[]string{"sku_name", "location"},
		),
	}
}

// NewSQLDatabaseHandler creates a new SQL Database handler for azurerm_sql_database (legacy).
func NewSQLDatabaseHandler() *SQLDatabaseHandler {
	return &SQLDatabaseHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_sql_database",
			[]string{"edition", "requested_service_objective_name", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure SQL Database.
// The cost is determined by the service tier (SKU name or edition + service objective).
func (h *SQLDatabaseHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract service tier.
	sku := h.extractServiceTier(resourceConfig)
	if sku == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required service tier configuration (sku_name or edition + requested_service_objective_name)",
		}, nil
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "sql",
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
			Details:    fmt.Sprintf("pricing not found for SQL Database tier %s in location %s", sku, location),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("SQL Database: %s, Location: %s", sku, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractServiceTier extracts the service tier from the database configuration.
// Tries sku_name first (for azurerm_mssql_database), then falls back to
// edition + requested_service_objective_name (for azurerm_sql_database).
func (h *SQLDatabaseHandler) extractServiceTier(resourceConfig map[string]interface{}) string {
	resourceType := h.ResourceType()

	// For azurerm_mssql_database, try sku_name first.
	if resourceType == "azurerm_mssql_database" {
		if skuName, ok := getStringValue(resourceConfig, "sku_name"); ok && skuName != "" {
			return skuName
		}
	}

	// For azurerm_sql_database or as fallback, try edition + requested_service_objective_name.
	edition, editionOk := getStringValue(resourceConfig, "edition")
	serviceObjective, objectiveOk := getStringValue(resourceConfig, "requested_service_objective_name")

	if editionOk && objectiveOk && edition != "" && serviceObjective != "" {
		// Combine edition and service objective (e.g., "Standard S0", "Premium P1")
		return fmt.Sprintf("%s %s", edition, serviceObjective)
	}

	// If only edition is available, return it.
	if editionOk && edition != "" {
		return edition
	}

	return ""
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *SQLDatabaseHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try server_id to extract location from server (if available).
	// For MVP, we'll skip this complex resolution and just use default.
	// In a full implementation, we would resolve the server resource.

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *SQLDatabaseHandler) calculateMonthlyCost(amount float64, unit string) float64 {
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

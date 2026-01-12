// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strconv"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// PostgreSQLServerHandler handles cost estimation for Azure PostgreSQL Servers.
// PostgreSQL servers use SKU-based pricing (e.g., B_Gen5_2, GP_Gen5_4) with storage costs.
type PostgreSQLServerHandler struct {
	*handlers.BaseHandler
}

// NewPostgreSQLServerHandler creates a new PostgreSQL Server handler.
func NewPostgreSQLServerHandler() *PostgreSQLServerHandler {
	return &PostgreSQLServerHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_postgresql_server",
			[]string{"sku_name", "location"},
			[]string{"storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure PostgreSQL Server.
// The cost is determined by the SKU name and storage size.
func (h *PostgreSQLServerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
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

	// Build lookup request for PostgreSQL instance pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "postgresql",
		SKU:      skuName,
		Region:   location,
	}

	// Look up instance pricing.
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
			Details:    fmt.Sprintf("pricing not found for PostgreSQL SKU %s in location %s", skuName, location),
		}, nil
	}

	// Calculate instance cost.
	instanceCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Storage cost is usage-based and requires a usage profile.
	// For now, return instance cost only.
	details := fmt.Sprintf("PostgreSQL Server - SKU: %s, Location: %s. Instance cost only - storage costs require usage-based modeling (storage_gb). Provide a usage profile with --usage-profile or --usage-file", skuName, location)

	confidence := handlers.ConfidenceEstimate
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	return &handlers.Estimate{
		Cost:       instanceCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *PostgreSQLServerHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// extractStorageSize extracts the storage size in GB from the resource configuration.
func (h *PostgreSQLServerHandler) extractStorageSize(resourceConfig map[string]interface{}) (int, bool) {
	// Try storage_mb attribute.
	if storageMB, ok := getIntValue(resourceConfig, "storage_mb"); ok && storageMB > 0 {
		// Convert MB to GB.
		return storageMB / 1024, true
	}

	// Try storage_profile.storage_mb.
	if storageProfile, ok := resourceConfig["storage_profile"].(map[string]interface{}); ok {
		if storageMB, ok := getIntValue(storageProfile, "storage_mb"); ok && storageMB > 0 {
			return storageMB / 1024, true
		}
	}

	// Try as string.
	if storageMBStr, ok := getStringValue(resourceConfig, "storage_mb"); ok && storageMBStr != "" {
		if storageMB, err := strconv.Atoi(storageMBStr); err == nil && storageMB > 0 {
			return storageMB / 1024, true
		}
	}

	return 0, false
}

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

// StorageTableHandler handles cost estimation for Azure Storage Tables.
// Storage tables are part of a storage account and their costs depend on the account tier,
// storage usage, and operations.
type StorageTableHandler struct {
	*handlers.BaseHandler
}

// NewStorageTableHandler creates a new Azure Storage Table handler.
func NewStorageTableHandler() *StorageTableHandler {
	return &StorageTableHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_storage_table",
			[]string{"storage_account_name", "location"},
			[]string{"storage_gb", "operations"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Storage Table.
// The cost is determined by the storage account tier, storage usage, and operations.
// Both storage and operations are usage-based and require a usage profile.
func (h *StorageTableHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Extract storage account name.
	storageAccountName, _ := getStringValue(resourceConfig, "storage_account_name")

	// Extract account tier (Standard or Premium).
	accountTier := h.extractAccountTier(resourceConfig)

	// Build lookup request for Azure Table Storage pricing.
	// Azure Table Storage pricing uses service="storage", SKU="Table", Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "storage",
		SKU:      "Table",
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
		// Azure Table Storage pricing not found - return unknown estimate.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Azure Storage Table pricing requires usage-based modeling. Account: %s, Tier: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file", storageAccountName, accountTier, location),
		}, nil
	}

	// Return a placeholder estimate noting that actual costs depend on storage usage and operations.
	details := fmt.Sprintf("Azure Storage Table - Account: %s, Tier: %s, Region: %s. Note: Actual costs depend on storage size (storage_gb) and operations. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", storageAccountName, accountTier, location)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *StorageTableHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// extractAccountTier extracts the Azure Storage account tier from the resource configuration.
// Defaults to "Standard" if not specified.
func (h *StorageTableHandler) extractAccountTier(resourceConfig map[string]interface{}) string {
	if tier, ok := getStringValue(resourceConfig, "account_tier"); ok && tier != "" {
		tier = strings.ToLower(tier)
		if tier == "premium" {
			return "Premium"
		}
		return "Standard"
	}

	// Default to Standard.
	return "Standard"
}

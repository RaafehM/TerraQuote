// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// StorageShareHandler handles cost estimation for Azure Storage Shares (File Storage).
// Storage shares are part of a storage account and their costs depend on the account tier,
// share quota (size), storage usage, and operations.
type StorageShareHandler struct {
	*handlers.BaseHandler
}

// NewStorageShareHandler creates a new Azure Storage Share handler.
func NewStorageShareHandler() *StorageShareHandler {
	return &StorageShareHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_storage_share",
			[]string{"storage_account_name", "location"},
			[]string{"storage_gb", "operations"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Storage Share.
// The cost is determined by the storage account tier, share quota, storage usage, and operations.
// Both storage and operations are usage-based and require a usage profile.
func (h *StorageShareHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Extract storage account name.
	storageAccountName, _ := getStringValue(resourceConfig, "storage_account_name")

	// Extract account tier (Standard or Premium).
	accountTier := h.extractAccountTier(resourceConfig)

	// Extract quota (share size in GB) if available.
	quotaGB := 0
	if quota, ok := getIntValue(resourceConfig, "quota"); ok && quota > 0 {
		quotaGB = quota
	} else if quotaStr, ok := getStringValue(resourceConfig, "quota"); ok && quotaStr != "" {
		if q, err := strconv.Atoi(quotaStr); err == nil && q > 0 {
			quotaGB = q
		}
	}

	// Build lookup request for Azure File Storage pricing.
	// Azure File Storage pricing uses service="storage", SKU="Files", Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "storage",
		SKU:      "Files",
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
		// Azure File Storage pricing not found - return unknown estimate.
		quotaInfo := ""
		if quotaGB > 0 {
			quotaInfo = fmt.Sprintf(", Quota: %d GB", quotaGB)
		}
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Azure Storage Share pricing requires usage-based modeling. Account: %s, Tier: %s, Region: %s%s. Provide a usage profile with --usage-profile or --usage-file", storageAccountName, accountTier, location, quotaInfo),
		}, nil
	}

	// Return a placeholder estimate noting that actual costs depend on storage usage and operations.
	quotaInfo := ""
	if quotaGB > 0 {
		quotaInfo = fmt.Sprintf(", Quota: %d GB", quotaGB)
	}
	details := fmt.Sprintf("Azure Storage Share - Account: %s, Tier: %s, Region: %s%s. Note: Actual costs depend on storage size (storage_gb) and operations. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", storageAccountName, accountTier, location, quotaInfo)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *StorageShareHandler) extractLocation(resourceConfig map[string]interface{}) string {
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
func (h *StorageShareHandler) extractAccountTier(resourceConfig map[string]interface{}) string {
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

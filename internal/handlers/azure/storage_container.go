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

// StorageContainerHandler handles cost estimation for Azure Storage Containers (Blob Storage).
// Storage containers are part of a storage account and their costs depend on the account tier,
// replication type, and storage usage.
type StorageContainerHandler struct {
	*handlers.BaseHandler
}

// NewStorageContainerHandler creates a new Azure Storage Container handler.
func NewStorageContainerHandler() *StorageContainerHandler {
	return &StorageContainerHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_storage_container",
			[]string{"storage_account_name", "location"},
			[]string{"storage_gb", "operations"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Storage Container.
// The cost is determined by the storage account tier, replication type, and storage usage.
// Operations are usage-based and require a usage profile.
func (h *StorageContainerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Extract storage account name to determine tier and replication.
	// In practice, we'd need to resolve the storage account reference to get tier/replication.
	// For MVP, we'll use defaults or extract from resource config if available.
	storageAccountName, _ := getStringValue(resourceConfig, "storage_account_name")

	// Extract account tier (Standard or Premium) - may be in storage account reference.
	accountTier := h.extractAccountTier(resourceConfig)

	// Extract replication type (LRS, GRS, RAGRS, ZRS).
	replicationType := h.extractReplicationType(resourceConfig)

	// Build lookup request for Azure Storage pricing.
	// Azure Storage pricing uses service="storage", SKU=accountTier-replicationType, Region=location.
	sku := fmt.Sprintf("%s-%s", accountTier, replicationType)
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "storage",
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
		// Azure Storage pricing not found - return unknown estimate.
		// Storage costs require usage-based modeling (storage_gb).
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Azure Storage Container pricing requires usage-based modeling. Account: %s, Tier: %s, Replication: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file", storageAccountName, accountTier, replicationType, location),
		}, nil
	}

	// Return a placeholder estimate noting that actual costs depend on storage usage.
	details := fmt.Sprintf("Azure Storage Container - Account: %s, Tier: %s, Replication: %s, Region: %s. Note: Actual costs depend on storage size (storage_gb) and operations. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", storageAccountName, accountTier, replicationType, location)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *StorageContainerHandler) extractLocation(resourceConfig map[string]interface{}) string {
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
func (h *StorageContainerHandler) extractAccountTier(resourceConfig map[string]interface{}) string {
	// Try to extract from storage account reference or direct attribute.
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

// extractReplicationType extracts the Azure Storage replication type from the resource configuration.
// Defaults to "LRS" (Locally Redundant Storage) if not specified.
func (h *StorageContainerHandler) extractReplicationType(resourceConfig map[string]interface{}) string {
	if replication, ok := getStringValue(resourceConfig, "account_replication_type"); ok && replication != "" {
		// Normalize replication type.
		replication = strings.ToUpper(replication)
		// Valid types: LRS, GRS, RAGRS, ZRS
		validTypes := map[string]bool{
			"LRS":   true,
			"GRS":   true,
			"RAGRS": true,
			"ZRS":   true,
		}
		if validTypes[replication] {
			return replication
		}
	}

	// Default to LRS.
	return "LRS"
}

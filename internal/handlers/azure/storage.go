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

// StorageHandler handles cost estimation for Azure Storage Accounts.
// For MVP, this provides simplified storage cost estimation.
type StorageHandler struct {
	*handlers.BaseHandler
}

// NewStorageHandler creates a new Azure Storage handler.
func NewStorageHandler() *StorageHandler {
	return &StorageHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_storage_account",
			[]string{"account_tier", "account_replication_type", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Storage Account.
// For MVP, this provides a simplified estimate based on account tier, replication type, and region.
// More detailed estimation (storage size, transactions, data transfer) will be added in future phases.
func (h *StorageHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Extract account tier (Standard or Premium).
	accountTier := h.extractAccountTier(resourceConfig)

	// Extract replication type (LRS, GRS, RAGRS, ZRS).
	replicationType := h.extractReplicationType(resourceConfig)

	// For MVP, we estimate based on account tier, replication type, and region.
	// Actual storage costs depend on usage (GB stored, transactions, data transfer).
	// which requires usage-based modeling (Phase 1.4)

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
		// In MVP, we can't estimate without usage data anyway.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Azure Storage pricing requires usage-based modeling. Tier: %s, Replication: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file", accountTier, replicationType, location),
		}, nil
	}

	// Return a placeholder estimate.
	// Actual cost calculation requires storage size and transaction volume via usage profile.
	details := fmt.Sprintf("Azure Storage Account - Tier: %s, Replication: %s, Region: %s. Note: Actual costs depend on storage size and transactions. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", accountTier, replicationType, location)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *StorageHandler) extractLocation(resourceConfig map[string]interface{}) string {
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
func (h *StorageHandler) extractAccountTier(resourceConfig map[string]interface{}) string {
	if tier, ok := getStringValue(resourceConfig, "account_tier"); ok && tier != "" {
		// Normalize to Standard or Premium.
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
func (h *StorageHandler) extractReplicationType(resourceConfig map[string]interface{}) string {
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

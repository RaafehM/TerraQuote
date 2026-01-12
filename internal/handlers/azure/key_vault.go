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

// KeyVaultHandler handles cost estimation for Azure Key Vault.
// Key Vault has Standard (free for first 10K operations) and Premium tiers.
// Costs include vault instance cost, operations, and secrets storage.
type KeyVaultHandler struct {
	*handlers.BaseHandler
}

// NewKeyVaultHandler creates a new Azure Key Vault handler.
func NewKeyVaultHandler() *KeyVaultHandler {
	return &KeyVaultHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_key_vault",
			[]string{"sku_name", "location"},
			[]string{"operations", "secrets_stored"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Key Vault.
// It extracts the SKU name and location from the resource configuration
// and looks up pricing from the lookup engine.
func (h *KeyVaultHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract SKU name (standard or premium).
	skuName, ok := getStringValue(resourceConfig, "sku_name")
	if !ok || skuName == "" {
		// Default to Standard if not specified.
		skuName = "standard"
	}
	skuName = strings.ToLower(skuName)

	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		// Default to eastus if location cannot be determined.
		location = "eastus"
	}

	// Build lookup request for Azure Key Vault pricing.
	// Azure Key Vault pricing uses service="key-vault", SKU=skuName, Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "key-vault",
		SKU:      skuName,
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
		// Key Vault pricing not found - return unknown estimate.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for Key Vault SKU %s in region %s", skuName, location),
		}, nil
	}

	// Calculate monthly cost based on unit.
	// Key Vault has instance cost (vault price per month) plus usage-based costs.
	vaultMonthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Note: Operations and secrets storage costs are usage-based and require usage profile.
	// The base vault cost is included here, but operations and secrets costs need usage data.
	details := fmt.Sprintf("Key Vault - SKU: %s, Region: %s. Base vault cost included. Operations and secrets storage costs require usage profile with 'operations' and 'secrets_stored' keys", skuName, location)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	return &handlers.Estimate{
		Cost:       vaultMonthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
// It checks multiple possible locations: location, provider config.
func (h *KeyVaultHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
// Handles different unit types: "1 Hour" (hourly), "1 Month" (monthly), etc.
func (h *KeyVaultHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	return calculateMonthlyCost(amount, unit)
}

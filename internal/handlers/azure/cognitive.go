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

// CognitiveAccountHandler handles cost estimation for Azure Cognitive Services Account.
// Cognitive Services pricing is primarily based on transactions/API calls.
// Many services have free tiers (F0) with limited transactions.
type CognitiveAccountHandler struct {
	*handlers.BaseHandler
}

// NewCognitiveAccountHandler creates a new Cognitive Services Account handler.
func NewCognitiveAccountHandler() *CognitiveAccountHandler {
	return &CognitiveAccountHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_cognitive_account",
			[]string{"kind", "sku_name", "location"},
			[]string{"transactions"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Cognitive Services Account.
// It extracts the kind, SKU name, and location from the resource configuration.
// Actual costs depend on transaction volume, which requires usage-based modeling.
func (h *CognitiveAccountHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Extract kind (ComputerVision, TextAnalytics, etc.).
	kind := h.extractKind(resourceConfig)

	// Extract SKU name (F0, S0, S1, etc.).
	skuName := h.extractSKUName(resourceConfig)

	// Build SKU for lookup: kind-sku_name (e.g., "ComputerVision-S0").
	sku := fmt.Sprintf("%s-%s", kind, skuName)

	// Build lookup request for Azure Cognitive Services pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Cognitive Services",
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
		// Cognitive Services pricing not found - return unknown estimate.
		// Actual cost calculation requires usage data (transactions).
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Azure Cognitive Services pricing requires usage-based modeling. Kind: %s, SKU: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file. Note: Many services have free tiers (F0) with limited transactions", kind, skuName, location),
		}, nil
	}

	// Return a placeholder estimate.
	// Actual cost calculation requires transaction volume via usage profile.
	details := fmt.Sprintf("Azure Cognitive Services Account - Kind: %s, SKU: %s, Region: %s. Note: Actual costs depend on transaction volume. Many services have free tiers (F0) with limited transactions. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", kind, skuName, location)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *CognitiveAccountHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// extractKind extracts the Cognitive Services kind from the resource configuration.
// Defaults to "ComputerVision" if not specified.
func (h *CognitiveAccountHandler) extractKind(resourceConfig map[string]interface{}) string {
	if kind, ok := getStringValue(resourceConfig, "kind"); ok && kind != "" {
		// Normalize kind values.
		kindTrimmed := strings.TrimSpace(kind)
		// Common kinds: ComputerVision, TextAnalytics, Face, Speech, etc.
		// Return as-is (Azure uses PascalCase for kinds).
		return kindTrimmed
	}

	// Default to ComputerVision (common service).
	return "ComputerVision"
}

// extractSKUName extracts the Cognitive Services SKU name from the resource configuration.
// Defaults to "S0" if not specified.
func (h *CognitiveAccountHandler) extractSKUName(resourceConfig map[string]interface{}) string {
	if skuName, ok := getStringValue(resourceConfig, "sku_name"); ok && skuName != "" {
		// Normalize SKU name values.
		skuNameTrimmed := strings.TrimSpace(skuName)
		// Valid SKUs: F0 (free), S0, S1, S2, S3, S4, etc.
		// Return as-is (Azure uses these exact values).
		return skuNameTrimmed
	}

	// Default to S0 (standard tier).
	return "S0"
}

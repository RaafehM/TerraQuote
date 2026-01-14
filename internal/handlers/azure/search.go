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

// SearchServiceHandler handles cost estimation for Azure Search Service.
// Search Service pricing is based on search units (SU) and storage.
// Pricing varies by SKU (free, basic, standard, standard2, standard3, storage_optimized_l1, storage_optimized_l2).
type SearchServiceHandler struct {
	*handlers.BaseHandler
}

// NewSearchServiceHandler creates a new Search Service handler.
func NewSearchServiceHandler() *SearchServiceHandler {
	return &SearchServiceHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_search_service",
			[]string{"sku", "location"},
			[]string{"search_units", "storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Search Service.
// It extracts the SKU and location from the resource configuration.
// Actual costs depend on search units and storage, which require usage-based modeling.
func (h *SearchServiceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Extract SKU (free, basic, standard, standard2, standard3, storage_optimized_l1, storage_optimized_l2).
	sku := h.extractSKU(resourceConfig)

	// Build lookup request for Azure Search Service pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Search",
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
		// Search Service pricing not found - return unknown estimate.
		// Actual cost calculation requires usage data (search units and storage).
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Azure Search Service pricing requires usage-based modeling. SKU: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file. Note: Costs include search units (SU) and storage", sku, location),
		}, nil
	}

	// Return a placeholder estimate.
	// Actual cost calculation requires search units and storage volume via usage profile.
	details := fmt.Sprintf("Azure Search Service - SKU: %s, Region: %s. Note: Actual costs depend on search units (SU) and storage (GB). Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", sku, location)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *SearchServiceHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// extractSKU extracts the Search Service SKU from the resource configuration.
// Defaults to "standard" if not specified.
func (h *SearchServiceHandler) extractSKU(resourceConfig map[string]interface{}) string {
	if sku, ok := getStringValue(resourceConfig, "sku"); ok && sku != "" {
		// Normalize SKU values.
		skuLower := strings.ToLower(strings.TrimSpace(sku))
		// Valid SKUs: free, basic, standard, standard2, standard3, storage_optimized_l1, storage_optimized_l2
		validSKUs := map[string]string{
			"free":                 "free",
			"basic":                "basic",
			"standard":             "standard",
			"standard2":            "standard2",
			"standard3":            "standard3",
			"storage_optimized_l1": "storage_optimized_l1",
			"storage_optimized_l2": "storage_optimized_l2",
		}
		if normalized, ok := validSKUs[skuLower]; ok {
			return normalized
		}
		// Return original (trimmed) if not in map (might be a custom SKU).
		return strings.TrimSpace(sku)
	}

	// Default to standard (most common SKU).
	return "standard"
}

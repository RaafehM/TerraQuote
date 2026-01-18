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

// LogAnalyticsHandler handles cost estimation for Azure Log Analytics Workspace.
// Log Analytics pricing is based on ingestion (data ingested) and storage (data retained).
// The first 5 GB ingestion per month is free.
type LogAnalyticsHandler struct {
	*handlers.BaseHandler
}

// NewLogAnalyticsHandler creates a new Log Analytics Workspace handler.
func NewLogAnalyticsHandler() *LogAnalyticsHandler {
	return &LogAnalyticsHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_log_analytics_workspace",
			[]string{"sku", "location"},
			[]string{"ingestion_gb", "storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Log Analytics Workspace.
// It extracts the SKU and location from the resource configuration.
// Actual costs depend on data ingestion and storage, which require usage-based modeling.
func (h *LogAnalyticsHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Extract SKU (PerGB2018, CapacityReservation, etc.).
	sku := h.extractSKU(resourceConfig)

	// Build lookup request for Azure Log Analytics pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Log Analytics",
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
		// Log Analytics pricing not found - return unknown estimate.
		// Actual cost calculation requires usage data (ingestion and storage).
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Azure Log Analytics pricing requires usage-based modeling. SKU: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file. Note: First 5 GB ingestion/month is free", sku, location),
		}, nil
	}

	// Return a placeholder estimate.
	// Actual cost calculation requires ingestion and storage volume via usage profile.
	details := fmt.Sprintf("Azure Log Analytics Workspace - SKU: %s, Region: %s. Note: Actual costs depend on data ingestion (GB/month) and storage (GB retained). First 5 GB ingestion/month is free. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", sku, location)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *LogAnalyticsHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// extractSKU extracts the Log Analytics SKU from the resource configuration.
// Defaults to "PerGB2018" if not specified.
func (h *LogAnalyticsHandler) extractSKU(resourceConfig map[string]interface{}) string {
	if sku, ok := getStringValue(resourceConfig, "sku"); ok && sku != "" {
		// Normalize SKU values.
		skuLower := strings.ToLower(strings.TrimSpace(sku))
		// Valid SKUs: PerGB2018, CapacityReservation, Free, PerNode
		validSKUs := map[string]string{
			"pergb2018":           "PerGB2018",
			"capacityreservation": "CapacityReservation",
			"free":                "Free",
			"pernode":             "PerNode",
		}
		if normalized, ok := validSKUs[skuLower]; ok {
			return normalized
		}
		// Return original (trimmed) if not in map (might be a custom SKU).
		return strings.TrimSpace(sku)
	}

	// Default to PerGB2018 (most common SKU).
	return "PerGB2018"
}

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

// ContainerRegistryHandler handles cost estimation for Azure Container Registry.
// Container Registry has tier-based pricing (Basic, Standard, Premium) plus storage and operations costs.
type ContainerRegistryHandler struct {
	*handlers.BaseHandler
}

// NewContainerRegistryHandler creates a new Container Registry handler.
func NewContainerRegistryHandler() *ContainerRegistryHandler {
	return &ContainerRegistryHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_container_registry",
			[]string{"sku", "location"},
			[]string{"storage_gb", "operations"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Container Registry.
// It extracts the SKU (Basic, Standard, Premium) and location from the resource configuration
// and looks up pricing from the lookup engine.
func (h *ContainerRegistryHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		// Default to eastus if location cannot be determined.
		location = "eastus"
	}

	// Extract SKU (Basic, Standard, Premium).
	sku := h.extractSKU(resourceConfig)

	// Build lookup request for Container Registry pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "container-registry",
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

	// Calculate base monthly cost for the registry tier.
	var baseCost float64
	if result.Found {
		baseCost = calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
	} else {
		// Use default estimates if pricing not found.
		// Basic: ~$5/month, Standard: ~$20/month, Premium: ~$50/month
		switch strings.ToLower(sku) {
		case "basic":
			baseCost = 5.0
		case "standard":
			baseCost = 20.0
		case "premium":
			baseCost = 50.0
		default:
			baseCost = 20.0 // Default to Standard pricing
		}
	}

	// Note: Storage and operations costs are usage-based and require usage profiles.
	// For now, we return the base cost with a note about usage-based costs.
	confidence := handlers.ConfidenceExact
	if !result.Found {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Container Registry - SKU: %s, Location: %s. Note: Additional costs for storage and operations require usage profile with 'storage_gb' and 'operations' keys", sku, location)

	return &handlers.Estimate{
		Cost:       baseCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *ContainerRegistryHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// extractSKU extracts the Container Registry SKU from the resource configuration.
// Defaults to "Standard" if not specified.
func (h *ContainerRegistryHandler) extractSKU(resourceConfig map[string]interface{}) string {
	if sku, ok := getStringValue(resourceConfig, "sku"); ok && sku != "" {
		// Normalize SKU to Basic, Standard, or Premium.
		sku = strings.ToLower(sku)
		switch sku {
		case "basic":
			return "Basic"
		case "standard":
			return "Standard"
		case "premium":
			return "Premium"
		default:
			return "Standard"
		}
	}

	// Default to Standard.
	return "Standard"
}

// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ApplicationGatewayHandler handles cost estimation for Azure Application Gateways.
// Application Gateways have complex pricing based on SKU name, instance count, and capacity units.
type ApplicationGatewayHandler struct {
	*handlers.BaseHandler
}

// NewApplicationGatewayHandler creates a new Application Gateway handler.
func NewApplicationGatewayHandler() *ApplicationGatewayHandler {
	return &ApplicationGatewayHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_application_gateway",
			[]string{"sku.0.name", "location"},
			[]string{"capacity_units"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Application Gateway.
// Cost is based on SKU name, instance count (capacity), and capacity units.
func (h *ApplicationGatewayHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU name.
	skuName := h.extractSKUName(resourceConfig)
	if skuName == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: sku.name",
		}, nil
	}

	// Extract instance count (capacity).
	instanceCount := h.extractInstanceCount(resourceConfig)
	if instanceCount == 0 {
		instanceCount = 1 // Default to 1 instance
	}

	// Build lookup request for Application Gateway pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Application Gateway",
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
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for Application Gateway SKU %s in location %s", skuName, location),
		}, nil
	}

	// Calculate monthly cost: (gateway_price × instance_count × hours_per_month)
	baseMonthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
	monthlyCost := baseMonthlyCost * float64(instanceCount)

	details := fmt.Sprintf("Application Gateway - SKU: %s, Instances: %d, Location: %s. Base cost only - capacity units require usage-based modeling (capacity_units). Provide a usage profile with --usage-profile or --usage-file", skuName, instanceCount, location)

	confidence := handlers.ConfidenceEstimate
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *ApplicationGatewayHandler) extractLocation(resourceConfig map[string]interface{}) string {
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}
	return ""
}

// extractSKUName extracts the SKU name from the resource configuration.
// Supports nested structure: sku[0].name or sku.name
func (h *ApplicationGatewayHandler) extractSKUName(resourceConfig map[string]interface{}) string {
	// Try sku[0].name (array format)
	if skuArray, ok := resourceConfig["sku"].([]interface{}); ok && len(skuArray) > 0 {
		if skuMap, ok := skuArray[0].(map[string]interface{}); ok {
			if name, ok := getStringValue(skuMap, "name"); ok && name != "" {
				return name
			}
		}
	}

	// Try sku.name (object format)
	if skuMap, ok := resourceConfig["sku"].(map[string]interface{}); ok {
		if name, ok := getStringValue(skuMap, "name"); ok && name != "" {
			return name
		}
	}

	return ""
}

// extractInstanceCount extracts the instance count (capacity) from the resource configuration.
// Supports nested structure: sku[0].capacity or sku.capacity
func (h *ApplicationGatewayHandler) extractInstanceCount(resourceConfig map[string]interface{}) int {
	// Try sku[0].capacity (array format)
	if skuArray, ok := resourceConfig["sku"].([]interface{}); ok && len(skuArray) > 0 {
		if skuMap, ok := skuArray[0].(map[string]interface{}); ok {
			if capacity, ok := getIntValue(skuMap, "capacity"); ok && capacity > 0 {
				return capacity
			}
		}
	}

	// Try sku.capacity (object format)
	if skuMap, ok := resourceConfig["sku"].(map[string]interface{}); ok {
		if capacity, ok := getIntValue(skuMap, "capacity"); ok && capacity > 0 {
			return capacity
		}
	}

	return 0
}

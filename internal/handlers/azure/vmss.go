// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VMSSHandler handles cost estimation for Azure Virtual Machine Scale Sets.
type VMSSHandler struct {
	*handlers.BaseHandler
}

// NewVMSSHandler creates a new Azure VMSS handler.
func NewVMSSHandler() *VMSSHandler {
	return &VMSSHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_virtual_machine_scale_set",
			[]string{"sku", "location", "instances"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Virtual Machine Scale Set.
// It extracts the VM size from sku.name, instance count from sku.capacity, and location.
func (h *VMSSHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract SKU configuration.
	sku, ok := resourceConfig["sku"].(map[string]interface{})
	if !ok {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: sku",
		}, nil
	}

	// Extract VM size from sku.name.
	vmSize, ok := getStringValue(sku, "name")
	if !ok || vmSize == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: sku.name",
		}, nil
	}

	// Extract instance count from sku.capacity.
	instanceCount := 1 // Default to 1 if not specified
	if capacity, ok := getIntValue(sku, "capacity"); ok && capacity > 0 {
		instanceCount = capacity
	}

	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		// Default to eastus if location cannot be determined.
		location = "eastus"
	}

	// Build lookup request.
	// Azure VM pricing uses service="vm" (normalized), SKU=vmSize, Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "vm",
		SKU:      vmSize,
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
			Details:    fmt.Sprintf("pricing not found for VM size %s in region %s", vmSize, location),
		}, nil
	}

	// Calculate monthly cost per instance based on unit.
	monthlyCostPerInstance := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Total cost = cost per instance × instance count.
	totalMonthlyCost := monthlyCostPerInstance * float64(instanceCount)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("VM Size: %s, Instances: %d, Region: %s", vmSize, instanceCount, location)

	return &handlers.Estimate{
		Cost:       totalMonthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
// It checks multiple possible locations: location, provider config.
func (h *VMSSHandler) extractLocation(resourceConfig map[string]interface{}) string {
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
func (h *VMSSHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	return calculateMonthlyCost(amount, unit)
}

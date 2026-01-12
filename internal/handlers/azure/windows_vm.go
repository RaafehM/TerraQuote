// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// WindowsVMHandler handles cost estimation for Azure Windows Virtual Machines.
// Windows VMs include Windows license cost in the pricing.
type WindowsVMHandler struct {
	*handlers.BaseHandler
}

// NewWindowsVMHandler creates a new Azure Windows VM handler.
func NewWindowsVMHandler() *WindowsVMHandler {
	return &WindowsVMHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_windows_virtual_machine",
			[]string{"size", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Windows Virtual Machine.
// It extracts the VM size and location from the resource configuration.
// Windows license cost is included in the VM pricing from Azure.
func (h *WindowsVMHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract VM size.
	vmSize, ok := getStringValue(resourceConfig, "size")
	if !ok || vmSize == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: size",
		}, nil
	}

	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		// Default to eastus if location cannot be determined.
		location = "eastus"
	}

	// Build lookup request.
	// Azure VM pricing uses service="vm" (normalized), SKU=vmSize, Region=location.
	// Windows license is included in the VM price from Azure.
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

	// Calculate monthly cost based on unit.
	// Windows license is included in the VM price from Azure.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("VM Size: %s, Region: %s, OS: Windows (license included)", vmSize, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
// It checks multiple possible locations: location, provider config.
func (h *WindowsVMHandler) extractLocation(resourceConfig map[string]interface{}) string {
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
func (h *WindowsVMHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	return calculateMonthlyCost(amount, unit)
}

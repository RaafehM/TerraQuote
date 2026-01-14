// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VMHandler handles cost estimation for Azure Virtual Machines.
type VMHandler struct {
	*handlers.BaseHandler
}

// NewVMHandler creates a new Azure VM handler.
func NewVMHandler() *VMHandler {
	return &VMHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_virtual_machine",
			[]string{"vm_size", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Virtual Machine.
// It extracts the VM size and location from the resource configuration.
// and looks up pricing from the lookup engine.
func (h *VMHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract VM size.
	vmSize, ok := getStringValue(resourceConfig, "vm_size")
	if !ok || vmSize == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: vm_size",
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
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("VM Size: %s, Region: %s", vmSize, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
// It checks multiple possible locations: location, provider config.
func (h *VMHandler) extractLocation(resourceConfig map[string]interface{}) string {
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
func (h *VMHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	return calculateMonthlyCost(amount, unit)
}

// normalizeLocation normalizes Azure location codes.
// Handles variations like "eastus", "East US", etc.
func normalizeLocation(location string) string {
	location = strings.ToLower(strings.TrimSpace(location))

	// If already in standard format (e.g., "eastus"), return as-is
	if len(location) >= 5 && !strings.Contains(location, " ") {
		return location
	}

	// Map common location descriptions to codes.
	locationMap := map[string]string{
		"us east":              "eastus",
		"east us":              "eastus",
		"us east 2":            "eastus2",
		"us west":              "westus",
		"us west 2":            "westus2",
		"us central":           "centralus",
		"us north central":     "northcentralus",
		"us south central":     "southcentralus",
		"us west central":      "westcentralus",
		"canada east":          "canadaeast",
		"canada central":       "canadacentral",
		"uk south":             "uksouth",
		"uk west":              "ukwest",
		"west europe":          "westeurope",
		"north europe":         "northeurope",
		"france central":       "francecentral",
		"france south":         "francesouth",
		"germany west central": "germanywestcentral",
		"germany north":        "germanynorth",
		"switzerland north":    "switzerlandnorth",
		"switzerland west":     "switzerlandwest",
		"norway east":          "norwayeast",
		"norway west":          "norwaywest",
		"uae north":            "uaenorth",
		"uae central":          "uaecentral",
		"south africa north":   "southafricanorth",
		"south africa west":    "southafricawest",
		"japan east":           "japaneast",
		"japan west":           "japanwest",
		"korea central":        "koreacentral",
		"korea south":          "koreasouth",
		"india central":        "indiacentral",
		"india south":          "indiasouth",
		"india west":           "indiawest",
		"southeast asia":       "southeastasia",
		"east asia":            "eastasia",
		"australia east":       "australiaeast",
		"australia southeast":  "australiasoutheast",
		"australia central":    "australiacentral",
		"australia central 2":  "australiacentral2",
		"brazil south":         "brazilsouth",
		"brazil southeast":     "brazilsoutheast",
	}

	if normalized, ok := locationMap[location]; ok {
		return normalized
	}

	// Return as-is if no mapping found (might already be in correct format).
	return location
}

// getStringValue safely extracts a string value from a map.
// Handles nested maps and type conversions.
func getStringValue(m map[string]interface{}, key string) (string, bool) {
	value, ok := m[key]
	if !ok {
		return "", false
	}

	switch v := value.(type) {
	case string:
		return v, true
	case *string:
		if v != nil {
			return *v, true
		}
		return "", false
	case float64:
		// Handle numeric values that might be stored as numbers.
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case int:
		return strconv.Itoa(v), true
	case int64:
		return strconv.FormatInt(v, 10), true
	default:
		return "", false
	}
}

// getIntValue safely extracts an integer value from a map.
// Handles type conversions from various numeric types.
func getIntValue(m map[string]interface{}, key string) (int, bool) {
	value, ok := m[key]
	if !ok {
		return 0, false
	}

	switch v := value.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case string:
		if intValue, err := strconv.Atoi(v); err == nil {
			return intValue, true
		}
		return 0, false
	default:
		return 0, false
	}
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
// Handles different unit types: "1 Hour" (hourly), "1 Month" (monthly), etc.
// This is a shared function used by multiple Azure handlers.
func calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing (most common for Azure VMs).
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		// Convert hourly to monthly: hours per month = 730 (average)
		return amount * 730
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle per-second pricing (rare but possible).
	if (strings.Contains(unit, "sec") || strings.Contains(unit, "second")) && !strings.Contains(unit, "request") {
		// Convert per-second to monthly: seconds per month = 2,592,000
		return amount * 2592000
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}

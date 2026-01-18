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

// ManagedDiskHandler handles cost estimation for Azure Managed Disks.
// Managed disks have different types (Premium_LRS, Standard_LRS, StandardSSD_LRS, UltraSSD_LRS)
// with different pricing models. UltraSSD also has IOPS-based pricing.
type ManagedDiskHandler struct {
	*handlers.BaseHandler
}

// NewManagedDiskHandler creates a new Azure Managed Disk handler.
func NewManagedDiskHandler() *ManagedDiskHandler {
	return &ManagedDiskHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_managed_disk",
			[]string{"storage_account_type", "disk_size_gb", "location"},
			[]string{"iops"}, // For UltraSSD
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Managed Disk.
// The cost is determined by disk type, size, and location.
// For UltraSSD, IOPS pricing is also considered (usage-based).
func (h *ManagedDiskHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Extract disk type (storage account type).
	diskType := h.extractDiskType(resourceConfig)
	if diskType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: storage_account_type",
		}, nil
	}

	// Extract disk size in GB.
	diskSizeGB, ok := h.extractDiskSize(resourceConfig)
	if !ok || diskSizeGB <= 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing or invalid attribute: disk_size_gb",
		}, nil
	}

	// Build lookup request for Azure Disk pricing.
	// Azure Disk pricing uses service="storage", SKU=disk_type, Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "storage",
		SKU:      diskType,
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
			Details:    fmt.Sprintf("pricing not found for disk type %s in region %s", diskType, location),
		}, nil
	}

	// Calculate monthly cost: disk_size_gb × price_per_gb_month
	monthlyPricePerGB := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
	monthlyCost := monthlyPricePerGB * float64(diskSizeGB)

	// For UltraSSD, note that IOPS pricing is usage-based.
	details := fmt.Sprintf("Managed Disk - Type: %s, Size: %d GB, Region: %s", diskType, diskSizeGB, location)
	if strings.Contains(diskType, "UltraSSD") {
		details += ". Note: UltraSSD also has IOPS-based pricing (usage-based). Provide a usage profile with --usage-profile or --usage-file to estimate IOPS costs"
	}

	// Determine confidence.
	confidence := handlers.ConfidenceExact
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
func (h *ManagedDiskHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// extractDiskType extracts the Azure Managed Disk type from the resource configuration.
// Valid types: Premium_LRS, Standard_LRS, StandardSSD_LRS, UltraSSD_LRS
func (h *ManagedDiskHandler) extractDiskType(resourceConfig map[string]interface{}) string {
	diskType, ok := getStringValue(resourceConfig, "storage_account_type")
	if !ok || diskType == "" {
		return ""
	}

	// Normalize disk type.
	diskType = strings.ToUpper(diskType)
	validTypes := map[string]bool{
		"PREMIUM_LRS":     true,
		"STANDARD_LRS":    true,
		"STANDARDSSD_LRS": true,
		"ULTRASSD_LRS":    true,
	}

	if validTypes[diskType] {
		return diskType
	}

	// Return as-is if not in valid list (might be a valid variation).
	return diskType
}

// extractDiskSize extracts the disk size in GB from the resource configuration.
func (h *ManagedDiskHandler) extractDiskSize(resourceConfig map[string]interface{}) (int, bool) {
	// Try disk_size_gb attribute.
	if size, ok := getIntValue(resourceConfig, "disk_size_gb"); ok && size > 0 {
		return size, true
	}

	// Try as string.
	if sizeStr, ok := getStringValue(resourceConfig, "disk_size_gb"); ok && sizeStr != "" {
		if size, err := strconv.Atoi(sizeStr); err == nil && size > 0 {
			return size, true
		}
	}

	return 0, false
}

// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeDiskHandler handles cost estimation for GCP Compute Persistent Disks.
type ComputeDiskHandler struct {
	*handlers.BaseHandler
}

// NewComputeDiskHandler creates a new GCP Compute Persistent Disk handler.
func NewComputeDiskHandler() *ComputeDiskHandler {
	return &ComputeDiskHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_disk",
			[]string{"type", "size", "zone"},
		),
	}
}

// EstimateCost estimates the monthly cost for a GCP Compute Persistent Disk.
// It extracts the disk type (pd-standard, pd-ssd, pd-balanced, pd-extreme),
// size in GB, and zone/region from the resource configuration.
func (h *ComputeDiskHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract disk type.
	diskType, ok := getStringValue(resourceConfig, "type")
	if !ok || diskType == "" {
		// Default to pd-standard if not specified.
		diskType = "pd-standard"
	}

	// Normalize disk type (remove "projects/PROJECT/zones/ZONE/diskTypes/" prefix if present).
	diskType = normalizeDiskType(diskType)

	// Extract disk size in GB.
	diskSizeGB := h.extractDiskSize(resourceConfig)
	if diskSizeGB <= 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing or invalid disk size",
		}, nil
	}

	// Extract zone/region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-central1 if region cannot be determined.
		region = "us-central1"
	}

	// Build lookup request for disk storage pricing.
	// GCP disk pricing uses service="compute", SKU=diskType, Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "compute",
		SKU:      diskType,
		Region:   region,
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
			Details:    fmt.Sprintf("pricing not found for disk type %s in region %s", diskType, region),
		}, nil
	}

	// Calculate monthly cost based on unit (typically per GB per month).
	// GCP disk pricing is usually per GB per month.
	pricePerGBMonth := h.calculatePricePerGBMonth(result.Price.Amount, result.Price.Unit)

	// Total cost = price per GB per month × disk size in GB.
	totalMonthlyCost := pricePerGBMonth * float64(diskSizeGB)

	// For pd-extreme, we might need to add IOPS costs, but that's handled separately via usage profiles.
	// For now, we just calculate storage costs.

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Disk Type: %s, Size: %d GB, Region: %s", diskType, diskSizeGB, region)

	return &handlers.Estimate{
		Cost:       totalMonthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractDiskSize extracts the disk size in GB from the resource configuration.
func (h *ComputeDiskHandler) extractDiskSize(resourceConfig map[string]interface{}) int {
	// Try size attribute first.
	if size, ok := getIntValue(resourceConfig, "size"); ok && size > 0 {
		return size
	}

	// Try size_gb (alternative attribute name).
	if sizeGB, ok := getIntValue(resourceConfig, "size_gb"); ok && sizeGB > 0 {
		return sizeGB
	}

	return 0
}

// extractRegion extracts the GCP region from the resource configuration.
func (h *ComputeDiskHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try zone attribute first (most common).
	if zone, ok := getStringValue(resourceConfig, "zone"); ok && zone != "" {
		return normalizeZoneToRegion(zone)
	}

	// Try region attribute.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try provider config (nested structure).
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if zone, ok := getStringValue(provider, "zone"); ok && zone != "" {
			return normalizeZoneToRegion(zone)
		}
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// normalizeDiskType normalizes GCP disk type names.
// Removes "projects/PROJECT/zones/ZONE/diskTypes/" prefix if present.
func normalizeDiskType(diskType string) string {
	diskType = strings.TrimSpace(diskType)

	// Remove full path prefix if present.
	if idx := strings.LastIndex(diskType, "/"); idx >= 0 {
		diskType = diskType[idx+1:]
	}

	// Normalize common disk type names.
	switch diskType {
	case "pd-standard", "standard", "standard-persistent-disk":
		return "pd-standard"
	case "pd-ssd", "ssd", "ssd-persistent-disk":
		return "pd-ssd"
	case "pd-balanced", "balanced", "balanced-persistent-disk":
		return "pd-balanced"
	case "pd-extreme", "extreme", "extreme-persistent-disk":
		return "pd-extreme"
	default:
		return diskType
	}
}

// calculatePricePerGBMonth calculates the price per GB per month from the pricing result.
// GCP disk pricing is typically per GB per month, but we handle different unit formats.
func (h *ComputeDiskHandler) calculatePricePerGBMonth(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle monthly per GB pricing (most common for disks).
	// Units like "GiBy-mo", "GB-month", "gibibyte month", etc.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		// Check if it's per GB or per GiB.
		if strings.Contains(unit, "gib") || strings.Contains(unit, "gb") {
			return amount
		}
		// If unit is just "month" or "mo", assume it's per GB per month.
		return amount
	}

	// Handle hourly per GB pricing (less common but possible).
	if strings.Contains(unit, "h") && !strings.Contains(unit, "/s") {
		// Convert hourly to monthly: hours per month = 730
		return amount * 730
	}

	// Default: assume monthly per GB pricing.
	return amount
}

// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strconv"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SnapshotHandler handles cost estimation for Azure Snapshots.
// Snapshots are point-in-time copies of managed disks and are charged based on storage size.
type SnapshotHandler struct {
	*handlers.BaseHandler
}

// NewSnapshotHandler creates a new Azure Snapshot handler.
func NewSnapshotHandler() *SnapshotHandler {
	return &SnapshotHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_snapshot",
			[]string{"location"},
			[]string{"storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Snapshot.
// The cost is determined by snapshot size and location.
// Snapshot size can be extracted from source_uri (source disk) or disk_size_gb attribute.
func (h *SnapshotHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Extract snapshot size.
	// Try disk_size_gb first, then try to extract from source_uri if available.
	snapshotSizeGB, ok := h.extractSnapshotSize(resourceConfig)
	if !ok || snapshotSizeGB <= 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing or invalid attribute: disk_size_gb or source_uri. Snapshot size is required for cost estimation",
		}, nil
	}

	// Build lookup request for Azure Snapshot pricing.
	// Azure Snapshot pricing uses service="storage", SKU="Snapshot", Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "storage",
		SKU:      "Snapshot",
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
			Details:    fmt.Sprintf("pricing not found for Snapshots in region %s", location),
		}, nil
	}

	// Calculate monthly cost: snapshot_size_gb × price_per_gb_month
	monthlyPricePerGB := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
	monthlyCost := monthlyPricePerGB * float64(snapshotSizeGB)

	details := fmt.Sprintf("Snapshot - Size: %d GB, Region: %s", snapshotSizeGB, location)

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
func (h *SnapshotHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// extractSnapshotSize extracts the snapshot size in GB from the resource configuration.
// It tries disk_size_gb first, then attempts to extract from source_uri if available.
func (h *SnapshotHandler) extractSnapshotSize(resourceConfig map[string]interface{}) (int, bool) {
	// Try disk_size_gb attribute first.
	if size, ok := getIntValue(resourceConfig, "disk_size_gb"); ok && size > 0 {
		return size, true
	}

	// Try as string.
	if sizeStr, ok := getStringValue(resourceConfig, "disk_size_gb"); ok && sizeStr != "" {
		if size, err := strconv.Atoi(sizeStr); err == nil && size > 0 {
			return size, true
		}
	}

	// Try to extract from source_uri (source disk reference).
	// In practice, we'd need to resolve the source disk to get its size.
	// For MVP, we note that source_uri is present but can't extract size from it.
	if sourceURI, ok := getStringValue(resourceConfig, "source_uri"); ok && sourceURI != "" {
		// Note: In a full implementation, we would resolve the source disk reference
		// to get its size. For MVP, we return false to indicate size cannot be determined.
		return 0, false
	}

	return 0, false
}

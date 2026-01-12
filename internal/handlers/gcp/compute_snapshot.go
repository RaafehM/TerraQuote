// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeSnapshotHandler handles cost estimation for GCP Compute Snapshots.
type ComputeSnapshotHandler struct {
	*handlers.BaseHandler
}

// NewComputeSnapshotHandler creates a new GCP Compute Snapshot handler.
func NewComputeSnapshotHandler() *ComputeSnapshotHandler {
	return &ComputeSnapshotHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_snapshot",
			[]string{"location"},
		),
	}
}

// EstimateCost estimates the monthly cost for a GCP Compute Snapshot.
// It extracts the snapshot size from the source disk and location from the resource configuration.
// Snapshot costs are based on storage size (typically same as source disk initially).
func (h *ComputeSnapshotHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract snapshot size from source_disk or direct size specification.
	snapshotSizeGB := h.extractSnapshotSize(resourceConfig)
	if snapshotSizeGB <= 0 {
		// If we can't determine size, return unknown estimate.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "cannot determine snapshot size (source_disk size not available)",
		}, nil
	}

	// Extract location (region).
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-central1 if region cannot be determined.
		region = "us-central1"
	}

	// Build lookup request for snapshot storage pricing.
	// GCP snapshot pricing uses service="compute", SKU="Snapshot", Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "compute",
		SKU:      "Snapshot",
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
			Details:    fmt.Sprintf("pricing not found for snapshots in region %s", region),
		}, nil
	}

	// Calculate monthly cost based on unit (typically per GB per month).
	pricePerGBMonth := h.calculatePricePerGBMonth(result.Price.Amount, result.Price.Unit)

	// Total cost = price per GB per month × snapshot size in GB.
	totalMonthlyCost := pricePerGBMonth * float64(snapshotSizeGB)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Snapshot Size: %d GB, Region: %s", snapshotSizeGB, region)

	return &handlers.Estimate{
		Cost:       totalMonthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractSnapshotSize extracts the snapshot size in GB from the resource configuration.
// It tries to get size from source_disk reference or direct size specification.
func (h *ComputeSnapshotHandler) extractSnapshotSize(resourceConfig map[string]interface{}) int {
	// Try direct size attribute first.
	if size, ok := getIntValue(resourceConfig, "size"); ok && size > 0 {
		return size
	}

	// Try size_gb (alternative attribute name).
	if sizeGB, ok := getIntValue(resourceConfig, "size_gb"); ok && sizeGB > 0 {
		return sizeGB
	}

	// Try source_disk_size (if available from source disk).
	if sourceDiskSize, ok := getIntValue(resourceConfig, "source_disk_size"); ok && sourceDiskSize > 0 {
		return sourceDiskSize
	}

	// Note: We can't resolve source_disk reference to get the actual disk size
	// without additional context. This would require parsing the full Terraform plan
	// to resolve resource references. For now, we return 0 and let the user know
	// they need to provide size directly or we need to enhance the parser.

	return 0
}

// extractRegion extracts the GCP region from the resource configuration.
func (h *ComputeSnapshotHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try location attribute first (snapshots use "location" or "storage_locations").
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeZoneToRegion(location)
	}

	// Try storage_locations (array).
	if storageLocations, ok := resourceConfig["storage_locations"].([]interface{}); ok && len(storageLocations) > 0 {
		if loc, ok := storageLocations[0].(string); ok && loc != "" {
			return normalizeZoneToRegion(loc)
		}
	}

	// Try region attribute.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try provider config (nested structure).
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeZoneToRegion(location)
		}
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculatePricePerGBMonth calculates the price per GB per month from the pricing result.
func (h *ComputeSnapshotHandler) calculatePricePerGBMonth(amount float64, unit string) float64 {
	// Reuse the same logic from ComputeDiskHandler.
	handler := &ComputeDiskHandler{}
	return handler.calculatePricePerGBMonth(amount, unit)
}

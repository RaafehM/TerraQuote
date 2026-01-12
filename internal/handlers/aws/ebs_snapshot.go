// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// EBSSnapshotHandler handles cost estimation for AWS EBS snapshots.
type EBSSnapshotHandler struct {
	*handlers.BaseHandler
}

// NewEBSSnapshotHandler creates a new EBS snapshot handler.
func NewEBSSnapshotHandler() *EBSSnapshotHandler {
	return &EBSSnapshotHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_ebs_snapshot",
			[]string{"region"},
			[]string{"storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS EBS snapshot.
// It extracts the snapshot size and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *EBSSnapshotHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract snapshot size in GB.
	// Size can come from volume_size attribute or from the source volume.
	size, ok := h.extractSize(resourceConfig)
	if !ok || size <= 0 {
		// Try to get size from source volume reference.
		if volumeSize, ok := h.extractSizeFromVolume(resourceConfig); ok && volumeSize > 0 {
			size = volumeSize
		} else {
			return &handlers.Estimate{
				Cost:       0,
				Confidence: handlers.ConfidenceUnknown,
				Source:     lookup.SourceUnknown,
				Details:    "missing or invalid size attribute - cannot determine snapshot size",
			}, nil
		}
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request.
	// AWS EBS snapshot pricing uses service="ebs", SKU="snapshot-storage", Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "ebs",
		SKU:      "snapshot-storage",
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
			Details:    fmt.Sprintf("pricing not found for EBS snapshot storage in region %s", region),
		}, nil
	}

	// Calculate monthly cost: price per GB-month * size.
	// EBS snapshot pricing is typically per GB-month.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit, size)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Snapshot Size: %d GB, Region: %s", size, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractSize extracts the snapshot size in GB from the resource configuration.
func (h *EBSSnapshotHandler) extractSize(resourceConfig map[string]interface{}) (int, bool) {
	// Try "volume_size" attribute first (common in Terraform).
	if size, ok := getStringValue(resourceConfig, "volume_size"); ok {
		if sizeInt, err := strconv.Atoi(size); err == nil && sizeInt > 0 {
			return sizeInt, true
		}
	}

	// Try "size" attribute.
	if size, ok := getStringValue(resourceConfig, "size"); ok {
		if sizeInt, err := strconv.Atoi(size); err == nil && sizeInt > 0 {
			return sizeInt, true
		}
	}

	// Try numeric value directly.
	if size, ok := resourceConfig["volume_size"]; ok {
		switch v := size.(type) {
		case int:
			if v > 0 {
				return v, true
			}
		case int64:
			if v > 0 {
				return int(v), true
			}
		case float64:
			if v > 0 {
				return int(v), true
			}
		}
	}

	if size, ok := resourceConfig["size"]; ok {
		switch v := size.(type) {
		case int:
			if v > 0 {
				return v, true
			}
		case int64:
			if v > 0 {
				return int(v), true
			}
		case float64:
			if v > 0 {
				return int(v), true
			}
		}
	}

	return 0, false
}

// extractSizeFromVolume attempts to extract size from a referenced volume.
// This is a placeholder - in practice, this would require resolving the volume reference.
func (h *EBSSnapshotHandler) extractSizeFromVolume(resourceConfig map[string]interface{}) (int, bool) {
	// If volume_id is specified, we would need to resolve it.
	// For now, return false as we can't resolve references without additional context.
	return 0, false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *EBSSnapshotHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost for EBS snapshot storage.
// EBS snapshot pricing is typically per GB-month, so we multiply price per GB by size.
func (h *EBSSnapshotHandler) calculateMonthlyCost(amount float64, unit string, size int) float64 {
	unit = strings.ToLower(unit)

	// Handle per GB-month pricing (most common for EBS snapshots).
	if strings.Contains(unit, "gb") && (strings.Contains(unit, "mo") || strings.Contains(unit, "month")) {
		return amount * float64(size)
	}

	// Handle per GB-hour pricing (convert to monthly).
	if strings.Contains(unit, "gb") && (strings.Contains(unit, "hr") || strings.Contains(unit, "hour")) {
		return amount * float64(size) * 730
	}

	// Default: assume per GB-month.
	return amount * float64(size)
}

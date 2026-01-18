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

// EBSHandler handles cost estimation for AWS EBS volumes.
type EBSHandler struct {
	*handlers.BaseHandler
}

// NewEBSHandler creates a new EBS handler.
func NewEBSHandler() *EBSHandler {
	return &EBSHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_ebs_volume",
			[]string{"volume_type", "size", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS EBS volume.
// It extracts the volume type, size, and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *EBSHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract volume type (gp3, gp2, io1, io2, st1, sc1).
	volumeType, ok := getStringValue(resourceConfig, "type")
	if !ok || volumeType == "" {
		// Try "volume_type" as alternative.
		volumeType, ok = getStringValue(resourceConfig, "volume_type")
		if !ok || volumeType == "" {
			// Default to gp3 if not specified.
			volumeType = "gp3"
		}
	}

	// Normalize volume type.
	volumeType = h.normalizeVolumeType(volumeType)

	// Extract size in GB.
	size, ok := h.extractSize(resourceConfig)
	if !ok || size <= 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing or invalid size attribute",
		}, nil
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request.
	// AWS EBS pricing uses service="ebs", SKU=volumeType, Region=region.
	// Size is typically included in the pricing per GB.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "ebs",
		SKU:      volumeType,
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
			Details:    fmt.Sprintf("pricing not found for volume type %s in region %s", volumeType, region),
		}, nil
	}

	// Calculate monthly cost: price per GB-month * size.
	// EBS pricing is typically per GB-month.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit, size)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Volume Type: %s, Size: %d GB, Region: %s", volumeType, size, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// normalizeVolumeType normalizes EBS volume type names.
// Handles variations like "gp3", "GP3", "general purpose ssd (gp3)", etc.
func (h *EBSHandler) normalizeVolumeType(volumeType string) string {
	volumeType = strings.ToLower(strings.TrimSpace(volumeType))

	// Map common volume type descriptions to standard names.
	volumeTypeMap := map[string]string{
		"general purpose ssd (gp3)":      "gp3",
		"general purpose ssd (gp2)":      "gp2",
		"provisioned iops ssd (io1)":     "io1",
		"provisioned iops ssd (io2)":     "io2",
		"throughput optimized hdd (st1)": "st1",
		"cold hdd (sc1)":                 "sc1",
		"gp3":                            "gp3",
		"gp2":                            "gp2",
		"io1":                            "io1",
		"io2":                            "io2",
		"st1":                            "st1",
		"sc1":                            "sc1",
	}

	if normalized, ok := volumeTypeMap[volumeType]; ok {
		return normalized
	}

	// If it contains a known type, extract it.
	for key, value := range volumeTypeMap {
		if strings.Contains(volumeType, key) {
			return value
		}
	}

	// Default to gp3 if unrecognized.
	return "gp3"
}

// extractSize extracts the volume size in GB from the resource configuration.
func (h *EBSHandler) extractSize(resourceConfig map[string]interface{}) (int, bool) {
	// Try "size" attribute first.
	if size, ok := getStringValue(resourceConfig, "size"); ok {
		if sizeInt, err := strconv.Atoi(size); err == nil && sizeInt > 0 {
			return sizeInt, true
		}
	}

	// Try numeric value directly.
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

// extractRegion extracts the AWS region from the resource configuration.
// Reuses the same logic as EC2Handler.
func (h *EBSHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try availability_zone (extract region from AZ).
	if az, ok := getStringValue(resourceConfig, "availability_zone"); ok && az != "" {
		az = strings.TrimSpace(az)
		lastDash := strings.LastIndex(az, "-")
		if lastDash > 0 {
			for i := lastDash + 1; i < len(az); i++ {
				if az[i] < '0' || az[i] > '9' {
					return az[:i]
				}
			}
			return az
		}
		parts := strings.Split(az, "-")
		if len(parts) >= 3 {
			return strings.Join(parts[:3], "-")
		}
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost for EBS storage.
// EBS pricing is typically per GB-month, so we multiply price per GB by size.
func (h *EBSHandler) calculateMonthlyCost(amount float64, unit string, size int) float64 {
	unit = strings.ToLower(unit)

	// Handle per GB-month pricing (most common for EBS).
	if strings.Contains(unit, "gb") && (strings.Contains(unit, "mo") || strings.Contains(unit, "month")) {
		return amount * float64(size)
	}

	// Handle per GB-hour pricing (convert to monthly).
	if strings.Contains(unit, "gb") && (strings.Contains(unit, "hr") || strings.Contains(unit, "hour")) {
		return amount * float64(size) * 730
	}

	// Handle flat monthly pricing (uncommon for EBS, but possible).
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		// If it's a flat monthly price, assume it's per volume, not per GB.
		// This is rare for EBS, but we'll handle it.
		return amount
	}

	// Default: assume per GB-month.
	return amount * float64(size)
}

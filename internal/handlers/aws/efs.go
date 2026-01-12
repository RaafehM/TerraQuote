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

// EFSHandler handles cost estimation for AWS EFS (Elastic File System).
type EFSHandler struct {
	*handlers.BaseHandler
}

// NewEFSHandler creates a new EFS handler.
func NewEFSHandler() *EFSHandler {
	return &EFSHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_efs_file_system",
			[]string{"performance_mode", "throughput_mode", "region"},
			[]string{"storage_gb", "throughput_mibps"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS EFS file system.
// It extracts the performance mode, throughput mode, and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *EFSHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract performance mode (generalPurpose or maxIO).
	performanceMode := h.extractPerformanceMode(resourceConfig)

	// Extract throughput mode (bursting or provisioned).
	throughputMode := h.extractThroughputMode(resourceConfig)

	// Extract provisioned throughput in MiB/s (only relevant for provisioned mode).
	provisionedThroughput := h.extractProvisionedThroughput(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request for EFS storage pricing.
	// AWS EFS pricing uses service="efs", SKU based on performance/throughput mode.
	sku := h.buildEFSSKU(performanceMode, throughputMode)
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "efs",
		SKU:      sku,
		Region:   region,
	}

	// Look up storage pricing.
	storageResult, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	// For provisioned throughput, look up throughput pricing first (can work even if storage pricing not found).
	var throughputCost float64
	if throughputMode == "provisioned" && provisionedThroughput > 0 {
		throughputReq := lookup.Request{
			Provider: pricing.ProviderAWS,
			Service:  "efs",
			SKU:      "provisioned-throughput",
			Region:   region,
		}

		throughputResult, err := lookupEngine.Lookup(ctx, throughputReq)
		if err == nil && throughputResult.Found {
			// Calculate monthly throughput cost: price per MiB/s-month * throughput.
			throughputCost = h.calculateThroughputCost(throughputResult.Price.Amount, throughputResult.Price.Unit, provisionedThroughput)
		}
	}

	if !storageResult.Found {
		// If we have throughput cost, return it; otherwise return unknown.
		if throughputCost > 0 {
			return &handlers.Estimate{
				Cost:       throughputCost,
				Confidence: handlers.ConfidenceEstimate,
				Source:     lookup.SourceBundled,
				Details:    fmt.Sprintf("EFS File System - Performance Mode: %s, Throughput Mode: %s, Region: %s. Throughput Cost: $%.2f/month. Storage pricing not found - provide a usage profile with storage_gb to estimate storage costs", performanceMode, throughputMode, region, throughputCost),
			}, nil
		}
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("EFS storage pricing not found for performance mode %s, throughput mode %s in region %s. Provide a usage profile with storage_gb to estimate costs", performanceMode, throughputMode, region),
		}, nil
	}

	// Note: Actual storage cost requires storage_gb from usage profile.
	// We return a placeholder estimate indicating usage-based modeling is needed.
	details := fmt.Sprintf("EFS File System - Performance Mode: %s, Throughput Mode: %s, Region: %s", performanceMode, throughputMode, region)
	if throughputMode == "provisioned" && provisionedThroughput > 0 {
		details += fmt.Sprintf(", Provisioned Throughput: %d MiB/s", provisionedThroughput)
		details += fmt.Sprintf(" (Throughput Cost: $%.2f/month)", throughputCost)
	}
	details += ". Note: Storage costs depend on storage_gb. Provide a usage profile with --usage-profile or --usage-file to estimate storage costs"

	return &handlers.Estimate{
		Cost:       throughputCost, // Only throughput cost if provisioned, storage requires usage data
		Confidence: handlers.ConfidenceEstimate,
		Source:     storageResult.Source,
		Details:    details,
	}, nil
}

// extractPerformanceMode extracts the EFS performance mode from the resource configuration.
// Defaults to "generalPurpose" if not specified.
func (h *EFSHandler) extractPerformanceMode(resourceConfig map[string]interface{}) string {
	if mode, ok := getStringValue(resourceConfig, "performance_mode"); ok && mode != "" {
		mode = strings.ToLower(strings.TrimSpace(mode))
		if mode == "generalpurpose" {
			return "generalPurpose"
		}
		if mode == "maxio" {
			return "maxIO"
		}
		return mode
	}

	// Default to generalPurpose.
	return "generalPurpose"
}

// extractThroughputMode extracts the EFS throughput mode from the resource configuration.
// Defaults to "bursting" if not specified.
func (h *EFSHandler) extractThroughputMode(resourceConfig map[string]interface{}) string {
	if mode, ok := getStringValue(resourceConfig, "throughput_mode"); ok && mode != "" {
		mode = strings.ToLower(strings.TrimSpace(mode))
		if mode == "bursting" || mode == "burst" {
			return "bursting"
		}
		if mode == "provisioned" || mode == "provision" {
			return "provisioned"
		}
		return mode
	}

	// Default to bursting.
	return "bursting"
}

// extractProvisionedThroughput extracts the provisioned throughput in MiB/s.
// Returns 0 if not specified or not applicable.
func (h *EFSHandler) extractProvisionedThroughput(resourceConfig map[string]interface{}) int {
	if throughput, ok := getStringValue(resourceConfig, "provisioned_throughput_in_mibps"); ok {
		if throughputInt, err := strconv.Atoi(throughput); err == nil && throughputInt > 0 {
			return throughputInt
		}
	}

	// Try numeric value directly.
	if throughput, ok := resourceConfig["provisioned_throughput_in_mibps"]; ok {
		switch v := throughput.(type) {
		case int:
			if v > 0 {
				return v
			}
		case int64:
			if v > 0 {
				return int(v)
			}
		case float64:
			if v > 0 {
				return int(v)
			}
		}
	}

	return 0
}

// buildEFSSKU builds the SKU for EFS pricing lookup based on performance and throughput modes.
func (h *EFSHandler) buildEFSSKU(performanceMode, throughputMode string) string {
	// EFS SKU format: "efs-storage-{performanceMode}-{throughputMode}"
	// Convert to lowercase for SKU format (e.g., "efs-storage-generalpurpose-bursting")
	performanceModeLower := strings.ToLower(performanceMode)
	throughputModeLower := strings.ToLower(throughputMode)
	return fmt.Sprintf("efs-storage-%s-%s", performanceModeLower, throughputModeLower)
}

// calculateThroughputCost calculates the monthly cost for provisioned throughput.
func (h *EFSHandler) calculateThroughputCost(amount float64, unit string, throughputMibps int) float64 {
	unit = strings.ToLower(unit)

	// Handle per MiB/s-month pricing (most common for EFS throughput).
	// Check for various unit formats: "mibps-mo", "mibps/month", "mib/s-month", etc.
	if (strings.Contains(unit, "mibps") || strings.Contains(unit, "mib/s")) && (strings.Contains(unit, "mo") || strings.Contains(unit, "month")) {
		return amount * float64(throughputMibps)
	}

	// Handle per MiB/s-hour pricing (convert to monthly).
	if (strings.Contains(unit, "mibps") || strings.Contains(unit, "mib/s")) && (strings.Contains(unit, "hr") || strings.Contains(unit, "hour")) {
		return amount * float64(throughputMibps) * 730
	}

	// Default: assume per MiB/s-month.
	return amount * float64(throughputMibps)
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *EFSHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try availability zones (EFS can span multiple AZs, use first one).
	if availabilityZones, ok := resourceConfig["availability_zones"].([]interface{}); ok && len(availabilityZones) > 0 {
		if az, ok := availabilityZones[0].(string); ok && az != "" {
			// Extract region from AZ (e.g., "us-east-1a" -> "us-east-1").
			// AWS AZ format is typically: {region}{letter} (e.g., "us-east-1a")
			az = strings.TrimSpace(az)
			// Remove trailing letter(s) to get region
			// Pattern: region ends with a number, then optional letter(s)
			parts := strings.Split(az, "-")
			if len(parts) >= 3 {
				// Extract numeric portion from the last part (e.g., "1a" -> "1")
				lastPart := parts[2]
				// Find where the numeric portion ends
				numEnd := 0
				for i, r := range lastPart {
					if r < '0' || r > '9' {
						numEnd = i
						break
					}
					numEnd = i + 1
				}
				// If we found digits, use only the numeric portion
				if numEnd > 0 {
					parts[2] = lastPart[:numEnd]
				}
				// Join first 3 parts (e.g., "us", "east", "1") to get "us-east-1"
				region := strings.Join(parts[:3], "-")
				return normalizeRegion(region)
			}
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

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

// FSxLustreHandler handles cost estimation for AWS FSx for Lustre file systems.
type FSxLustreHandler struct {
	*handlers.BaseHandler
}

// NewFSxLustreHandler creates a new FSx Lustre handler.
func NewFSxLustreHandler() *FSxLustreHandler {
	return &FSxLustreHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_fsx_lustre_file_system",
			[]string{"deployment_type", "storage_capacity", "region"},
			[]string{"storage_gb", "throughput_mbps"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS FSx for Lustre file system.
// It extracts the deployment type, storage capacity, and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *FSxLustreHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract deployment type (SCRATCH_1, SCRATCH_2, PERSISTENT_1, PERSISTENT_2).
	deploymentType := h.extractDeploymentType(resourceConfig)

	// Extract storage capacity in GB.
	storageCapacity, ok := h.extractStorageCapacity(resourceConfig)
	if !ok || storageCapacity <= 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing or invalid storage_capacity attribute",
		}, nil
	}

	// Extract per unit storage throughput (for PERSISTENT types).
	perUnitStorageThroughput := h.extractPerUnitStorageThroughput(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request for FSx Lustre storage pricing.
	sku := h.buildFSxLustreSKU(deploymentType)
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "fsx",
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

	if !storageResult.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("FSx Lustre pricing not found for deployment type %s in region %s", deploymentType, region),
		}, nil
	}

	// Calculate storage cost: price per GB-month * storage capacity.
	storageCost := h.calculateStorageCost(storageResult.Price.Amount, storageResult.Price.Unit, storageCapacity)

	// For PERSISTENT types with per unit storage throughput, calculate throughput cost.
	var throughputCost float64
	if (deploymentType == "PERSISTENT_1" || deploymentType == "PERSISTENT_2") && perUnitStorageThroughput > 0 {
		throughputReq := lookup.Request{
			Provider: pricing.ProviderAWS,
			Service:  "fsx",
			SKU:      fmt.Sprintf("fsx-lustre-throughput-%s", strings.ToLower(deploymentType)),
			Region:   region,
		}

		throughputResult, err := lookupEngine.Lookup(ctx, throughputReq)
		if err == nil && throughputResult.Found {
			// Calculate throughput: per unit throughput * storage capacity / 1000 (to get MB/s).
			throughputMbps := float64(perUnitStorageThroughput) * float64(storageCapacity) / 1000.0
			throughputCost = h.calculateThroughputCost(throughputResult.Price.Amount, throughputResult.Price.Unit, int(throughputMbps))
		}
	}

	totalCost := storageCost + throughputCost

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if storageResult.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("FSx Lustre - Deployment Type: %s, Storage Capacity: %d GB, Region: %s", deploymentType, storageCapacity, region)
	if throughputCost > 0 {
		details += fmt.Sprintf(", Throughput Cost: $%.2f/month", throughputCost)
	}

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     storageResult.Source,
		Details:    details,
	}, nil
}

// extractDeploymentType extracts the FSx Lustre deployment type from the resource configuration.
// Defaults to "PERSISTENT_1" if not specified.
func (h *FSxLustreHandler) extractDeploymentType(resourceConfig map[string]interface{}) string {
	if deploymentType, ok := getStringValue(resourceConfig, "deployment_type"); ok && deploymentType != "" {
		deploymentType = strings.ToUpper(strings.TrimSpace(deploymentType))
		// Validate deployment type.
		validTypes := []string{"SCRATCH_1", "SCRATCH_2", "PERSISTENT_1", "PERSISTENT_2"}
		for _, validType := range validTypes {
			if deploymentType == validType {
				return deploymentType
			}
		}
		// If it contains a valid type, extract it.
		for _, validType := range validTypes {
			if strings.Contains(deploymentType, validType) {
				return validType
			}
		}
		return deploymentType
	}

	// Default to PERSISTENT_1.
	return "PERSISTENT_1"
}

// extractStorageCapacity extracts the storage capacity in GB from the resource configuration.
func (h *FSxLustreHandler) extractStorageCapacity(resourceConfig map[string]interface{}) (int, bool) {
	// Try "storage_capacity" attribute first.
	if capacity, ok := getStringValue(resourceConfig, "storage_capacity"); ok {
		if capacityInt, err := strconv.Atoi(capacity); err == nil && capacityInt > 0 {
			return capacityInt, true
		}
	}

	// Try numeric value directly.
	if capacity, ok := resourceConfig["storage_capacity"]; ok {
		switch v := capacity.(type) {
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

// extractPerUnitStorageThroughput extracts the per unit storage throughput.
// This is only relevant for PERSISTENT deployment types.
func (h *FSxLustreHandler) extractPerUnitStorageThroughput(resourceConfig map[string]interface{}) int {
	if throughput, ok := getStringValue(resourceConfig, "per_unit_storage_throughput"); ok {
		if throughputInt, err := strconv.Atoi(throughput); err == nil && throughputInt > 0 {
			return throughputInt
		}
	}

	// Try numeric value directly.
	if throughput, ok := resourceConfig["per_unit_storage_throughput"]; ok {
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

// buildFSxLustreSKU builds the SKU for FSx Lustre pricing lookup based on deployment type.
func (h *FSxLustreHandler) buildFSxLustreSKU(deploymentType string) string {
	// FSx Lustre SKU format: "fsx-lustre-{deploymentType}"
	// For example: "fsx-lustre-persistent-1" or "fsx-lustre-persistent_1"
	deploymentTypeLower := strings.ToLower(deploymentType)
	// Replace underscores with hyphens for SKU format
	deploymentTypeLower = strings.ReplaceAll(deploymentTypeLower, "_", "-")
	return fmt.Sprintf("fsx-lustre-%s", deploymentTypeLower)
}

// calculateStorageCost calculates the monthly cost for FSx Lustre storage.
func (h *FSxLustreHandler) calculateStorageCost(amount float64, unit string, capacity int) float64 {
	unit = strings.ToLower(unit)

	// Handle per GB-month pricing (most common for FSx).
	if strings.Contains(unit, "gb") && (strings.Contains(unit, "mo") || strings.Contains(unit, "month")) {
		return amount * float64(capacity)
	}

	// Handle per GB-hour pricing (convert to monthly).
	if strings.Contains(unit, "gb") && (strings.Contains(unit, "hr") || strings.Contains(unit, "hour")) {
		return amount * float64(capacity) * 730
	}

	// Default: assume per GB-month.
	return amount * float64(capacity)
}

// calculateThroughputCost calculates the monthly cost for FSx Lustre throughput.
func (h *FSxLustreHandler) calculateThroughputCost(amount float64, unit string, throughputMbps int) float64 {
	unit = strings.ToLower(unit)

	// Handle per MB/s-month pricing.
	if strings.Contains(unit, "mbps") && (strings.Contains(unit, "mo") || strings.Contains(unit, "month")) {
		return amount * float64(throughputMbps)
	}

	// Handle per MB/s-hour pricing (convert to monthly).
	if strings.Contains(unit, "mbps") && (strings.Contains(unit, "hr") || strings.Contains(unit, "hour")) {
		return amount * float64(throughputMbps) * 730
	}

	// Default: assume per MB/s-month.
	return amount * float64(throughputMbps)
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *FSxLustreHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try subnet IDs (extract region from subnet if possible).
	if subnetIDs, ok := resourceConfig["subnet_ids"].([]interface{}); ok && len(subnetIDs) > 0 {
		// Subnet IDs don't directly contain region info, but we can try provider config.
		_ = subnetIDs // Placeholder for future subnet-based region detection
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// Package aws provides AWS resource handlers for cost estimation.

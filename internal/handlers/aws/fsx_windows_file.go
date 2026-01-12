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

// FSxWindowsHandler handles cost estimation for AWS FSx for Windows File Server.
type FSxWindowsHandler struct {
	*handlers.BaseHandler
}

// NewFSxWindowsHandler creates a new FSx Windows handler.
func NewFSxWindowsHandler() *FSxWindowsHandler {
	return &FSxWindowsHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_fsx_windows_file_system",
			[]string{"deployment_type", "storage_capacity", "region"},
			[]string{"storage_gb", "throughput_mbps"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS FSx for Windows file system.
// It extracts the deployment type, storage capacity, and throughput from the resource configuration
// and looks up pricing from the lookup engine.
func (h *FSxWindowsHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract deployment type (SINGLE_AZ_1, SINGLE_AZ_2, MULTI_AZ_1, MULTI_AZ_2).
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

	// Extract throughput capacity in MB/s (optional).
	throughputCapacity := h.extractThroughputCapacity(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request for FSx Windows storage pricing.
	sku := h.buildFSxWindowsSKU(deploymentType)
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
			Details:    fmt.Sprintf("FSx Windows pricing not found for deployment type %s in region %s", deploymentType, region),
		}, nil
	}

	// Calculate storage cost: price per GB-month * storage capacity.
	storageCost := h.calculateStorageCost(storageResult.Price.Amount, storageResult.Price.Unit, storageCapacity)

	// For throughput capacity, calculate throughput cost if specified.
	var throughputCost float64
	if throughputCapacity > 0 {
		throughputReq := lookup.Request{
			Provider: pricing.ProviderAWS,
			Service:  "fsx",
			SKU:      fmt.Sprintf("fsx-windows-throughput-%s", strings.ReplaceAll(strings.ToLower(deploymentType), "_", "-")),
			Region:   region,
		}

		throughputResult, err := lookupEngine.Lookup(ctx, throughputReq)
		if err == nil && throughputResult.Found {
			throughputCost = h.calculateThroughputCost(throughputResult.Price.Amount, throughputResult.Price.Unit, throughputCapacity)
		}
	}

	totalCost := storageCost + throughputCost

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if storageResult.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("FSx Windows - Deployment Type: %s, Storage Capacity: %d GB, Region: %s", deploymentType, storageCapacity, region)
	if throughputCost > 0 {
		details += fmt.Sprintf(", Throughput: %d MB/s (Cost: $%.2f/month)", throughputCapacity, throughputCost)
	}

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     storageResult.Source,
		Details:    details,
	}, nil
}

// extractDeploymentType extracts the FSx Windows deployment type from the resource configuration.
// Defaults to "SINGLE_AZ_1" if not specified.
func (h *FSxWindowsHandler) extractDeploymentType(resourceConfig map[string]interface{}) string {
	if deploymentType, ok := getStringValue(resourceConfig, "deployment_type"); ok && deploymentType != "" {
		deploymentType = strings.ToUpper(strings.TrimSpace(deploymentType))
		// Validate deployment type.
		validTypes := []string{"SINGLE_AZ_1", "SINGLE_AZ_2", "MULTI_AZ_1", "MULTI_AZ_2"}
		for _, validType := range validTypes {
			if deploymentType == validType {
				return deploymentType
			}
		}
		return deploymentType
	}

	// Default to SINGLE_AZ_1.
	return "SINGLE_AZ_1"
}

// extractStorageCapacity extracts the storage capacity in GB from the resource configuration.
func (h *FSxWindowsHandler) extractStorageCapacity(resourceConfig map[string]interface{}) (int, bool) {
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

// extractThroughputCapacity extracts the throughput capacity in MB/s.
func (h *FSxWindowsHandler) extractThroughputCapacity(resourceConfig map[string]interface{}) int {
	if throughput, ok := getStringValue(resourceConfig, "throughput_capacity"); ok {
		if throughputInt, err := strconv.Atoi(throughput); err == nil && throughputInt > 0 {
			return throughputInt
		}
	}

	// Try numeric value directly.
	if throughput, ok := resourceConfig["throughput_capacity"]; ok {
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

// buildFSxWindowsSKU builds the SKU for FSx Windows pricing lookup based on deployment type.
func (h *FSxWindowsHandler) buildFSxWindowsSKU(deploymentType string) string {
	// FSx Windows SKU format: "fsx-windows-{deploymentType}"
	deploymentTypeLower := strings.ToLower(deploymentType)
	// Replace underscores with hyphens for SKU format
	deploymentTypeLower = strings.ReplaceAll(deploymentTypeLower, "_", "-")
	return fmt.Sprintf("fsx-windows-%s", deploymentTypeLower)
}

// calculateStorageCost calculates the monthly cost for FSx Windows storage.
func (h *FSxWindowsHandler) calculateStorageCost(amount float64, unit string, capacity int) float64 {
	unit = strings.ToLower(unit)

	// Handle per GB-month pricing.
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

// calculateThroughputCost calculates the monthly cost for FSx Windows throughput.
func (h *FSxWindowsHandler) calculateThroughputCost(amount float64, unit string, throughputMbps int) float64 {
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
func (h *FSxWindowsHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

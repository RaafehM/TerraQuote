// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// BatchPoolHandler handles cost estimation for Azure Batch Pools.
// Batch pools use VMs for compute, so costs are based on VM pricing.
type BatchPoolHandler struct {
	*handlers.BaseHandler
}

// NewBatchPoolHandler creates a new Azure Batch Pool handler.
func NewBatchPoolHandler() *BatchPoolHandler {
	return &BatchPoolHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_batch_pool",
			[]string{"vm_size", "location", "node_count"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Batch Pool.
// It extracts VM size, node count, and location from the resource configuration.
func (h *BatchPoolHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract VM size from vm_configuration or fixed_scale_configuration.
	vmSize := h.extractVMSize(resourceConfig)
	if vmSize == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: vm_size (from vm_configuration or fixed_scale_configuration)",
		}, nil
	}

	// Extract node count.
	nodeCount := h.extractNodeCount(resourceConfig)
	if nodeCount <= 0 {
		nodeCount = 1 // Default to 1 if not specified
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

	// Calculate monthly cost per node based on unit.
	monthlyCostPerNode := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Total cost = cost per node × node count.
	totalMonthlyCost := monthlyCostPerNode * float64(nodeCount)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("VM Size: %s, Nodes: %d, Region: %s", vmSize, nodeCount, location)

	return &handlers.Estimate{
		Cost:       totalMonthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractVMSize extracts the VM size from vm_configuration or fixed_scale_configuration.
func (h *BatchPoolHandler) extractVMSize(resourceConfig map[string]interface{}) string {
	// Try vm_configuration first.
	if vmConfig, ok := resourceConfig["vm_configuration"].(map[string]interface{}); ok {
		if imageReference, ok := vmConfig["image_reference"].(map[string]interface{}); ok {
			if vmSize, ok := getStringValue(imageReference, "vm_size"); ok && vmSize != "" {
				return vmSize
			}
		}
		// Try direct vm_size in vm_configuration.
		if vmSize, ok := getStringValue(vmConfig, "vm_size"); ok && vmSize != "" {
			return vmSize
		}
	}

	// Try fixed_scale_configuration for node configuration.
	if fixedScale, ok := resourceConfig["fixed_scale_configuration"].(map[string]interface{}); ok {
		if vmSize, ok := getStringValue(fixedScale, "vm_size"); ok && vmSize != "" {
			return vmSize
		}
	}

	// Try auto_scale_configuration.
	if autoScale, ok := resourceConfig["auto_scale_configuration"].(map[string]interface{}); ok {
		if vmSize, ok := getStringValue(autoScale, "vm_size"); ok && vmSize != "" {
			return vmSize
		}
	}

	// Try direct vm_size attribute.
	if vmSize, ok := getStringValue(resourceConfig, "vm_size"); ok && vmSize != "" {
		return vmSize
	}

	return ""
}

// extractNodeCount extracts the node count from fixed_scale_configuration or auto_scale_configuration.
func (h *BatchPoolHandler) extractNodeCount(resourceConfig map[string]interface{}) int {
	// Try fixed_scale_configuration.target_dedicated_nodes.
	if fixedScale, ok := resourceConfig["fixed_scale_configuration"].(map[string]interface{}); ok {
		if count, ok := getIntValue(fixedScale, "target_dedicated_nodes"); ok && count > 0 {
			return count
		}
		if count, ok := getIntValue(fixedScale, "target_low_priority_nodes"); ok && count > 0 {
			return count
		}
	}

	// Try auto_scale_configuration.
	if autoScale, ok := resourceConfig["auto_scale_configuration"].(map[string]interface{}); ok {
		// Auto-scale might have min/max, use min as estimate.
		if count, ok := getIntValue(autoScale, "min_nodes"); ok && count > 0 {
			return count
		}
		if count, ok := getIntValue(autoScale, "max_nodes"); ok && count > 0 {
			return count
		}
	}

	// Try direct node_count attribute.
	if count, ok := getIntValue(resourceConfig, "node_count"); ok && count > 0 {
		return count
	}

	return 0
}

// extractLocation extracts the Azure location (region) from the resource configuration.
// It checks multiple possible locations: location, provider config.
func (h *BatchPoolHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

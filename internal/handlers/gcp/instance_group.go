// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// InstanceGroupHandler handles cost estimation for GCP Compute Instance Group Managers.
type InstanceGroupHandler struct {
	*handlers.BaseHandler
}

// NewInstanceGroupHandler creates a new GCP Instance Group Manager handler.
func NewInstanceGroupHandler() *InstanceGroupHandler {
	return &InstanceGroupHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_instance_group_manager",
			[]string{"machine_type", "zone", "target_size"},
		),
	}
}

// EstimateCost estimates the monthly cost for a GCP Instance Group Manager.
// It extracts the machine type from the instance template, instance count from target_size or autoscaling,
// and zone/region from the resource configuration.
func (h *InstanceGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract machine type from version[].instance_template or direct machine_type.
	machineType := h.extractMachineType(resourceConfig)
	if machineType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: machine_type (from instance_template or direct)",
		}, nil
	}

	// Extract instance count from target_size or autoscaling.max_replicas.
	instanceCount := h.extractInstanceCount(resourceConfig)
	if instanceCount <= 0 {
		instanceCount = 1 // Default to 1 if not specified
	}

	// Extract zone/region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-central1 if region cannot be determined.
		region = "us-central1"
	}

	// Build lookup request.
	// GCP Compute Engine pricing uses service="compute", SKU=machineType, Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "compute",
		SKU:      machineType,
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
			Details:    fmt.Sprintf("pricing not found for machine type %s in region %s", machineType, region),
		}, nil
	}

	// Calculate monthly cost per instance based on unit.
	monthlyCostPerInstance := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Total cost = cost per instance × instance count.
	totalMonthlyCost := monthlyCostPerInstance * float64(instanceCount)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Machine Type: %s, Instances: %d, Region: %s", machineType, instanceCount, region)

	return &handlers.Estimate{
		Cost:       totalMonthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractMachineType extracts the machine type from the instance template or direct configuration.
func (h *InstanceGroupHandler) extractMachineType(resourceConfig map[string]interface{}) string {
	// Try direct machine_type first.
	if machineType, ok := getStringValue(resourceConfig, "machine_type"); ok && machineType != "" {
		return machineType
	}

	// Try version[].instance_template structure.
	if versions, ok := resourceConfig["version"].([]interface{}); ok && len(versions) > 0 {
		if version, ok := versions[0].(map[string]interface{}); ok {
			if instanceTemplate, ok := getStringValue(version, "instance_template"); ok && instanceTemplate != "" {
				// Instance template reference - we can't resolve it here, but we can try
				// to extract from properties if available.
				_ = instanceTemplate // Placeholder for future template resolution logic
				// For now, return empty and let the user know they need to provide machine_type directly.
			}
		}
	}

	// Try properties.machine_type from version.
	if versions, ok := resourceConfig["version"].([]interface{}); ok && len(versions) > 0 {
		if version, ok := versions[0].(map[string]interface{}); ok {
			if properties, ok := version["properties"].(map[string]interface{}); ok {
				if machineType, ok := getStringValue(properties, "machine_type"); ok && machineType != "" {
					return machineType
				}
			}
		}
	}

	return ""
}

// extractInstanceCount extracts the instance count from target_size or autoscaling configuration.
func (h *InstanceGroupHandler) extractInstanceCount(resourceConfig map[string]interface{}) int {
	// Try target_size first.
	if targetSize, ok := getIntValue(resourceConfig, "target_size"); ok && targetSize > 0 {
		return targetSize
	}

	// Try autoscaling.max_replicas.
	if autoscaling, ok := resourceConfig["autoscaling"].(map[string]interface{}); ok {
		if maxReplicas, ok := getIntValue(autoscaling, "max_replicas"); ok && maxReplicas > 0 {
			return maxReplicas
		}
	}

	return 0
}

// extractRegion extracts the GCP region from the resource configuration.
func (h *InstanceGroupHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *InstanceGroupHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	// Reuse the same logic from ComputeHandler.
	handler := &ComputeHandler{}
	return handler.calculateMonthlyCost(amount, unit)
}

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

// CloudRunHandler handles cost estimation for Google Cloud Run services.
type CloudRunHandler struct {
	*handlers.BaseHandler
}

// NewCloudRunHandler creates a new Cloud Run handler.
func NewCloudRunHandler() *CloudRunHandler {
	return &CloudRunHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_cloud_run_service",
			[]string{"location", "template"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Cloud Run service.
// Cloud Run costs are based on CPU and memory allocation, plus request processing.
// For MVP, this estimates base costs based on CPU and memory configuration.
func (h *CloudRunHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "us-central1" // Default region
	}

	// Extract CPU and memory from template.
	cpu, memory := h.extractCPUMemory(resourceConfig)
	if cpu == "" && memory == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing CPU and memory configuration in template",
		}, nil
	}

	// Build SKU for lookup: use CPU and memory if available, or just CPU
	sku := cpu
	if memory != "" {
		sku = fmt.Sprintf("%s-%s", cpu, memory)
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "cloudrun",
		SKU:      sku,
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
		// Cloud Run costs are mostly usage-based (CPU-seconds, memory-seconds, requests).
		// For MVP, return placeholder estimate.
		details := fmt.Sprintf("Cloud Run Service - CPU: %s, Memory: %s, Location: %s. Note: Cloud Run costs are usage-based (CPU-seconds, memory-seconds, requests). Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", cpu, memory, location)
		if cpu == "" {
			details = fmt.Sprintf("Cloud Run Service - Memory: %s, Location: %s. Note: Cloud Run costs are usage-based. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", memory, location)
		}

		return &handlers.Estimate{
			Cost:       0, // Placeholder - requires usage data
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// If pricing is found, calculate monthly cost.
	// This would typically be a base cost, with usage costs handled separately.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceEstimate // Even with pricing, usage costs are unknown
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Cloud Run Service - CPU: %s, Memory: %s, Location: %s. Base cost only - usage costs (CPU-seconds, memory-seconds, requests) require a usage profile. Use --usage-profile or --usage-file to estimate usage costs", cpu, memory, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractCPUMemory extracts CPU and memory from the Cloud Run service template.
func (h *CloudRunHandler) extractCPUMemory(resourceConfig map[string]interface{}) (cpu, memory string) {
	// Try template.containers[0].resources block.
	if template, ok := resourceConfig["template"].(map[string]interface{}); ok {
		if containers, ok := template["containers"].([]interface{}); ok && len(containers) > 0 {
			if container, ok := containers[0].(map[string]interface{}); ok {
				if resources, ok := container["resources"].(map[string]interface{}); ok {
					if limits, ok := resources["limits"].(map[string]interface{}); ok {
						if cpuVal, ok := getStringValue(limits, "cpu"); ok {
							cpu = cpuVal
						}
						if memoryVal, ok := getStringValue(limits, "memory"); ok {
							memory = memoryVal
						}
					}
				}
			}
		}
	}

	// Try direct template.resources (alternative structure).
	if template, ok := resourceConfig["template"].(map[string]interface{}); ok {
		if resources, ok := template["resources"].(map[string]interface{}); ok {
			if limits, ok := resources["limits"].(map[string]interface{}); ok {
				if cpuVal, ok := getStringValue(limits, "cpu"); ok && cpu == "" {
					cpu = cpuVal
				}
				if memoryVal, ok := getStringValue(limits, "memory"); ok && memory == "" {
					memory = memoryVal
				}
			}
		}
	}

	return cpu, memory
}

// extractLocation extracts the GCP location from the resource configuration.
func (h *CloudRunHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeZoneToRegion(location)
	}

	// Try provider config.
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

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *CloudRunHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle per-second pricing first.
	if strings.Contains(unit, "/s") || strings.Contains(unit, "sec") || strings.Contains(unit, "second") {
		if !strings.Contains(unit, "request") {
			return amount * 2592000
		}
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle hourly pricing.
	if strings.Contains(unit, "h") && !strings.Contains(unit, "/s") && !strings.Contains(unit, "month") && !strings.Contains(unit, "mo") {
		return amount * 730
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}

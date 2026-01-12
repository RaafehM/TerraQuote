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

// ContainerGroupHandler handles cost estimation for Azure Container Instances (ACI).
type ContainerGroupHandler struct {
	*handlers.BaseHandler
}

// NewContainerGroupHandler creates a new Azure Container Group handler.
func NewContainerGroupHandler() *ContainerGroupHandler {
	return &ContainerGroupHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_container_group",
			[]string{"location"},
			[]string{"vcpu_hours", "memory_gb_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Container Group.
// It extracts CPU, memory, and location from the resource configuration.
// ACI uses vCPU + memory pricing model.
func (h *ContainerGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		// Default to eastus if location cannot be determined.
		location = "eastus"
	}

	// Extract containers configuration.
	containers, ok := resourceConfig["container"].([]interface{})
	if !ok || len(containers) == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: container",
		}, nil
	}

	var totalCPUCost float64
	var totalMemoryCost float64
	var allSources []lookup.Source
	var detailsParts []string

	// Process each container in the group.
	for i, containerItem := range containers {
		container, ok := containerItem.(map[string]interface{})
		if !ok {
			continue
		}

		// Extract resources configuration.
		resources, ok := container["resources"].(map[string]interface{})
		if !ok {
			continue
		}

		// Extract CPU (can be string like "1.0" or number).
		cpuStr, ok := getStringValue(resources, "cpu")
		if !ok {
			// Try as number.
			if cpuVal, ok := resources["cpu"]; ok {
				switch v := cpuVal.(type) {
				case float64:
					cpuStr = strconv.FormatFloat(v, 'f', -1, 64)
				case int:
					cpuStr = strconv.Itoa(v)
				}
			}
		}
		if cpuStr == "" {
			continue
		}

		cpu, err := strconv.ParseFloat(cpuStr, 64)
		if err != nil || cpu <= 0 {
			continue
		}

		// Extract memory (in GB, can be string or number).
		memoryStr, ok := getStringValue(resources, "memory")
		if !ok {
			// Try as number.
			if memoryVal, ok := resources["memory"]; ok {
				switch v := memoryVal.(type) {
				case float64:
					memoryStr = strconv.FormatFloat(v, 'f', -1, 64)
				case int:
					memoryStr = strconv.Itoa(v)
				}
			}
		}
		if memoryStr == "" {
			continue
		}

		memory, err := strconv.ParseFloat(memoryStr, 64)
		if err != nil || memory <= 0 {
			continue
		}

		// Look up vCPU pricing for ACI.
		cpuReq := lookup.Request{
			Provider: pricing.ProviderAzure,
			Service:  "container-instances",
			SKU:      "vCPU",
			Region:   location,
		}

		cpuResult, err := lookupEngine.Lookup(ctx, cpuReq)
		if err == nil && cpuResult.Found {
			cpuMonthlyPrice := calculateMonthlyCost(cpuResult.Price.Amount, cpuResult.Price.Unit)
			totalCPUCost += cpuMonthlyPrice * cpu
			allSources = append(allSources, cpuResult.Source)
		}

		// Look up memory pricing for ACI.
		memoryReq := lookup.Request{
			Provider: pricing.ProviderAzure,
			Service:  "container-instances",
			SKU:      "Memory",
			Region:   location,
		}

		memoryResult, err := lookupEngine.Lookup(ctx, memoryReq)
		if err == nil && memoryResult.Found {
			memoryMonthlyPrice := calculateMonthlyCost(memoryResult.Price.Amount, memoryResult.Price.Unit)
			totalMemoryCost += memoryMonthlyPrice * memory
			if len(allSources) == 0 || allSources[len(allSources)-1] != memoryResult.Source {
				allSources = append(allSources, memoryResult.Source)
			}
		}

		containerName := fmt.Sprintf("container-%d", i+1)
		if name, ok := getStringValue(container, "name"); ok {
			containerName = name
		}

		detailsParts = append(detailsParts, fmt.Sprintf("%s: %.1f vCPU, %.1f GB memory", containerName, cpu, memory))
	}

	if totalCPUCost == 0 && totalMemoryCost == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for Container Instances in region %s", location),
		}, nil
	}

	totalMonthlyCost := totalCPUCost + totalMemoryCost

	// Determine confidence.
	confidence := handlers.ConfidenceExact
	for _, source := range allSources {
		if source == lookup.SourceUnknown {
			confidence = handlers.ConfidenceUnknown
			break
		}
	}

	details := fmt.Sprintf("Container Group: %s, Region: %s. Breakdown: %s", location, location, fmt.Sprintf("%v", detailsParts))

	return &handlers.Estimate{
		Cost:       totalMonthlyCost,
		Confidence: confidence,
		Source:     allSources[0], // Use first source
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
// It checks multiple possible locations: location, provider config.
func (h *ContainerGroupHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

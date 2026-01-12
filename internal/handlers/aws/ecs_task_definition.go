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

// ECSTaskDefinitionHandler handles cost estimation for AWS ECS task definitions.
// For Fargate: calculates cost based on vCPU and memory.
// Note: Task definitions are typically used by ECS services, so this handler provides
// cost estimation when a task definition is created independently.
type ECSTaskDefinitionHandler struct {
	*handlers.BaseHandler
}

// NewECSTaskDefinitionHandler creates a new ECS task definition handler.
func NewECSTaskDefinitionHandler() *ECSTaskDefinitionHandler {
	return &ECSTaskDefinitionHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_ecs_task_definition",
			[]string{"region"},
			[]string{"vcpu_hours", "memory_gb_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS ECS task definition.
// For Fargate: calculates cost based on vCPU and memory.
// For EC2: returns $0 (costs come from underlying EC2 instances).
func (h *ECSTaskDefinitionHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Extract requires_compatibilities to determine if Fargate.
	requiresCompatibilities, ok := resourceConfig["requires_compatibilities"].([]interface{})
	isFargate := false
	if ok {
		for _, compat := range requiresCompatibilities {
			if compatStr, ok := compat.(string); ok && strings.ToUpper(compatStr) == "FARGATE" {
				isFargate = true
				break
			}
		}
	}

	// If not Fargate, return $0 (costs come from EC2).
	if !isFargate {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceExact,
			Source:     lookup.SourceUnknown,
			Details:    "ECS task definition for EC2: costs come from underlying EC2 instances",
		}, nil
	}

	// Extract CPU and memory.
	cpu, memory := h.extractCPUMemory(resourceConfig)

	if cpu == "" || memory == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attributes: cpu and/or memory (required for Fargate)",
		}, nil
	}

	// Parse CPU (can be "256", "512", "1024", "2048", "4096", "8192", "16384")
	cpuValue, err := strconv.Atoi(cpu)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("invalid cpu value: %s", cpu),
		}, nil
	}

	// Convert CPU from units (256 = 0.25 vCPU) to vCPU.
	vCPU := float64(cpuValue) / 1024.0

	// Parse memory (in MB, e.g., "512", "1024", "2048")
	memoryValue, err := strconv.Atoi(strings.TrimSuffix(strings.ToUpper(memory), "MB"))
	if err != nil {
		// Try parsing as-is
		if mem, err2 := strconv.Atoi(memory); err2 == nil {
			memoryValue = mem
		} else {
			return &handlers.Estimate{
				Cost:       0,
				Confidence: handlers.ConfidenceUnknown,
				Source:     lookup.SourceUnknown,
				Details:    fmt.Sprintf("invalid memory value: %s", memory),
			}, nil
		}
	}

	// Convert memory from MB to GB.
	memoryGB := float64(memoryValue) / 1024.0

	// Look up Fargate vCPU pricing.
	vCPUReq := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "ecs",
		SKU:      "Fargate-vCPU",
		Region:   region,
	}

	vCPUResult, err := lookupEngine.Lookup(ctx, vCPUReq)
	if err != nil || !vCPUResult.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Fargate vCPU pricing not found for region %s", region),
		}, nil
	}

	// Look up Fargate memory pricing.
	memoryReq := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "ecs",
		SKU:      "Fargate-Memory",
		Region:   region,
	}

	memoryResult, err := lookupEngine.Lookup(ctx, memoryReq)
	if err != nil || !memoryResult.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Fargate memory pricing not found for region %s", region),
		}, nil
	}

	// Calculate hourly costs.
	vCPUHourlyCost := vCPUResult.Price.Amount * vCPU
	memoryHourlyCost := memoryResult.Price.Amount * memoryGB

	// Calculate monthly cost (for one task).
	monthlyCost := h.calculateMonthlyCost(vCPUHourlyCost, vCPUResult.Price.Unit) + h.calculateMonthlyCost(memoryHourlyCost, memoryResult.Price.Unit)

	// Determine confidence.
	confidence := handlers.ConfidenceExact
	if vCPUResult.Source == lookup.SourceUnknown || memoryResult.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("ECS Task Definition (Fargate): %.2f vCPU, %.2f GB memory, Region: %s",
		vCPU, memoryGB, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     vCPUResult.Source,
		Details:    details,
	}, nil
}

// extractCPUMemory extracts CPU and memory from the task definition configuration.
func (h *ECSTaskDefinitionHandler) extractCPUMemory(resourceConfig map[string]interface{}) (cpu, memory string) {
	// Try cpu and memory at task definition level (for Fargate).
	if cpuVal, ok := getStringValue(resourceConfig, "cpu"); ok {
		cpu = cpuVal
	}
	if memoryVal, ok := getStringValue(resourceConfig, "memory"); ok {
		memory = memoryVal
	}

	// Try container definitions (first container).
	if containerDefs, ok := resourceConfig["container_definitions"].([]interface{}); ok && len(containerDefs) > 0 {
		if container, ok := containerDefs[0].(map[string]interface{}); ok {
			if cpuVal, ok := getStringValue(container, "cpu"); ok && cpu == "" {
				cpu = cpuVal
			}
			if memoryVal, ok := getStringValue(container, "memory"); ok && memory == "" {
				memory = memoryVal
			}
		}
	}

	return cpu, memory
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *ECSTaskDefinitionHandler) extractRegion(resourceConfig map[string]interface{}) string {
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *ECSTaskDefinitionHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount * 730
}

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

// ECSServiceHandler handles cost estimation for AWS ECS services.
// Costs depend on launch type: Fargate (vCPU + memory) or EC2 (no additional cost, uses underlying EC2).
type ECSServiceHandler struct {
	*handlers.BaseHandler
}

// NewECSServiceHandler creates a new ECS service handler.
func NewECSServiceHandler() *ECSServiceHandler {
	return &ECSServiceHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_ecs_service",
			[]string{"region"},
			[]string{"vcpu_hours", "memory_gb_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS ECS service.
// For Fargate: calculates cost based on vCPU and memory from task definition.
// For EC2: returns $0 (costs come from underlying EC2 instances).
func (h *ECSServiceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract launch type.
	launchType, ok := getStringValue(resourceConfig, "launch_type")
	if !ok || launchType == "" {
		// Default to EC2 if not specified.
		launchType = "EC2"
	}

	// If EC2 launch type, return $0 (costs come from EC2 instances).
	if strings.ToUpper(launchType) == "EC2" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceExact,
			Source:     lookup.SourceUnknown,
			Details:    "ECS service with EC2 launch type: costs come from underlying EC2 instances",
		}, nil
	}

	// For Fargate, extract CPU and memory from task definition.
	if strings.ToUpper(launchType) != "FARGATE" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("unsupported launch type: %s", launchType),
		}, nil
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Extract desired count.
	desiredCount := h.extractIntValue(resourceConfig, "desired_count")
	if desiredCount <= 0 {
		desiredCount = 1 // Default to 1
	}

	// Extract CPU and memory from task definition reference or inline configuration.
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

	// Calculate monthly cost per task.
	monthlyCostPerTask := h.calculateMonthlyCost(vCPUHourlyCost, vCPUResult.Price.Unit) + h.calculateMonthlyCost(memoryHourlyCost, memoryResult.Price.Unit)

	// Multiply by desired count.
	totalMonthlyCost := monthlyCostPerTask * float64(desiredCount)

	// Determine confidence.
	confidence := handlers.ConfidenceExact
	if vCPUResult.Source == lookup.SourceUnknown || memoryResult.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("ECS Service (Fargate): %d tasks, %.2f vCPU, %.2f GB memory per task, Region: %s. Cost per task: $%.2f/month",
		desiredCount, vCPU, memoryGB, region, monthlyCostPerTask)

	return &handlers.Estimate{
		Cost:       totalMonthlyCost,
		Confidence: confidence,
		Source:     vCPUResult.Source,
		Details:    details,
	}, nil
}

// extractCPUMemory extracts CPU and memory from the ECS service configuration.
func (h *ECSServiceHandler) extractCPUMemory(resourceConfig map[string]interface{}) (cpu, memory string) {
	// Try network_configuration.awsvpc_configuration (for Fargate).
	// CPU and memory are typically in task definition, not in network config.
	if networkConfig, ok := resourceConfig["network_configuration"].(map[string]interface{}); ok {
		if _, hasAwsVPC := networkConfig["awsvpc_configuration"].(map[string]interface{}); hasAwsVPC {
			// Network config exists, but CPU/memory are in task definition.
			_ = hasAwsVPC // Placeholder for future network config processing
		}
	}

	// Try task_definition reference (might be inline or reference).
	if taskDef, ok := resourceConfig["task_definition"].(map[string]interface{}); ok {
		// Inline task definition.
		if containerDefs, ok := taskDef["container_definitions"].([]interface{}); ok && len(containerDefs) > 0 {
			if container, ok := containerDefs[0].(map[string]interface{}); ok {
				if cpuVal, ok := getStringValue(container, "cpu"); ok {
					cpu = cpuVal
				}
				if memoryVal, ok := getStringValue(container, "memory"); ok {
					memory = memoryVal
				}
			}
		}

		// Try cpu and memory at task definition level (for Fargate).
		if cpuVal, ok := getStringValue(taskDef, "cpu"); ok && cpu == "" {
			cpu = cpuVal
		}
		if memoryVal, ok := getStringValue(taskDef, "memory"); ok && memory == "" {
			memory = memoryVal
		}
	}

	// Try direct cpu and memory attributes (some configurations).
	if cpuVal, ok := getStringValue(resourceConfig, "cpu"); ok && cpu == "" {
		cpu = cpuVal
	}
	if memoryVal, ok := getStringValue(resourceConfig, "memory"); ok && memory == "" {
		memory = memoryVal
	}

	return cpu, memory
}

// extractIntValue extracts an integer value from a map.
func (h *ECSServiceHandler) extractIntValue(m map[string]interface{}, key string) int {
	if value, ok := m[key]; ok {
		switch v := value.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		}
	}

	if value, ok := getStringValue(m, key); ok {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}

	return 0
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *ECSServiceHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *ECSServiceHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount * 730
}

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

// FargateHandler handles cost estimation for AWS Fargate resources.
// Fargate pricing is based on vCPU and memory allocation.
// Note: Fargate is typically used through ECS services and task definitions,
// but this handler provides direct Fargate cost estimation.
type FargateHandler struct {
	*handlers.BaseHandler
}

// NewFargateHandler creates a new Fargate handler.
func NewFargateHandler() *FargateHandler {
	return &FargateHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_fargate",
			[]string{"region"},
			[]string{"vcpu_hours", "memory_gb_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for AWS Fargate resources.
// It extracts vCPU and memory allocation and calculates costs based on Fargate pricing.
func (h *FargateHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Extract CPU and memory.
	cpu, memory := h.extractCPUMemory(resourceConfig)

	if cpu == "" || memory == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attributes: cpu and/or memory",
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

	// Extract count (number of tasks/containers).
	count := h.extractIntValue(resourceConfig, "count")
	if count <= 0 {
		count = 1 // Default to 1
	}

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

	// Multiply by count.
	totalMonthlyCost := monthlyCostPerTask * float64(count)

	// Determine confidence.
	confidence := handlers.ConfidenceExact
	if vCPUResult.Source == lookup.SourceUnknown || memoryResult.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Fargate: %d tasks, %.2f vCPU, %.2f GB memory per task, Region: %s. Cost per task: $%.2f/month",
		count, vCPU, memoryGB, region, monthlyCostPerTask)

	return &handlers.Estimate{
		Cost:       totalMonthlyCost,
		Confidence: confidence,
		Source:     vCPUResult.Source,
		Details:    details,
	}, nil
}

// extractCPUMemory extracts CPU and memory from the resource configuration.
func (h *FargateHandler) extractCPUMemory(resourceConfig map[string]interface{}) (cpu, memory string) {
	// Try direct cpu and memory attributes.
	if cpuVal, ok := getStringValue(resourceConfig, "cpu"); ok {
		cpu = cpuVal
	}
	if memoryVal, ok := getStringValue(resourceConfig, "memory"); ok {
		memory = memoryVal
	}

	return cpu, memory
}

// extractIntValue extracts an integer value from a map.
func (h *FargateHandler) extractIntValue(m map[string]interface{}, key string) int {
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
func (h *FargateHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *FargateHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount * 730
}

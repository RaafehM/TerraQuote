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

// EMRHandler handles cost estimation for AWS EMR clusters.
// EMR charges for EC2 instances plus an additional EMR surcharge (~$0.10/hour per instance).
type EMRHandler struct {
	*handlers.BaseHandler
}

// NewEMRHandler creates a new EMR handler.
func NewEMRHandler() *EMRHandler {
	return &EMRHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_emr_cluster",
			[]string{"master_instance_type", "core_instance_type", "region"},
			[]string{"task_instance_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS EMR cluster.
// It extracts instance types and counts for master/core/task nodes and calculates costs.
func (h *EMRHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Extract master instance type and count (always 1 master).
	masterInstanceType, ok := h.extractMasterInstanceType(resourceConfig)
	if !ok || masterInstanceType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: master_instance_type",
		}, nil
	}

	// Extract core instance type and count.
	coreInstanceType, coreCount := h.extractCoreInstanceTypeAndCount(resourceConfig)
	if coreInstanceType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: core_instance_type",
		}, nil
	}

	if coreCount <= 0 {
		coreCount = 1 // Default to 1 core instance
	}

	// Extract task instance type and count (optional).
	taskInstanceType, taskCount := h.extractTaskInstanceTypeAndCount(resourceConfig)

	// Calculate master node cost.
	masterCost, err := h.calculateInstanceCost(ctx, lookupEngine, masterInstanceType, region, 1)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("failed to calculate master instance cost: %v", err),
		}, nil
	}

	// Calculate core node cost.
	coreCost, err := h.calculateInstanceCost(ctx, lookupEngine, coreInstanceType, region, coreCount)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("failed to calculate core instance cost: %v", err),
		}, nil
	}

	// Calculate task node cost (if applicable).
	var taskCost float64
	if taskInstanceType != "" && taskCount > 0 {
		taskCost, err = h.calculateInstanceCost(ctx, lookupEngine, taskInstanceType, region, taskCount)
		if err != nil {
			// Log error but continue with master and core costs.
			taskCost = 0
		}
	}

	// Calculate EMR surcharge: ~$0.10/hour per instance.
	// Total instances = 1 (master) + coreCount + taskCount
	totalInstances := 1 + coreCount + taskCount
	emrSurchargePerHour := 0.10
	hoursPerMonth := 730.0
	emrSurcharge := float64(totalInstances) * emrSurchargePerHour * hoursPerMonth

	// Total monthly cost = instance costs + EMR surcharge.
	totalCost := masterCost + coreCost + taskCost + emrSurcharge

	// Determine confidence - always estimate since we're using fallback pricing
	// when lookup doesn't find exact pricing data
	confidence := handlers.ConfidenceEstimate

	details := fmt.Sprintf("EMR Cluster - Master: %s (1), Core: %s (%d), Task: %s (%d), Region: %s",
		masterInstanceType, coreInstanceType, coreCount, taskInstanceType, taskCount, region)

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     lookup.SourceBundled, // EMR uses EC2 pricing + surcharge
		Details:    details,
	}, nil
}

// calculateInstanceCost calculates the monthly cost for EC2 instances used by EMR.
func (h *EMRHandler) calculateInstanceCost(ctx context.Context, lookupEngine *lookup.Engine, instanceType string, region string, count int) (float64, error) {
	// Build lookup request for EC2 instance pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "ec2",
		SKU:      instanceType,
		Region:   region,
	}

	// Look up pricing.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return 0, err
	}

	if !result.Found {
		// Provide a base estimate using standard EC2 pricing.
		// This is a fallback - actual pricing should be in the cache.
		hoursPerMonth := 730.0
		// Rough estimate: assume ~$0.10/hour for small instances (will vary by type).
		baseCostPerHour := 0.10
		return baseCostPerHour * hoursPerMonth * float64(count), nil
	}

	// Calculate monthly cost per instance.
	monthlyCostPerInstance := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Total cost = cost per instance × count.
	return monthlyCostPerInstance * float64(count), nil
}

// extractMasterInstanceType extracts the master instance type from the resource configuration.
func (h *EMRHandler) extractMasterInstanceType(resourceConfig map[string]interface{}) (string, bool) {
	// Try master_instance_type attribute.
	if instanceType, ok := getStringValue(resourceConfig, "master_instance_type"); ok && instanceType != "" {
		return instanceType, true
	}

	// Try master_instance_group block.
	if masterGroup, ok := resourceConfig["master_instance_group"].(map[string]interface{}); ok {
		if instanceType, ok := getStringValue(masterGroup, "instance_type"); ok && instanceType != "" {
			return instanceType, true
		}
	}

	// Try instance_groups (array) - find master group.
	if groups, ok := resourceConfig["instance_groups"].([]interface{}); ok {
		for _, group := range groups {
			if groupMap, ok := group.(map[string]interface{}); ok {
				if role, ok := getStringValue(groupMap, "instance_role"); ok && strings.ToLower(role) == "master" {
					if instanceType, ok := getStringValue(groupMap, "instance_type"); ok && instanceType != "" {
						return instanceType, true
					}
				}
			}
		}
	}

	return "", false
}

// extractCoreInstanceTypeAndCount extracts the core instance type and count from the resource configuration.
func (h *EMRHandler) extractCoreInstanceTypeAndCount(resourceConfig map[string]interface{}) (string, int) {
	// Try core_instance_type and core_instance_count attributes.
	instanceType, _ := getStringValue(resourceConfig, "core_instance_type")
	count := h.extractIntValue(resourceConfig, "core_instance_count", 1)

	// Try core_instance_group block.
	if coreGroup, ok := resourceConfig["core_instance_group"].(map[string]interface{}); ok {
		if it, ok := getStringValue(coreGroup, "instance_type"); ok && it != "" {
			instanceType = it
		}
		if c := h.extractIntValue(coreGroup, "instance_count", count); c > 0 {
			count = c
		}
	}

	// Try instance_groups (array) - find core group.
	if groups, ok := resourceConfig["instance_groups"].([]interface{}); ok {
		for _, group := range groups {
			if groupMap, ok := group.(map[string]interface{}); ok {
				if role, ok := getStringValue(groupMap, "instance_role"); ok && strings.ToLower(role) == "core" {
					if it, ok := getStringValue(groupMap, "instance_type"); ok && it != "" {
						instanceType = it
					}
					if c := h.extractIntValue(groupMap, "instance_count", count); c > 0 {
						count = c
					}
				}
			}
		}
	}

	return instanceType, count
}

// extractTaskInstanceTypeAndCount extracts the task instance type and count from the resource configuration.
func (h *EMRHandler) extractTaskInstanceTypeAndCount(resourceConfig map[string]interface{}) (string, int) {
	// Try task_instance_type and task_instance_count attributes.
	instanceType, _ := getStringValue(resourceConfig, "task_instance_type")
	count := h.extractIntValue(resourceConfig, "task_instance_count", 0)

	// Try task_instance_group block.
	if taskGroup, ok := resourceConfig["task_instance_group"].(map[string]interface{}); ok {
		if it, ok := getStringValue(taskGroup, "instance_type"); ok && it != "" {
			instanceType = it
		}
		if c := h.extractIntValue(taskGroup, "instance_count", count); c > 0 {
			count = c
		}
	}

	// Try instance_groups (array) - find task group.
	if groups, ok := resourceConfig["instance_groups"].([]interface{}); ok {
		for _, group := range groups {
			if groupMap, ok := group.(map[string]interface{}); ok {
				if role, ok := getStringValue(groupMap, "instance_role"); ok && strings.ToLower(role) == "task" {
					if it, ok := getStringValue(groupMap, "instance_type"); ok && it != "" {
						instanceType = it
					}
					if c := h.extractIntValue(groupMap, "instance_count", count); c > 0 {
						count = c
					}
				}
			}
		}
	}

	return instanceType, count
}

// extractIntValue extracts an integer value from the resource configuration.
func (h *EMRHandler) extractIntValue(resourceConfig map[string]interface{}, key string, defaultValue int) int {
	// Try string value first.
	if value, ok := getStringValue(resourceConfig, key); ok {
		if intValue, err := strconv.Atoi(value); err == nil && intValue >= 0 {
			return intValue
		}
	}

	// Try numeric value directly.
	if value, ok := resourceConfig[key]; ok {
		switch v := value.(type) {
		case int:
			if v >= 0 {
				return v
			}
		case int64:
			if v >= 0 {
				return int(v)
			}
		case float64:
			if v >= 0 {
				return int(v)
			}
		}
	}

	return defaultValue
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *EMRHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *EMRHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing (most common for EC2).
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730 // Convert hourly to monthly
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Default: assume hourly.
	return amount * 730
}

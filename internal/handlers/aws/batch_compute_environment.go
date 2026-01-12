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

// BatchComputeEnvironmentHandler handles cost estimation for AWS Batch compute environments.
// Costs depend on compute resources: EC2 instances or Fargate.
type BatchComputeEnvironmentHandler struct {
	*handlers.BaseHandler
}

// NewBatchComputeEnvironmentHandler creates a new Batch compute environment handler.
func NewBatchComputeEnvironmentHandler() *BatchComputeEnvironmentHandler {
	return &BatchComputeEnvironmentHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_batch_compute_environment",
			[]string{"region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Batch compute environment.
// It extracts compute resources (EC2 or Fargate) and calculates costs accordingly.
// Note: Actual costs depend on job execution (usage-based), so this provides an estimate
// based on the compute environment configuration.
func (h *BatchComputeEnvironmentHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Extract compute resources.
	computeResources, ok := resourceConfig["compute_resources"].(map[string]interface{})
	if !ok {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: compute_resources",
		}, nil
	}

	// Check if Fargate configuration is present.
	if fargateConfig, ok := computeResources["fargate_configuration"].(map[string]interface{}); ok {
		return h.estimateFargateCost(ctx, fargateConfig, region, lookupEngine)
	}

	// Check for EC2 instance types.
	if instanceTypes, ok := computeResources["instance_types"].([]interface{}); ok && len(instanceTypes) > 0 {
		return h.estimateEC2Cost(ctx, instanceTypes, computeResources, region, lookupEngine)
	}

	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     lookup.SourceUnknown,
		Details:    "unable to determine compute type: neither Fargate nor EC2 instance types found",
	}, nil
}

// estimateFargateCost estimates cost for Fargate-based compute environment.
func (h *BatchComputeEnvironmentHandler) estimateFargateCost(ctx context.Context, fargateConfig map[string]interface{}, region string, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract platform version (optional).
	platformVersion, _ := getStringValue(fargateConfig, "platform_version")

	// For Batch with Fargate, we need to estimate based on typical job requirements.
	// Since actual CPU/memory depends on jobs, we'll use a conservative estimate.
	// In practice, this would need job-level configuration.

	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceEstimate,
		Source:     lookup.SourceUnknown,
		Details:    fmt.Sprintf("Batch compute environment with Fargate (platform: %s): actual costs depend on job execution. Use ECS Fargate handlers for task-level cost estimation.", platformVersion),
	}, nil
}

// estimateEC2Cost estimates cost for EC2-based compute environment.
func (h *BatchComputeEnvironmentHandler) estimateEC2Cost(ctx context.Context, instanceTypes []interface{}, computeResources map[string]interface{}, region string, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract min/max vCPUs or desired vCPUs.
	minVCPUs := h.extractIntValue(computeResources, "min_vcpus")
	maxVCPUs := h.extractIntValue(computeResources, "max_vcpus")
	desiredVCPUs := h.extractIntValue(computeResources, "desired_vcpus")

	// Use desired if available, otherwise use min as estimate.
	targetVCPUs := desiredVCPUs
	if targetVCPUs == 0 {
		targetVCPUs = minVCPUs
	}
	if targetVCPUs == 0 {
		targetVCPUs = 1 // Default to 1 vCPU
	}

	var totalMonthlyCost float64
	var allSources []lookup.Source
	var detailsParts []string

	// Process each instance type.
	for _, instanceTypeItem := range instanceTypes {
		instanceType, ok := instanceTypeItem.(string)
		if !ok {
			continue
		}

		// Look up pricing for this instance type.
		req := lookup.Request{
			Provider: pricing.ProviderAWS,
			Service:  "ec2",
			SKU:      instanceType,
			Region:   region,
		}

		result, err := lookupEngine.Lookup(ctx, req)
		if err != nil || !result.Found {
			continue
		}

		// Calculate hourly price.
		hourlyPrice := result.Price.Amount

		// For simplicity, distribute vCPUs evenly across instance types.
		// In practice, you'd need to know the vCPU count per instance type.
		instanceTypeVCPUs := targetVCPUs / len(instanceTypes)
		if instanceTypeVCPUs == 0 {
			instanceTypeVCPUs = 1
		}

		// Estimate instance count (rough estimate: assume 2 vCPUs per instance on average).
		estimatedInstances := instanceTypeVCPUs / 2
		if estimatedInstances == 0 {
			estimatedInstances = 1
		}

		// Calculate monthly cost.
		monthlyCost := h.calculateMonthlyCost(hourlyPrice, result.Price.Unit) * float64(estimatedInstances)
		totalMonthlyCost += monthlyCost
		allSources = append(allSources, result.Source)

		detailsParts = append(detailsParts, fmt.Sprintf("%s: $%.2f/month (estimated %d instances)", instanceType, monthlyCost, estimatedInstances))
	}

	if totalMonthlyCost == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "unable to calculate compute environment cost: no valid instance types found",
		}, nil
	}

	// Determine confidence.
	confidence := handlers.ConfidenceEstimate // Always estimate for Batch (depends on job execution)
	for _, source := range allSources {
		if source == lookup.SourceUnknown {
			confidence = handlers.ConfidenceEstimate
			break
		}
	}

	details := fmt.Sprintf("Batch Compute Environment (EC2): Target vCPUs: %d (min: %d, max: %d), Region: %s. Breakdown: %s. Note: Actual costs depend on job execution.",
		targetVCPUs, minVCPUs, maxVCPUs, region, fmt.Sprintf("%v", detailsParts))

	return &handlers.Estimate{
		Cost:       totalMonthlyCost,
		Confidence: confidence,
		Source:     allSources[0],
		Details:    details,
	}, nil
}

// extractIntValue extracts an integer value from a map.
func (h *BatchComputeEnvironmentHandler) extractIntValue(m map[string]interface{}, key string) int {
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
func (h *BatchComputeEnvironmentHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *BatchComputeEnvironmentHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount * 730
}

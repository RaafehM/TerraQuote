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

// EC2FleetHandler handles cost estimation for AWS EC2 Fleet resources.
type EC2FleetHandler struct {
	*handlers.BaseHandler
}

// NewEC2FleetHandler creates a new EC2 Fleet handler.
func NewEC2FleetHandler() *EC2FleetHandler {
	return &EC2FleetHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_ec2_fleet",
			[]string{"region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS EC2 Fleet.
// It extracts fleet configuration including launch template, target capacity, and spot/on-demand mix.
func (h *EC2FleetHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Extract target capacity specification.
	targetCapacitySpec, ok := resourceConfig["target_capacity_specification"].(map[string]interface{})
	if !ok {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: target_capacity_specification",
		}, nil
	}

	// Extract total target capacity.
	totalCapacity := h.extractIntValue(targetCapacitySpec, "total_target_capacity")
	if totalCapacity <= 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing or invalid total_target_capacity",
		}, nil
	}

	// Extract launch template configuration.
	launchTemplateConfig, ok := resourceConfig["launch_template_config"].([]interface{})
	if !ok || len(launchTemplateConfig) == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: launch_template_config",
		}, nil
	}

	// Extract on-demand and spot capacity from target capacity specification.
	onDemandTargetCapacity := h.extractIntValue(targetCapacitySpec, "on_demand_target_capacity")
	spotTargetCapacity := h.extractIntValue(targetCapacitySpec, "spot_target_capacity")

	// If not specified, assume all on-demand.
	if onDemandTargetCapacity == 0 && spotTargetCapacity == 0 {
		onDemandTargetCapacity = totalCapacity
	}

	var totalMonthlyCost float64
	var allSources []lookup.Source
	var detailsParts []string

	// Process each launch template configuration.
	for _, ltConfigItem := range launchTemplateConfig {
		ltConfig, ok := ltConfigItem.(map[string]interface{})
		if !ok {
			continue
		}

		// Extract launch template spec (for reference, not used in pricing calculation).
		if _, ok := ltConfig["launch_template_specification"].(map[string]interface{}); !ok {
			continue
		}

		// Extract instance type overrides.
		overrides, ok := ltConfig["overrides"].([]interface{})
		if !ok || len(overrides) == 0 {
			// No overrides, try to get instance type from launch template reference.
			// For now, we'll skip if no overrides are provided.
			continue
		}

		// Process each override.
		for _, overrideItem := range overrides {
			override, ok := overrideItem.(map[string]interface{})
			if !ok {
				continue
			}

			instanceType, ok := getStringValue(override, "instance_type")
			if !ok || instanceType == "" {
				continue
			}

			// Extract allocation strategy (on-demand vs spot).
			allocationStrategy := h.extractAllocationStrategy(override, targetCapacitySpec)

			// Calculate capacity for this instance type.
			// For simplicity, distribute capacity evenly across instance types.
			instanceTypeCapacity := totalCapacity / len(overrides)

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

			// Apply spot discount if applicable (spot prices are typically 50-90% of on-demand).
			if allocationStrategy == "spot" {
				hourlyPrice = hourlyPrice * 0.7 // Use 70% as average spot discount
			}

			// Calculate monthly cost for this instance type.
			monthlyCost := h.calculateMonthlyCost(hourlyPrice, result.Price.Unit) * float64(instanceTypeCapacity)
			totalMonthlyCost += monthlyCost
			allSources = append(allSources, result.Source)

			detailsParts = append(detailsParts, fmt.Sprintf("%s: $%.2f/month (capacity: %d, strategy: %s)", instanceType, monthlyCost, instanceTypeCapacity, allocationStrategy))
		}
	}

	if totalMonthlyCost == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "unable to calculate fleet cost: no valid instance types found",
		}, nil
	}

	// Determine confidence based on sources.
	confidence := handlers.ConfidenceExact
	for _, source := range allSources {
		if source == lookup.SourceUnknown {
			confidence = handlers.ConfidenceEstimate
			break
		}
	}

	details := fmt.Sprintf("EC2 Fleet: Total Capacity: %d (On-Demand: %d, Spot: %d), Region: %s. Breakdown: %s",
		totalCapacity, onDemandTargetCapacity, spotTargetCapacity, region, fmt.Sprintf("%v", detailsParts))

	return &handlers.Estimate{
		Cost:       totalMonthlyCost,
		Confidence: confidence,
		Source:     allSources[0], // Use first source
		Details:    details,
	}, nil
}

// extractAllocationStrategy determines if an instance should use spot or on-demand pricing.
func (h *EC2FleetHandler) extractAllocationStrategy(override map[string]interface{}, targetCapacitySpec map[string]interface{}) string {
	// Check override for allocation strategy.
	if strategy, ok := getStringValue(override, "allocation_strategy"); ok {
		if strategy == "spot" || strategy == "spot-price" {
			return "spot"
		}
	}

	// Check if spot target capacity is specified and greater than 0.
	if spotCapacity := h.extractIntValue(targetCapacitySpec, "spot_target_capacity"); spotCapacity > 0 {
		// For simplicity, assume mixed allocation if both are specified.
		// In a real implementation, you'd need to track which instances are spot vs on-demand.
		return "mixed"
	}

	return "on-demand"
}

// extractIntValue extracts an integer value from a map.
func (h *EC2FleetHandler) extractIntValue(m map[string]interface{}, key string) int {
	// Try direct numeric value.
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

	// Try string value.
	if value, ok := getStringValue(m, key); ok {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}

	return 0
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *EC2FleetHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *EC2FleetHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount * 730
}

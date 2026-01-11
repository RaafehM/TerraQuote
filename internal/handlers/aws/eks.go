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

// EKSHandler handles cost estimation for AWS EKS clusters and node groups.
// This handler supports both aws_eks_cluster and aws_eks_node_group resources.
type EKSHandler struct {
	*handlers.BaseHandler
}

// NewEKSClusterHandler creates a new EKS handler for clusters.
func NewEKSClusterHandler() *EKSHandler {
	return &EKSHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_eks_cluster",
			[]string{"cluster_name", "region"},
		),
	}
}

// NewEKSNodeGroupHandler creates a new EKS handler for node groups.
func NewEKSNodeGroupHandler() *EKSHandler {
	return &EKSHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_eks_node_group",
			[]string{"instance_type", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS EKS cluster or node group.
// For clusters, it estimates the cluster management cost.
// For node groups, it estimates the node instance costs.
func (h *EKSHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	resourceType := h.ResourceType()

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	if resourceType == "aws_eks_cluster" {
		return h.estimateClusterCost(ctx, resourceConfig, lookupEngine, region)
	}

	// Handle node group.
	return h.estimateNodeGroupCost(ctx, resourceConfig, lookupEngine, region)
}

// estimateClusterCost estimates the cost for an EKS cluster.
// EKS charges $0.10 per hour per cluster (~$73/month).
func (h *EKSHandler) estimateClusterCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine, region string) (*handlers.Estimate, error) {
	// Build lookup request for EKS cluster pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "eks",
		SKU:      "cluster",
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
		// EKS cluster cost: $0.10 per hour = ~$73 per month
		baseCost := 73.0

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    "estimated EKS cluster management cost (~$73/month per cluster)",
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("EKS Cluster, Region: %s", region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// estimateNodeGroupCost estimates the cost for an EKS node group.
// Node costs are based on the EC2 instance types used.
func (h *EKSHandler) estimateNodeGroupCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine, region string) (*handlers.Estimate, error) {
	// Extract instance types from node group configuration.
	instanceTypes := h.extractInstanceTypes(resourceConfig)
	if len(instanceTypes) == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing instance type configuration",
		}, nil
	}

	// Extract scaling configuration.
	desiredSize, _ := h.extractScalingValue(resourceConfig, "desired_size")
	minSize, _ := h.extractScalingValue(resourceConfig, "min_size")
	_, _ = h.extractScalingValue(resourceConfig, "max_size") // maxSize not used in calculation but extracted for completeness

	// Use desired_size if available, otherwise use min_size, otherwise default to 1.
	nodeCount := 1
	if desiredSize > 0 {
		nodeCount = desiredSize
	} else if minSize > 0 {
		nodeCount = minSize
	}

	// For simplicity, estimate cost for the first instance type.
	// In a real scenario, you might want to estimate for all instance types.
	instanceType := instanceTypes[0]

	// Look up EC2 pricing for the instance type.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "ec2",
		SKU:      instanceType,
		Region:   region,
	}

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
			Details:    fmt.Sprintf("pricing not found for instance type %s in region %s", instanceType, region),
		}, nil
	}

	// Calculate monthly cost per node, then multiply by node count.
	monthlyCostPerNode := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
	totalCost := monthlyCostPerNode * float64(nodeCount)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("EKS Node Group: %d nodes of type %s, Region: %s", nodeCount, instanceType, region)

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractInstanceTypes extracts instance types from the node group configuration.
func (h *EKSHandler) extractInstanceTypes(resourceConfig map[string]interface{}) []string {
	var instanceTypes []string

	// Try "instance_types" (array).
	if types, ok := resourceConfig["instance_types"]; ok {
		if typeList, ok := types.([]interface{}); ok {
			for _, t := range typeList {
				if typeStr, ok := getStringValue(map[string]interface{}{"type": t}, "type"); ok {
					instanceTypes = append(instanceTypes, typeStr)
				}
			}
		}
	}

	// Try "instance_type" (single value).
	if instanceType, ok := getStringValue(resourceConfig, "instance_type"); ok && instanceType != "" {
		instanceTypes = append(instanceTypes, instanceType)
	}

	return instanceTypes
}

// extractScalingValue extracts a scaling configuration value (desired_size, min_size, max_size).
func (h *EKSHandler) extractScalingValue(resourceConfig map[string]interface{}, key string) (int, bool) {
	// Try direct attribute.
	if value, ok := getStringValue(resourceConfig, key); ok {
		if intValue, err := strconv.Atoi(value); err == nil && intValue > 0 {
			return intValue, true
		}
	}

	// Try numeric value directly.
	if value, ok := resourceConfig[key]; ok {
		switch v := value.(type) {
		case int:
			if v > 0 {
				return v, true
			}
		case int64:
			if v > 0 {
				return int(v), true
			}
		case float64:
			if v > 0 {
				return int(v), true
			}
		}
	}

	// Try scaling_config block.
	if scaling, ok := resourceConfig["scaling_config"].(map[string]interface{}); ok {
		return h.extractScalingValue(scaling, key)
	}

	return 0, false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *EKSHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try cluster_name to get region from cluster (if available).
	// For node groups, region might be inherited from cluster.

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *EKSHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing (most common for EC2/EKS).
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

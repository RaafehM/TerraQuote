// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// EKSFargateProfileHandler handles cost estimation for AWS EKS Fargate profiles.
// EKS Fargate pricing is based on vCPU and memory allocation per pod.
// Note: Actual costs depend on pod configuration and usage.
type EKSFargateProfileHandler struct {
	*handlers.BaseHandler
}

// NewEKSFargateProfileHandler creates a new EKS Fargate profile handler.
func NewEKSFargateProfileHandler() *EKSFargateProfileHandler {
	return &EKSFargateProfileHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_eks_fargate_profile",
			[]string{"region"},
			[]string{"vcpu_hours", "memory_gb_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS EKS Fargate profile.
// It extracts vCPU and memory allocation from pod selectors and calculates costs.
// Note: Requires pod configuration to determine actual usage.
func (h *EKSFargateProfileHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Extract selector to identify pods using Fargate.
	// The selector is used to match pods, but actual CPU/memory come from pod specs.
	selector := h.extractSelector(resourceConfig)

	// For cost estimation, we need pod CPU and memory configuration.
	// Since this is typically in the pod spec (not in the Fargate profile),
	// we return an estimate indicating usage data is needed.
	// Fargate pricing: vCPU and memory per hour.
	// Typical pod configurations: 0.25-4 vCPU, 0.5-8 GB memory.

	// Build lookup request for Fargate vCPU pricing.
	vCPUReq := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "eks",
		SKU:      "Fargate-vCPU",
		Region:   region,
	}

	vCPUResult, err := lookupEngine.Lookup(ctx, vCPUReq)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	// Build lookup request for Fargate memory pricing.
	memoryReq := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "eks",
		SKU:      "Fargate-Memory",
		Region:   region,
	}

	memoryResult, err := lookupEngine.Lookup(ctx, memoryReq)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	if !vCPUResult.Found || !memoryResult.Found {
		// Provide a base estimate using standard Fargate pricing.
		// Fargate: ~$0.04048 per vCPU-hour, ~$0.004445 per GB-hour (us-east-1)
		// Example: 1 vCPU, 2 GB memory, 730 hours/month = ~$36.15/month
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("EKS Fargate Profile - Region: %s. Selector: %v. Provide a usage profile with vcpu_hours and memory_gb_hours to estimate costs. Typical: ~$0.04048 per vCPU-hour, ~$0.004445 per GB-hour", region, selector),
		}, nil
	}

	// Return an estimate indicating usage data is needed.
	// Actual cost depends on pod CPU/memory configuration and runtime hours.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceEstimate,
		Source:     vCPUResult.Source,
		Details:    fmt.Sprintf("EKS Fargate Profile - Region: %s. Selector: %v. Provide a usage profile with vcpu_hours and memory_gb_hours to estimate costs. Pricing: $%.5f per vCPU-hour, $%.5f per GB-hour", region, selector, vCPUResult.Price.Amount, memoryResult.Price.Amount),
	}, nil
}

// extractSelector extracts the pod selector from the Fargate profile configuration.
func (h *EKSFargateProfileHandler) extractSelector(resourceConfig map[string]interface{}) map[string]interface{} {
	// Try selector block.
	if selector, ok := resourceConfig["selector"].(map[string]interface{}); ok {
		return selector
	}

	// Try selectors (array).
	if selectors, ok := resourceConfig["selectors"].([]interface{}); ok && len(selectors) > 0 {
		if selector, ok := selectors[0].(map[string]interface{}); ok {
			return selector
		}
	}

	return nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *EKSFargateProfileHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try cluster_name to get region from cluster (if available).
	if clusterName, ok := getStringValue(resourceConfig, "cluster_name"); ok && clusterName != "" {
		// Region might be inferred from cluster, but we can't access it here.
		// For now, we'll rely on provider config.
		_ = clusterName // Placeholder for future cluster-based region detection
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SageMakerEndpointHandler handles cost estimation for AWS SageMaker endpoint configurations.
type SageMakerEndpointHandler struct {
	*handlers.BaseHandler
}

// NewSageMakerEndpointHandler creates a new SageMaker endpoint handler.
func NewSageMakerEndpointHandler() *SageMakerEndpointHandler {
	return &SageMakerEndpointHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_sagemaker_endpoint_configuration",
			[]string{"instance_type", "region"},
			[]string{"inference_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS SageMaker endpoint.
// Endpoint costs depend on instance type, instance count, and inference duration.
func (h *SageMakerEndpointHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract instance configuration.
	instanceType, instanceCount := h.extractInstanceConfig(resourceConfig)
	if instanceType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: production_variants.instance_type",
		}, nil
	}

	if instanceCount <= 0 {
		instanceCount = 1
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "sagemaker",
		SKU:      instanceType,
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

	// Actual cost calculation requires usage data (inference hours) via usage profile.
	details := fmt.Sprintf("SageMaker Endpoint - Instance Type: %s, Instance Count: %d, Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate inference costs", instanceType, instanceCount, region)

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// Return placeholder estimate (requires usage data).
	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractInstanceConfig extracts the instance type and count from the resource configuration.
func (h *SageMakerEndpointHandler) extractInstanceConfig(resourceConfig map[string]interface{}) (string, int) {
	if productionVariants, ok := resourceConfig["production_variants"].([]interface{}); ok && len(productionVariants) > 0 {
		if variant, ok := productionVariants[0].(map[string]interface{}); ok {
			instanceType, _ := getStringValue(variant, "instance_type")
			instanceCount, _ := getIntValue(variant, "initial_instance_count")
			return instanceType, instanceCount
		}
	}
	instanceType, _ := getStringValue(resourceConfig, "instance_type")
	instanceCount, _ := getIntValue(resourceConfig, "instance_count")
	return instanceType, instanceCount
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *SageMakerEndpointHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

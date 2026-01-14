// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SageMakerTrainingHandler handles cost estimation for AWS SageMaker training jobs.
type SageMakerTrainingHandler struct {
	*handlers.BaseHandler
}

// NewSageMakerTrainingHandler creates a new SageMaker training handler.
func NewSageMakerTrainingHandler() *SageMakerTrainingHandler {
	return &SageMakerTrainingHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_sagemaker_training_job",
			[]string{"instance_type", "region"},
			[]string{"training_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS SageMaker training job.
// Training costs depend on instance type, instance count, and training duration.
func (h *SageMakerTrainingHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract instance type.
	instanceType, ok := h.extractInstanceType(resourceConfig)
	if !ok || instanceType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: resource_config.instance_type",
		}, nil
	}

	// Extract instance count.
	instanceCount := h.extractInstanceCount(resourceConfig)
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

	// Actual cost calculation requires usage data (training hours) via usage profile.
	details := fmt.Sprintf("SageMaker Training Job - Instance Type: %s, Instance Count: %d, Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate training costs", instanceType, instanceCount, region)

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

// extractInstanceType extracts the instance type from the resource configuration.
func (h *SageMakerTrainingHandler) extractInstanceType(resourceConfig map[string]interface{}) (string, bool) {
	if resourceConfig, ok := resourceConfig["resource_config"].(map[string]interface{}); ok {
		if instanceType, ok := getStringValue(resourceConfig, "instance_type"); ok && instanceType != "" {
			return instanceType, true
		}
	}
	if instanceType, ok := getStringValue(resourceConfig, "instance_type"); ok && instanceType != "" {
		return instanceType, true
	}
	return "", false
}

// extractInstanceCount extracts the instance count from the resource configuration.
func (h *SageMakerTrainingHandler) extractInstanceCount(resourceConfig map[string]interface{}) int {
	if resourceConfig, ok := resourceConfig["resource_config"].(map[string]interface{}); ok {
		if count, ok := getIntValue(resourceConfig, "instance_count"); ok && count > 0 {
			return count
		}
	}
	if count, ok := getIntValue(resourceConfig, "instance_count"); ok && count > 0 {
		return count
	}
	return 1
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *SageMakerTrainingHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

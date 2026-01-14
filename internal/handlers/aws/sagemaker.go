// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SageMakerHandler handles cost estimation for AWS SageMaker notebook instances.
type SageMakerHandler struct {
	*handlers.BaseHandler
}

// NewSageMakerHandler creates a new SageMaker handler.
func NewSageMakerHandler() *SageMakerHandler {
	return &SageMakerHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_sagemaker_notebook_instance",
			[]string{"instance_type", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS SageMaker notebook instance.
func (h *SageMakerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract instance type.
	instanceType, ok := getStringValue(resourceConfig, "instance_type")
	if !ok || instanceType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: instance_type",
		}, nil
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

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for SageMaker instance type %s in region %s", instanceType, region),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("SageMaker Notebook Instance - Instance Type: %s, Region: %s", instanceType, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *SageMakerHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *SageMakerHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}
	return amount * 730
}

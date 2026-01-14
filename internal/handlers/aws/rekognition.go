// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// RekognitionHandler handles cost estimation for AWS Rekognition collections.
type RekognitionHandler struct {
	*handlers.BaseHandler
}

// NewRekognitionHandler creates a new Rekognition handler.
func NewRekognitionHandler() *RekognitionHandler {
	return &RekognitionHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_rekognition_collection",
			[]string{"region"},
			[]string{"images"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Rekognition collection.
// Rekognition pricing is per image processed.
func (h *RekognitionHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "rekognition",
		SKU:      "image",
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

	details := fmt.Sprintf("Rekognition Collection - Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate image processing costs", region)

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

func (h *RekognitionHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

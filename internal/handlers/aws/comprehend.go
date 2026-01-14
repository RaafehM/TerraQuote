// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComprehendHandler handles cost estimation for AWS Comprehend document classifiers.
type ComprehendHandler struct {
	*handlers.BaseHandler
}

// NewComprehendHandler creates a new Comprehend handler.
func NewComprehendHandler() *ComprehendHandler {
	return &ComprehendHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_comprehend_document_classifier",
			[]string{"region"},
			[]string{"documents"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Comprehend document classifier.
// Comprehend pricing is per document processed.
func (h *ComprehendHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "comprehend",
		SKU:      "document",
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

	details := fmt.Sprintf("Comprehend Document Classifier - Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate document processing costs", region)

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

func (h *ComprehendHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

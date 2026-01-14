// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// TranscribeHandler handles cost estimation for AWS Transcribe vocabularies.
type TranscribeHandler struct {
	*handlers.BaseHandler
}

// NewTranscribeHandler creates a new Transcribe handler.
func NewTranscribeHandler() *TranscribeHandler {
	return &TranscribeHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_transcribe_vocabulary",
			[]string{"region"},
			[]string{"transcription_minutes"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Transcribe vocabulary.
// Transcribe pricing is per minute of audio transcribed.
func (h *TranscribeHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "transcribe",
		SKU:      "minute",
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

	details := fmt.Sprintf("Transcribe Vocabulary - Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate transcription costs", region)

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

func (h *TranscribeHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// KinesisFirehoseHandler handles cost estimation for AWS Kinesis Firehose delivery streams.
// Firehose charges per GB of data ingested.
type KinesisFirehoseHandler struct {
	*handlers.BaseHandler
}

// NewKinesisFirehoseHandler creates a new Kinesis Firehose handler.
func NewKinesisFirehoseHandler() *KinesisFirehoseHandler {
	return &KinesisFirehoseHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_kinesis_firehose_delivery_stream",
			[]string{"region"},
			[]string{"data_ingested_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Kinesis Firehose delivery stream.
// It extracts the region from the resource configuration.
// Note: Actual costs depend on data_ingested_gb from usage profile.
func (h *KinesisFirehoseHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request for Firehose pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "firehose",
		SKU:      "ingestion",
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

	details := fmt.Sprintf("Kinesis Firehose Delivery Stream - Region: %s. Provide a usage profile with data_ingested_gb to estimate costs", region)

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0, // Placeholder - requires usage data
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceEstimate,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *KinesisFirehoseHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

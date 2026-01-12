// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SQSHandler handles cost estimation for AWS SQS queues.
// SQS charges per request. Standard queues: $0.40 per million requests.
// FIFO queues: $0.50 per million requests.
type SQSHandler struct {
	*handlers.BaseHandler
}

// NewSQSHandler creates a new SQS handler.
func NewSQSHandler() *SQSHandler {
	return &SQSHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_sqs_queue",
			[]string{"region", "fifo_queue"},
			[]string{"requests"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS SQS queue.
// It extracts the queue type (standard vs FIFO) and region from the resource configuration.
// Note: Actual costs depend on requests from usage profile.
func (h *SQSHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Extract queue type (standard vs FIFO).
	isFIFO := h.extractFIFOQueue(resourceConfig)

	// Build lookup request for SQS pricing.
	sku := "standard-request"
	if isFIFO {
		sku = "fifo-request"
	}

	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "sqs",
		SKU:      sku,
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

	queueType := "Standard"
	if isFIFO {
		queueType = "FIFO"
	}

	details := fmt.Sprintf("SQS Queue - Type: %s, Region: %s. Provide a usage profile with requests to estimate costs", queueType, region)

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

// extractFIFOQueue extracts whether the queue is a FIFO queue.
func (h *SQSHandler) extractFIFOQueue(resourceConfig map[string]interface{}) bool {
	// Try "fifo_queue" boolean attribute.
	if fifo, ok := resourceConfig["fifo_queue"]; ok {
		switch v := fifo.(type) {
		case bool:
			return v
		case string:
			return v == "true" || v == "True" || v == "TRUE"
		}
	}

	// Check if queue name ends with .fifo (FIFO queue naming convention).
	if name, ok := getStringValue(resourceConfig, "name"); ok {
		if len(name) >= 5 && name[len(name)-5:] == ".fifo" {
			return true
		}
	}

	return false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *SQSHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

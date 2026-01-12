// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// CloudWatchLogStreamHandler handles cost estimation for AWS CloudWatch Log Stream.
// CloudWatch Log Streams are free resources - they incur no cost.
type CloudWatchLogStreamHandler struct {
	*handlers.BaseHandler
}

// NewCloudWatchLogStreamHandler creates a new CloudWatch Log Stream handler.
func NewCloudWatchLogStreamHandler() *CloudWatchLogStreamHandler {
	return &CloudWatchLogStreamHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_cloudwatch_log_stream",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for CloudWatch Log Stream (free resource).
func (h *CloudWatchLogStreamHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

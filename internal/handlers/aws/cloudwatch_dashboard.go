// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// CloudWatchDashboardHandler handles cost estimation for AWS CloudWatch Dashboard.
// CloudWatch Dashboards are free resources - they incur no cost.
type CloudWatchDashboardHandler struct {
	*handlers.BaseHandler
}

// NewCloudWatchDashboardHandler creates a new CloudWatch Dashboard handler.
func NewCloudWatchDashboardHandler() *CloudWatchDashboardHandler {
	return &CloudWatchDashboardHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_cloudwatch_dashboard",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for CloudWatch Dashboard (free resource).
func (h *CloudWatchDashboardHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

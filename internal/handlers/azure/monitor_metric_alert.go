// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// MonitorMetricAlertHandler handles cost estimation for Azure Monitor Metric Alert.
// Monitor Metric Alerts are free resources - they incur no cost (basic metrics are free).
type MonitorMetricAlertHandler struct {
	*handlers.BaseHandler
}

// NewMonitorMetricAlertHandler creates a new Monitor Metric Alert handler.
func NewMonitorMetricAlertHandler() *MonitorMetricAlertHandler {
	return &MonitorMetricAlertHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_monitor_metric_alert",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Monitor Metric Alert (free resource).
// Note: Basic monitoring metrics are free, custom metrics may incur costs.
func (h *MonitorMetricAlertHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost (basic metrics are free)",
	}, nil
}

// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// MonitoringUptimeCheckConfigHandler handles cost estimation for GCP MonitoringUptimeCheckConfig.
// MonitoringUptimeCheckConfigs are free resources - they incur no cost.
type MonitoringUptimeCheckConfigHandler struct {
	*handlers.BaseHandler
}

// NewMonitoringUptimeCheckConfigHandler creates a new MonitoringUptimeCheckConfig handler.
func NewMonitoringUptimeCheckConfigHandler() *MonitoringUptimeCheckConfigHandler {
	return &MonitoringUptimeCheckConfigHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_monitoring_uptime_check_config",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for MonitoringUptimeCheckConfig (free resource).
func (h *MonitoringUptimeCheckConfigHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

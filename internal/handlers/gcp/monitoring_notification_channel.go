// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// MonitoringNotificationChannelHandler handles cost estimation for GCP MonitoringNotificationChannel.
// MonitoringNotificationChannels are free resources - they incur no cost.
type MonitoringNotificationChannelHandler struct {
	*handlers.BaseHandler
}

// NewMonitoringNotificationChannelHandler creates a new MonitoringNotificationChannel handler.
func NewMonitoringNotificationChannelHandler() *MonitoringNotificationChannelHandler {
	return &MonitoringNotificationChannelHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_monitoring_notification_channel",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for MonitoringNotificationChannel (free resource).
func (h *MonitoringNotificationChannelHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

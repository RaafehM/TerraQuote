// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// MonitorActionGroupHandler handles cost estimation for Azure Monitor Action Group.
// Monitor Action Groups are free resources - they incur no cost.
type MonitorActionGroupHandler struct {
	*handlers.BaseHandler
}

// NewMonitorActionGroupHandler creates a new Monitor Action Group handler.
func NewMonitorActionGroupHandler() *MonitorActionGroupHandler {
	return &MonitorActionGroupHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_monitor_action_group",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Monitor Action Group (free resource).
func (h *MonitorActionGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

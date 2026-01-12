// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// NetworkWatcherHandler handles cost estimation for Azure Network Watcher.
// Network Watchers are free resources - they incur no cost (basic features are free).
type NetworkWatcherHandler struct {
	*handlers.BaseHandler
}

// NewNetworkWatcherHandler creates a new Network Watcher handler.
func NewNetworkWatcherHandler() *NetworkWatcherHandler {
	return &NetworkWatcherHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_network_watcher",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Network Watcher (free resource).
func (h *NetworkWatcherHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost (basic features are free)",
	}, nil
}

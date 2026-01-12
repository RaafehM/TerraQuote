// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// LaunchConfigurationHandler handles cost estimation for AWS Launch Configuration.
// Launch Configurations are free resources - they incur no cost (costs come from instances).
type LaunchConfigurationHandler struct {
	*handlers.BaseHandler
}

// NewLaunchConfigurationHandler creates a new Launch Configuration handler.
func NewLaunchConfigurationHandler() *LaunchConfigurationHandler {
	return &LaunchConfigurationHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_launch_configuration",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Launch Configuration (free resource).
// Note: Launch configurations are free, but the instances they launch incur costs.
func (h *LaunchConfigurationHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost (costs from instances)",
	}, nil
}

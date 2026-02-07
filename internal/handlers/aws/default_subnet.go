// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// DefaultSubnetHandler handles cost estimation for AWS Default Subnet.
// Default subnets are free resources - they incur no cost.
type DefaultSubnetHandler struct {
	*handlers.BaseHandler
}

// NewDefaultSubnetHandler creates a new Default Subnet handler.
func NewDefaultSubnetHandler() *DefaultSubnetHandler {
	return &DefaultSubnetHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_default_subnet",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Default Subnet (free resource).
func (h *DefaultSubnetHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - default subnet has no cost",
	}, nil
}

// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// DefaultVPCHandler handles cost estimation for AWS Default VPC.
// Default VPCs are free resources - they incur no cost.
type DefaultVPCHandler struct {
	*handlers.BaseHandler
}

// NewDefaultVPCHandler creates a new Default VPC handler.
func NewDefaultVPCHandler() *DefaultVPCHandler {
	return &DefaultVPCHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_default_vpc",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Default VPC (free resource).
func (h *DefaultVPCHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - default VPC has no cost",
	}, nil
}

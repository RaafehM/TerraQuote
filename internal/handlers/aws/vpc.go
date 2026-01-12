// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VPCHandler handles cost estimation for AWS VPC.
// VPCs are free resources - they incur no cost.
type VPCHandler struct {
	*handlers.BaseHandler
}

// NewVPCHandler creates a new VPC handler.
func NewVPCHandler() *VPCHandler {
	return &VPCHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_vpc",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for VPC (free resource).
func (h *VPCHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

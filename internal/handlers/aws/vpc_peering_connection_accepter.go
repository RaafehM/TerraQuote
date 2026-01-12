// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VPCPeeringConnectionAccepterHandler handles cost estimation for AWS VPC Peering Connection Accepter.
// VPC Peering Connection Accepters are free resources - they incur no cost.
type VPCPeeringConnectionAccepterHandler struct {
	*handlers.BaseHandler
}

// NewVPCPeeringConnectionAccepterHandler creates a new VPC Peering Connection Accepter handler.
func NewVPCPeeringConnectionAccepterHandler() *VPCPeeringConnectionAccepterHandler {
	return &VPCPeeringConnectionAccepterHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_vpc_peering_connection_accepter",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for VPC Peering Connection Accepter (free resource).
func (h *VPCPeeringConnectionAccepterHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

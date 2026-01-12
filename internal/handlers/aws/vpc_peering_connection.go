// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VPCPeeringConnectionHandler handles cost estimation for AWS VPC Peering Connection.
// VPC Peering Connections are free resources - they incur no cost (data transfer may have costs).
type VPCPeeringConnectionHandler struct {
	*handlers.BaseHandler
}

// NewVPCPeeringConnectionHandler creates a new VPC Peering Connection handler.
func NewVPCPeeringConnectionHandler() *VPCPeeringConnectionHandler {
	return &VPCPeeringConnectionHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_vpc_peering_connection",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for VPC Peering Connection (free resource).
// Note: VPC peering itself is free, but data transfer may incur costs.
func (h *VPCPeeringConnectionHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost (data transfer may have costs)",
	}, nil
}

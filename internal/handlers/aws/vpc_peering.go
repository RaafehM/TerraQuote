// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VPCPeeringHandler handles cost estimation for AWS VPC Peering Connection.
// VPC Peering Connections are free resources - they incur no cost (data transfer may have costs).
// Note: This is a separate handler from VPCPeeringConnectionHandler for consistency with plan naming.
type VPCPeeringHandler struct {
	*handlers.BaseHandler
}

// NewVPCPeeringHandler creates a new VPC Peering handler.
func NewVPCPeeringHandler() *VPCPeeringHandler {
	return &VPCPeeringHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_vpc_peering",
			[]string{"region"},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for VPC Peering Connection (free resource).
// Note: VPC peering itself is free, but data transfer may incur costs.
func (h *VPCPeeringHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost (data transfer may have costs)",
	}, nil
}

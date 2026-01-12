// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VPCDHCPOptionsHandler handles cost estimation for AWS VPC DHCP Options.
// VPC DHCP Options are free resources - they incur no cost.
type VPCDHCPOptionsHandler struct {
	*handlers.BaseHandler
}

// NewVPCDHCPOptionsHandler creates a new VPC DHCP Options handler.
func NewVPCDHCPOptionsHandler() *VPCDHCPOptionsHandler {
	return &VPCDHCPOptionsHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_vpc_dhcp_options",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for VPC DHCP Options (free resource).
func (h *VPCDHCPOptionsHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

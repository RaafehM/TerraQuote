// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VPCDHCPOptionsAssociationHandler handles cost estimation for AWS VPC DHCP Options Association.
// VPC DHCP Options Associations are free resources - they incur no cost.
type VPCDHCPOptionsAssociationHandler struct {
	*handlers.BaseHandler
}

// NewVPCDHCPOptionsAssociationHandler creates a new VPC DHCP Options Association handler.
func NewVPCDHCPOptionsAssociationHandler() *VPCDHCPOptionsAssociationHandler {
	return &VPCDHCPOptionsAssociationHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_vpc_dhcp_options_association",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for VPC DHCP Options Association (free resource).
func (h *VPCDHCPOptionsAssociationHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

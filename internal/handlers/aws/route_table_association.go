// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// RouteTableAssociationHandler handles cost estimation for AWS Route Table Association.
// Route Table Associations are free resources - they incur no cost.
type RouteTableAssociationHandler struct {
	*handlers.BaseHandler
}

// NewRouteTableAssociationHandler creates a new Route Table Association handler.
func NewRouteTableAssociationHandler() *RouteTableAssociationHandler {
	return &RouteTableAssociationHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_route_table_association",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Route Table Association (free resource).
func (h *RouteTableAssociationHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

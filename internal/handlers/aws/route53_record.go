// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// Route53RecordHandler handles cost estimation for AWS Route53 Record.
// Route53 records themselves are free, but queries have costs (handled via zone).
type Route53RecordHandler struct {
	*handlers.BaseHandler
}

// NewRoute53RecordHandler creates a new Route53 Record handler.
func NewRoute53RecordHandler() *Route53RecordHandler {
	return &Route53RecordHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_route53_record",
			[]string{},          // No usage keys needed
			[]string{"queries"}, // Query costs are usage-based
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Route53 Record (free resource).
// Query costs are handled via the zone and are usage-based.
func (h *Route53RecordHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost (query costs are handled via zone and are usage-based)",
	}, nil
}

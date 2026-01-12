// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// Route53ZoneHandler handles cost estimation for AWS Route53 Hosted Zone.
// Route53 zones have fixed monthly costs ($0.50/month) plus per-query costs.
type Route53ZoneHandler struct {
	*handlers.BaseHandler
}

// NewRoute53ZoneHandler creates a new Route53 Zone handler.
func NewRoute53ZoneHandler() *Route53ZoneHandler {
	return &Route53ZoneHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_route53_zone",
			[]string{"region"}, // Route53 is global, but we track region for consistency
			[]string{"queries"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Route53 Hosted Zone.
// Public and private hosted zones both cost $0.50/month.
// Query costs are handled via usage-based cost modeling.
func (h *Route53ZoneHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract zone type (public vs private).
	zoneType := h.extractZoneType(resourceConfig)

	// Fixed cost: $0.50/month for both public and private zones.
	monthlyCost := 0.50

	details := fmt.Sprintf("Route53 %s Hosted Zone - $0.50/month (query costs are usage-based)", zoneType)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    details,
	}, nil
}

// extractZoneType extracts the zone type from the resource configuration.
func (h *Route53ZoneHandler) extractZoneType(resourceConfig map[string]interface{}) string {
	// Check if it's a private zone (has vpc block).
	if vpc, ok := resourceConfig["vpc"]; ok {
		if vpcList, ok := vpc.([]interface{}); ok && len(vpcList) > 0 {
			return "Private"
		}
	}

	// Check vpc_id attribute.
	if vpcID, ok := getStringValue(resourceConfig, "vpc_id"); ok && vpcID != "" {
		return "Private"
	}

	// Default to Public.
	return "Public"
}

// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// InternetGatewayHandler handles cost estimation for AWS Internet Gateway.
// Internet Gateways are free resources - they incur no cost.
type InternetGatewayHandler struct {
	*handlers.BaseHandler
}

// NewInternetGatewayHandler creates a new Internet Gateway handler.
func NewInternetGatewayHandler() *InternetGatewayHandler {
	return &InternetGatewayHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_internet_gateway",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Internet Gateway (free resource).
func (h *InternetGatewayHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// AppSyncResolverHandler handles cost estimation for AWS AppSync resolvers.
// Resolvers themselves have no direct cost; costs come from the parent API (requests).
type AppSyncResolverHandler struct {
	*handlers.BaseHandler
}

// NewAppSyncResolverHandler creates a new AppSync resolver handler.
func NewAppSyncResolverHandler() *AppSyncResolverHandler {
	return &AppSyncResolverHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_appsync_resolver",
			[]string{},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS AppSync resolver.
// Resolvers have no direct cost; costs are incurred by the parent GraphQL API through requests.
func (h *AppSyncResolverHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Resolvers have no direct cost.
	// Costs are incurred by the parent GraphQL API through requests.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceUnknown,
		Details:    "AppSync resolver has no direct cost. Costs are incurred by the parent GraphQL API through requests.",
	}, nil
}

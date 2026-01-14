// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// KMSAliasHandler handles cost estimation for AWS KMS aliases.
// Aliases themselves have no direct cost; costs come from the underlying key.
type KMSAliasHandler struct {
	*handlers.BaseHandler
}

// NewKMSAliasHandler creates a new KMS alias handler.
func NewKMSAliasHandler() *KMSAliasHandler {
	return &KMSAliasHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_kms_alias",
			[]string{},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS KMS alias.
// Aliases have no direct cost; costs are incurred by the underlying key.
func (h *KMSAliasHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Aliases have no direct cost.
	// Costs are incurred by the underlying key.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceUnknown,
		Details:    "KMS alias has no direct cost. Costs are incurred by the underlying key.",
	}, nil
}

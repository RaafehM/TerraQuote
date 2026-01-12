// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// KeyPairHandler handles cost estimation for AWS Key Pair.
// Key Pairs are free resources - they incur no cost.
type KeyPairHandler struct {
	*handlers.BaseHandler
}

// NewKeyPairHandler creates a new Key Pair handler.
func NewKeyPairHandler() *KeyPairHandler {
	return &KeyPairHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_key_pair",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Key Pair (free resource).
func (h *KeyPairHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

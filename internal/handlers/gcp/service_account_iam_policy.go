// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ServiceAccountIAMPolicyHandler handles cost estimation for GCP ServiceAccountIAMPolicy.
// ServiceAccountIAMPolicys are free resources - they incur no cost.
type ServiceAccountIAMPolicyHandler struct {
	*handlers.BaseHandler
}

// NewServiceAccountIAMPolicyHandler creates a new ServiceAccountIAMPolicy handler.
func NewServiceAccountIAMPolicyHandler() *ServiceAccountIAMPolicyHandler {
	return &ServiceAccountIAMPolicyHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_service_account_iam_policy",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ServiceAccountIAMPolicy (free resource).
func (h *ServiceAccountIAMPolicyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// FolderIAMBindingHandler handles cost estimation for GCP FolderIAMBinding.
// FolderIAMBindings are free resources - they incur no cost.
type FolderIAMBindingHandler struct {
	*handlers.BaseHandler
}

// NewFolderIAMBindingHandler creates a new FolderIAMBinding handler.
func NewFolderIAMBindingHandler() *FolderIAMBindingHandler {
	return &FolderIAMBindingHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_folder_iam_binding",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for FolderIAMBinding (free resource).
func (h *FolderIAMBindingHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// FolderIAMMemberHandler handles cost estimation for GCP FolderIAMMember.
// FolderIAMMembers are free resources - they incur no cost.
type FolderIAMMemberHandler struct {
	*handlers.BaseHandler
}

// NewFolderIAMMemberHandler creates a new FolderIAMMember handler.
func NewFolderIAMMemberHandler() *FolderIAMMemberHandler {
	return &FolderIAMMemberHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_folder_iam_member",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for FolderIAMMember (free resource).
func (h *FolderIAMMemberHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}

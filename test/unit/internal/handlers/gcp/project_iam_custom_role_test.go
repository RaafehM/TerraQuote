//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
)

func TestNewProjectIAMCustomRoleHandler(t *testing.T) {
	handler := gcp.NewProjectIAMCustomRoleHandler()

	if handler == nil {
		t.Fatal("gcp.NewProjectIAMCustomRoleHandler() returned nil")
	}

	if handler.ResourceType() != "google_project_iam_custom_role" {
		t.Errorf("ResourceType() = %v, want google_project_iam_custom_role", handler.ResourceType())
	}
}

func TestProjectIAMCustomRoleHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test lookup engine.
	lookupEngine, err := NewEmptyTestLookupEngine()
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := gcp.NewProjectIAMCustomRoleHandler()

	estimate, err := handler.EstimateCost(ctx, map[string]interface{}{}, lookupEngine)
	if err != nil {
		t.Fatalf("EstimateCost() error = %v", err)
	}

	if estimate.Cost != 0 {
		t.Errorf("EstimateCost() Cost = %v, want 0", estimate.Cost)
	}

	if estimate.Confidence != handlers.ConfidenceExact {
		t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, handlers.ConfidenceExact)
	}
}

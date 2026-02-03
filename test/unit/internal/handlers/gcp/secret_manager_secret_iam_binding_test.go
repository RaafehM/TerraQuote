//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
)

func TestNewSecretManagerSecretIAMBindingHandler(t *testing.T) {
	handler := gcp.NewSecretManagerSecretIAMBindingHandler()

	if handler == nil {
		t.Fatal("gcp.NewSecretManagerSecretIAMBindingHandler() returned nil")
	}

	if handler.ResourceType() != "google_secret_manager_secret_iam_binding" {
		t.Errorf("ResourceType() = %v, want google_secret_manager_secret_iam_binding", handler.ResourceType())
	}
}

func TestSecretManagerSecretIAMBindingHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test lookup engine.
	lookupEngine, err := NewEmptyTestLookupEngine()
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := gcp.NewSecretManagerSecretIAMBindingHandler()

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

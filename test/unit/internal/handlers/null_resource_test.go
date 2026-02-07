//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
)

func TestNewNullResourceHandler(t *testing.T) {
	handler := handlers.NewNullResourceHandler()

	if handler == nil {
		t.Fatal("handlers.NewNullResourceHandler() returned nil")
	}

	if handler.ResourceType() != "null_resource" {
		t.Errorf("ResourceType() = %v, want null_resource", handler.ResourceType())
	}
}

func TestNullResourceHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test lookup engine.
	lookupEngine, err := NewEmptyTestLookupEngine()
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := handlers.NewNullResourceHandler()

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

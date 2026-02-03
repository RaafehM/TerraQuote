//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
)

func TestNewIAMRolePolicyAttachmentHandler(t *testing.T) {
	handler := aws.NewIAMRolePolicyAttachmentHandler()

	if handler == nil {
		t.Fatal("NewIAMRolePolicyAttachmentHandler() returned nil")
	}

	if handler.ResourceType() != "aws_iam_role_policy_attachment" {
		t.Errorf("ResourceType() = %v, want aws_iam_role_policy_attachment", handler.ResourceType())
	}
}

func TestIAMRolePolicyAttachmentHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test lookup engine.
	lookupEngine, err := NewEmptyTestLookupEngine()
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := aws.NewIAMRolePolicyAttachmentHandler()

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

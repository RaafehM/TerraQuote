package parser

import (
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
)

func TestCalculateHCLConfidence(t *testing.T) {
	tests := []struct {
		name            string
		resourceChanges []ResourceChange
		unresolvedVars  []string
		expected        handlers.Confidence
	}{
		{
			name: "all variables resolved",
			resourceChanges: []ResourceChange{
				{Type: "aws_instance", Name: "example"},
			},
			unresolvedVars: []string{},
			expected:        handlers.ConfidenceExact,
		},
		{
			name: "some unresolved variables",
			resourceChanges: []ResourceChange{
				{Type: "aws_instance", Name: "example"},
			},
			unresolvedVars: []string{"var1"},
			expected:        handlers.ConfidenceEstimate,
		},
		{
			name:            "many unresolved variables",
			resourceChanges: []ResourceChange{{Type: "aws_instance", Name: "example"}},
			unresolvedVars:  []string{"var1", "var2", "var3", "var4"},
			expected:        handlers.ConfidenceUnknown,
		},
		{
			name:            "no resources",
			resourceChanges: []ResourceChange{},
			unresolvedVars:  []string{},
			expected:        handlers.ConfidenceUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateHCLConfidence(tt.resourceChanges, tt.unresolvedVars)
			if result != tt.expected {
				t.Errorf("expected confidence %v but got %v", tt.expected, result)
			}
		})
	}
}

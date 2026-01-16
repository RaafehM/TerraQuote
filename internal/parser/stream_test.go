package parser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestParsePlanFileStreaming(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a small plan file (< 10MB).
	smallPlan := &Plan{
		FormatVersion: "0.2",
		ResourceChanges: []ResourceChange{
			{
				Address: "aws_instance.test",
				Type:    "aws_instance",
			},
		},
	}

	smallFile := filepath.Join(tmpDir, "small-plan.json")
	data, err := json.Marshal(smallPlan)
	if err != nil {
		t.Fatalf("failed to marshal plan: %v", err)
	}

	if err := os.WriteFile(smallFile, data, 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	// Test parsing small file.
	parsed, err := ParsePlanFileStreaming(smallFile)
	if err != nil {
		t.Fatalf("ParsePlanFileStreaming() error = %v", err)
	}

	if parsed.FormatVersion != "0.2" {
		t.Errorf("FormatVersion = %v, want 0.2", parsed.FormatVersion)
	}

	if len(parsed.ResourceChanges) != 1 {
		t.Errorf("ResourceChanges length = %v, want 1", len(parsed.ResourceChanges))
	}
}

func TestParsePlanFileStreaming_InvalidFile(t *testing.T) {
	// Test with non-existent file.
	_, err := ParsePlanFileStreaming("/nonexistent/file.json")
	if err == nil {
		t.Error("ParsePlanFileStreaming() expected error for non-existent file")
	}
}

package parser

import (
	"os"
	"path/filepath"
	"testing"
)

// getFixturePath returns the absolute path to a test fixture file.
// It assumes the test is running from the project root.
func getFixturePath(relativePath string) string {
	// Get the project root by going up from internal/parser.
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	// If we're in internal/parser, go up to project root.
	if filepath.Base(wd) == "parser" {
		return filepath.Join(wd, "..", "..", relativePath)
	}
	// Otherwise assume we're at project root.
	return relativePath
}

func TestParsePlanFile(t *testing.T) {
	tests := []struct {
		name      string
		fixture   string
		wantErr   bool
		checkFunc func(*testing.T, *Plan)
	}{
		{
			name:    "valid AWS simple plan",
			fixture: getFixturePath("test/fixtures/plans/aws-simple/plan.json"),
			wantErr: false,
			checkFunc: func(t *testing.T, plan *Plan) {
				if plan.FormatVersion != "0.1" {
					t.Errorf("FormatVersion = %v, want 0.1", plan.FormatVersion)
				}
				if len(plan.ResourceChanges) != 1 {
					t.Errorf("ResourceChanges length = %v, want 1", len(plan.ResourceChanges))
				}
			},
		},
		{
			name:    "valid AWS multi-resource plan",
			fixture: getFixturePath("test/fixtures/plans/aws-multi/plan.json"),
			wantErr: false,
			checkFunc: func(t *testing.T, plan *Plan) {
				if len(plan.ResourceChanges) != 3 {
					t.Errorf("ResourceChanges length = %v, want 3", len(plan.ResourceChanges))
				}
			},
		},
		{
			name:    "valid Azure plan",
			fixture: getFixturePath("test/fixtures/plans/azure-simple/plan.json"),
			wantErr: false,
			checkFunc: func(t *testing.T, plan *Plan) {
				if len(plan.ResourceChanges) != 1 {
					t.Errorf("ResourceChanges length = %v, want 1", len(plan.ResourceChanges))
				}
				if plan.ResourceChanges[0].Type != "azurerm_virtual_machine" {
					t.Errorf("Type = %v, want azurerm_virtual_machine", plan.ResourceChanges[0].Type)
				}
			},
		},
		{
			name:    "valid GCP plan",
			fixture: getFixturePath("test/fixtures/plans/gcp-simple/plan.json"),
			wantErr: false,
			checkFunc: func(t *testing.T, plan *Plan) {
				if len(plan.ResourceChanges) != 1 {
					t.Errorf("ResourceChanges length = %v, want 1", len(plan.ResourceChanges))
				}
				if plan.ResourceChanges[0].Type != "google_compute_instance" {
					t.Errorf("Type = %v, want google_compute_instance", plan.ResourceChanges[0].Type)
				}
			},
		},
		{
			name:    "valid multi-cloud plan format 0.2",
			fixture: getFixturePath("test/fixtures/plans/multi-cloud/plan.json"),
			wantErr: false,
			checkFunc: func(t *testing.T, plan *Plan) {
				if plan.FormatVersion != "0.2" {
					t.Errorf("FormatVersion = %v, want 0.2", plan.FormatVersion)
				}
				if len(plan.ResourceChanges) != 3 {
					t.Errorf("ResourceChanges length = %v, want 3", len(plan.ResourceChanges))
				}
			},
		},
		{
			name:    "invalid plan missing format_version",
			fixture: getFixturePath("test/fixtures/plans/invalid/plan.json"),
			wantErr: true,
		},
		{
			name:    "non-existent file",
			fixture: "test/fixtures/plans/nonexistent/plan.json",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := ParsePlanFile(tt.fixture)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if plan == nil {
				t.Fatal("plan is nil")
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, plan)
			}
		})
	}
}

func TestParsePlanJSON(t *testing.T) {
	tests := []struct {
		name      string
		jsonData  []byte
		wantErr   bool
		checkFunc func(*testing.T, *Plan)
	}{
		{
			name:     "valid plan JSON",
			jsonData: []byte(`{"format_version": "0.1", "resource_changes": []}`),
			wantErr:  false,
			checkFunc: func(t *testing.T, plan *Plan) {
				if plan.FormatVersion != "0.1" {
					t.Errorf("FormatVersion = %v, want 0.1", plan.FormatVersion)
				}
			},
		},
		{
			name:     "invalid JSON",
			jsonData: []byte(`{invalid json}`),
			wantErr:  true,
		},
		{
			name:     "missing format_version",
			jsonData: []byte(`{"resource_changes": []}`),
			wantErr:  true,
		},
		{
			name:     "unsupported format version",
			jsonData: []byte(`{"format_version": "99.99"}`),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := ParsePlanJSON(tt.jsonData)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if plan == nil {
				t.Fatal("plan is nil")
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, plan)
			}
		})
	}
}

func TestValidatePlan(t *testing.T) {
	tests := []struct {
		name    string
		plan    *Plan
		wantErr bool
	}{
		{
			name: "valid plan format 0.1",
			plan: &Plan{
				FormatVersion: "0.1",
			},
			wantErr: false,
		},
		{
			name: "valid plan format 0.2",
			plan: &Plan{
				FormatVersion: "0.2",
			},
			wantErr: false,
		},
		{
			name: "missing format_version",
			plan: &Plan{
				FormatVersion: "",
			},
			wantErr: true,
		},
		{
			name: "unsupported format version",
			plan: &Plan{
				FormatVersion: "0.3",
			},
			wantErr: true,
		},
		{
			name: "empty plan (no changes) is valid",
			plan: &Plan{
				FormatVersion:   "0.1",
				ResourceChanges: []ResourceChange{},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePlan(tt.plan)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestParsePlanFile_FileErrors(t *testing.T) {
	// Test file not found.
	_, err := ParsePlanFile("/nonexistent/path/plan.json")
	if err == nil {
		t.Error("expected error for non-existent file")
	}

	// Test permission error (if possible).
	tmpDir := t.TempDir()
	planFile := filepath.Join(tmpDir, "plan.json")
	if err := os.WriteFile(planFile, []byte(`{"format_version": "0.1"}`), 0000); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// On Unix systems, this should fail with permission error.
	// On Windows, it might succeed, so we just check it doesn't panic.
	_, err = ParsePlanFile(planFile)
	// We don't check the specific error type as it varies by OS.
	if err == nil {
		t.Log("Note: File permission test may not work on all systems")
	}
}

//go:build unit
// +build unit

package parser_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/raafeh/terraquote/internal/parser"
)

func TestParseVariableFile(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		expectError bool
		expectCount int
	}{
		{
			name: "simple string variable",
			content: `
instance_type = "t3.micro"
region = "us-east-1"
`,
			expectError: false,
			expectCount: 2,
		},
		{
			name: "number variable",
			content: `
count = 3
price = 10.5
`,
			expectError: false,
			expectCount: 2,
		},
		{
			name: "bool variable",
			content: `
enabled = true
disabled = false
`,
			expectError: false,
			expectCount: 2,
		},
		{
			name:        "invalid HCL",
			content:     `invalid syntax {`,
			expectError: true,
			expectCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			testFile := filepath.Join(tmpDir, "test.tfvars")
			if err := os.WriteFile(testFile, []byte(tt.content), 0644); err != nil {
				t.Fatalf("failed to create test file: %v", err)
			}

			vf, err := parser.ParseVariableFile(testFile)
			if tt.expectError {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if vf == nil {
				t.Fatal("expected VariableFile but got nil")
			}

			if len(vf.Variables) != tt.expectCount {
				t.Errorf("expected %d variables but got %d", tt.expectCount, len(vf.Variables))
			}
		})
	}
}

func TestParseVariableDeclarations(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "variables.tf")
	content := `
variable "instance_type" {
  type        = string
  description = "EC2 instance type"
  default     = "t3.micro"
}

variable "count" {
  type    = number
  default = 1
}

variable "enabled" {
  type    = bool
  default = true
}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	file, diags := parser.ParseHCLFile(testFile)
	if diags.HasErrors() {
		t.Fatalf("failed to parse HCL file: %v", diags)
	}
	if file == nil {
		t.Fatal("expected file but got nil")
	}

	decls, err := parser.ParseVariableDeclarations([]*hcl.File{file})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(decls) != 3 {
		t.Errorf("expected 3 variable declarations but got %d", len(decls))
	}

	// Check instance_type variable.
	if instType, ok := decls["instance_type"]; ok {
		if instType.Name != "instance_type" {
			t.Errorf("expected name 'instance_type' but got '%s'", instType.Name)
		}
		if instType.Default == nil {
			t.Error("expected default value for instance_type")
		}
	} else {
		t.Error("expected instance_type variable declaration")
	}
}

func TestReadVariableFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple .tfvars files.
	file1 := filepath.Join(tmpDir, "terraform.tfvars")
	file2 := filepath.Join(tmpDir, "production.tfvars")

	if err := os.WriteFile(file1, []byte(`var1 = "value1"`), 0644); err != nil {
		t.Fatalf("failed to create file1: %v", err)
	}

	if err := os.WriteFile(file2, []byte(`var2 = "value2"`), 0644); err != nil {
		t.Fatalf("failed to create file2: %v", err)
	}

	files, err := parser.ReadVariableFiles([]string{file1, file2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("expected 2 variable files but got %d", len(files))
	}

	// Test with non-existent file (should be skipped).
	files, err = parser.ReadVariableFiles([]string{file1, filepath.Join(tmpDir, "nonexistent.tfvars")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 variable file but got %d", len(files))
	}
}

//go:build unit
// +build unit

package parser_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/raafeh/terraquote/internal/parser"
)

func TestParseHCLFile(t *testing.T) {
	// Create a temporary HCL file for testing.
	tmpDir := t.TempDir()
	validFile := filepath.Join(tmpDir, "test.tf")
	testContent := `resource "aws_instance" "example" {
  instance_type = "t3.micro"
}
`
	if err := os.WriteFile(validFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	tests := []struct {
		name        string
		filename    string
		expectError bool
	}{
		{
			name:        "valid HCL file",
			filename:    validFile,
			expectError: false,
		},
		{
			name:        "non-existent file",
			filename:    filepath.Join(tmpDir, "nonexistent.tf"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, diags := parser.ParseHCLFile(tt.filename)

			if tt.expectError {
				if file != nil || !diags.HasErrors() {
					t.Errorf("expected error but got file=%v, diags.HasErrors()=%v", file != nil, diags.HasErrors())
				}
			} else {
				if file == nil {
					t.Fatal("expected file but got nil")
				}
				if diags.HasErrors() {
					t.Errorf("unexpected errors: %v", diags)
				}
			}
		})
	}
}

func TestParseHCLDirectory(t *testing.T) {
	// Create a temporary directory with HCL files for testing.
	tmpDir := t.TempDir()

	// Create main.tf
	mainFile := filepath.Join(tmpDir, "main.tf")
	if err := os.WriteFile(mainFile, []byte(`resource "aws_instance" "web" {}`), 0644); err != nil {
		t.Fatalf("failed to create main.tf: %v", err)
	}

	// Create variables.tf
	variablesFile := filepath.Join(tmpDir, "variables.tf")
	if err := os.WriteFile(variablesFile, []byte(`variable "test" {}`), 0644); err != nil {
		t.Fatalf("failed to create variables.tf: %v", err)
	}

	tests := []struct {
		name        string
		dir         string
		expectFiles int
		expectError bool
	}{
		{
			name:        "directory with HCL files",
			dir:         tmpDir,
			expectFiles: 2, // main.tf and variables.tf
			expectError: false,
		},
		{
			name:        "non-existent directory",
			dir:         filepath.Join(tmpDir, "nonexistent"),
			expectFiles: 0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files, diags := parser.ParseHCLDirectory(tt.dir)

			if tt.expectError {
				if len(files) != 0 || !diags.HasErrors() {
					t.Errorf("expected error but got files=%d, diags.HasErrors()=%v", len(files), diags.HasErrors())
				}
			} else {
				if len(files) != tt.expectFiles {
					t.Errorf("expected %d files but got %d", tt.expectFiles, len(files))
				}
				if diags.HasErrors() {
					t.Errorf("unexpected errors: %v", diags)
				}
			}
		})
	}
}

func TestExtractBlocks(t *testing.T) {
	// Create a temporary HCL file for testing.
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.tf")
	testContent := `
resource "aws_instance" "example" {
  instance_type = "t3.micro"
}

variable "test_var" {
  type = string
}
`
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	file, diags := parser.ParseHCLFile(testFile)
	if diags.HasErrors() {
		t.Fatalf("failed to parse test file: %v", diags)
	}

	tests := []struct {
		name        string
		blockType   string
		expectCount int
		expectError bool
	}{
		{
			name:        "extract resource blocks",
			blockType:   "resource",
			expectCount: 1,
			expectError: false,
		},
		{
			name:        "extract variable blocks",
			blockType:   "variable",
			expectCount: 1,
			expectError: false,
		},
		{
			name:        "extract non-existent blocks",
			blockType:   "output",
			expectCount: 0,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks, err := parser.ExtractBlocks(file, tt.blockType)

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if len(blocks) != tt.expectCount {
					t.Errorf("expected %d blocks but got %d", tt.expectCount, len(blocks))
				}
			}
		})
	}
}

func TestExtractAllBlocks(t *testing.T) {
	// Create a temporary HCL file for testing.
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.tf")
	testContent := `
resource "aws_instance" "example" {
  instance_type = "t3.micro"
}

variable "test_var" {
  type = string
}

output "test_output" {
  value = "test"
}
`
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	file, diags := parser.ParseHCLFile(testFile)
	if diags.HasErrors() {
		t.Fatalf("failed to parse test file: %v", diags)
	}

	blocksByType, err := parser.ExtractAllBlocks(file)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedTypes := map[string]int{
		"resource": 1,
		"variable": 1,
		"output":   1,
	}

	for blockType, expectedCount := range expectedTypes {
		blocks, ok := blocksByType[blockType]
		if !ok {
			t.Errorf("expected block type %s not found", blockType)
			continue
		}
		if len(blocks) != expectedCount {
			t.Errorf("expected %d blocks of type %s but got %d", expectedCount, blockType, len(blocks))
		}
	}
}

func TestExtractBlocks_NilFile(t *testing.T) {
	blocks, err := parser.ExtractBlocks(nil, "resource")
	if err == nil {
		t.Error("expected error for nil file but got nil")
	}
	if blocks != nil {
		t.Errorf("expected nil blocks but got %v", blocks)
	}
}

func TestExtractAllBlocks_NilFile(t *testing.T) {
	blocks, err := parser.ExtractAllBlocks(nil)
	if err == nil {
		t.Error("expected error for nil file but got nil")
	}
	if blocks != nil {
		t.Errorf("expected nil blocks but got %v", blocks)
	}
}

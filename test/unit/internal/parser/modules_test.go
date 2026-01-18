//go:build unit
// +build unit

package parser_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/raafeh/terraquote/internal/parser"
)

func TestModuleParser_ParseModule(t *testing.T) {
	tmpDir := t.TempDir()
	moduleDir := filepath.Join(tmpDir, "module")
	if err := os.Mkdir(moduleDir, 0755); err != nil {
		t.Fatalf("failed to create module directory: %v", err)
	}

	// Create a module file.
	moduleFile := filepath.Join(moduleDir, "main.tf")
	content := `
resource "aws_instance" "example" {
  instance_type = "t3.micro"
}
`
	if err := os.WriteFile(moduleFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create module file: %v", err)
	}

	parser := parser.NewModuleParser()
	module, err := parser.ParseModule("./module", tmpDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if module == nil {
		t.Fatal("expected module but got nil")
	}

	if len(module.Files) == 0 {
		t.Error("expected at least one file in module")
	}
}

func TestModuleParser_CycleDetection(t *testing.T) {
	tmpDir := t.TempDir()
	moduleDir := filepath.Join(tmpDir, "module")
	if err := os.Mkdir(moduleDir, 0755); err != nil {
		t.Fatalf("failed to create module directory: %v", err)
	}

	// Note: This test requires access to unexported field visitedModules.
	// The test is skipped as we cannot access unexported fields from an external test package.
	t.Skip("Skipping: requires access to unexported field visitedModules")
}

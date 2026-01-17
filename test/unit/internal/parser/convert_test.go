//go:build unit
// +build unit

package parser_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/raafeh/terraquote/internal/parser"
)

func TestConvertHCLToResourceChanges(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "main.tf")
	content := `
variable "instance_type" {
  default = "t3.micro"
}

resource "aws_instance" "example" {
  instance_type = var.instance_type
  ami           = "ami-12345678"
}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Parse HCL files.
	files, diags := parser.ParseHCLDirectory(tmpDir)
	if diags.HasErrors() {
		t.Fatalf("failed to parse HCL directory: %v", diags)
	}

	// Parse variable declarations.
	decls, err := parser.ParseVariableDeclarations(files)
	if err != nil {
		t.Fatalf("failed to parse variable declarations: %v", err)
	}

	// Create resolver and evaluator.
	resolver := parser.NewVariableResolver(decls, []*parser.VariableFile{}, map[string]interface{}{})
	evaluator := parser.NewEvalContext(map[string]interface{}{})

	// Convert to resource changes.
	resourceChanges, warnings, err := parser.ConvertHCLToResourceChanges(files, resolver, evaluator)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resourceChanges) == 0 {
		t.Error("expected at least one resource change")
	}

	// Check that we have the aws_instance resource.
	found := false
	for _, rc := range resourceChanges {
		if rc.Type == "aws_instance" && rc.Name == "example" {
			found = true
			if rc.Change.Actions[0] != "create" {
				t.Errorf("expected action 'create' but got '%s'", rc.Change.Actions[0])
			}
		}
	}

	if !found {
		t.Error("expected to find aws_instance.example resource")
	}

	// Warnings are acceptable for MVP.
	_ = warnings
}

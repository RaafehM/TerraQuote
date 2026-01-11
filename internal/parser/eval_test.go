package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zclconf/go-cty/cty"
)

func TestEvalContext_EvaluateExpression(t *testing.T) {
	// Create a test HCL file with expressions.
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.tf")
	content := `
variable "count" {
  default = 3
}

resource "aws_instance" "example" {
  count = var.count
  instance_type = "t3.micro"
}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	file, diags := ParseHCLFile(testFile)
	if diags.HasErrors() {
		t.Fatalf("failed to parse test file: %v", diags)
	}

	// Extract variable block to get the default expression.
	blocks, err := ExtractBlocks(file, "variable")
	if err != nil {
		t.Fatalf("failed to extract variable blocks: %v", err)
	}

	if len(blocks) == 0 {
		t.Fatal("expected at least one variable block")
	}

	varBlock := blocks[0]
	attrs, _ := varBlock.Body.JustAttributes()
	defaultAttr := attrs["default"]

	// Create eval context with variables.
	ctx := NewEvalContext(map[string]interface{}{
		"count": 3,
	})

	// Evaluate the default expression.
	val, err := ctx.EvaluateExpression(defaultAttr.Expr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !val.Equals(cty.NumberIntVal(3)).True() {
		t.Errorf("expected value 3 but got %v", val)
	}
}

func TestEvalContext_EvaluateCount(t *testing.T) {
	// Create a test HCL file with count expression.
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.tf")
	content := `
resource "aws_instance" "example" {
  count = 3
}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	file, diags := ParseHCLFile(testFile)
	if diags.HasErrors() {
		t.Fatalf("failed to parse test file: %v", diags)
	}

	blocks, err := ExtractBlocks(file, "resource")
	if err != nil {
		t.Fatalf("failed to extract resource blocks: %v", err)
	}

	if len(blocks) == 0 {
		t.Fatal("expected at least one resource block")
	}

	attrs, _ := blocks[0].Body.JustAttributes()
	countAttr := attrs["count"]

	ctx := NewEvalContext(map[string]interface{}{})
	count, err := ctx.EvaluateCount(countAttr.Expr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if count != 3 {
		t.Errorf("expected count 3 but got %d", count)
	}
}

func TestEvalContext_EvaluateConditional(t *testing.T) {
	// Create a test HCL file with conditional.
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.tf")
	content := `
variable "enabled" {
  default = true
}

resource "aws_instance" "example" {
  count = var.enabled ? 1 : 0
}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	file, diags := ParseHCLFile(testFile)
	if diags.HasErrors() {
		t.Fatalf("failed to parse test file: %v", diags)
	}

	blocks, err := ExtractBlocks(file, "variable")
	if err != nil {
		t.Fatalf("failed to extract variable blocks: %v", err)
	}

	if len(blocks) == 0 {
		t.Fatal("expected at least one variable block")
	}

	attrs, _ := blocks[0].Body.JustAttributes()
	defaultAttr := attrs["default"]

	ctx := NewEvalContext(map[string]interface{}{
		"enabled": true,
	})

	result, err := ctx.EvaluateConditional(defaultAttr.Expr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result {
		t.Error("expected true but got false")
	}
}

func TestEvalContext_MaxDepth(t *testing.T) {
	ctx := NewEvalContext(map[string]interface{}{})
	ctx.MaxDepth = 1
	ctx.currentDepth = 1

	// Create a simple expression from a file.
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.tf")
	content := `count = 1`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	file, diags := ParseHCLFile(testFile)
	if diags.HasErrors() {
		t.Fatalf("failed to parse test file: %v", diags)
	}

	attrs, _ := file.Body.JustAttributes()
	countAttr := attrs["count"]

	_, err := ctx.EvaluateExpression(countAttr.Expr)
	if err == nil {
		t.Error("expected error for exceeding max depth")
	}
}

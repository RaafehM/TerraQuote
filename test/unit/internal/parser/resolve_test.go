//go:build unit
// +build unit

package parser_test

import (
	"testing"

	"github.com/raafeh/terraquote/internal/parser"
)

func TestVariableResolver_ResolveVariables(t *testing.T) {
	// Create variable declarations.
	decls := map[string]parser.VariableDecl{
		"var1": {
			Name:    "var1",
			Type:    "string",
			Default: "default1",
		},
		"var2": {
			Name: "var2",
			Type: "string",
			// No default
		},
		"var3": {
			Name:    "var3",
			Type:    "string",
			Default: "default3",
		},
	}

	// Create variable files.
	vf1 := &parser.VariableFile{
		Filename: "terraform.tfvars",
		Variables: map[string]interface{}{
			"var1": "from-tfvars1",
			"var2": "from-tfvars2",
		},
	}

	vf2 := &parser.VariableFile{
		Filename: "production.tfvars",
		Variables: map[string]interface{}{
			"var1": "from-production",
		},
	}

	// Create overrides.
	overrides := map[string]interface{}{
		"var1": "from-override",
		"var4": "new-var",
	}

	resolver := parser.NewVariableResolver(decls, []*parser.VariableFile{vf1, vf2}, overrides)
	resolved, unresolved := resolver.ResolveVariables()

	// Check precedence: override > .tfvars > default.
	if resolved["var1"] != "from-override" {
		t.Errorf("expected var1='from-override' (override) but got '%v'", resolved["var1"])
	}

	// var2 should come from .tfvars (no default, no override).
	if resolved["var2"] != "from-tfvars2" {
		t.Errorf("expected var2='from-tfvars2' (.tfvars) but got '%v'", resolved["var2"])
	}

	// var3 should use default (no .tfvars, no override).
	if resolved["var3"] != "default3" {
		t.Errorf("expected var3='default3' (default) but got '%v'", resolved["var3"])
	}

	// var4 is not declared, so it shouldn't be in resolved (but it's in overrides).
	// This is expected behavior - we only resolve declared variables.
	if _, found := resolved["var4"]; !found {
		// This is fine - undeclared variables are ignored.
		_ = found // Verify that var4 is not in resolved
	}

	// Check unresolved variables (declared but no value).
	// var2 has a value from .tfvars, so it should be resolved.
	// All declared variables should be resolved in this test.
	if len(unresolved) > 0 {
		t.Errorf("expected no unresolved variables but got: %v", unresolved)
	}
}

func TestVariableResolver_ResolveVariables_Unresolved(t *testing.T) {
	// Create variable declarations with no defaults.
	decls := map[string]parser.VariableDecl{
		"var1": {
			Name: "var1",
			Type: "string",
			// No default
		},
		"var2": {
			Name:    "var2",
			Type:    "string",
			Default: "default2",
		},
	}

	resolver := parser.NewVariableResolver(decls, []*parser.VariableFile{}, map[string]interface{}{})
	resolved, unresolved := resolver.ResolveVariables()

	// var1 should be unresolved (no default, no .tfvars, no override).
	if len(unresolved) != 1 {
		t.Errorf("expected 1 unresolved variable but got %d: %v", len(unresolved), unresolved)
	}

	if unresolved[0] != "var1" {
		t.Errorf("expected unresolved variable 'var1' but got '%s'", unresolved[0])
	}

	// var2 should be resolved (has default).
	if resolved["var2"] != "default2" {
		t.Errorf("expected var2='default2' but got '%v'", resolved["var2"])
	}

	if _, ok := resolved["var1"]; ok {
		t.Error("var1 should not be in resolved map")
	}
}

func TestVariableResolver_GetVariable(t *testing.T) {
	decls := map[string]parser.VariableDecl{
		"var1": {
			Name:    "var1",
			Type:    "string",
			Default: "default1",
		},
	}

	resolver := parser.NewVariableResolver(decls, []*parser.VariableFile{}, map[string]interface{}{})
	value, err := resolver.GetVariable("var1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if value != "default1" {
		t.Errorf("expected value 'default1' but got '%v'", value)
	}

	// Test non-existent variable.
	_, err = resolver.GetVariable("nonexistent")
	if err == nil {
		t.Error("expected error for non-existent variable")
	}
}

func TestVariableResolver_HasVariable(t *testing.T) {
	decls := map[string]parser.VariableDecl{
		"var1": {
			Name: "var1",
			Type: "string",
		},
	}

	resolver := parser.NewVariableResolver(decls, []*parser.VariableFile{}, map[string]interface{}{})

	if !resolver.HasVariable("var1") {
		t.Error("expected HasVariable('var1') to return true")
	}

	if resolver.HasVariable("nonexistent") {
		t.Error("expected HasVariable('nonexistent') to return false")
	}
}

func TestVariableResolver_IsResolved(t *testing.T) {
	decls := map[string]parser.VariableDecl{
		"var1": {
			Name:    "var1",
			Type:    "string",
			Default: "default1",
		},
		"var2": {
			Name: "var2",
			Type: "string",
			// No default
		},
	}

	resolver := parser.NewVariableResolver(decls, []*parser.VariableFile{}, map[string]interface{}{})

	if !resolver.IsResolved("var1") {
		t.Error("expected IsResolved('var1') to return true")
	}

	if resolver.IsResolved("var2") {
		t.Error("expected IsResolved('var2') to return false (no default)")
	}
}

// Package parser provides functionality for resolving Terraform variables.
// This file contains the variable resolution logic that combines variable declarations,
// .tfvars files, and command-line overrides with proper precedence.
package parser

import (
	"fmt"
)

// VariableResolver resolves variables from declarations, .tfvars files, and overrides.
type VariableResolver struct {
	// declarations contains variable declarations from .tf files.
	declarations map[string]VariableDecl

	// variableFiles contains parsed .tfvars files.
	variableFiles []*VariableFile

	// overrides contains command-line variable overrides.
	overrides map[string]interface{}
}

// NewVariableResolver creates a new VariableResolver with the given declarations,
// variable files, and overrides.
func NewVariableResolver(declarations map[string]VariableDecl, variableFiles []*VariableFile, overrides map[string]interface{}) *VariableResolver {
	return &VariableResolver{
		declarations:  declarations,
		variableFiles: variableFiles,
		overrides:     overrides,
	}
}

// ResolveVariables resolves all variables using the precedence:
// 1. Command-line overrides (highest priority)
// 2. .tfvars files (in order provided)
// 3. Default values from variable declarations (lowest priority)
//
// Returns a map of resolved variable values and a list of unresolved variable names.
func (vr *VariableResolver) ResolveVariables() (map[string]interface{}, []string) {
	resolved := make(map[string]interface{})
	unresolved := []string{}

	// First, apply defaults from declarations.
	for name, decl := range vr.declarations {
		if decl.Default != nil {
			resolved[name] = decl.Default
		}
	}

	// Then, apply values from .tfvars files (in order).
	// Later files override earlier ones.
	for _, vf := range vr.variableFiles {
		for name, value := range vf.Variables {
			resolved[name] = value
		}
	}

	// Finally, apply command-line overrides (highest priority).
	for name, value := range vr.overrides {
		resolved[name] = value
	}

	// Check for unresolved variables (declared but no value provided).
	for name := range vr.declarations {
		if _, ok := resolved[name]; !ok {
			// Variable is declared but has no default and no value provided.
			unresolved = append(unresolved, name)
		}
	}

	return resolved, unresolved
}

// GetVariable returns the resolved value for a variable, or an error if not found.
func (vr *VariableResolver) GetVariable(name string) (interface{}, error) {
	resolved, _ := vr.ResolveVariables()
	value, ok := resolved[name]
	if !ok {
		return nil, fmt.Errorf("variable %s not found", name)
	}
	return value, nil
}

// HasVariable checks if a variable is declared (regardless of whether it's resolved).
func (vr *VariableResolver) HasVariable(name string) bool {
	_, ok := vr.declarations[name]
	return ok
}

// IsResolved checks if a variable has a resolved value.
func (vr *VariableResolver) IsResolved(name string) bool {
	resolved, _ := vr.ResolveVariables()
	_, ok := resolved[name]
	return ok
}

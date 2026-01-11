// Package parser provides functionality for parsing Terraform variable files and declarations.
// This file contains functions for parsing .tfvars files and extracting variable declarations
// from Terraform HCL files.
package parser

import (
	"fmt"
	"os"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/zclconf/go-cty/cty"
)

// VariableFile represents a parsed .tfvars file containing variable values.
type VariableFile struct {
	// Filename is the path to the variable file.
	Filename string

	// Variables is a map of variable names to their values.
	Variables map[string]interface{}
}

// VariableDecl represents a variable declaration from a .tf file.
type VariableDecl struct {
	// Name is the variable name.
	Name string

	// Type is the variable type (string, number, bool, list, map).
	Type string

	// Default is the default value for the variable (if any).
	Default interface{}

	// Description is the variable description (if any).
	Description string
}

// ParseVariableFile parses a .tfvars file and returns a VariableFile.
// The file can contain variable assignments in HCL format.
func ParseVariableFile(filename string) (*VariableFile, error) {
	parser := hclparse.NewParser()
	file, diags := parser.ParseHCLFile(filename)
	if diags != nil && diags.HasErrors() {
		return nil, fmt.Errorf("failed to parse variable file %s: %v", filename, diags)
	}

	if file == nil {
		return nil, fmt.Errorf("file is nil: %s", filename)
	}

	// Extract all attributes from the file body.
	// .tfvars files contain variable assignments as attributes.
	attrs, diags := file.Body.JustAttributes()
	if diags != nil && diags.HasErrors() {
		return nil, fmt.Errorf("failed to extract attributes from %s: %v", filename, diags)
	}

	variables := make(map[string]interface{})
	// Create a minimal eval context for simple literal values.
	// For MVP, we only support simple literals. Complex expressions will be handled in Phase 3.
	ctx := &hcl.EvalContext{
		Variables: make(map[string]cty.Value),
	}

	for name, attr := range attrs {
		// Try to evaluate the expression with the minimal context.
		// This works for simple literals (strings, numbers, bools).
		val, diags := attr.Expr.Value(ctx)
		if diags != nil && diags.HasErrors() {
			// If we can't evaluate the expression, skip it for now.
			// Complex expressions will be handled in Phase 3.
			continue
		}

		// Convert cty.Value to Go interface{}.
		if val.Type().IsPrimitiveType() {
			if val.Type() == cty.String {
				variables[name] = val.AsString()
			} else if val.Type() == cty.Number {
				// Convert to float64 for now.
				bf := val.AsBigFloat()
				f, _ := bf.Float64()
				variables[name] = f
			} else if val.Type() == cty.Bool {
				variables[name] = val.True()
			}
		} else {
			// For complex types (lists, maps), store as cty.Value for now.
			// We'll handle these properly in Phase 3.
			variables[name] = val
		}
	}

	return &VariableFile{
		Filename:  filename,
		Variables: variables,
	}, nil
}

// ParseVariableDeclarations extracts variable declarations from HCL files.
// Returns a map of variable names to VariableDecl structs.
func ParseVariableDeclarations(files []*hcl.File) (map[string]VariableDecl, error) {
	decls := make(map[string]VariableDecl)

	for _, file := range files {
		if file == nil || file.Body == nil {
			continue
		}

		// Extract variable blocks.
		blocks, err := ExtractBlocks(file, "variable")
		if err != nil {
			return nil, fmt.Errorf("failed to extract variable blocks: %w", err)
		}

		for _, block := range blocks {
			if len(block.Labels) == 0 {
				continue
			}

			varName := block.Labels[0]
			decl := VariableDecl{
				Name: varName,
			}

			// Extract attributes from the variable block.
			attrs, diags := block.Body.JustAttributes()
			if diags != nil && diags.HasErrors() {
				// Continue processing other variables even if one has errors.
				continue
			}

			// Create a minimal eval context for simple literal values.
			ctx := &hcl.EvalContext{
				Variables: make(map[string]cty.Value),
			}

			// Extract type.
			if typeAttr, ok := attrs["type"]; ok {
				typeVal, diags := typeAttr.Expr.Value(ctx)
				if diags == nil || !diags.HasErrors() {
					if typeVal.Type().IsCapsuleType() {
						decl.Type = "string" // Default type
					} else {
						decl.Type = typeVal.Type().FriendlyName()
					}
				} else {
					// If type is a string literal, extract it directly.
					// Terraform variable types are often specified as strings like "string", "number", etc.
					decl.Type = "string" // Default type
				}
			}

			// Extract default value.
			if defaultAttr, ok := attrs["default"]; ok {
				defaultVal, diags := defaultAttr.Expr.Value(ctx)
				if diags == nil || !diags.HasErrors() {
					if defaultVal.Type().IsPrimitiveType() {
						if defaultVal.Type() == cty.String {
							decl.Default = defaultVal.AsString()
						} else if defaultVal.Type() == cty.Number {
							bf := defaultVal.AsBigFloat()
							f, _ := bf.Float64()
							decl.Default = f
						} else if defaultVal.Type() == cty.Bool {
							decl.Default = defaultVal.True()
						}
					} else {
						// For complex types, store as cty.Value for now.
						decl.Default = defaultVal
					}
				}
			}

			// Extract description.
			if descAttr, ok := attrs["description"]; ok {
				descVal, diags := descAttr.Expr.Value(ctx)
				if diags == nil || !diags.HasErrors() {
					if descVal.Type() == cty.String {
						decl.Description = descVal.AsString()
					}
				}
			}

			decls[varName] = decl
		}
	}

	return decls, nil
}

// ReadVariableFiles reads multiple .tfvars files and returns a slice of VariableFile.
func ReadVariableFiles(filenames []string) ([]*VariableFile, error) {
	var files []*VariableFile

	for _, filename := range filenames {
		if _, err := os.Stat(filename); os.IsNotExist(err) {
			// Skip non-existent files.
			continue
		}

		vf, err := ParseVariableFile(filename)
		if err != nil {
			return nil, fmt.Errorf("failed to parse variable file %s: %w", filename, err)
		}

		files = append(files, vf)
	}

	return files, nil
}

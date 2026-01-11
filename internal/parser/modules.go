// Package parser provides functionality for parsing Terraform modules.
// This file contains module parsing logic for local modules.
package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/zclconf/go-cty/cty"
)

// HCLModule represents a parsed Terraform module from HCL files.
type HCLModule struct {
	// Name is the module name.
	Name string

	// Source is the module source path.
	Source string

	// Files contains the parsed HCL files in the module.
	Files []*hcl.File

	// Variables contains the module's input variables.
	Variables map[string]interface{}
}

// ModuleParser parses Terraform modules.
type ModuleParser struct {
	// visitedModules tracks visited modules to detect cycles.
	visitedModules map[string]bool
}

// NewModuleParser creates a new module parser.
func NewModuleParser() *ModuleParser {
	return &ModuleParser{
		visitedModules: make(map[string]bool),
	}
}

// ParseModule parses a module from a source path.
// Supports local modules (./path or ../path).
func (mp *ModuleParser) ParseModule(source string, baseDir string) (*HCLModule, error) {
	// Resolve module source path.
	modulePath := mp.resolveModulePath(source, baseDir)
	if modulePath == "" {
		return nil, fmt.Errorf("invalid module source: %s", source)
	}

	// Check for cycles.
	moduleKey := filepath.Clean(modulePath)
	if mp.visitedModules[moduleKey] {
		return nil, fmt.Errorf("module cycle detected: %s", moduleKey)
	}

	mp.visitedModules[moduleKey] = true
	defer delete(mp.visitedModules, moduleKey)

	// Check if module directory exists.
	if info, err := os.Stat(modulePath); os.IsNotExist(err) || !info.IsDir() {
		return nil, fmt.Errorf("module directory not found: %s", modulePath)
	}

	// Parse all .tf files in the module directory.
	files, diags := ParseHCLDirectory(modulePath)
	if diags != nil && diags.HasErrors() {
		return nil, fmt.Errorf("failed to parse module files: %v", diags)
	}

	// Extract module name from source.
	moduleName := filepath.Base(modulePath)

	return &HCLModule{
		Name:      moduleName,
		Source:    source,
		Files:     files,
		Variables: make(map[string]interface{}),
	}, nil
}

// resolveModulePath resolves a module source path relative to baseDir.
// Supports local paths (./path, ../path) and absolute paths.
func (mp *ModuleParser) resolveModulePath(source string, baseDir string) string {
	// For MVP, only support local modules.
	if !strings.HasPrefix(source, "./") && !strings.HasPrefix(source, "../") {
		// Remote modules (Git, HTTP) not supported in MVP.
		return ""
	}

	// Resolve relative path.
	modulePath := filepath.Join(baseDir, source)
	modulePath = filepath.Clean(modulePath)

	return modulePath
}

// ParseModulesFromFiles extracts and parses all module blocks from HCL files.
func (mp *ModuleParser) ParseModulesFromFiles(files []*hcl.File, baseDir string) ([]*HCLModule, error) {
	var modules []*HCLModule

	for _, file := range files {
		if file == nil {
			continue
		}

		// Extract module blocks.
		blocks, err := ExtractBlocks(file, "module")
		if err != nil {
			return nil, fmt.Errorf("failed to extract module blocks: %w", err)
		}

		for _, block := range blocks {
			if len(block.Labels) == 0 {
				continue
			}

			moduleName := block.Labels[0]

			// Extract source attribute.
			attrs, diags := block.Body.JustAttributes()
			if diags != nil && diags.HasErrors() {
				continue
			}

			sourceAttr, ok := attrs["source"]
			if !ok {
				continue
			}

			// For MVP, we'll extract the source as a string literal.
			// In a full implementation, we'd evaluate the expression.
			// For now, we'll try to get it as a string.
			ctx := &hcl.EvalContext{}
			sourceVal, diags := sourceAttr.Expr.Value(ctx)
			if diags != nil && diags.HasErrors() {
				// Skip modules with complex source expressions for MVP.
				continue
			}

			if sourceVal.Type() != cty.String {
				// Skip non-string sources for MVP.
				continue
			}

			source := sourceVal.AsString()

			// Parse the module.
			module, err := mp.ParseModule(source, baseDir)
			if err != nil {
				// Log error but continue with other modules.
				continue
			}

			module.Name = moduleName
			modules = append(modules, module)
		}
	}

	return modules, nil
}

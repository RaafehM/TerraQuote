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

// ModuleInstance represents a single instance of a module (handles count).
type ModuleInstance struct {
	// Module is the parsed module.
	Module *HCLModule

	// ModuleName is the name of the module block.
	ModuleName string

	// InstanceIndex is the index for this instance (for count > 1).
	// -1 means no index (single instance).
	InstanceIndex int

	// Block is the original module block (needed for variable extraction).
	Block *hcl.Block
}

// ParseModulesFromFiles extracts and parses all module blocks from HCL files.
// It uses the provided evaluator to evaluate module source expressions, supporting
// variable-based sources like var.module_path or local.module_path.
// It returns ModuleInstance structs that handle count attributes.
func (mp *ModuleParser) ParseModulesFromFiles(files []*hcl.File, baseDir string, evaluator *EvalContext) ([]*ModuleInstance, []string, error) {
	var instances []*ModuleInstance
	var warnings []string

	for _, file := range files {
		if file == nil {
			continue
		}

		// Extract module blocks.
		blocks, err := ExtractBlocks(file, "module")
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("failed to extract module blocks: %v", err))
			continue
		}

		for _, block := range blocks {
			if len(block.Labels) == 0 {
				continue
			}

			moduleName := block.Labels[0]

			// Extract source attribute.
			attrs, diags := block.Body.JustAttributes()
			if diags != nil && diags.HasErrors() {
				warnings = append(warnings, fmt.Sprintf("failed to extract attributes from module.%s: %v", moduleName, diags))
				continue
			}

			sourceAttr, ok := attrs["source"]
			if !ok {
				warnings = append(warnings, fmt.Sprintf("module.%s missing source attribute", moduleName))
				continue
			}

			// Evaluate source expression using the evaluator.
			// This supports variable-based sources like var.module_path.
			var source string
			if evaluator != nil {
				sourceVal, err := evaluator.EvaluateExpression(sourceAttr.Expr)
				if err != nil {
					warnings = append(warnings, fmt.Sprintf("failed to evaluate source for module.%s: %v", moduleName, err))
					continue
				}

				if sourceVal.Type() != cty.String {
					warnings = append(warnings, fmt.Sprintf("module.%s source must be a string, got %s", moduleName, sourceVal.Type().FriendlyName()))
					continue
				}

				source = sourceVal.AsString()
			} else {
				// Fallback to empty context for backward compatibility.
				ctx := &hcl.EvalContext{}
				sourceVal, diags := sourceAttr.Expr.Value(ctx)
				if diags != nil && diags.HasErrors() {
					warnings = append(warnings, fmt.Sprintf("failed to evaluate source for module.%s: %v", moduleName, diags))
					continue
				}

				if sourceVal.Type() != cty.String {
					warnings = append(warnings, fmt.Sprintf("module.%s source must be a string, got %s", moduleName, sourceVal.Type().FriendlyName()))
					continue
				}

				source = sourceVal.AsString()
			}

			// Handle for_each (not supported yet, log warning).
			if _, ok := attrs["for_each"]; ok {
				warnings = append(warnings, fmt.Sprintf("module.%s uses for_each, skipping (not yet supported)", moduleName))
				continue
			}

			// Handle count attribute.
			count := 1
			if countAttr, ok := attrs["count"]; ok {
				if evaluator != nil {
					countVal, err := evaluator.EvaluateCount(countAttr.Expr)
					if err != nil {
						warnings = append(warnings, fmt.Sprintf("failed to evaluate count for module.%s: %v", moduleName, err))
						continue
					}
					count = countVal
				} else {
					// Fallback: try to evaluate with empty context.
					ctx := &hcl.EvalContext{}
					countVal, diags := countAttr.Expr.Value(ctx)
					if diags != nil && diags.HasErrors() {
						warnings = append(warnings, fmt.Sprintf("failed to evaluate count for module.%s: %v", moduleName, diags))
						continue
					}
					if !countVal.Type().Equals(cty.Number) {
						warnings = append(warnings, fmt.Sprintf("module.%s count must be a number, got %s", moduleName, countVal.Type().FriendlyName()))
						continue
					}
					bf := countVal.AsBigFloat()
					intVal, _ := bf.Int64()
					count = int(intVal)
				}
			}

			// Parse the module (only once, then create multiple instances).
			module, err := mp.ParseModule(source, baseDir)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("failed to parse module.%s: %v", moduleName, err))
				continue
			}

			module.Name = moduleName

			// Create instances based on count.
			for i := 0; i < count; i++ {
				instance := &ModuleInstance{
					Module:        module,
					ModuleName:    moduleName,
					InstanceIndex: i,
					Block:         block,
				}
				// If count > 1, set index; otherwise -1 for single instance.
				if count > 1 {
					instance.InstanceIndex = i
				} else {
					instance.InstanceIndex = -1
				}
				instances = append(instances, instance)
			}
		}
	}

	return instances, warnings, nil
}

// ExtractModuleVariables extracts input variables from a module block.
// It evaluates all module block attributes (excluding source, count, for_each)
// and returns them as a map of variable names to values.
// Returns warnings for any variables that couldn't be evaluated.
func (mp *ModuleParser) ExtractModuleVariables(block *hcl.Block, evaluator *EvalContext) (map[string]interface{}, []string) {
	variables := make(map[string]interface{})
	var warnings []string

	if block == nil {
		return variables, warnings
	}

	// Extract all attributes from the module block.
	attrs, diags := block.Body.JustAttributes()
	if diags != nil && diags.HasErrors() {
		warnings = append(warnings, fmt.Sprintf("failed to extract attributes from module block: %v", diags))
		return variables, warnings
	}

	// Process each attribute (excluding special attributes).
	for attrName, attr := range attrs {
		// Skip special attributes that aren't module variables.
		if attrName == "source" || attrName == "count" || attrName == "for_each" {
			continue
		}

		// Evaluate the attribute expression.
		if evaluator != nil {
			val, err := evaluator.EvaluateExpression(attr.Expr)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("failed to evaluate module variable %s: %v", attrName, err))
				continue
			}

			// Convert cty.Value to Go interface{}.
			variables[attrName] = convertCtyValueToInterface(val)
		} else {
			// Fallback: try to get as literal value.
			ctx := &hcl.EvalContext{}
			val, diags := attr.Expr.Value(ctx)
			if diags != nil && diags.HasErrors() {
				warnings = append(warnings, fmt.Sprintf("failed to evaluate module variable %s: %v", attrName, diags))
				continue
			}

			variables[attrName] = convertCtyValueToInterface(val)
		}
	}

	return variables, warnings
}

// ProcessModulesRecursively processes modules and their nested modules recursively.
// It builds module address paths (e.g., "module.vpc.module.subnet") and processes
// modules depth-first. It returns all resource changes from modules and their nested modules.
func ProcessModulesRecursively(
	files []*hcl.File,
	baseDir string,
	moduleAddressPrefix string,
	parentResolver *VariableResolver,
	parentEvaluator *EvalContext,
	visited map[string]bool,
) ([]ResourceChange, []string, error) {
	var allResourceChanges []ResourceChange
	var allWarnings []string

	// Initialize visited map if nil.
	if visited == nil {
		visited = make(map[string]bool)
	}

	// Create module parser.
	moduleParser := NewModuleParser()

	// Parse modules from files.
	instances, warnings, err := moduleParser.ParseModulesFromFiles(files, baseDir, parentEvaluator)
	if err != nil {
		return nil, allWarnings, fmt.Errorf("failed to parse modules: %w", err)
	}
	allWarnings = append(allWarnings, warnings...)

	// Process each module instance.
	for _, instance := range instances {
		// Build module address.
		moduleAddress := fmt.Sprintf("module.%s", instance.ModuleName)
		if moduleAddressPrefix != "" {
			moduleAddress = fmt.Sprintf("%s.%s", moduleAddressPrefix, instance.ModuleName)
		}

		// Add index if count > 1.
		if instance.InstanceIndex >= 0 {
			moduleAddress = fmt.Sprintf("%s[%d]", moduleAddress, instance.InstanceIndex)
		}

		// Check for cycles using module path.
		moduleKey := filepath.Clean(instance.Module.Source)
		if visited[moduleKey] {
			allWarnings = append(allWarnings, fmt.Sprintf("module cycle detected: %s (skipping)", moduleKey))
			continue
		}
		visited[moduleKey] = true
		defer delete(visited, moduleKey)

		// Extract module variables from the module block.
		moduleVars, varWarnings := moduleParser.ExtractModuleVariables(instance.Block, parentEvaluator)
		allWarnings = append(allWarnings, varWarnings...)

		// Set module variables.
		instance.Module.Variables = moduleVars

		// Convert module resources to ResourceChange format.
		moduleResourceChanges, moduleWarnings, err := ConvertModuleResourcesToResourceChanges(
			instance.Module,
			moduleAddress,
			parentResolver,
			parentEvaluator,
		)
		if err != nil {
			allWarnings = append(allWarnings, fmt.Sprintf("failed to convert module %s resources: %v", moduleAddress, err))
			continue
		}
		allWarnings = append(allWarnings, moduleWarnings...)
		allResourceChanges = append(allResourceChanges, moduleResourceChanges...)

		// Process nested modules recursively.
		nestedResourceChanges, nestedWarnings, err := ProcessModulesRecursively(
			instance.Module.Files,
			filepath.Join(baseDir, instance.Module.Source),
			moduleAddress,
			parentResolver,
			parentEvaluator,
			visited,
		)
		if err != nil {
			allWarnings = append(allWarnings, fmt.Sprintf("failed to process nested modules in %s: %v", moduleAddress, err))
			continue
		}
		allWarnings = append(allWarnings, nestedWarnings...)
		allResourceChanges = append(allResourceChanges, nestedResourceChanges...)
	}

	return allResourceChanges, allWarnings, nil
}

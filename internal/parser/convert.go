// Package parser provides functionality for converting HCL resources to ResourceChange format.
// This file contains conversion logic to transform parsed HCL resources into the format
// expected by the estimation engine.
package parser

import (
	"fmt"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/zclconf/go-cty/cty"
)

// ConvertHCLToResourceChanges converts HCL resource blocks to ResourceChange format.
// It evaluates expressions, handles count/for_each, and returns resource changes
// compatible with the existing estimation engine.
func ConvertHCLToResourceChanges(files []*hcl.File, resolver *VariableResolver, evaluator *EvalContext) ([]ResourceChange, []string, error) {
	var resourceChanges []ResourceChange
	var warnings []string

	// Resolve variables.
	resolvedVars, unresolved := resolver.ResolveVariables()
	if len(unresolved) > 0 {
		warnings = append(warnings, fmt.Sprintf("unresolved variables: %v", unresolved))
	}

	// Update evaluator with resolved variables.
	if evaluator == nil {
		evaluator = NewEvalContext(resolvedVars)
	} else {
		// Update existing evaluator's variables.
		for name, val := range resolvedVars {
			evaluator.Variables[name] = convertToCtyValue(val)
		}
	}

	// Process all files.
	for _, file := range files {
		if file == nil {
			continue
		}

		// Extract resource blocks.
		blocks, err := ExtractBlocks(file, "resource")
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("failed to extract resource blocks: %v", err))
			continue
		}

		for _, block := range blocks {
			if len(block.Labels) < 2 {
				continue
			}

			resourceType := block.Labels[0]
			resourceName := block.Labels[1]

			// Build resource address.
			address := fmt.Sprintf("%s.%s", resourceType, resourceName)

			// Extract attributes from resource block.
			attrs, diags := block.Body.JustAttributes()
			if diags != nil && diags.HasErrors() {
				warnings = append(warnings, fmt.Sprintf("failed to extract attributes from %s: %v", address, diags))
				continue
			}

			// Handle count attribute.
			count := 1
			if countAttr, ok := attrs["count"]; ok {
				countVal, err := evaluator.EvaluateCount(countAttr.Expr)
				if err != nil {
					warnings = append(warnings, fmt.Sprintf("failed to evaluate count for %s: %v", address, err))
				} else {
					count = countVal
				}
			}

			// Handle for_each attribute (for MVP, we'll skip resources with for_each).
			if _, ok := attrs["for_each"]; ok {
				warnings = append(warnings, fmt.Sprintf("resource %s uses for_each, skipping (not yet supported)", address))
				continue
			}

			// Create resource instances based on count.
			for i := 0; i < count; i++ {
				var instanceAddress string
				if count > 1 {
					instanceAddress = fmt.Sprintf("%s[%d]", address, i)
				} else {
					instanceAddress = address
				}

				// Convert resource configuration to map[string]interface{}.
				config := make(map[string]interface{})
				for attrName, attr := range attrs {
					// Skip count and for_each attributes.
					if attrName == "count" || attrName == "for_each" {
						continue
					}

					// Evaluate attribute expression.
					val, err := evaluator.EvaluateExpression(attr.Expr)
					if err != nil {
						// If evaluation fails, mark as unresolved.
						warnings = append(warnings, fmt.Sprintf("failed to evaluate attribute %s.%s: %v", instanceAddress, attrName, err))
						continue
					}

					// Convert cty.Value to Go interface{}.
					config[attrName] = convertCtyValueToInterface(val)
				}

				// Create ResourceChange.
				resourceChange := ResourceChange{
					Address:      instanceAddress,
					Type:         resourceType,
					Name:         resourceName,
					ProviderName: extractProvider(resourceType),
					Change: Change{
						Actions: []string{"create"}, // HCL resources are always creates.
						Before:  nil,                // No before state for HCL.
						After:   config,
					},
				}

				resourceChanges = append(resourceChanges, resourceChange)
			}
		}
	}

	return resourceChanges, warnings, nil
}

// convertCtyValueToInterface converts a cty.Value to a Go interface{}.
func convertCtyValueToInterface(val cty.Value) interface{} {
	if val.IsNull() {
		return nil
	}

	typ := val.Type()
	switch {
	case typ == cty.String:
		return val.AsString()
	case typ == cty.Bool:
		return val.True()
	case typ == cty.Number:
		bf := val.AsBigFloat()
		if bf.IsInt() {
			intVal, _ := bf.Int64()
			return int(intVal)
		}
		f, _ := bf.Float64()
		return f
	case typ.IsListType() || typ.IsTupleType():
		var result []interface{}
		for it := val.ElementIterator(); it.Next(); {
			_, elem := it.Element()
			result = append(result, convertCtyValueToInterface(elem))
		}
		return result
	case typ.IsMapType() || typ.IsObjectType():
		result := make(map[string]interface{})
		for it := val.ElementIterator(); it.Next(); {
			key, value := it.Element()
			keyStr := key.AsString()
			result[keyStr] = convertCtyValueToInterface(value)
		}
		return result
	default:
		// For unknown types, return as string representation.
		return val.GoString()
	}
}

// extractProvider extracts the provider name from a resource type.
// e.g., "aws_instance" -> "aws"
func extractProvider(resourceType string) string {
	parts := strings.Split(resourceType, "_")
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

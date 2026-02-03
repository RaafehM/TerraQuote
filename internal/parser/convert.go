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

// resourceBlockSchema lists nested block types and optional attributes so PartialContent
// can consume blocks and return attributes. hclsyntax only copies schema-listed attributes
// into content.Attributes, so we list common resource attributes as optional.
var resourceBlockSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: "name", Required: false}, {Name: "count", Required: false}, {Name: "for_each", Required: false},
		{Name: "depends_on", Required: false}, {Name: "tags", Required: false}, {Name: "provider", Required: false},
		// AWS
		{Name: "ami", Required: false}, {Name: "instance_type", Required: false},
		{Name: "security_groups", Required: false}, {Name: "subnet_id", Required: false},
		{Name: "vpc_id", Required: false}, {Name: "user_data", Required: false},
		{Name: "description", Required: false},
		{Name: "region", Required: false},
		// AWS ELB/ALB
		{Name: "load_balancer_type", Required: false},
		// AWS ECS
		{Name: "launch_type", Required: false}, {Name: "desired_count", Required: false}, {Name: "task_definition", Required: false},
		// AWS ECS task definition
		{Name: "cpu", Required: false}, {Name: "memory", Required: false}, {Name: "family", Required: false},
		// GCP
		{Name: "machine_type", Required: false}, {Name: "zone", Required: false},
		{Name: "project", Required: false}, {Name: "metadata_startup_script", Required: false},
		{Name: "network", Required: false}, {Name: "source_ranges", Required: false},
		{Name: "target_tags", Required: false},
		// Azure
		{Name: "size", Required: false}, {Name: "location", Required: false},
		{Name: "resource_group_name", Required: false},
	},
	Blocks: []hcl.BlockHeaderSchema{
		{Type: "root_block_device"}, {Type: "ebs_block_device"}, {Type: "ephemeral_block_device"},
		{Type: "boot_disk"}, {Type: "scratch_disk"}, {Type: "network_interface"},
		{Type: "service_account"}, {Type: "metadata"}, {Type: "scheduling"},
		{Type: "guest_accelerator"}, {Type: "shielded_instance_config"}, {Type: "initialize_params"},
		{Type: "access_config"}, {Type: "alias"}, {Type: "attached_disk"},
		{Type: "os_disk"}, {Type: "source_image_reference"}, {Type: "secret"},
		{Type: "storage_os_disk"}, {Type: "storage_image_reference"},
		{Type: "allow"}, {Type: "deny"}, // GCP firewall
		{Type: "network_configuration"}, {Type: "load_balancer"}, {Type: "default_action"}, // AWS ECS/ALB
		{Type: "route"}, {Type: "ingress"}, {Type: "egress"},
		{Type: "dynamic", LabelNames: []string{"type"}}, // Terraform dynamic blocks (e.g. ingress/egress)
	},
}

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

			// Extract attributes from resource block. JustAttributes() fails when the body
			// contains nested blocks (e.g. root_block_device, boot_disk); strip known blocks
			// with PartialContent and get attributes from the remainder.
			attrs, attrsDiags := block.Body.JustAttributes()
			if attrsDiags != nil && attrsDiags.HasErrors() {
				content, _, partDiags := block.Body.PartialContent(resourceBlockSchema)
				if partDiags != nil && partDiags.HasErrors() {
					warnings = append(warnings, fmt.Sprintf("failed to extract attributes from %s: %v", address, attrsDiags))
					continue
				}
				// Use content.Attributes: with only Blocks in the schema, the remainder body
				// still contains all blocks (hidden), so remain.JustAttributes() would fail.
				// content.Attributes contains schema-listed attributes; we list common resource attrs.
				if content != nil && content.Attributes != nil {
					attrs = content.Attributes
				} else {
					warnings = append(warnings, fmt.Sprintf("failed to extract attributes from %s: no attributes in content", address))
					continue
				}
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

	// Merge ECS task definition cpu/memory into ECS service config when service
	// references a task definition by family (so Fargate handler can estimate).
	resourceChanges = mergeECSTaskDefIntoService(resourceChanges)

	return resourceChanges, warnings, nil
}

// mergeECSTaskDefIntoService copies cpu and memory from aws_ecs_task_definition into
// aws_ecs_service when the service's task_definition is a string (family name), or
// when there is exactly one task definition (fallback for unresolved references).
func mergeECSTaskDefIntoService(changes []ResourceChange) []ResourceChange {
	taskDefByFamily := make(map[string]map[string]interface{})
	var singleTaskDef map[string]interface{}
	var taskDefCount int
	for i := range changes {
		if changes[i].Type != "aws_ecs_task_definition" {
			continue
		}
		after := changes[i].Change.After
		if after == nil {
			continue
		}
		taskDefCount++
		singleTaskDef = after
		family, _ := after["family"].(string)
		if family != "" {
			taskDefByFamily[family] = after
		}
	}
	for i := range changes {
		if changes[i].Type != "aws_ecs_service" {
			continue
		}
		after := changes[i].Change.After
		if after == nil {
			continue
		}
		if after["cpu"] != nil && after["memory"] != nil {
			continue
		}
		var td map[string]interface{}
		if taskDefRef, ok := after["task_definition"].(string); ok && taskDefRef != "" {
			td = taskDefByFamily[taskDefRef]
		}
		if td == nil && taskDefCount == 1 && singleTaskDef != nil {
			td = singleTaskDef
		}
		if td != nil {
			if cpu, has := td["cpu"]; has && after["cpu"] == nil {
				after["cpu"] = cpu
			}
			if memory, has := td["memory"]; has && after["memory"] == nil {
				after["memory"] = memory
			}
		}
	}
	return changes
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

// ConvertModuleResourcesToResourceChanges converts resources from a module to ResourceChange format.
// It prefixes resource addresses with the module path (e.g., "module.vpc.aws_instance.web")
// and sets the ModuleAddress field. It creates a module-specific variable resolver and evaluator
// that includes both parent variables and module input variables.
func ConvertModuleResourcesToResourceChanges(
	module *HCLModule,
	moduleAddress string,
	parentResolver *VariableResolver,
	parentEvaluator *EvalContext,
) ([]ResourceChange, []string, error) {
	if module == nil {
		return nil, nil, fmt.Errorf("module is nil")
	}

	var allResourceChanges []ResourceChange
	var allWarnings []string

	// Parse variable declarations from module files.
	moduleVarDecls, err := ParseVariableDeclarations(module.Files)
	if err != nil {
		allWarnings = append(allWarnings, fmt.Sprintf("failed to parse variable declarations in module %s: %v", moduleAddress, err))
		// Continue with empty declarations
		moduleVarDecls = make(map[string]VariableDecl)
	}

	// Create module-specific variable resolver.
	// Module variables come from the module block attributes (already in module.Variables).
	// Parent variables are available through the parent resolver.
	// We need to merge parent variables with module input variables.
	parentVars, _ := parentResolver.ResolveVariables()

	// Merge parent variables with module input variables.
	// Module input variables take precedence for variable resolution within the module.
	mergedVars := make(map[string]interface{})
	for k, v := range parentVars {
		mergedVars[k] = v
	}
	for k, v := range module.Variables {
		mergedVars[k] = v
	}

	// Create module variable resolver with module's variable declarations and merged variables.
	// Module variables are passed as overrides (highest priority).
	moduleResolver := NewVariableResolver(moduleVarDecls, nil, module.Variables)

	// Create module-specific evaluator with merged variables.
	moduleEvaluator := NewEvalContext(mergedVars)

	// Convert module resources to ResourceChange format.
	moduleResourceChanges, moduleWarnings, err := ConvertHCLToResourceChanges(module.Files, moduleResolver, moduleEvaluator)
	if err != nil {
		return nil, allWarnings, fmt.Errorf("failed to convert module %s resources: %w", moduleAddress, err)
	}

	allWarnings = append(allWarnings, moduleWarnings...)

	// Prefix all resource addresses with module path and set ModuleAddress.
	for _, rc := range moduleResourceChanges {
		// Build module-prefixed address.
		prefixedAddress := fmt.Sprintf("%s.%s", moduleAddress, rc.Address)

		// Create new ResourceChange with module addressing.
		moduleResourceChange := ResourceChange{
			Address:       prefixedAddress,
			ModuleAddress: moduleAddress,
			Type:          rc.Type,
			Name:          rc.Name,
			ProviderName:  rc.ProviderName,
			Change:        rc.Change,
		}

		allResourceChanges = append(allResourceChanges, moduleResourceChange)
	}

	return allResourceChanges, allWarnings, nil
}

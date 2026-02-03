// Package parser provides functionality for parsing Terraform HCL files.
// This file contains HCL v2 parsing functions for reading and processing
// Terraform configuration files directly without requiring terraform plan.
package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
)

// ParseHCLFile parses a single HCL file and returns the parsed file and diagnostics.
// If there are errors, they are returned in the diagnostics.
func ParseHCLFile(filename string) (*hcl.File, hcl.Diagnostics) {
	parser := hclparse.NewParser()
	file, diags := parser.ParseHCLFile(filename)
	return file, diags
}

// ParseHCLDirectoryRootOnly parses .tf files only in the given directory (no subdirectories).
// Use this for the root config so variable declarations and root resources do not include
// module files; modules are parsed separately when processed.
func ParseHCLDirectoryRootOnly(dir string) ([]*hcl.File, hcl.Diagnostics) {
	var files []*hcl.File
	var allDiags hcl.Diagnostics

	entries, err := os.ReadDir(dir)
	if err != nil {
		allDiags = append(allDiags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Failed to read directory",
			Detail:   fmt.Sprintf("Error reading directory %s: %v", dir, err),
		})
		return files, allDiags
	}

	parser := hclparse.NewParser()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".tf") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		file, diags := parser.ParseHCLFile(path)
		if file != nil {
			files = append(files, file)
		}
		if diags != nil && diags.HasErrors() {
			allDiags = append(allDiags, diags...)
		}
	}
	return files, allDiags
}

// ParseHCLDirectory parses all .tf files in the specified directory and returns
// a slice of parsed files along with any diagnostics. The function recursively
// searches for .tf files in subdirectories.
func ParseHCLDirectory(dir string) ([]*hcl.File, hcl.Diagnostics) {
	var files []*hcl.File
	var allDiags hcl.Diagnostics

	parser := hclparse.NewParser()

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Only process .tf files.
		if !info.IsDir() && strings.HasSuffix(path, ".tf") {
			file, diags := parser.ParseHCLFile(path)
			if file != nil {
				files = append(files, file)
			}
			if diags != nil && diags.HasErrors() {
				allDiags = append(allDiags, diags...)
			}
		}

		return nil
	})

	if err != nil {
		allDiags = append(allDiags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Failed to walk directory",
			Detail:   fmt.Sprintf("Error walking directory %s: %v", dir, err),
		})
		return files, allDiags
	}

	return files, allDiags
}

// ExtractBlocks extracts all blocks of the specified type from an HCL file.
// Returns an error if the file is nil or if there are issues accessing the body.
// Schema validation warnings are ignored; only actual parsing errors are returned.
func ExtractBlocks(file *hcl.File, blockType string) ([]*hcl.Block, error) {
	if file == nil {
		return nil, fmt.Errorf("file is nil")
	}

	if file.Body == nil {
		return nil, fmt.Errorf("file body is nil")
	}

	// Use a schema that includes common Terraform block types with their label requirements.
	// Terraform blocks have specific label requirements:
	// - resource: 2 labels (resource_type, resource_name)
	// - variable: 1 label (variable_name)
	// - output: 1 label (output_name)
	// - data: 2 labels (data_type, data_name)
	// - module: 1 label (module_name)
	// - provider: 1 label (provider_name)
	// - terraform: 0 labels
	// - locals: 0 labels (but it's actually a single block, not multiple)
	schema := &hcl.BodySchema{
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "resource", LabelNames: []string{"type", "name"}},
			{Type: "variable", LabelNames: []string{"name"}},
			{Type: "output", LabelNames: []string{"name"}},
			{Type: "data", LabelNames: []string{"type", "name"}},
			{Type: "module", LabelNames: []string{"name"}},
			{Type: "provider", LabelNames: []string{"name"}},
			{Type: "terraform", LabelNames: []string{}},
			{Type: "locals", LabelNames: []string{}},
		},
	}

	content, remaining, diags := file.Body.PartialContent(schema)

	// Also extract blocks from remaining body (for any block types not in schema).
	var allBlocks []*hcl.Block
	allBlocks = append(allBlocks, content.Blocks...)

	// Process remaining body to get any blocks not matching the schema.
	if remaining != nil {
		remainingContent, _, remainingDiags := remaining.PartialContent(&hcl.BodySchema{})
		allBlocks = append(allBlocks, remainingContent.Blocks...)
		if remainingDiags != nil {
			diags = append(diags, remainingDiags...)
		}
	}

	// Filter out schema-related warnings, only keep actual parsing errors.
	var parsingErrors hcl.Diagnostics
	for _, diag := range diags {
		// Only treat actual errors (not warnings) as failures.
		if diag.Severity == hcl.DiagError {
			// Check if it's a schema validation error (these are typically warnings).
			detail := diag.Detail
			if !strings.Contains(detail, "Unsupported block type") &&
				!strings.Contains(detail, "Extraneous label") &&
				!strings.Contains(detail, "Blocks of type") {
				parsingErrors = append(parsingErrors, diag)
			}
		}
	}

	if len(parsingErrors) > 0 {
		return nil, fmt.Errorf("failed to extract blocks: %v", parsingErrors)
	}

	// Filter blocks by type.
	var result []*hcl.Block
	for _, block := range allBlocks {
		if block.Type == blockType {
			result = append(result, block)
		}
	}

	return result, nil
}

// ExtractAllBlocks extracts all blocks from an HCL file, grouped by block type.
// Returns a map where keys are block types and values are slices of blocks.
// Schema validation warnings are ignored; only actual parsing errors are returned.
func ExtractAllBlocks(file *hcl.File) (map[string][]*hcl.Block, error) {
	if file == nil {
		return nil, fmt.Errorf("file is nil")
	}

	if file.Body == nil {
		return nil, fmt.Errorf("file body is nil")
	}

	// Use a schema that includes common Terraform block types with their label requirements.
	// Terraform blocks have specific label requirements:
	// - resource: 2 labels (resource_type, resource_name)
	// - variable: 1 label (variable_name)
	// - output: 1 label (output_name)
	// - data: 2 labels (data_type, data_name)
	// - module: 1 label (module_name)
	// - provider: 1 label (provider_name)
	// - terraform: 0 labels
	// - locals: 0 labels (but it's actually a single block, not multiple)
	schema := &hcl.BodySchema{
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "resource", LabelNames: []string{"type", "name"}},
			{Type: "variable", LabelNames: []string{"name"}},
			{Type: "output", LabelNames: []string{"name"}},
			{Type: "data", LabelNames: []string{"type", "name"}},
			{Type: "module", LabelNames: []string{"name"}},
			{Type: "provider", LabelNames: []string{"name"}},
			{Type: "terraform", LabelNames: []string{}},
			{Type: "locals", LabelNames: []string{}},
		},
	}

	content, remaining, diags := file.Body.PartialContent(schema)

	// Also extract blocks from remaining body (for any block types not in schema).
	var allBlocks []*hcl.Block
	allBlocks = append(allBlocks, content.Blocks...)

	// Process remaining body to get any blocks not matching the schema.
	if remaining != nil {
		remainingContent, _, remainingDiags := remaining.PartialContent(&hcl.BodySchema{})
		allBlocks = append(allBlocks, remainingContent.Blocks...)
		if remainingDiags != nil {
			diags = append(diags, remainingDiags...)
		}
	}

	// Filter out schema-related warnings, only keep actual parsing errors.
	var parsingErrors hcl.Diagnostics
	for _, diag := range diags {
		// Only treat actual errors (not warnings) as failures.
		if diag.Severity == hcl.DiagError {
			// Check if it's a schema validation error (these are typically warnings).
			detail := diag.Detail
			if !strings.Contains(detail, "Unsupported block type") &&
				!strings.Contains(detail, "Extraneous label") &&
				!strings.Contains(detail, "Blocks of type") {
				parsingErrors = append(parsingErrors, diag)
			}
		}
	}

	if len(parsingErrors) > 0 {
		return nil, fmt.Errorf("failed to extract blocks: %v", parsingErrors)
	}

	blocksByType := make(map[string][]*hcl.Block)
	for _, block := range allBlocks {
		blocksByType[block.Type] = append(blocksByType[block.Type], block)
	}

	return blocksByType, nil
}

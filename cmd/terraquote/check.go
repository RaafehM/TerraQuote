package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/output"
	"github.com/raafeh/terraquote/internal/parser"
	"github.com/raafeh/terraquote/internal/validation"
	"github.com/spf13/cobra"
)

var (
	checkCmd = &cobra.Command{
		Use:   "check [path]",
		Short: "Estimate costs from Terraform HCL files",
		Long: `Estimate infrastructure costs directly from Terraform HCL files without requiring terraform plan.

This command parses .tf files, resolves variables, and estimates costs for resources defined in the configuration.
The path can be a directory or a single .tf file.`,
		Args: cobra.MaximumNArgs(1),
		Example: `  # Estimate costs from the current directory (recursive)
  terraquote check .

  # Provide variable files for higher confidence
  terraquote check ./infra --var-file=prod.tfvars --var-file=shared.tfvars

  # Override variables inline
  terraquote check . --var="instance_type=t3.medium" --var="region=us-west-2"

  # Exclude local modules and output JSON
  terraquote check ./modules/network --exclude-modules --format json

  # Produce detailed output to a file
  terraquote check . --format detailed --output costs.txt`,
		RunE: runCheck,
	}

	checkVarFilesFlag       []string
	checkVarsFlag           []string
	checkExcludeModulesFlag bool
	checkFormatFlag         string
	checkOutputFlag         string
)

func init() {
	// Add check command to root.
	rootCmd.AddCommand(checkCmd)

	// Check command flags.
	checkCmd.Flags().StringArrayVar(&checkVarFilesFlag, "var-file", []string{}, "Path to a variable file (.tfvars)")
	checkCmd.Flags().StringArrayVar(&checkVarsFlag, "var", []string{}, "Set a variable value (format: key=value)")
	checkCmd.Flags().BoolVar(&checkExcludeModulesFlag, "exclude-modules", false, "Exclude local modules from cost estimation")
	checkCmd.Flags().StringVar(&checkFormatFlag, "format", "table", "Output format (table, json, detailed)")
	checkCmd.Flags().StringVar(&checkOutputFlag, "output", "", "Output file path (default: stdout)")
}

// runCheck executes the check command.
func runCheck(cmd *cobra.Command, args []string) error {
	applyOutputDefaults(cmd, &checkFormatFlag, &checkOutputFlag)

	// Determine path (default to current directory).
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	// Validate and sanitize path.
	validatedPath, err := validation.ValidateFilePathAllowAbsolute(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Validate path exists.
	info, err := os.Stat(validatedPath)
	if os.IsNotExist(err) {
		return fmt.Errorf("path not found: %s", validatedPath)
	}

	// Use validated path for further operations.
	path = validatedPath

	// Determine if path is file or directory.
	// Use root-only parse for directories so variable declarations and root resources
	// do not include module files (module variables would appear unresolved at root).
	var hclFiles []*hcl.File
	var diags hcl.Diagnostics
	if info.IsDir() {
		hclFiles, diags = parser.ParseHCLDirectoryRootOnly(path)
	} else {
		file, fileDiags := parser.ParseHCLFile(path)
		if file != nil {
			hclFiles = []*hcl.File{file}
		}
		diags = fileDiags
	}

	if diags != nil && diags.HasErrors() {
		// Show warnings but continue.
		for _, diag := range diags {
			if diag.Severity == hcl.DiagError {
				fmt.Fprintf(os.Stderr, "Warning: %s\n", diag.Summary)
			}
		}
	}

	if len(hclFiles) == 0 {
		return fmt.Errorf("no HCL files found at path: %s", path)
	}

	// Parse variable declarations.
	decls, err := parser.ParseVariableDeclarations(hclFiles)
	if err != nil {
		return fmt.Errorf("failed to parse variable declarations: %w", err)
	}

	// Parse variable files.
	varFiles, err := parser.ReadVariableFiles(checkVarFilesFlag)
	if err != nil {
		return fmt.Errorf("failed to read variable files: %w", err)
	}

	// Parse command-line variable overrides.
	overrides := make(map[string]interface{})
	for _, varFlag := range checkVarsFlag {
		parts := strings.SplitN(varFlag, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid variable format: %s (expected key=value)", varFlag)
		}
		overrides[parts[0]] = parts[1]
	}

	// Create variable resolver.
	resolver := parser.NewVariableResolver(decls, varFiles, overrides)

	// Resolve variables.
	resolvedVars, unresolvedVars := resolver.ResolveVariables()
	if len(unresolvedVars) > 0 {
		fmt.Fprintf(os.Stderr, "Warning: %d unresolved variables: %v\n", len(unresolvedVars), unresolvedVars)
	}

	// Create evaluator.
	evaluator := parser.NewEvalContext(resolvedVars)

	// Convert HCL to resource changes.
	resourceChanges, warnings, err := parser.ConvertHCLToResourceChanges(hclFiles, resolver, evaluator)
	if err != nil {
		return fmt.Errorf("failed to convert HCL to resource changes: %w", err)
	}

	// Process modules if not excluded.
	if !checkExcludeModulesFlag {
		// Determine base directory for module resolution.
		baseDir := path
		if !info.IsDir() {
			baseDir = filepath.Dir(path)
		}

		// Process modules recursively.
		moduleResourceChanges, moduleWarnings, err := parser.ProcessModulesRecursively(
			hclFiles,
			baseDir,
			"", // Root level, no prefix
			resolver,
			evaluator,
			nil, // Visited map will be created internally
		)
		if err != nil {
			// Log error but continue with direct resources.
			warnings = append(warnings, fmt.Sprintf("failed to process modules: %v", err))
		} else {
			// Append module resources to main resource changes.
			resourceChanges = append(resourceChanges, moduleResourceChanges...)
			warnings = append(warnings, moduleWarnings...)
		}
	}

	// Show warnings.
	for _, warning := range warnings {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", warning)
	}

	// #region agent log
	{
		warningsSample := warnings
		if len(warningsSample) > 10 {
			warningsSample = warningsSample[:10]
		}
		payload := map[string]interface{}{
			"sessionId":    "debug-session",
			"runId":        "pre-fix",
			"hypothesisId": "H1",
			"location":     "cmd/terraquote/check.go:196",
			"message":      "hcl_resource_changes_summary",
			"data": map[string]interface{}{
				"path":                    path,
				"resource_changes_count":  len(resourceChanges),
				"warnings_count":          len(warnings),
				"warnings_sample":         warningsSample,
				"resolved_vars_count":     len(resolvedVars),
				"unresolved_vars_count":   len(unresolvedVars),
				"exclude_modules":         checkExcludeModulesFlag,
				"parsed_hcl_files_count":  len(hclFiles),
				"hcl_files_is_dir":        info.IsDir(),
			},
			"timestamp": time.Now().UnixMilli(),
		}
		if b, err := json.Marshal(payload); err == nil {
			if f, err := os.OpenFile("/Users/raafeh/Documents/Projects/TerraQuote/.cursor/debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
				_, _ = f.Write(append(b, '\n'))
				_ = f.Close()
			}
		}
	}
	// #endregion

	if len(resourceChanges) == 0 {
		fmt.Println("No resources found in HCL files.")
		return nil
	}

	// Use live API pricing only (no cache or sync).
	ctx := context.Background()
	lookupEngine, err := newLiveLookupEngine(ctx, LiveEngineOptions{Verbose: false})
	if err != nil {
		return fmt.Errorf("failed to create live lookup engine: %w", err)
	}

	// Register handlers (single source of truth: internal/handlers/all.go).
	registry := handlers.NewRegistry()
	if err := registry.RegisterBatch(allHandlers()); err != nil {
		return fmt.Errorf("failed to register handlers: %w", err)
	}

	// Create calculator.
	calculator, err := estimate.NewCalculator(estimate.Config{
		Registry:     registry,
		LookupEngine: lookupEngine,
	})
	if err != nil {
		return fmt.Errorf("failed to create calculator: %w", err)
	}

	// Calculate costs.
	result, err := calculator.Calculate(ctx, resourceChanges)
	if err != nil {
		return fmt.Errorf("failed to calculate costs: %w", err)
	}

	// #region agent log
	{
		payload := map[string]interface{}{
			"sessionId":    "debug-session",
			"runId":        "pre-fix",
			"hypothesisId": "H2",
			"location":     "cmd/terraquote/check.go:234",
			"message":      "hcl_cost_calculation_summary",
			"data": map[string]interface{}{
				"total_cost":              result.TotalCost,
				"fixed_cost":              result.FixedCost,
				"usage_cost":              result.UsageCost,
				"resource_estimates":      len(result.ResourceEstimates),
				"unknown_resources_count": len(result.UnknownResources),
				"confidence":              string(result.Confidence),
			},
			"timestamp": time.Now().UnixMilli(),
		}
		if b, err := json.Marshal(payload); err == nil {
			if f, err := os.OpenFile("/Users/raafeh/Documents/Projects/TerraQuote/.cursor/debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
				_, _ = f.Write(append(b, '\n'))
				_ = f.Close()
			}
		}
	}
	// #endregion

	// Calculate confidence.
	confidence := parser.CalculateHCLConfidence(resourceChanges, unresolvedVars)

	// Update result confidence if HCL-based confidence is better (e.g. all vars resolved => exact).
	if handlers.ConfidenceLess(result.Confidence, confidence) {
		result.Confidence = confidence
	}

	// Select formatter based on format flag.
	var formatter output.Formatter
	switch checkFormatFlag {
	case "json":
		formatter = output.NewJSONFormatter()
	case "detailed":
		formatter = output.NewDetailedFormatter()
	default:
		formatter = output.NewTableFormatter()
	}

	// Determine output destination.
	var outputWriter io.Writer = os.Stdout
	if checkOutputFlag != "" {
		file, err := os.Create(checkOutputFlag)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer file.Close()
		outputWriter = file
	}

	// Format and write output.
	if err := formatter.Format(outputWriter, result); err != nil {
		return fmt.Errorf("failed to format output: %w", err)
	}

	return nil
}

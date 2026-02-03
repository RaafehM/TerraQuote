package main

import (
	"fmt"
	"os"

	"github.com/raafeh/terraquote/internal/pricing/custom"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	pricingCmd = &cobra.Command{
		Use:   "pricing",
		Short: "Manage custom pricing data",
		Long:  "Commands for importing custom pricing data from cloud provider billing exports.",
		Example: `  # Generate custom pricing from AWS CUR
  terraquote pricing import-cur --file cur.csv --output custom-pricing.yaml

  # Generate custom pricing from Azure billing export
  terraquote pricing import-azure --file azure-billing.csv --output custom-pricing.yaml

  # Generate custom pricing from GCP billing export
  terraquote pricing import-gcp --file gcp-billing.csv --output custom-pricing.yaml`,
	}

	importCurCmd = &cobra.Command{
		Use:   "import-cur",
		Short: "Import pricing from AWS Cost and Usage Report (CUR)",
		Long:  "Import pricing data from an AWS Cost and Usage Report CSV file and generate a custom pricing file.",
		Example: `  # Generate custom pricing from CUR CSV
  terraquote pricing import-cur --file cur.csv --output custom-pricing.yaml`,
		RunE: runImportCUR,
	}

	importAzureCmd = &cobra.Command{
		Use:   "import-azure",
		Short: "Import pricing from Azure billing export",
		Long:  "Import pricing data from an Azure billing export file (CSV or JSON) and generate a custom pricing file.",
		Example: `  # Generate custom pricing from Azure billing export
  terraquote pricing import-azure --file azure-billing.csv --output custom-pricing.yaml`,
		RunE: runImportAzure,
	}

	importGCPCmd = &cobra.Command{
		Use:   "import-gcp",
		Short: "Import pricing from GCP billing export",
		Long:  "Import pricing data from a GCP billing export file (CSV or BigQuery) and generate a custom pricing file.",
		Example: `  # Generate custom pricing from GCP billing export CSV
  terraquote pricing import-gcp --file gcp-billing.csv --output custom-pricing.yaml`,
		RunE: runImportGCP,
	}
)

var (
	importCurFileFlag     string
	importCurOutputFlag   string
	importAzureFileFlag   string
	importAzureOutputFlag string
	importGCPFileFlag     string
	importGCPOutputFlag   string
)

func init() {
	// Add pricing commands to root.
	rootCmd.AddCommand(pricingCmd)
	pricingCmd.AddCommand(importCurCmd)
	pricingCmd.AddCommand(importAzureCmd)
	pricingCmd.AddCommand(importGCPCmd)

	// Import CUR command flags.
	importCurCmd.Flags().StringVar(&importCurFileFlag, "file", "", "Path to AWS CUR CSV file (required)")
	importCurCmd.Flags().StringVar(&importCurOutputFlag, "output", "custom-pricing.yaml", "Output file path for custom pricing file (default: custom-pricing.yaml)")

	// Import Azure command flags.
	importAzureCmd.Flags().StringVar(&importAzureFileFlag, "file", "", "Path to Azure billing export file (CSV or JSON) (required)")
	importAzureCmd.Flags().StringVar(&importAzureOutputFlag, "output", "custom-pricing.yaml", "Output file path for custom pricing file (default: custom-pricing.yaml)")

	// Import GCP command flags.
	importGCPCmd.Flags().StringVar(&importGCPFileFlag, "file", "", "Path to GCP billing export file (CSV) (required)")
	importGCPCmd.Flags().StringVar(&importGCPOutputFlag, "output", "custom-pricing.yaml", "Output file path for custom pricing file (default: custom-pricing.yaml)")
}

// runImportCUR executes the import-cur command.
// It imports pricing data from an AWS Cost and Usage Report CSV file
// and generates a custom pricing file.
func runImportCUR(cmd *cobra.Command, args []string) error {
	if importCurFileFlag == "" {
		return fmt.Errorf("--file flag is required")
	}

	if _, err := os.Stat(importCurFileFlag); os.IsNotExist(err) {
		return fmt.Errorf("CUR file not found: %s", importCurFileFlag)
	}

	fmt.Printf("Importing pricing from AWS CUR: %s\n", importCurFileFlag)

	importer := custom.NewCURImporter()
	pricingFile, err := importer.ImportFromFile(importCurFileFlag)
	if err != nil {
		return fmt.Errorf("failed to import CUR: %w", err)
	}

	// Write custom pricing file.
	data, err := yaml.Marshal(pricingFile)
	if err != nil {
		return fmt.Errorf("failed to marshal pricing file: %w", err)
	}

	if err := os.WriteFile(importCurOutputFlag, data, 0o600); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	fmt.Printf("Custom pricing file generated: %s\n", importCurOutputFlag)

	// Count overrides.
	totalOverrides := 0
	for _, services := range pricingFile.Overrides {
		for _, overrides := range services {
			totalOverrides += len(overrides)
		}
	}
	fmt.Printf("Total pricing overrides: %d\n", totalOverrides)

	return nil
}

// runImportAzure executes the import-azure command.
// It imports pricing data from an Azure billing export file
// and generates a custom pricing file.
func runImportAzure(cmd *cobra.Command, args []string) error {
	if importAzureFileFlag == "" {
		return fmt.Errorf("--file flag is required")
	}

	if _, err := os.Stat(importAzureFileFlag); os.IsNotExist(err) {
		return fmt.Errorf("Azure billing file not found: %s", importAzureFileFlag)
	}

	fmt.Printf("Importing pricing from Azure billing export: %s\n", importAzureFileFlag)

	importer := custom.NewAzureBillingImporter()
	pricingFile, err := importer.ImportFromFile(importAzureFileFlag)
	if err != nil {
		return fmt.Errorf("failed to import Azure billing: %w", err)
	}

	// Write custom pricing file.
	data, err := yaml.Marshal(pricingFile)
	if err != nil {
		return fmt.Errorf("failed to marshal pricing file: %w", err)
	}

	if err := os.WriteFile(importAzureOutputFlag, data, 0o600); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	fmt.Printf("Custom pricing file generated: %s\n", importAzureOutputFlag)

	// Count overrides.
	totalOverrides := 0
	for _, services := range pricingFile.Overrides {
		for _, overrides := range services {
			totalOverrides += len(overrides)
		}
	}
	fmt.Printf("Total pricing overrides: %d\n", totalOverrides)

	return nil
}

// runImportGCP executes the import-gcp command.
// It imports pricing data from a GCP billing export file
// and generates a custom pricing file.
func runImportGCP(cmd *cobra.Command, args []string) error {
	if importGCPFileFlag == "" {
		return fmt.Errorf("--file flag is required")
	}

	if _, err := os.Stat(importGCPFileFlag); os.IsNotExist(err) {
		return fmt.Errorf("GCP billing file not found: %s", importGCPFileFlag)
	}

	fmt.Printf("Importing pricing from GCP billing export: %s\n", importGCPFileFlag)

	importer := custom.NewGCPBillingImporter()
	pricingFile, err := importer.ImportFromFile(importGCPFileFlag)
	if err != nil {
		return fmt.Errorf("failed to import GCP billing: %w", err)
	}

	// Write custom pricing file.
	data, err := yaml.Marshal(pricingFile)
	if err != nil {
		return fmt.Errorf("failed to marshal pricing file: %w", err)
	}

	if err := os.WriteFile(importGCPOutputFlag, data, 0o600); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	fmt.Printf("Custom pricing file generated: %s\n", importGCPOutputFlag)

	// Count overrides.
	totalOverrides := 0
	for _, services := range pricingFile.Overrides {
		for _, overrides := range services {
			totalOverrides += len(overrides)
		}
	}
	fmt.Printf("Total pricing overrides: %d\n", totalOverrides)

	return nil
}

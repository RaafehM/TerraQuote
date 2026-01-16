package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/aws"
	"github.com/raafeh/terraquote/internal/pricing/azure"
	"github.com/raafeh/terraquote/internal/pricing/bundled"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/custom"
	"github.com/raafeh/terraquote/internal/pricing/gcp"
	"github.com/raafeh/terraquote/internal/pricing/offline"
	"github.com/raafeh/terraquote/internal/pricing/storage"
	"github.com/raafeh/terraquote/internal/pricing/sync"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	pricingCmd = &cobra.Command{
		Use:   "pricing",
		Short: "Manage pricing data synchronization",
		Long:  "Commands for syncing, managing, and downloading cloud provider pricing data.",
		Example: `  # Sync pricing for all providers
  terraquote pricing sync --providers aws,azure,gcp --verbose

  # Check cache status and freshness
  terraquote pricing status

  # Download/upload cache via artifact storage
  terraquote pricing download --storage-type s3 --storage-config s3-config.json
  terraquote pricing upload --storage-type github --version v1.2.3

  # Export/import for air-gapped environments
  terraquote pricing export --file cache.tar.gz --compress
  terraquote pricing import --file cache.tar.gz --force`,
	}

	syncCmd = &cobra.Command{
		Use:   "sync",
		Short: "Sync pricing data from cloud provider APIs",
		Long:  "Sync pricing data from AWS, Azure, and/or GCP APIs and store in local cache.",
		Example: `  # Sync all providers with verbose output
  terraquote pricing sync --providers aws,azure,gcp --verbose

  # Sync a single provider and region incrementally
  terraquote pricing sync --providers aws --region us-east-1 --incremental

  # Force a full sync for GCP
  terraquote pricing sync --providers gcp --force-full

  # Prepare cache for offline environments
  terraquote pricing sync --providers azure --offline`,
		RunE: runSync,
	}

	statusCmd = &cobra.Command{
		Use:   "status",
		Short: "Show pricing cache status",
		Long:  "Display information about the local pricing cache, including entry counts and last sync times.",
		Example: `  # Show cache status with default freshness tolerance
  terraquote pricing status

  # Increase tolerance to 45 days for offline-heavy workflows
  terraquote pricing status --freshness-tolerance-days 45`,
		RunE: runStatus,
	}

	downloadCmd = &cobra.Command{
		Use:   "download",
		Short: "Download pricing cache from artifact storage",
		Long:  "Download a pricing cache file from configured artifact storage (S3, GitHub Releases, or local).",
		Example: `  # Download latest cache from local artifacts directory
  terraquote pricing download --storage-type local --storage-config ./artifacts

  # Download a specific version from S3 for AWS only
  terraquote pricing download --storage-type s3 --storage-config s3-config.json --version v2025-01-15 --provider aws

  # Download latest cache from GitHub Releases
  terraquote pricing download --storage-type github --storage-config github-config.json`,
		RunE: runDownload,
	}

	uploadCmd = &cobra.Command{
		Use:   "upload",
		Short: "Upload pricing cache to artifact storage",
		Long:  "Upload the local pricing cache to configured artifact storage.",
		Example: `  # Upload cache to local artifacts directory
  terraquote pricing upload --storage-type local --storage-config ./artifacts

  # Upload cache to S3 with an explicit version
  terraquote pricing upload --storage-type s3 --storage-config s3-config.json --version v2025-01-15

  # Upload only Azure pricing data to GitHub Releases
  terraquote pricing upload --storage-type github --storage-config github-config.json --provider azure`,
		RunE: runUpload,
	}

	exportCmd = &cobra.Command{
		Use:   "export",
		Short: "Export pricing cache to file",
		Long:  "Export the local pricing cache to a file for transfer to air-gapped environments.",
		Example: `  # Export cache without compression
  terraquote pricing export --file pricing-cache.db

  # Export compressed cache with a version tag
  terraquote pricing export --file pricing-cache.tar.gz --compress --version v2025-01-15`,
		RunE: runExport,
	}

	importCmd = &cobra.Command{
		Use:   "import",
		Short: "Import pricing data from file",
		Long:  "Import pricing data from a file (typically from an internet-connected machine).",
		Example: `  # Import cache file and overwrite existing cache
  terraquote pricing import --file pricing-cache.tar.gz --force`,
		RunE: runImport,
	}

	infoCmd = &cobra.Command{
		Use:   "info",
		Short: "Show bundled pricing data information",
		Long:  "Display information about bundled pricing data embedded in the binary.",
		Example: `  # Show embedded bundle version and freshness
  terraquote pricing info`,
		RunE: runInfo,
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
	providersFlag          string
	regionFlag             string
	verboseFlag            bool
	incrementalFlag        bool
	forceFullFlag          bool
	storageTypeFlag        string
	storageConfigFlag      string
	versionFlag            string
	exportFileFlag         string
	exportCompressFlag     bool
	importFileFlag         string
	importForceFlag        bool
	//nolint:unused // Reserved for future offline mode support
	offlineFlag            bool
	freshnessToleranceFlag int
	importCurFileFlag      string
	importCurOutputFlag    string
	importAzureFileFlag    string
	importAzureOutputFlag  string
	importGCPFileFlag      string
	importGCPOutputFlag    string
)

func init() {
	// Add pricing commands to root.
	rootCmd.AddCommand(pricingCmd)
	pricingCmd.AddCommand(syncCmd)
	pricingCmd.AddCommand(statusCmd)
	pricingCmd.AddCommand(downloadCmd)
	pricingCmd.AddCommand(uploadCmd)
	pricingCmd.AddCommand(exportCmd)
	pricingCmd.AddCommand(importCmd)
	pricingCmd.AddCommand(infoCmd)
	pricingCmd.AddCommand(importCurCmd)
	pricingCmd.AddCommand(importAzureCmd)
	pricingCmd.AddCommand(importGCPCmd)

	// Sync command flags.
	syncCmd.Flags().StringVar(&providersFlag, "providers", "", "Comma-separated list of providers to sync (aws,azure,gcp). If empty, syncs all configured providers.")
	syncCmd.Flags().StringVar(&regionFlag, "region", "", "Region to sync (optional, syncs all regions if not specified)")
	syncCmd.Flags().BoolVar(&verboseFlag, "verbose", false, "Enable verbose output")
	syncCmd.Flags().BoolVar(&incrementalFlag, "incremental", false, "Perform incremental sync (only fetch changes since last sync)")
	syncCmd.Flags().BoolVar(&forceFullFlag, "force-full", false, "Force full sync even if incremental is available")

	// Download command flags.
	downloadCmd.Flags().StringVar(&storageTypeFlag, "storage-type", "local", "Storage backend type (local, s3, github)")
	downloadCmd.Flags().StringVar(&storageConfigFlag, "storage-config", "", "Storage backend configuration (JSON or path)")
	downloadCmd.Flags().StringVar(&versionFlag, "version", "", "Version to download (optional, downloads latest if not specified)")
	downloadCmd.Flags().StringVar(&providersFlag, "provider", "", "Provider to download (optional)")

	// Upload command flags.
	uploadCmd.Flags().StringVar(&storageTypeFlag, "storage-type", "local", "Storage backend type (local, s3, github)")
	uploadCmd.Flags().StringVar(&storageConfigFlag, "storage-config", "", "Storage backend configuration (JSON or path)")
	uploadCmd.Flags().StringVar(&versionFlag, "version", "", "Version identifier for upload (optional, uses timestamp if not specified)")
	uploadCmd.Flags().StringVar(&providersFlag, "provider", "", "Provider to upload (optional, uploads all if not specified)")

	// Export command flags.
	exportCmd.Flags().StringVar(&exportFileFlag, "file", "", "Output file path (required)")
	exportCmd.Flags().BoolVar(&exportCompressFlag, "compress", false, "Compress the exported file using gzip")
	exportCmd.Flags().StringVar(&versionFlag, "version", "", "Version identifier (optional, uses current date if not specified)")

	// Import command flags.
	importCmd.Flags().StringVar(&importFileFlag, "file", "", "Input file path (required)")
	importCmd.Flags().BoolVar(&importForceFlag, "force", false, "Overwrite existing cache without backup")

	// Status command flags.
	statusCmd.Flags().IntVar(&freshnessToleranceFlag, "freshness-tolerance-days", 30, "Freshness tolerance threshold in days")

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

// runSync executes the pricing sync command.
// This command syncs pricing data from cloud provider APIs and stores it in the local cache.
// It supports syncing all providers or specific providers, with optional region filtering.
//
// The function:
//  1. Initializes the local SQLite cache database
//  2. Parses provider flags to determine which providers to sync
//  3. Creates API clients for each provider (with credential detection)
//  4. Uses the sync coordinator to perform parallel syncs
//  5. Displays results with progress information
//
// GCP requires GCP_PROJECT_ID environment variable. If not set, GCP sync is skipped
// (with a warning if verbose mode is enabled).
func runSync(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	providersFlag = resolveProviders(providersFlag)

	// Initialize database connection to the local SQLite cache.
	// The cache stores all synced pricing data for fast lookups during cost estimation.
	db, err := cache.NewDB(dbConfigFromAppConfig())
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Parse providers from the --providers flag.
	// If the flag is empty, default to syncing all providers (AWS, Azure, GCP).
	var providers []pricing.Provider
	if providersFlag != "" {
		providerStrs := strings.Split(providersFlag, ",")
		for _, p := range providerStrs {
			p = strings.TrimSpace(strings.ToLower(p))
			switch p {
			case "aws":
				providers = append(providers, pricing.ProviderAWS)
			case "azure":
				providers = append(providers, pricing.ProviderAzure)
			case "gcp":
				providers = append(providers, pricing.ProviderGCP)
			default:
				return fmt.Errorf("unknown provider: %s", p)
			}
		}
	} else {
		// Default to all providers if --providers flag is not specified.
		providers = []pricing.Provider{pricing.ProviderAWS, pricing.ProviderAzure, pricing.ProviderGCP}
	}

	// Create API clients for requested providers.
	// Each provider uses its own authentication mechanism:
	//   - AWS: Uses AWS SDK default credential chain (env vars, IAM role, ~/.aws/credentials)
	//   - Azure: Public API (no auth required), but supports authentication for extensibility
	//   - GCP: Requires GCP_PROJECT_ID environment variable and uses Application Default Credentials
	//
	// If a client fails to create, it's skipped (with a warning in verbose mode).
	// This allows partial syncs when some providers aren't configured.
	var awsClient *aws.Client
	var azureClient *azure.Client
	var gcpClient *gcp.Client

	for _, p := range providers {
		switch p {
		case pricing.ProviderAWS:
			// AWS client uses default credential chain - no explicit credentials needed.
			awsCfg := aws.Config{}
			client, err := aws.NewClient(ctx, awsCfg)
			if err != nil {
				if verboseFlag {
					fmt.Fprintf(os.Stderr, "Warning: Failed to create AWS client: %v\n", err)
				}
			} else {
				awsClient = client
			}
		case pricing.ProviderAzure:
			// Azure client works without authentication (public API).
			azureCfg := azure.Config{}
			client, err := azure.NewClient(ctx, azureCfg)
			if err != nil {
				if verboseFlag {
					fmt.Fprintf(os.Stderr, "Warning: Failed to create Azure client: %v\n", err)
				}
			} else {
				azureClient = client
			}
		case pricing.ProviderGCP:
			// GCP requires project ID - try from environment variable.
			// If not set, GCP sync is skipped (this is expected in some environments).
			projectID := os.Getenv("GCP_PROJECT_ID")
			if projectID == "" {
				if verboseFlag {
					fmt.Fprintf(os.Stderr, "Warning: GCP_PROJECT_ID not set, skipping GCP sync\n")
				}
			} else {
				gcpCfg := gcp.Config{ProjectID: projectID}
				client, err := gcp.NewClient(ctx, gcpCfg)
				if err != nil {
					if verboseFlag {
						fmt.Fprintf(os.Stderr, "Warning: Failed to create GCP client: %v\n", err)
					}
				} else {
					gcpClient = client
					defer client.Close() // GCP client needs explicit cleanup
				}
			}
		}
	}

	// Create sync coordinator to orchestrate the pricing data sync.
	// The coordinator manages parallel execution, progress tracking, and result aggregation.
	coordinator, err := sync.NewCoordinator(sync.Config{
		DB:          db,
		AWSClient:   awsClient,
		AzureClient: azureClient,
		GCPClient:   gcpClient,
	})
	if err != nil {
		return fmt.Errorf("failed to create coordinator: %w", err)
	}

	// Perform sync operation.
	// If only one provider is requested, use SyncProvider for simpler output.
	// If multiple providers, use SyncAllProviders for parallel execution.
	if len(providers) == 1 {
		// Sync single provider with detailed result reporting.
		result, err := coordinator.SyncProvider(ctx, providers[0], regionFlag)
		if err != nil {
			return fmt.Errorf("sync failed: %w", err)
		}

		if verboseFlag {
			fmt.Printf("Sync completed for %s:\n", result.Provider)
			fmt.Printf("  Entries: %d\n", result.EntryCount)
			fmt.Printf("  Duration: %v\n", result.Duration)
			if result.Error != nil {
				fmt.Printf("  Error: %v\n", result.Error)
			}
		} else {
			if result.Success {
				fmt.Printf("✓ Synced %s: %d entries in %v\n", result.Provider, result.EntryCount, result.Duration)
			} else {
				fmt.Fprintf(os.Stderr, "✗ Failed to sync %s: %v\n", result.Provider, result.Error)
				return result.Error
			}
		}
	} else {
		// Sync all providers in parallel for optimal performance.
		// Each provider syncs in its own goroutine, allowing AWS, Azure, and GCP.
		// to sync simultaneously rather than sequentially.
		results, err := coordinator.SyncAllProviders(ctx, regionFlag)
		if err != nil {
			return fmt.Errorf("sync failed: %w", err)
		}

		for provider, result := range results {
			if verboseFlag {
				fmt.Printf("Sync completed for %s:\n", provider)
				fmt.Printf("  Entries: %d\n", result.EntryCount)
				fmt.Printf("  Duration: %v\n", result.Duration)
				if result.Error != nil {
					fmt.Printf("  Error: %v\n", result.Error)
				}
			} else {
				if result.Success {
					fmt.Printf("✓ Synced %s: %d entries in %v\n", provider, result.EntryCount, result.Duration)
				} else {
					fmt.Fprintf(os.Stderr, "✗ Failed to sync %s: %v\n", provider, result.Error)
				}
			}
		}
	}

	return nil
}

// runStatus executes the pricing status command.
// This command displays information about the local pricing cache, including:
//   - Last sync time for each provider
//   - Version information
//   - Total number of pricing entries per provider
//   - Freshness information with warnings for stale data
//
// This is useful for checking cache freshness and understanding what pricing data.
// is available locally before running cost estimation.
func runStatus(cmd *cobra.Command, args []string) error {
	// Initialize database connection to read cache status.
	db, err := cache.NewDBWithBundledFallback(dbConfigFromAppConfig())
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Get tolerance days (default 30).
	toleranceDays := freshnessToleranceFlag
	if toleranceDays <= 0 {
		toleranceDays = 30
	}

	// Calculate freshness for all providers.
	calculator := offline.NewFreshnessCalculator(db, toleranceDays)
	freshnessInfos, err := calculator.CalculateFreshnessAll(toleranceDays)
	if err != nil {
		// Continue even if freshness calculation fails.
	}

	// Get statistics for each provider to display comprehensive cache status.
	providers := []pricing.Provider{pricing.ProviderAWS, pricing.ProviderAzure, pricing.ProviderGCP}

	fmt.Println("Pricing Cache Status")
	fmt.Println("===================")

	for _, provider := range providers {
		version, err := db.GetLatestVersion(string(provider))
		if err != nil {
			continue
		}

		count, err := db.CountPricingEntries(string(provider), "", "", "")
		if err != nil {
			continue
		}

		fmt.Printf("\n%s:\n", provider)
		if version != nil {
			fmt.Printf("  Last Sync: %s\n", time.Unix(0, int64(version.SyncedAt)*int64(time.Millisecond)).Format(time.RFC3339))
			fmt.Printf("  Version: %s\n", version.Version)
			fmt.Printf("  Entry Count: %d\n", version.EntryCount)
		} else {
			fmt.Printf("  Last Sync: Never\n")
		}
		fmt.Printf("  Total Entries: %d\n", count)

		// Show freshness information.
		if info, ok := freshnessInfos[provider]; ok {
			statusIcon := "✅"
			switch info.Status {
			case offline.FreshnessStale:
				statusIcon = "⚠️"
			case offline.FreshnessVeryStale:
				statusIcon = "❌"
			}
			fmt.Printf("  Freshness: %s %d days old (%s)\n", statusIcon, info.Age, info.Status)
		}
	}

	// Show warnings for stale data.
	if len(freshnessInfos) > 0 {
		warningGen := offline.NewWarningGenerator(toleranceDays)
		warnings := warningGen.GenerateWarnings(freshnessInfos)
		if len(warnings) > 0 {
			fmt.Println("\nWarnings:")
			for _, warning := range warnings {
				fmt.Printf("  %s\n", warning)
			}
		}
	}

	fmt.Printf("\nFreshness Tolerance: %d days\n", toleranceDays)

	return nil
}

// runDownload executes the pricing download command.
// This command downloads a pricing cache from artifact storage (S3, GitHub Releases, or local).
// This is useful in CI/CD pipelines where you want to use a pre-synced cache rather than.
// running a full sync (which takes 5-10 minutes).
//
// The downloaded cache is verified using checksum and size validation to ensure data integrity.
func runDownload(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Create storage backend based on --storage-type flag.
	// Supported types: "local", "s3", "github"
	backend, err := createStorageBackend(storageTypeFlag, storageConfigFlag)
	if err != nil {
		return fmt.Errorf("failed to create storage backend: %w", err)
	}

	// Create downloader to handle cache download and verification.
	downloader := sync.NewCacheDownloader(backend)

	// Determine provider.
	var provider pricing.Provider
	if providersFlag != "" {
		switch strings.ToLower(providersFlag) {
		case "aws":
			provider = pricing.ProviderAWS
		case "azure":
			provider = pricing.ProviderAzure
		case "gcp":
			provider = pricing.ProviderGCP
		default:
			return fmt.Errorf("unknown provider: %s", providersFlag)
		}
	}

	// Download.
	var cachePath string
	if versionFlag != "" {
		// Download specific version.
		cachePath, err = downloader.Download(ctx, sync.DownloadConfig{
			Version:        versionFlag,
			Provider:       provider,
			VerifyChecksum: true,
		})
	} else {
		// Download latest.
		cachePath, err = downloader.DownloadLatest(ctx, provider, "")
	}

	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}

	fmt.Printf("Downloaded cache to: %s\n", cachePath)
	return nil
}

// runUpload executes the pricing upload command.
// This command uploads the local pricing cache to artifact storage (S3, GitHub Releases, or local).
// This is typically done after a sync operation to make the cache available for CI/CD pipelines.
//
// The cache is uploaded with metadata including version, checksum, size, and timestamp.
// This enables verification and version tracking when downloading the cache later.
func runUpload(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Initialize database to access the cache file for upload.
	db, err := cache.NewDB(dbConfigFromAppConfig())
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Create storage backend based on --storage-type flag.
	backend, err := createStorageBackend(storageTypeFlag, storageConfigFlag)
	if err != nil {
		return fmt.Errorf("failed to create storage backend: %w", err)
	}

	// Create uploader to handle cache upload with checksum calculation and metadata.
	uploader := sync.NewCacheUploader(db, backend)

	// Determine provider.
	var provider pricing.Provider
	if providersFlag != "" {
		switch strings.ToLower(providersFlag) {
		case "aws":
			provider = pricing.ProviderAWS
		case "azure":
			provider = pricing.ProviderAzure
		case "gcp":
			provider = pricing.ProviderGCP
		default:
			return fmt.Errorf("unknown provider: %s", providersFlag)
		}
	}

	// Upload.
	var path string
	if versionFlag != "" {
		path, err = uploader.Upload(ctx, sync.UploadConfig{
			Provider: provider,
			Version:  versionFlag,
			Compress: true,
		})
	} else {
		path, err = uploader.UploadWithVersion(ctx, provider)
	}

	if err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}

	fmt.Printf("Uploaded cache to: %s\n", path)
	return nil
}

// createStorageBackend creates a storage backend based on type and config.
// This is a helper function that instantiates the appropriate storage backend.
// implementation based on the storage type. Currently supports:
//   - "local": Local filesystem storage
//   - "s3": AWS S3 storage (requires JSON configuration or environment variables)
//   - "github": GitHub Releases storage (requires JSON configuration or environment variables)
//
// The config parameter is interpreted differently based on storage type:
//   - For "local": config is the base path (defaults to "./artifacts" if empty)
//   - For "s3" and "github": config is a JSON string or path to JSON file
//   - Environment variables can also be used (see parseS3Config and parseGitHubConfig)
func createStorageBackend(storageType, config string) (storage.Backend, error) {
	switch storageType {
	case "local":
		basePath := config
		if basePath == "" {
			basePath = "./artifacts"
		}
		return storage.NewLocalBackend(storage.LocalConfig{BasePath: basePath})
	case "s3":
		s3Config, err := parseS3Config(config)
		if err != nil {
			return nil, fmt.Errorf("failed to parse S3 config: %w", err)
		}
		return storage.NewS3Backend(s3Config)
	case "github":
		githubConfig, err := parseGitHubConfig(config)
		if err != nil {
			return nil, fmt.Errorf("failed to parse GitHub config: %w", err)
		}
		return storage.NewGitHubBackend(githubConfig)
	default:
		return nil, fmt.Errorf("unknown storage type: %s", storageType)
	}
}

// parseS3Config parses S3 configuration from JSON string, JSON file path, or environment variables.
// The config parameter can be:
//   - A JSON string with S3Config fields
//   - A path to a JSON file containing S3Config
//   - Empty string (will use environment variables)
//
// Environment variables (used as fallback):
//   - AWS_S3_BUCKET: S3 bucket name (required)
//   - AWS_REGION: AWS region (defaults to "us-east-1")
//   - AWS_S3_PREFIX: Key prefix (optional)
//   - AWS_PROFILE: AWS profile name (optional)
//   - AWS_ACCESS_KEY_ID: AWS access key ID (optional)
//   - AWS_SECRET_ACCESS_KEY: AWS secret access key (optional, required if AccessKeyID is set)
func parseS3Config(config string) (storage.S3Config, error) {
	var s3Config storage.S3Config

	// If config is provided, try to parse it as JSON (string or file path).
	if config != "" {
		var jsonData []byte

		// Check if config is a file path.
		if _, statErr := os.Stat(config); statErr == nil {
			// It's a file path.
			var err error
			jsonData, err = os.ReadFile(config)
			if err != nil {
				return s3Config, fmt.Errorf("failed to read config file: %w", err)
			}
		} else {
			// Assume it's a JSON string.
			jsonData = []byte(config)
		}

		// Parse JSON.
		if err := json.Unmarshal(jsonData, &s3Config); err != nil {
			return s3Config, fmt.Errorf("failed to parse JSON config: %w", err)
		}
	}

	// Fill in missing values from environment variables.
	if s3Config.Bucket == "" {
		s3Config.Bucket = os.Getenv("AWS_S3_BUCKET")
	}
	if s3Config.Region == "" {
		s3Config.Region = os.Getenv("AWS_REGION")
		if s3Config.Region == "" {
			s3Config.Region = "us-east-1" // Default
		}
	}
	if s3Config.Prefix == "" {
		s3Config.Prefix = os.Getenv("AWS_S3_PREFIX")
	}
	if s3Config.Profile == "" {
		s3Config.Profile = os.Getenv("AWS_PROFILE")
	}
	if s3Config.AccessKeyID == "" {
		s3Config.AccessKeyID = os.Getenv("AWS_ACCESS_KEY_ID")
	}
	if s3Config.SecretAccessKey == "" {
		s3Config.SecretAccessKey = os.Getenv("AWS_SECRET_ACCESS_KEY")
	}

	// Validate required fields.
	if s3Config.Bucket == "" {
		return s3Config, fmt.Errorf("S3 bucket name is required (set in config JSON or AWS_S3_BUCKET environment variable)")
	}

	return s3Config, nil
}

// parseGitHubConfig parses GitHub configuration from JSON string, JSON file path, or environment variables.
// The config parameter can be:
//   - A JSON string with GitHubConfig fields
//   - A path to a JSON file containing GitHubConfig
//   - Empty string (will use environment variables)
//
// Environment variables (used as fallback):
//   - GITHUB_OWNER: GitHub repository owner (required)
//   - GITHUB_REPO: GitHub repository name (required)
//   - GITHUB_TOKEN: GitHub personal access token (optional, but required for private repos)
func parseGitHubConfig(config string) (storage.GitHubConfig, error) {
	var githubConfig storage.GitHubConfig

	// If config is provided, try to parse it as JSON (string or file path).
	if config != "" {
		var jsonData []byte

		// Check if config is a file path.
		if _, statErr := os.Stat(config); statErr == nil {
			// It's a file path.
			var err error
			jsonData, err = os.ReadFile(config)
			if err != nil {
				return githubConfig, fmt.Errorf("failed to read config file: %w", err)
			}
		} else {
			// Assume it's a JSON string.
			jsonData = []byte(config)
		}

		// Parse JSON.
		if err := json.Unmarshal(jsonData, &githubConfig); err != nil {
			return githubConfig, fmt.Errorf("failed to parse JSON config: %w", err)
		}
	}

	// Fill in missing values from environment variables.
	if githubConfig.Owner == "" {
		githubConfig.Owner = os.Getenv("GITHUB_OWNER")
	}
	if githubConfig.Repo == "" {
		githubConfig.Repo = os.Getenv("GITHUB_REPO")
	}
	if githubConfig.Token == "" {
		githubConfig.Token = os.Getenv("GITHUB_TOKEN")
	}

	// Validate required fields.
	if githubConfig.Owner == "" {
		return githubConfig, fmt.Errorf("GitHub owner is required (set in config JSON or GITHUB_OWNER environment variable)")
	}
	if githubConfig.Repo == "" {
		return githubConfig, fmt.Errorf("GitHub repo is required (set in config JSON or GITHUB_REPO environment variable)")
	}

	return githubConfig, nil
}

// runExport executes the pricing export command.
// This command exports the local pricing cache to a file for transfer to air-gapped environments.
func runExport(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	if exportFileFlag == "" {
		return fmt.Errorf("--file is required")
	}

	// Initialize database.
	db, err := cache.NewDBWithBundledFallback(dbConfigFromAppConfig())
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Create exporter and export.
	exporter := offline.NewExporter(db)
	if err := exporter.Export(ctx, offline.ExportConfig{
		OutputPath: exportFileFlag,
		Compress:   exportCompressFlag,
		Version:    versionFlag,
	}); err != nil {
		return fmt.Errorf("export failed: %w", err)
	}

	fmt.Printf("Exported pricing data to: %s\n", exportFileFlag)
	if exportCompressFlag {
		fmt.Printf("Metadata file: %s.metadata.json\n", exportFileFlag)
	} else {
		fmt.Printf("Metadata file: %s.metadata.json\n", exportFileFlag)
	}

	return nil
}

// runImport executes the pricing import command.
// This command imports pricing data from a file (typically from an internet-connected machine).
func runImport(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	if importFileFlag == "" {
		return fmt.Errorf("--file is required")
	}

	// Initialize database.
	db, err := cache.NewDBWithBundledFallback(dbConfigFromAppConfig())
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Get cache path for importer.
	cachePath, err := effectiveCachePath()
	if err != nil {
		return fmt.Errorf("failed to get cache path: %w", err)
	}

	// Create importer and import.
	importer := offline.NewImporter(db)
	if err := importer.Import(ctx, offline.ImportConfig{
		FilePath: importFileFlag,
		Force:    importForceFlag,
	}); err != nil {
		return fmt.Errorf("import failed: %w", err)
	}

	fmt.Printf("Imported pricing data from: %s\n", importFileFlag)
	fmt.Printf("Cache location: %s\n", cachePath)

	return nil
}

// runInfo executes the pricing info command.
// This command displays information about bundled pricing data embedded in the binary.
func runInfo(cmd *cobra.Command, args []string) error {
	fmt.Println("Pricing Data Information")
	fmt.Println("========================")

	// Check for embedded data.
	if !bundled.HasEmbeddedData() {
		fmt.Println("\nBundled Data: Not available")
		fmt.Println("(Binary was built without embedded pricing data)")
		return nil
	}

	databaseData, metadataData := bundled.GetEmbeddedData()

	// Parse metadata.
	var metadata bundled.Metadata
	if err := json.Unmarshal(metadataData, &metadata); err != nil {
		return fmt.Errorf("failed to parse bundled metadata: %w", err)
	}

	fmt.Println("\nBundled Data:")
	fmt.Printf("  Version: %s\n", metadata.Version)
	fmt.Printf("  Created: %s\n", metadata.CreatedAtTime().Format(time.RFC3339))
	fmt.Printf("  Age: %d days\n", metadata.Age())
	fmt.Printf("  Total Entries: %d\n", metadata.TotalEntries)
	fmt.Printf("  Database Size: %d bytes\n", metadata.DatabaseSize)
	fmt.Printf("  Compressed Size: %d bytes\n", len(databaseData))
	if metadata.DatabaseSize > 0 {
		ratio := float64(len(databaseData)) / float64(metadata.DatabaseSize) * 100
		fmt.Printf("  Compression Ratio: %.2f%%\n", ratio)
	}

	if len(metadata.EntryCounts) > 0 {
		fmt.Println("\n  Entry Counts by Provider:")
		for provider, count := range metadata.EntryCounts {
			fmt.Printf("    %s: %d\n", provider, count)
		}
	}

	// Check for local cache.
	cachePath, err := effectiveCachePath()
	if err == nil {
		if _, err := os.Stat(cachePath); err == nil {
			// Local cache exists.
			db, err := cache.NewDB(cache.Config{DBPath: cachePath})
			if err == nil {
				defer db.Close()
				count, _ := db.CountPricingEntries("", "", "", "")
				fmt.Printf("\nLocal Cache:\n")
				fmt.Printf("  Location: %s\n", cachePath)
				fmt.Printf("  Total Entries: %d\n", count)

				// Compare with bundled data.
				if count > metadata.TotalEntries {
					fmt.Printf("\nActive Data Source: Local cache (newer than bundled)\n")
				} else {
					fmt.Printf("\nActive Data Source: Bundled data (local cache missing or older)\n")
				}
			}
		} else {
			fmt.Printf("\nLocal Cache: Not found\n")
			fmt.Printf("  Location: %s\n", cachePath)
			fmt.Printf("\nActive Data Source: Bundled data (will be extracted on first use)\n")
		}
	}

	return nil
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

	if err := os.WriteFile(importCurOutputFlag, data, 0600); err != nil {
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

	if err := os.WriteFile(importAzureOutputFlag, data, 0600); err != nil {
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

	if err := os.WriteFile(importGCPOutputFlag, data, 0600); err != nil {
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

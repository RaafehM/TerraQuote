package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/aws"
	"github.com/raafeh/terraquote/internal/pricing/azure"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/gcp"
	"github.com/raafeh/terraquote/internal/pricing/storage"
	"github.com/raafeh/terraquote/internal/pricing/sync"
	"github.com/spf13/cobra"
)

var (
	pricingCmd = &cobra.Command{
		Use:   "pricing",
		Short: "Manage pricing data synchronization",
		Long:  "Commands for syncing, managing, and downloading cloud provider pricing data.",
	}

	syncCmd = &cobra.Command{
		Use:   "sync",
		Short: "Sync pricing data from cloud provider APIs",
		Long:  "Sync pricing data from AWS, Azure, and/or GCP APIs and store in local cache.",
		RunE:  runSync,
	}

	statusCmd = &cobra.Command{
		Use:   "status",
		Short: "Show pricing cache status",
		Long:  "Display information about the local pricing cache, including entry counts and last sync times.",
		RunE:  runStatus,
	}

	downloadCmd = &cobra.Command{
		Use:   "download",
		Short: "Download pricing cache from artifact storage",
		Long:  "Download a pricing cache file from configured artifact storage (S3, GitHub Releases, or local).",
		RunE:  runDownload,
	}

	uploadCmd = &cobra.Command{
		Use:   "upload",
		Short: "Upload pricing cache to artifact storage",
		Long:  "Upload the local pricing cache to configured artifact storage.",
		RunE:  runUpload,
	}
)

var (
	providersFlag     string
	regionFlag        string
	verboseFlag       bool
	incrementalFlag   bool
	forceFullFlag     bool
	storageTypeFlag   string
	storageConfigFlag string
	versionFlag       string
)

func init() {
	// Add pricing commands to root.
	rootCmd.AddCommand(pricingCmd)
	pricingCmd.AddCommand(syncCmd)
	pricingCmd.AddCommand(statusCmd)
	pricingCmd.AddCommand(downloadCmd)
	pricingCmd.AddCommand(uploadCmd)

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

	// Initialize database connection to the local SQLite cache.
	// The cache stores all synced pricing data for fast lookups during cost estimation.
	db, err := cache.NewDB(cache.Config{})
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
//
// This is useful for checking cache freshness and understanding what pricing data.
// is available locally before running cost estimation.
func runStatus(cmd *cobra.Command, args []string) error {
	// Initialize database connection to read cache status.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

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
	}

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
	db, err := cache.NewDB(cache.Config{})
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
//   - "s3": AWS S3 storage (requires configuration, not yet fully implemented)
//   - "github": GitHub Releases storage (requires configuration, not yet fully implemented)
//
// The config parameter is interpreted differently based on storage type:
//   - For "local": config is the base path (defaults to "./artifacts" if empty)
//   - For "s3" and "github": config would be JSON configuration (not yet implemented)
func createStorageBackend(storageType, config string) (storage.StorageBackend, error) {
	switch storageType {
	case "local":
		basePath := config
		if basePath == "" {
			basePath = "./artifacts"
		}
		return storage.NewLocalBackend(storage.LocalConfig{BasePath: basePath})
	case "s3":
		// S3 config would need to be parsed from JSON or env vars.
		// For now, return error indicating it needs configuration.
		return nil, fmt.Errorf("S3 storage requires configuration (not yet implemented)")
	case "github":
		// GitHub config would need to be parsed from JSON or env vars.
		// For now, return error indicating it needs configuration.
		return nil, fmt.Errorf("GitHub storage requires configuration (not yet implemented)")
	default:
		return nil, fmt.Errorf("unknown storage type: %s", storageType)
	}
}

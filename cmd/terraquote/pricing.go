package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/aws"
	"github.com/raafeh/terraquote/internal/pricing/azure"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/gcp"
	"github.com/raafeh/terraquote/internal/pricing/sync"
	"github.com/raafeh/terraquote/internal/pricing/storage"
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
	providersFlag    string
	regionFlag       string
	verboseFlag      bool
	incrementalFlag  bool
	forceFullFlag    bool
	storageTypeFlag  string
	storageConfigFlag string
	versionFlag      string
)

func init() {
	// Add pricing commands to root
	rootCmd.AddCommand(pricingCmd)
	pricingCmd.AddCommand(syncCmd)
	pricingCmd.AddCommand(statusCmd)
	pricingCmd.AddCommand(downloadCmd)
	pricingCmd.AddCommand(uploadCmd)

	// Sync command flags
	syncCmd.Flags().StringVar(&providersFlag, "providers", "", "Comma-separated list of providers to sync (aws,azure,gcp). If empty, syncs all configured providers.")
	syncCmd.Flags().StringVar(&regionFlag, "region", "", "Region to sync (optional, syncs all regions if not specified)")
	syncCmd.Flags().BoolVar(&verboseFlag, "verbose", false, "Enable verbose output")
	syncCmd.Flags().BoolVar(&incrementalFlag, "incremental", false, "Perform incremental sync (only fetch changes since last sync)")
	syncCmd.Flags().BoolVar(&forceFullFlag, "force-full", false, "Force full sync even if incremental is available")

	// Download command flags
	downloadCmd.Flags().StringVar(&storageTypeFlag, "storage-type", "local", "Storage backend type (local, s3, github)")
	downloadCmd.Flags().StringVar(&storageConfigFlag, "storage-config", "", "Storage backend configuration (JSON or path)")
	downloadCmd.Flags().StringVar(&versionFlag, "version", "", "Version to download (optional, downloads latest if not specified)")
	downloadCmd.Flags().StringVar(&providersFlag, "provider", "", "Provider to download (optional)")

	// Upload command flags
	uploadCmd.Flags().StringVar(&storageTypeFlag, "storage-type", "local", "Storage backend type (local, s3, github)")
	uploadCmd.Flags().StringVar(&storageConfigFlag, "storage-config", "", "Storage backend configuration (JSON or path)")
	uploadCmd.Flags().StringVar(&versionFlag, "version", "", "Version identifier for upload (optional, uses timestamp if not specified)")
	uploadCmd.Flags().StringVar(&providersFlag, "provider", "", "Provider to upload (optional, uploads all if not specified)")
}

func runSync(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Initialize database
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Parse providers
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
		// Default to all providers
		providers = []pricing.Provider{pricing.ProviderAWS, pricing.ProviderAzure, pricing.ProviderGCP}
	}

	// Create clients for requested providers
	var awsClient *aws.Client
	var azureClient *azure.Client
	var gcpClient *gcp.Client

	for _, p := range providers {
		switch p {
		case pricing.ProviderAWS:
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
			// GCP requires project ID - try from environment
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
					defer client.Close()
				}
			}
		}
	}

	// Create coordinator
	coordinator, err := sync.NewCoordinator(sync.Config{
		DB:          db,
		AWSClient:   awsClient,
		AzureClient: azureClient,
		GCPClient:   gcpClient,
	})
	if err != nil {
		return fmt.Errorf("failed to create coordinator: %w", err)
	}

	// Perform sync
	if len(providers) == 1 {
		// Sync single provider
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
		// Sync all providers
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

func runStatus(cmd *cobra.Command, args []string) error {
	// Initialize database
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Get statistics for each provider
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

func runDownload(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Create storage backend
	backend, err := createStorageBackend(storageTypeFlag, storageConfigFlag)
	if err != nil {
		return fmt.Errorf("failed to create storage backend: %w", err)
	}

	// Create downloader
	downloader := sync.NewCacheDownloader(backend)

	// Determine provider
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

	// Download
	var cachePath string
	if versionFlag != "" {
		// Download specific version
		cachePath, err = downloader.Download(ctx, sync.DownloadConfig{
			Version:        versionFlag,
			Provider:       provider,
			VerifyChecksum: true,
		})
	} else {
		// Download latest
		cachePath, err = downloader.DownloadLatest(ctx, provider, "")
	}

	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}

	fmt.Printf("Downloaded cache to: %s\n", cachePath)
	return nil
}

func runUpload(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Initialize database
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Create storage backend
	backend, err := createStorageBackend(storageTypeFlag, storageConfigFlag)
	if err != nil {
		return fmt.Errorf("failed to create storage backend: %w", err)
	}

	// Create uploader
	uploader := sync.NewCacheUploader(db, backend)

	// Determine provider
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

	// Upload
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
func createStorageBackend(storageType, config string) (storage.StorageBackend, error) {
	switch storageType {
	case "local":
		basePath := config
		if basePath == "" {
			basePath = "./artifacts"
		}
		return storage.NewLocalBackend(storage.LocalConfig{BasePath: basePath})
	case "s3":
		// S3 config would need to be parsed from JSON or env vars
		// For now, return error indicating it needs configuration
		return nil, fmt.Errorf("S3 storage requires configuration (not yet implemented)")
	case "github":
		// GitHub config would need to be parsed from JSON or env vars
		// For now, return error indicating it needs configuration
		return nil, fmt.Errorf("GitHub storage requires configuration (not yet implemented)")
	default:
		return nil, fmt.Errorf("unknown storage type: %s", storageType)
	}
}

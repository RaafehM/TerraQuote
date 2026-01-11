// Package sync provides pricing data synchronization orchestration for terraquote.
package sync

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/aws"
	"github.com/raafeh/terraquote/internal/pricing/azure"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/gcp"
)

// Coordinator orchestrates pricing data synchronization across multiple cloud providers.
// It manages parallel execution of sync operations, progress tracking, and result aggregation.
// The coordinator is designed to handle syncs for AWS, Azure, and GCP simultaneously,.
// with each provider running in its own goroutine for optimal performance.
type Coordinator struct {
	// db is the database connection for storing synced pricing data.
	db *cache.DB

	// awsClient is the AWS Pricing API client.
	// If nil, AWS sync operations will be skipped.
	awsClient *aws.Client

	// azureClient is the Azure Retail Prices API client.
	// If nil, Azure sync operations will be skipped.
	azureClient *azure.Client

	// gcpClient is the GCP Cloud Billing API client.
	// If nil, GCP sync operations will be skipped.
	gcpClient *gcp.Client

	// progress tracks the progress of sync operations across all providers.
	progress *ProgressTracker
}

// Config holds configuration for the sync coordinator.
type Config struct {
	// DB is the database connection for caching pricing data.
	DB *cache.DB

	// AWSClient is the AWS Pricing API client.
	// If nil, AWS sync will be skipped.
	AWSClient *aws.Client

	// AzureClient is the Azure Retail Prices API client.
	// If nil, Azure sync will be skipped.
	AzureClient *azure.Client

	// GCPClient is the GCP Cloud Billing API client.
	// If nil, GCP sync will be skipped.
	GCPClient *gcp.Client
}

// NewCoordinator creates a new sync coordinator with the given configuration.
// The coordinator requires at least a database connection. Provider clients are optional;
// if a client is nil, that provider's sync will be skipped when calling SyncAllProviders.
//
// The coordinator initializes a progress tracker to monitor sync operations.
// This allows callers to track progress in real-time during long-running syncs.
func NewCoordinator(cfg Config) (*Coordinator, error) {
	if cfg.DB == nil {
		return nil, fmt.Errorf("database connection is required")
	}

	return &Coordinator{
		db:          cfg.DB,
		awsClient:   cfg.AWSClient,
		azureClient: cfg.AzureClient,
		gcpClient:   cfg.GCPClient,
		progress:    NewProgressTracker(),
	}, nil
}

// SyncResult represents the result of a sync operation for a single provider.
// This is returned by both SyncProvider and SyncAllProviders to report.
// the outcome of each provider's sync operation.
type SyncResult struct {
	// Provider is the cloud provider that was synced.
	Provider pricing.Provider

	// Success indicates whether the sync completed successfully.
	// If false, check the Error field for details.
	Success bool

	// EntryCount is the number of pricing entries that were synced and stored.
	EntryCount int

	// Error contains any error that occurred during the sync operation.
	// Nil if the sync was successful.
	Error error

	// Duration is the time taken to complete the sync operation.
	Duration time.Duration

	// Services is a list of service names that were synced (e.g., ["ec2", "rds", "s3"]).
	// This provides visibility into which services were processed.
	Services []string
}

// SyncAllProviders syncs pricing data for all configured providers in parallel.
// This is the primary method for syncing multiple providers simultaneously.
//
// Each provider with a non-nil client is synced in its own goroutine, allowing.
// AWS, Azure, and GCP syncs to run concurrently for optimal performance.
// The function waits for all provider syncs to complete before returning.
//
// The region parameter is optional. If empty, all regions are synced for each provider.
// If specified, only that region is synced (provider-specific region format).
//
// Results are stored in the database automatically. Each provider's result is tracked
// in the progress tracker for real-time monitoring.
//
// Returns a map of provider to sync result, allowing callers to inspect the outcome.
// for each provider individually. Returns an error only if no providers are configured.
func (c *Coordinator) SyncAllProviders(ctx context.Context, region string) (map[pricing.Provider]SyncResult, error) {
	results := make(map[pricing.Provider]SyncResult)
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Track which providers are being synced.
	providers := []struct {
		provider pricing.Provider
		sync     func(context.Context, string) ([]pricing.Price, error)
		client   interface{}
	}{}

	if c.awsClient != nil {
		providers = append(providers, struct {
			provider pricing.Provider
			sync     func(context.Context, string) ([]pricing.Price, error)
			client   interface{}
		}{
			provider: pricing.ProviderAWS,
			sync:     c.awsClient.SyncAllServices,
			client:   c.awsClient,
		})
	}

	if c.azureClient != nil {
		providers = append(providers, struct {
			provider pricing.Provider
			sync     func(context.Context, string) ([]pricing.Price, error)
			client   interface{}
		}{
			provider: pricing.ProviderAzure,
			sync:     c.azureClient.SyncAllServices,
			client:   c.azureClient,
		})
	}

	if c.gcpClient != nil {
		providers = append(providers, struct {
			provider pricing.Provider
			sync     func(context.Context, string) ([]pricing.Price, error)
			client   interface{}
		}{
			provider: pricing.ProviderGCP,
			sync:     c.gcpClient.SyncAllServices,
			client:   c.gcpClient,
		})
	}

	if len(providers) == 0 {
		return nil, fmt.Errorf("no providers configured")
	}

	// Sync all providers in parallel using goroutines.
	// Each provider syncs independently, and we use a WaitGroup to wait for all to complete.
	// Results are collected in a thread-safe map using a mutex.
	for _, p := range providers {
		wg.Add(1)
		go func(provider pricing.Provider, syncFunc func(context.Context, string) ([]pricing.Price, error)) {
			defer wg.Done()

			startTime := time.Now()
			c.progress.StartProvider(provider)

			prices, err := syncFunc(ctx, region)
			duration := time.Since(startTime)

			mu.Lock()
			if err != nil {
				results[provider] = SyncResult{
					Provider:   provider,
					Success:    false,
					EntryCount: 0,
					Error:      err,
					Duration:   duration,
				}
			} else {
				// Store prices in cache.
				entryCount := 0
				if len(prices) > 0 {
					if err := c.db.InsertPricingEntriesBatch(prices); err != nil {
						results[provider] = SyncResult{
							Provider:   provider,
							Success:    false,
							EntryCount: 0,
							Error:      fmt.Errorf("failed to store prices: %w", err),
							Duration:   duration,
						}
					} else {
						entryCount = len(prices)
						results[provider] = SyncResult{
							Provider:   provider,
							Success:    true,
							EntryCount: entryCount,
							Duration:   duration,
						}
					}
				} else {
					results[provider] = SyncResult{
						Provider:   provider,
						Success:    true,
						EntryCount: 0,
						Duration:   duration,
					}
				}
			}
			c.progress.CompleteProvider(provider)
			mu.Unlock()
		}(p.provider, p.sync)
	}

	wg.Wait()

	return results, nil
}

// SyncProvider syncs pricing data for a specific provider.
// This method is useful when you only want to sync a single provider rather than all providers.
//
// The provider must have a corresponding client configured (awsClient, azureClient, or gcpClient).
// If the client is nil, an error is returned indicating the provider is not configured.
//
// The region parameter is optional. If empty, all regions are synced for the provider.
// If specified, only that region is synced (provider-specific region format).
//
// Results are automatically stored in the database. Progress is tracked in the progress tracker.
//
// Returns a SyncResult with details about the sync operation, or an error if the provider.
// is not configured or if the sync fails.
func (c *Coordinator) SyncProvider(ctx context.Context, provider pricing.Provider, region string) (SyncResult, error) {
	c.progress.StartProvider(provider)
	defer c.progress.CompleteProvider(provider)

	startTime := time.Now()
	var prices []pricing.Price
	var err error

	switch provider {
	case pricing.ProviderAWS:
		if c.awsClient == nil {
			return SyncResult{
				Provider: provider,
				Success:  false,
				Error:    fmt.Errorf("AWS client not configured"),
			}, fmt.Errorf("AWS client not configured")
		}
		prices, err = c.awsClient.SyncAllServices(ctx, region)

	case pricing.ProviderAzure:
		if c.azureClient == nil {
			return SyncResult{
				Provider: provider,
				Success:  false,
				Error:    fmt.Errorf("Azure client not configured"),
			}, fmt.Errorf("Azure client not configured")
		}
		prices, err = c.azureClient.SyncAllServices(ctx, region)

	case pricing.ProviderGCP:
		if c.gcpClient == nil {
			return SyncResult{
				Provider: provider,
				Success:  false,
				Error:    fmt.Errorf("GCP client not configured"),
			}, fmt.Errorf("GCP client not configured")
		}
		prices, err = c.gcpClient.SyncAllServices(ctx, region)

	default:
		return SyncResult{
			Provider: provider,
			Success:  false,
			Error:    fmt.Errorf("unsupported provider: %s", provider),
		}, fmt.Errorf("unsupported provider: %s", provider)
	}

	duration := time.Since(startTime)

	if err != nil {
		return SyncResult{
			Provider:   provider,
			Success:    false,
			EntryCount: 0,
			Error:      err,
			Duration:   duration,
		}, nil
	}

	// Store prices in cache.
	entryCount := 0
	if len(prices) > 0 {
		if err := c.db.InsertPricingEntriesBatch(prices); err != nil {
			return SyncResult{
				Provider:   provider,
				Success:    false,
				EntryCount: 0,
				Error:      fmt.Errorf("failed to store prices: %w", err),
				Duration:   duration,
			}, nil
		}
		entryCount = len(prices)
	}

	return SyncResult{
		Provider:   provider,
		Success:    true,
		EntryCount: entryCount,
		Duration:   duration,
	}, nil
}

// GetProgress returns the current sync progress.
func (c *Coordinator) GetProgress() *ProgressTracker {
	return c.progress
}

// GetDB returns the database connection.
func (c *Coordinator) GetDB() *cache.DB {
	return c.db
}

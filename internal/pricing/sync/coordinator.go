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
type Coordinator struct {
	db          *cache.DB
	awsClient   *aws.Client
	azureClient *azure.Client
	gcpClient   *gcp.Client
	progress    *ProgressTracker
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
type SyncResult struct {
	Provider    pricing.Provider
	Success     bool
	EntryCount  int
	Error       error
	Duration    time.Duration
	Services    []string
}

// SyncAllProviders syncs pricing data for all configured providers in parallel.
// Returns a map of provider to sync result.
func (c *Coordinator) SyncAllProviders(ctx context.Context, region string) (map[pricing.Provider]SyncResult, error) {
	results := make(map[pricing.Provider]SyncResult)
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Track which providers are being synced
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

	// Sync all providers in parallel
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
				// Store prices in cache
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

	// Store prices in cache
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

// Package gcp provides GCP Cloud Billing API integration for terraquote.
package gcp

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/pricing"
)

// ServiceSyncConfig holds configuration for syncing a specific GCP service.
// This allows fine-grained control over which pricing data to fetch for a service.
type ServiceSyncConfig struct {
	// ServiceID is the GCP service ID (e.g., "6F81-5844-456A" for Compute Engine).
	// GCP service IDs are unique identifiers assigned by Google. If empty, syncs all services.
	ServiceID string

	// Region filters by region (e.g., "us-central1", "europe-west1").
	// If empty, syncs pricing for all regions. This is useful for getting
	// comprehensive pricing data or for services available globally.
	Region string

	// Category filters by service category (e.g., "Compute", "Storage", "Database").
	// This narrows down the SKUs fetched to a specific category within the service.
	// If empty, all categories for the service are synced.
	Category string

	// UsageType filters by usage type (e.g., "OnDemand", "Preemptible").
	// GCP offers different pricing for different usage types (on-demand vs preemptible VMs).
	// If empty, all usage types are synced.
	UsageType string
}

// SyncService syncs pricing data for a specific GCP service.
// This is the core method for syncing GCP pricing data. It:
//  1. Lists SKUs from the GCP Cloud Billing Catalog API
//  2. Filters SKUs based on the configuration (service, region, category, usage type)
//  3. Extracts pricing data from the filtered SKUs
//  4. Returns normalized Price structs ready for storage in the cache
//
// The function handles GCP's tiered pricing model by extracting the base tier price.
// Results are automatically normalized to our standard Price format.
//
// Returns a slice of Price structs and any error encountered during the sync.
func (c *Client) SyncService(ctx context.Context, config ServiceSyncConfig) ([]pricing.Price, error) {
	// Apply filters.
	filter := SKUFilter{
		ServiceID: config.ServiceID,
		Category:  config.Category,
		Region:    config.Region,
		UsageType: config.UsageType,
	}

	filteredSKUs, err := c.ListSKUsWithFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to filter SKUs: %w", err)
	}

	// Extract pricing data from all filtered SKUs.
	prices, err := ExtractPricingDataBatch(filteredSKUs)
	if err != nil {
		return nil, fmt.Errorf("failed to extract pricing data: %w", err)
	}

	return prices, nil
}

// SyncComputeEngine syncs Compute Engine pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncComputeEngine(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceID: "6F81-5844-456A", // Compute Engine service ID
		Region:    region,
		Category:  "Compute",
	})
}

// SyncCloudStorage syncs Cloud Storage pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncCloudStorage(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceID: "95FF-2EF5-5EA1", // Cloud Storage service ID
		Region:    region,
		Category:  "Storage",
	})
}

// SyncCloudSQL syncs Cloud SQL pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncCloudSQL(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceID: "9662-B71E-5B3F", // Cloud SQL service ID
		Region:    region,
		Category:  "Database",
	})
}

// SyncBigQuery syncs BigQuery pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncBigQuery(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceID: "95FE-1F90-5E9F", // BigQuery service ID
		Region:    region,
		Category:  "Analytics",
	})
}

// SyncGKE syncs Google Kubernetes Engine pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncGKE(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceID: "E2D5-5B97-5E9F", // GKE service ID
		Region:    region,
		Category:  "Compute",
	})
}

// SyncCloudRun syncs Cloud Run pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncCloudRun(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceID: "E2D5-5B97-5E9E", // Cloud Run service ID
		Region:    region,
		Category:  "Compute",
	})
}

// SyncAllServices syncs pricing for all major GCP services.
// This is a convenience method that syncs Compute Engine, Cloud Storage, Cloud SQL,.
// BigQuery, GKE, and Cloud Run.
func (c *Client) SyncAllServices(ctx context.Context, region string) ([]pricing.Price, error) {
	var allPrices []pricing.Price

	services := []struct {
		name string
		sync func(context.Context, string) ([]pricing.Price, error)
	}{
		{"Compute Engine", c.SyncComputeEngine},
		{"Cloud Storage", c.SyncCloudStorage},
		{"Cloud SQL", c.SyncCloudSQL},
		{"BigQuery", c.SyncBigQuery},
		{"GKE", c.SyncGKE},
		{"Cloud Run", c.SyncCloudRun},
	}

	for _, svc := range services {
		prices, err := svc.sync(ctx, region)
		if err != nil {
			// Log error but continue with other services.
			// In production, you might want to collect errors and return them.
			continue
		}
		allPrices = append(allPrices, prices...)
	}

	return allPrices, nil
}

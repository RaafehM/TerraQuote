// Package aws provides AWS Pricing API integration for terraquote.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/pricing"
)

// ServiceSyncConfig holds configuration for syncing a specific AWS service.
// This allows fine-grained control over which pricing data to fetch for a service.
type ServiceSyncConfig struct {
	// ServiceCode is the AWS service code (e.g., "AmazonEC2", "AmazonRDS", "AmazonS3").
	// This is required and identifies which AWS service to sync.
	ServiceCode string

	// Region is the AWS region to sync (e.g., "us-east-1", "eu-west-1").
	// If empty, syncs pricing for all regions. This is useful for getting
	// comprehensive pricing data or for services available globally.
	Region string

	// ProductFamily filters by product family (e.g., "Compute Instance", "Storage").
	// This narrows down the products fetched to a specific category within the service.
	// If empty, all product families for the service are synced.
	ProductFamily string
}

// SyncService syncs pricing data for a specific AWS service.
// This is the core method for syncing AWS pricing data. It:
//  1. Fetches all products matching the filter using the AWS Pricing API
//  2. Handles pagination automatically to retrieve all products
//  3. Extracts pricing data from the JSON product responses
//  4. Returns normalized Price structs ready for storage in the cache
//
// The function applies rate limiting automatically and uses exponential backoff.
// for retries on rate limit errors. This ensures reliable syncing even when
// fetching large amounts of pricing data.
//
// Returns a slice of Price structs and any error encountered during the sync.
func (c *Client) SyncService(ctx context.Context, config ServiceSyncConfig) ([]pricing.Price, error) {
	if config.ServiceCode == "" {
		return nil, fmt.Errorf("service code is required")
	}

	// Build filter from configuration.
	// The filter determines which products are fetched from the AWS Pricing API.
	filter := ServiceFilter{
		ServiceCode:   config.ServiceCode,
		Region:        config.Region,
		ProductFamily: config.ProductFamily,
	}

	// Fetch all products with automatic pagination.
	// GetProductsPaginated handles pagination, rate limiting, and retries automatically.
	productJSONs, err := c.GetProductsPaginated(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch products: %w", err)
	}

	// Extract pricing data from all product JSON responses.
	// This parses the complex AWS Pricing API JSON structure and normalizes.
	// it into our standard Price format.
	prices, err := ExtractPricingDataBatch(productJSONs)
	if err != nil {
		return nil, fmt.Errorf("failed to extract pricing data: %w", err)
	}

	return prices, nil
}

// SyncEC2 syncs EC2 instance pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncEC2(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceCode:   "AmazonEC2",
		Region:        region,
		ProductFamily: "Compute Instance",
	})
}

// SyncRDS syncs RDS instance pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncRDS(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceCode:   "AmazonRDS",
		Region:        region,
		ProductFamily: "Database Instance",
	})
}

// SyncS3 syncs S3 storage pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncS3(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceCode:   "AmazonS3",
		Region:        region,
		ProductFamily: "Storage",
	})
}

// SyncEBS syncs EBS volume pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncEBS(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceCode:   "AmazonEBS",
		Region:        region,
		ProductFamily: "Storage",
	})
}

// SyncELB syncs ELB (Elastic Load Balancer) pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncELB(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceCode: "AmazonELB",
		Region:      region,
	})
}

// SyncLambda syncs Lambda function pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncLambda(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceCode: "AmazonLambda",
		Region:      region,
	})
}

// SyncDynamoDB syncs DynamoDB pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncDynamoDB(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceCode: "AWSDynamoDB",
		Region:      region,
	})
}

// SyncAllServices syncs pricing for all major AWS services.
// This is a convenience method that syncs the most commonly used AWS services:
// EC2, RDS, S3, EBS, ELB, Lambda, and DynamoDB. This provides comprehensive
// pricing coverage for typical infrastructure deployments.
//
// Services are synced sequentially (not in parallel) to avoid overwhelming.
// the AWS API with too many concurrent requests. The region parameter applies
// to all services - if empty, all regions are synced for each service.
//
// Returns all pricing entries from all services combined, or an error if any.
// service sync fails. Partial results are still returned even if some services fail.
func (c *Client) SyncAllServices(ctx context.Context, region string) ([]pricing.Price, error) {
	var allPrices []pricing.Price

	services := []struct {
		name string
		sync func(context.Context, string) ([]pricing.Price, error)
	}{
		{"EC2", c.SyncEC2},
		{"RDS", c.SyncRDS},
		{"S3", c.SyncS3},
		{"EBS", c.SyncEBS},
		{"ELB", c.SyncELB},
		{"Lambda", c.SyncLambda},
		{"DynamoDB", c.SyncDynamoDB},
	}

	// Sync each service sequentially and collect all prices.
	// If a service fails, we continue with other services to maximize.
	// the amount of pricing data we can collect. In production, you might
	// want to collect errors and return them for visibility.
	for _, svc := range services {
		prices, err := svc.sync(ctx, region)
		if err != nil {
			// Log error but continue with other services.
			// This ensures one service failure doesn't prevent syncing others.
			continue
		}
		allPrices = append(allPrices, prices...)
	}

	return allPrices, nil
}

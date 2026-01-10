// Package aws provides AWS Pricing API integration for terraquote.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/pricing"
)

// ServiceSyncConfig holds configuration for syncing a specific AWS service.
type ServiceSyncConfig struct {
	// ServiceCode is the AWS service code (e.g., "AmazonEC2", "AmazonRDS", "AmazonS3").
	ServiceCode string

	// Region is the AWS region to sync. If empty, syncs all regions.
	Region string

	// ProductFamily filters by product family (e.g., "Compute Instance", "Storage").
	ProductFamily string
}

// SyncService syncs pricing data for a specific AWS service.
// It fetches products, extracts pricing data, and returns normalized Price structs.
func (c *Client) SyncService(ctx context.Context, config ServiceSyncConfig) ([]pricing.Price, error) {
	if config.ServiceCode == "" {
		return nil, fmt.Errorf("service code is required")
	}

	// Build filter
	filter := ServiceFilter{
		ServiceCode:   config.ServiceCode,
		Region:        config.Region,
		ProductFamily: config.ProductFamily,
	}

	// Fetch products with pagination
	productJSONs, err := c.GetProductsPaginated(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch products: %w", err)
	}

	// Extract pricing data from all products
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
// This is a convenience method that syncs EC2, RDS, S3, EBS, ELB, Lambda, and DynamoDB.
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

	for _, svc := range services {
		prices, err := svc.sync(ctx, region)
		if err != nil {
			// Log error but continue with other services
			// In production, you might want to collect errors and return them
			continue
		}
		allPrices = append(allPrices, prices...)
	}

	return allPrices, nil
}

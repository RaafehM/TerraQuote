// Package azure provides Azure Retail Prices API integration for terraquote.
package azure

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/raafeh/terraquote/internal/pricing"
)

// ServiceSyncConfig holds configuration for syncing a specific Azure service.
type ServiceSyncConfig struct {
	// ServiceName is the Azure service name (e.g., "Virtual Machines", "Storage", "SQL Database").
	ServiceName string

	// Region is the Azure region to sync (e.g., "eastus", "westus2").
	// If empty, syncs all regions.
	Region string

	// ServiceFamily filters by service family (e.g., "Compute", "Storage").
	ServiceFamily string

	// Type filters by pricing type (e.g., "Consumption", "Reservation").
	// Defaults to "Consumption" if not specified.
	Type string
}

// SyncService syncs pricing data for a specific Azure service.
// It fetches pricing data using OData queries, extracts pricing data, and returns normalized Price structs.
func (c *Client) SyncService(ctx context.Context, config ServiceSyncConfig) ([]pricing.Price, error) {
	if config.ServiceName == "" {
		return nil, fmt.Errorf("service name is required")
	}

	// Set default type to Consumption if not specified.
	priceType := config.Type
	if priceType == "" {
		priceType = "Consumption"
	}

	// Build query.
	qb := NewQueryBuilder().
		WithService(config.ServiceName).
		WithType(priceType)

	if config.Region != "" {
		qb.WithRegion(config.Region)
	}

	if config.ServiceFamily != "" {
		qb.WithServiceFamily(config.ServiceFamily)
	}

	// Fetch all pages.
	var allPrices []pricing.Price
	nextPageLink := ""

	for {
		var queryURL string
		var err error

		if nextPageLink != "" {
			// Use NextPageLink directly.
			queryURL = nextPageLink
		} else {
			// Build initial query.
			queryURL, err = qb.BuildQuery(c.baseURL)
			if err != nil {
				return nil, fmt.Errorf("failed to build query: %w", err)
			}
		}

		// Make HTTP request.
		req, err := http.NewRequestWithContext(ctx, "GET", queryURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		// Add authentication header if credential is available.
		if c.credential != nil {
			token, err := c.GetToken(ctx, nil)
			if err == nil {
				req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token.Token))
			}
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to make request: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
		}

		// Read response body.
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %w", err)
		}

		// Extract pricing data.
		prices, err := ExtractPricingData(string(body))
		if err != nil {
			return nil, fmt.Errorf("failed to extract pricing data: %w", err)
		}

		allPrices = append(allPrices, prices...)

		// Check for next page.
		var response PriceResponse
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("failed to unmarshal response: %w", err)
		}

		if response.NextPageLink == "" {
			break
		}

		nextPageLink = response.NextPageLink
	}

	return allPrices, nil
}

// SyncVirtualMachines syncs Virtual Machine pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncVirtualMachines(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceName: "Virtual Machines",
		Region:      region,
		Type:        "Consumption",
	})
}

// SyncStorage syncs Storage Account pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncStorage(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceName: "Storage",
		Region:      region,
		Type:        "Consumption",
	})
}

// SyncSQL syncs SQL Database pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncSQL(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceName: "SQL Database",
		Region:      region,
		Type:        "Consumption",
	})
}

// SyncCosmosDB syncs Cosmos DB pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncCosmosDB(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceName: "Azure Cosmos DB",
		Region:      region,
		Type:        "Consumption",
	})
}

// SyncAKS syncs Azure Kubernetes Service pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncAKS(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceName: "Azure Kubernetes Service",
		Region:      region,
		Type:        "Consumption",
	})
}

// SyncAppService syncs App Service pricing for the specified region.
// If region is empty, syncs all regions.
func (c *Client) SyncAppService(ctx context.Context, region string) ([]pricing.Price, error) {
	return c.SyncService(ctx, ServiceSyncConfig{
		ServiceName: "App Service",
		Region:      region,
		Type:        "Consumption",
	})
}

// SyncAllServices syncs pricing for all major Azure services.
// This is a convenience method that syncs Virtual Machines, Storage, SQL Database,.
// Cosmos DB, AKS, and App Service.
func (c *Client) SyncAllServices(ctx context.Context, region string) ([]pricing.Price, error) {
	var allPrices []pricing.Price

	services := []struct {
		name string
		sync func(context.Context, string) ([]pricing.Price, error)
	}{
		{"Virtual Machines", c.SyncVirtualMachines},
		{"Storage", c.SyncStorage},
		{"SQL Database", c.SyncSQL},
		{"Cosmos DB", c.SyncCosmosDB},
		{"AKS", c.SyncAKS},
		{"App Service", c.SyncAppService},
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

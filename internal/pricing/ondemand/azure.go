// Package ondemand provides on-demand pricing query functionality for terraquote.
package ondemand

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/azure"
)

// AzureBackend implements QueryBackend for Azure.
// This backend queries the Azure Retail Prices API on-demand for specific resources.
// when pricing data is not available in the local cache.
type AzureBackend struct {
	// client is the Azure Retail Prices API client used to query pricing data.
	client *azure.Client
}

// NewAzureBackend creates a new Azure on-demand query backend.
// The backend uses the provided Azure client to query the Retail Prices API.
func NewAzureBackend(client *azure.Client) *AzureBackend {
	return &AzureBackend{
		client: client,
	}
}

// Query queries pricing information for a specific Azure resource.
// This performs an on-demand query to the Azure Retail Prices API for the exact resource.
// specified in the request (service, SKU, region). This is slower than cache lookups
// but ensures we get the latest pricing data when the cache is unavailable.
//
// The function builds an OData query with filters for service, SKU, and region,.
// makes an HTTP request to the Azure API, and extracts the matching price from the response.
func (b *AzureBackend) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if req.Provider != pricing.ProviderAzure {
		return nil, fmt.Errorf("Azure backend does not support provider: %s", req.Provider)
	}

	if req.Service == "" || req.SKU == "" || req.Region == "" {
		return nil, fmt.Errorf("service, SKU, and region are required for Azure queries")
	}

	// Map service name to Azure service name.
	serviceName := mapServiceToAzureName(req.Service)
	if serviceName == "" {
		return nil, fmt.Errorf("unknown Azure service: %s", req.Service)
	}

	// Build query for specific resource.
	qb := azure.NewQueryBuilder().
		WithService(serviceName).
		WithType("Consumption")

	if req.Region != "" {
		qb.WithRegion(req.Region)
	}

	// Add SKU filter to narrow down results significantly.
	// For VMs, use armSkuName filter (e.g., "Standard_B1s").
	if req.SKU != "" {
		qb.WithArmSKU(req.SKU)
	}

	// Build query URL.
	queryURL, err := qb.BuildQuery(b.client.GetBaseURL())
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	// Make HTTP request.
	httpReq, err := http.NewRequestWithContext(ctx, "GET", queryURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authentication if available.
	if b.client.GetCredential() != nil {
		token, err := b.client.GetToken(ctx, nil)
		if err == nil {
			httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token.Token))
		}
	}

	resp, err := b.client.GetHTTPClient().Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Read response.
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Extract pricing data.
	prices, err := azure.ExtractPricingData(string(body))
	if err != nil {
		return nil, fmt.Errorf("failed to extract pricing data: %w", err)
	}

	// Find matching SKU (case-insensitive matching for Azure SKUs).
	for _, price := range prices {
		if strings.EqualFold(price.SKU, req.SKU) && strings.EqualFold(price.Region, req.Region) {
			return &QueryResult{
				Price:       price,
				Source:      SourceAPI,
				RetrievedAt: time.Now(),
				Cached:      false,
			}, nil
		}
	}

	return nil, fmt.Errorf("SKU %s not found for service %s in region %s", req.SKU, req.Service, req.Region)
}

// QueryBatch queries pricing information for multiple Azure resources.
func (b *AzureBackend) QueryBatch(ctx context.Context, requests []QueryRequest) (map[QueryRequest]*QueryResult, map[QueryRequest]error) {
	results := make(map[QueryRequest]*QueryResult)
	errors := make(map[QueryRequest]error)

	for _, req := range requests {
		result, err := b.Query(ctx, req)
		if err != nil {
			errors[req] = err
		} else {
			results[req] = result
		}
	}

	return results, errors
}

// SupportsProvider checks if this backend supports queries for the given provider.
func (b *AzureBackend) SupportsProvider(provider pricing.Provider) bool {
	return provider == pricing.ProviderAzure
}

// mapServiceToAzureName maps our internal service names to Azure service names.
func mapServiceToAzureName(service string) string {
	mappings := map[string]string{
		"vm":           "Virtual Machines",
		"storage":      "Storage",
		"sql":          "SQL Database",
		"cosmosdb":     "Azure Cosmos DB",
		"aks":          "Azure Kubernetes Service",
		"appservice":   "App Service",
		"functions":    "Azure Functions",
		"aci":          "Azure Container Instances",
		"acr":          "Azure Container Registry",
		"loadbalancer": "Azure Load Balancer",
		"appgateway":   "Azure Application Gateway",
		"vpngateway":   "Azure VPN Gateway",
		"expressroute": "Azure ExpressRoute",
		"cdn":          "Azure CDN",
		"dns":          "Azure DNS",
		"firewall":     "Azure Firewall",
		"keyvault":     "Azure Key Vault",
	}

	if name, ok := mappings[service]; ok {
		return name
	}

	// Return as-is if not found (might already be the Azure name).
	return service
}

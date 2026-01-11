// Package ondemand provides on-demand pricing query functionality for terraquote.
package ondemand

import (
	"context"
	"fmt"
	"strings"
	"time"

	"cloud.google.com/go/billing/apiv1/billingpb"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/gcp"
)

// GCPBackend implements QueryBackend for GCP.
// This backend queries the GCP Cloud Billing Catalog API on-demand for specific resources.
// when pricing data is not available in the local cache.
type GCPBackend struct {
	// client is the GCP Cloud Billing API client used to query pricing data.
	client *gcp.Client
}

// NewGCPBackend creates a new GCP on-demand query backend.
// The backend uses the provided GCP client to query the Cloud Billing Catalog API.
func NewGCPBackend(client *gcp.Client) *GCPBackend {
	return &GCPBackend{
		client: client,
	}
}

// Query queries pricing information for a specific GCP resource.
// This performs an on-demand query to the GCP Cloud Billing Catalog API for the exact resource.
// specified in the request (service, SKU, region). This is slower than cache lookups
// but ensures we get the latest pricing data when the cache is unavailable.
//
// The function maps the service name to a GCP service ID, filters SKUs by the requested.
// SKU and region, and extracts pricing data from the matching SKU. GCP's tiered pricing
// is simplified to the base tier price for cost estimation.
func (b *GCPBackend) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if req.Provider != pricing.ProviderGCP {
		return nil, fmt.Errorf("GCP backend does not support provider: %s", req.Provider)
	}

	if req.Service == "" || req.SKU == "" {
		return nil, fmt.Errorf("service and SKU are required for GCP queries")
	}

	// Map service name (e.g., "compute") to GCP service ID (e.g., "6F81-5844-456A").
	// The service name in the request is our normalized format, but GCP API.
	// requires the service ID for listing SKUs.
	serviceID := mapServiceToGCPID(req.Service)
	if serviceID == "" {
		return nil, fmt.Errorf("unknown GCP service: %s", req.Service)
	}

	// Filter SKUs by the requested service ID and region.
	// This narrows down the SKU list to only those relevant to the query.
	filter := gcp.SKUFilter{
		ServiceID: serviceID,
		Region:    req.Region,
	}

	filteredSKUs, err := b.client.ListSKUsWithFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to filter SKUs: %w", err)
	}

	// Find the exact matching SKU in the filtered list.
	// GCP SKU names follow the format "services/{service}/skus/{sku-id}",.
	// so we extract the SKU ID from the name for comparison.
	for _, sku := range filteredSKUs {
		// Extract SKU ID from name (format: services/{service}/skus/{sku-id}).
		// We also check the SkuId field directly as a fallback.
		skuID := extractSKUIDFromName(sku.Name)
		if skuID == req.SKU || sku.SkuId == req.SKU {
			// Extract pricing data.
			prices, err := gcp.ExtractPricingDataBatch([]*billingpb.Sku{sku})
			if err != nil {
				continue
			}

			if len(prices) > 0 {
				price := prices[0]
				// Override region if specified.
				if req.Region != "" {
					price.Region = req.Region
				}

				return &QueryResult{
					Price:       price,
					Source:      SourceAPI,
					RetrievedAt: time.Now(),
					Cached:      false,
				}, nil
			}
		}
	}

	return nil, fmt.Errorf("SKU %s not found for service %s", req.SKU, req.Service)
}

// QueryBatch queries pricing information for multiple GCP resources.
func (b *GCPBackend) QueryBatch(ctx context.Context, requests []QueryRequest) (map[QueryRequest]*QueryResult, map[QueryRequest]error) {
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
func (b *GCPBackend) SupportsProvider(provider pricing.Provider) bool {
	return provider == pricing.ProviderGCP
}

// mapServiceToGCPID maps a service name to GCP service ID.
func mapServiceToGCPID(service string) string {
	// Common service mappings.
	mappings := map[string]string{
		"compute":       "6F81-5844-456A", // Compute Engine
		"storage":       "95FF-2EF5-5EA1", // Cloud Storage
		"sql":           "9662-B71E-5B3F", // Cloud SQL
		"bigquery":      "95FE-1F90-5E9F", // BigQuery
		"gke":           "E2D5-5B97-5E9F", // GKE
		"cloudrun":      "E2D5-5B97-5E9E", // Cloud Run
		"computeengine": "6F81-5844-456A",
		"cloudstorage":  "95FF-2EF5-5EA1",
		"cloudsql":      "9662-B71E-5B3F",
	}

	// Try exact match first.
	if id, ok := mappings[service]; ok {
		return id
	}

	// Try case-insensitive match.
	serviceLower := strings.ToLower(service)
	for k, v := range mappings {
		if strings.ToLower(k) == serviceLower {
			return v
		}
	}

	// If service is already a service ID (format: XXXX-XXXX-XXXX), return as-is
	if len(service) == 13 && service[4] == '-' && service[9] == '-' {
		return service
	}

	return ""
}

// extractSKUIDFromName extracts the SKU ID from a GCP SKU name.
// Format: services/{service-id}/skus/{sku-id}
func extractSKUIDFromName(name string) string {
	parts := strings.Split(name, "/")
	if len(parts) == 4 && parts[0] == "services" && parts[2] == "skus" {
		return parts[3]
	}
	return ""
}

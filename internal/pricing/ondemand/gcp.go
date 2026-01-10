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
type GCPBackend struct {
	client *gcp.Client
}

// NewGCPBackend creates a new GCP on-demand query backend.
func NewGCPBackend(client *gcp.Client) *GCPBackend {
	return &GCPBackend{
		client: client,
	}
}

// Query queries pricing information for a specific GCP resource.
func (b *GCPBackend) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if req.Provider != pricing.ProviderGCP {
		return nil, fmt.Errorf("GCP backend does not support provider: %s", req.Provider)
	}

	if req.Service == "" || req.SKU == "" {
		return nil, fmt.Errorf("service and SKU are required for GCP queries")
	}

	// Map service name to GCP service ID
	serviceID := mapServiceToGCPID(req.Service)
	if serviceID == "" {
		return nil, fmt.Errorf("unknown GCP service: %s", req.Service)
	}

	// Filter SKUs by the requested SKU ID and region
	filter := gcp.SKUFilter{
		ServiceID: serviceID,
		Region:    req.Region,
	}

	filteredSKUs, err := b.client.ListSKUsWithFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to filter SKUs: %w", err)
	}

	// Find matching SKU
	for _, sku := range filteredSKUs {
		// Extract SKU ID from name (format: services/{service}/skus/{sku-id})
		skuID := extractSKUIDFromName(sku.Name)
		if skuID == req.SKU || sku.SkuId == req.SKU {
			// Extract pricing data
			prices, err := gcp.ExtractPricingDataBatch([]*billingpb.Sku{sku})
			if err != nil {
				continue
			}

			if len(prices) > 0 {
				price := prices[0]
				// Override region if specified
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
	// Common service mappings
	mappings := map[string]string{
		"compute":     "6F81-5844-456A", // Compute Engine
		"storage":     "95FF-2EF5-5EA1", // Cloud Storage
		"sql":         "9662-B71E-5B3F", // Cloud SQL
		"bigquery":    "95FE-1F90-5E9F", // BigQuery
		"gke":         "E2D5-5B97-5E9F", // GKE
		"cloudrun":    "E2D5-5B97-5E9E", // Cloud Run
		"computeengine": "6F81-5844-456A",
		"cloudstorage": "95FF-2EF5-5EA1",
		"cloudsql":      "9662-B71E-5B3F",
	}

	// Try exact match first
	if id, ok := mappings[service]; ok {
		return id
	}

	// Try case-insensitive match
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

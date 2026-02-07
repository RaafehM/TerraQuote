// Package ondemand provides on-demand pricing query functionality for terraquote.
package ondemand

import (
	"context"
	"fmt"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/aws"
)

// AWSBackend implements QueryBackend for AWS.
// This backend queries the AWS Pricing API on-demand for specific resources.
// when pricing data is not available in the local cache.
type AWSBackend struct {
	// client is the AWS Pricing API client used to query pricing data.
	client *aws.Client
}

// NewAWSBackend creates a new AWS on-demand query backend.
// The backend uses the provided AWS client to query the Pricing API.
func NewAWSBackend(client *aws.Client) *AWSBackend {
	return &AWSBackend{
		client: client,
	}
}

// Query queries pricing information for a specific AWS resource.
// This performs an on-demand query to the AWS Pricing API for the exact resource.
// specified in the request (service, SKU, region). This is slower than cache lookups
// but ensures we get the latest pricing data when the cache is unavailable.
//
// The function maps the service name to an AWS service code, filters products by.
// the specific SKU and region, and extracts the matching price. If no matching
// price is found, an error is returned.
func (b *AWSBackend) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if req.Provider != pricing.ProviderAWS {
		return nil, fmt.Errorf("AWS backend does not support provider: %s", req.Provider)
	}

	if req.Service == "" || req.SKU == "" || req.Region == "" {
		return nil, fmt.Errorf("service, SKU, and region are required for AWS queries")
	}

	// Map service name (e.g., "ec2") to AWS service code (e.g., "AmazonEC2").
	// The service name in the request is our normalized format, but AWS API.
	// requires the full service code.
	serviceCode := mapServiceToAWSCode(req.Service)
	if serviceCode == "" {
		return nil, fmt.Errorf("unknown AWS service: %s", req.Service)
	}

	// Build filter for the specific resource (service + region + SKU).
	// For EC2, the SKU is the instance type. We add additional filters to get
	// the standard on-demand Linux pricing (most common use case).
	filter := aws.ServiceFilter{
		ServiceCode: serviceCode,
		Region:      req.Region,
	}

	// Add service-specific filters to narrow down the search.
	// This significantly reduces API response size and latency.
	switch serviceCode {
	case "AmazonEC2":
		filter.InstanceType = req.SKU // SKU is instance type for EC2
		filter.OperatingSystem = "Linux"
		filter.Tenancy = "Shared"
		filter.CapacityStatus = "Used"
		filter.PreInstalledSW = "NA"
	}

	// Get products matching the filter.
	// With instance type filter, this should return a small number of products.
	productJSONs, err := b.client.GetProductsPaginated(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to query AWS API: %w", err)
	}

	// Extract pricing data from all products.
	// This gives us a list of prices that we can search for the specific SKU.
	prices, err := aws.ExtractPricingDataBatch(productJSONs)
	if err != nil {
		return nil, fmt.Errorf("failed to extract pricing data: %w", err)
	}

	// Find the exact matching SKU in the extracted prices.
	// We match both SKU and region to ensure we get the correct price.
	for _, price := range prices {
		if price.SKU == req.SKU && price.Region == req.Region {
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

// QueryBatch queries pricing information for multiple AWS resources.
// This is more efficient than calling Query individually, as it can batch.
// API calls where possible. However, AWS Pricing API doesn't support true batching,
// so this currently calls Query for each request sequentially.
//
// Returns two maps: results for successful queries and errors for failed queries.
func (b *AWSBackend) QueryBatch(ctx context.Context, requests []QueryRequest) (map[QueryRequest]*QueryResult, map[QueryRequest]error) {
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
func (b *AWSBackend) SupportsProvider(provider pricing.Provider) bool {
	return provider == pricing.ProviderAWS
}

// mapServiceToAWSCode maps a service name to AWS service code.
func mapServiceToAWSCode(service string) string {
	// Common service mappings.
	mappings := map[string]string{
		"ec2":         "AmazonEC2",
		"rds":         "AmazonRDS",
		"s3":          "AmazonS3",
		"lambda":      "AWSLambda",
		"ecs":         "AmazonECS",
		"eks":         "AmazonEKS",
		"elasticache": "AmazonElastiCache",
		"redshift":    "AmazonRedshift",
		"dynamodb":    "AmazonDynamoDB",
		"cloudfront":  "AmazonCloudFront",
		"route53":     "AmazonRoute53",
		"apigateway":  "AmazonApiGateway",
	}

	// Try exact match first.
	if code, ok := mappings[service]; ok {
		return code
	}

	// Try case-insensitive match.
	for k, v := range mappings {
		if k == service || fmt.Sprintf("Amazon%s", k) == service {
			return v
		}
	}

	// If service already starts with "Amazon", return as-is.
	if len(service) > 6 && service[:6] == "Amazon" {
		return service
	}

	return ""
}

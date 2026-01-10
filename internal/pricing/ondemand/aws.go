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
type AWSBackend struct {
	client *aws.Client
}

// NewAWSBackend creates a new AWS on-demand query backend.
func NewAWSBackend(client *aws.Client) *AWSBackend {
	return &AWSBackend{
		client: client,
	}
}

// Query queries pricing information for a specific AWS resource.
func (b *AWSBackend) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if req.Provider != pricing.ProviderAWS {
		return nil, fmt.Errorf("AWS backend does not support provider: %s", req.Provider)
	}

	if req.Service == "" || req.SKU == "" || req.Region == "" {
		return nil, fmt.Errorf("service, SKU, and region are required for AWS queries")
	}

	// Map service name to AWS service code
	serviceCode := mapServiceToAWSCode(req.Service)
	if serviceCode == "" {
		return nil, fmt.Errorf("unknown AWS service: %s", req.Service)
	}

	// Build filter for specific resource
	filter := aws.ServiceFilter{
		ServiceCode: serviceCode,
		Region:      req.Region,
	}

	// Get products matching the filter
	productJSONs, err := b.client.GetProductsPaginated(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to query AWS API: %w", err)
	}

	// Extract pricing data
	prices, err := aws.ExtractPricingDataBatch(productJSONs)
	if err != nil {
		return nil, fmt.Errorf("failed to extract pricing data: %w", err)
	}

	// Find matching SKU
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
	// Common service mappings
	mappings := map[string]string{
		"ec2":        "AmazonEC2",
		"rds":        "AmazonRDS",
		"s3":         "AmazonS3",
		"lambda":     "AWSLambda",
		"ecs":        "AmazonECS",
		"eks":        "AmazonEKS",
		"elasticache": "AmazonElastiCache",
		"redshift":   "AmazonRedshift",
		"dynamodb":   "AmazonDynamoDB",
		"cloudfront": "AmazonCloudFront",
		"route53":    "AmazonRoute53",
		"apigateway": "AmazonApiGateway",
	}

	// Try exact match first
	if code, ok := mappings[service]; ok {
		return code
	}

	// Try case-insensitive match
	for k, v := range mappings {
		if k == service || fmt.Sprintf("Amazon%s", k) == service {
			return v
		}
	}

	// If service already starts with "Amazon", return as-is
	if len(service) > 6 && service[:6] == "Amazon" {
		return service
	}

	return ""
}

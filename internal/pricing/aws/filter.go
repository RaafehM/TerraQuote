// Package aws provides AWS Pricing API integration for terraquote.
package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
	"github.com/aws/aws-sdk-go-v2/service/pricing/types"
)

// ServiceFilter represents a filter for AWS services.
type ServiceFilter struct {
	// ServiceCode is the AWS service code (e.g., "AmazonEC2", "AmazonRDS", "AmazonS3").
	ServiceCode string

	// Region is the AWS region (e.g., "us-east-1", "eu-west-1").
	// If empty, fetches pricing for all regions.
	Region string

	// ProductFamily filters by product family (e.g., "Compute Instance", "Storage").
	ProductFamily string

	// Location filters by location/region description.
	Location string

	// InstanceType filters by EC2 instance type (e.g., "t3.micro", "m5.large").
	// Only applicable for EC2 service.
	InstanceType string

	// VolumeType filters by EBS volume type (e.g., "gp2", "gp3", "io1").
	// Only applicable for EBS service.
	VolumeType string

	// OperatingSystem filters by operating system (e.g., "Linux", "Windows").
	// Only applicable for EC2 service.
	OperatingSystem string

	// Tenancy filters by tenancy (e.g., "Shared", "Dedicated", "Host").
	// Only applicable for EC2 service.
	Tenancy string

	// CapacityStatus filters by capacity status (e.g., "Used").
	// Only applicable for EC2 service. Default is "Used" for on-demand pricing.
	CapacityStatus string

	// PreInstalledSW filters by pre-installed software (e.g., "NA").
	// Only applicable for EC2 service. Default is "NA" for no pre-installed software.
	PreInstalledSW string
}

// BuildFilterExpression builds a filter expression for the AWS Pricing API GetProducts call.
// This converts a ServiceFilter into the AWS SDK Filter format required by the API.
// Only non-empty filter fields are included in the expression.
//
// The filters use TERM_MATCH type, which performs exact string matching.
// Multiple filters are combined with AND logic (all must match).
func BuildFilterExpression(filter ServiceFilter) []types.Filter {
	var filters []types.Filter

	// Service code filter (required).
	if filter.ServiceCode != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("ServiceCode"),
			Value: aws.String(filter.ServiceCode),
		})
	}

	// Region filter.
	// AWS Pricing API uses location descriptions (e.g., "US East (N. Virginia)")
	// not region codes (e.g., "us-east-1"). Convert region code to location.
	if filter.Region != "" {
		location := regionCodeToLocation(filter.Region)
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("location"),
			Value: aws.String(location),
		})
	}

	// Product family filter.
	if filter.ProductFamily != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("productFamily"),
			Value: aws.String(filter.ProductFamily),
		})
	}

	// Location filter.
	if filter.Location != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("location"),
			Value: aws.String(filter.Location),
		})
	}

	// Instance type filter (EC2).
	if filter.InstanceType != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("instanceType"),
			Value: aws.String(filter.InstanceType),
		})
	}

	// Volume type filter (EBS).
	if filter.VolumeType != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("volumeType"),
			Value: aws.String(filter.VolumeType),
		})
	}

	// Operating system filter (EC2).
	if filter.OperatingSystem != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("operatingSystem"),
			Value: aws.String(filter.OperatingSystem),
		})
	}

	// Tenancy filter (EC2).
	if filter.Tenancy != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("tenancy"),
			Value: aws.String(filter.Tenancy),
		})
	}

	// Capacity status filter (EC2).
	if filter.CapacityStatus != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("capacitystatus"),
			Value: aws.String(filter.CapacityStatus),
		})
	}

	// Pre-installed software filter (EC2).
	if filter.PreInstalledSW != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("preInstalledSw"),
			Value: aws.String(filter.PreInstalledSW),
		})
	}

	return filters
}

// regionCodeToLocation maps AWS region codes to location descriptions used by the Pricing API.
// The AWS Pricing API uses location descriptions like "US East (N. Virginia)" for filtering,
// not region codes like "us-east-1". This function provides the mapping.
func regionCodeToLocation(regionCode string) string {
	// Map region codes to AWS Pricing API location descriptions.
	locationMap := map[string]string{
		"us-east-1":      "US East (N. Virginia)",
		"us-east-2":      "US East (Ohio)",
		"us-west-1":      "US West (N. California)",
		"us-west-2":      "US West (Oregon)",
		"af-south-1":     "Africa (Cape Town)",
		"ap-east-1":      "Asia Pacific (Hong Kong)",
		"ap-south-1":     "Asia Pacific (Mumbai)",
		"ap-south-2":     "Asia Pacific (Hyderabad)",
		"ap-southeast-1": "Asia Pacific (Singapore)",
		"ap-southeast-2": "Asia Pacific (Sydney)",
		"ap-southeast-3": "Asia Pacific (Jakarta)",
		"ap-southeast-4": "Asia Pacific (Melbourne)",
		"ap-northeast-1": "Asia Pacific (Tokyo)",
		"ap-northeast-2": "Asia Pacific (Seoul)",
		"ap-northeast-3": "Asia Pacific (Osaka)",
		"ca-central-1":   "Canada (Central)",
		"ca-west-1":      "Canada West (Calgary)",
		"eu-central-1":   "EU (Frankfurt)",
		"eu-central-2":   "EU (Zurich)",
		"eu-west-1":      "EU (Ireland)",
		"eu-west-2":      "EU (London)",
		"eu-west-3":      "EU (Paris)",
		"eu-south-1":     "EU (Milan)",
		"eu-south-2":     "EU (Spain)",
		"eu-north-1":     "EU (Stockholm)",
		"il-central-1":   "Israel (Tel Aviv)",
		"me-south-1":     "Middle East (Bahrain)",
		"me-central-1":   "Middle East (UAE)",
		"sa-east-1":      "South America (Sao Paulo)",
	}

	if location, ok := locationMap[regionCode]; ok {
		return location
	}

	// If not found, return the region code as-is (fallback).
	// This handles new regions not yet in our mapping.
	return regionCode
}

// GetProductsPaginated retrieves all products matching the filter with automatic pagination.
// This function handles pagination automatically by following NextToken until all pages.
// are retrieved. This is the recommended method for fetching all pricing data for a service.
//
// Products are returned as JSON strings (PriceList from AWS API). Each string contains
// a complete product definition with attributes and pricing terms.
//
// Rate limiting is applied automatically between requests to respect AWS API limits.
// The function uses exponential backoff with retry logic for rate limit errors.
func (c *Client) GetProductsPaginated(ctx context.Context, filter ServiceFilter) ([]string, error) {
	var allProducts []string
	var nextToken *string

	// Pagination loop: continue fetching pages until NextToken is nil.
	// Each iteration fetches up to 100 products (AWS API maximum) and appends.
	// them to the results. The loop continues until AWS indicates no more pages.
	for {
		// Throttle requests proactively to avoid hitting rate limits.
		// This delay between requests helps stay within AWS API rate limits.
		if err := c.rateLimiter.Throttle(ctx); err != nil {
			return nil, fmt.Errorf("throttle failed: %w", err)
		}

		input := &pricing.GetProductsInput{
			ServiceCode: aws.String(filter.ServiceCode),
			Filters:     BuildFilterExpression(filter),
			MaxResults:  aws.Int32(100), // AWS API maximum per page
		}

		if nextToken != nil {
			input.NextToken = nextToken
		}

		// Execute API call with automatic retry on rate limit errors.
		// RetryWithBackoff handles exponential backoff and retries automatically.
		// if the API returns a rate limit error.
		var output *pricing.GetProductsOutput
		err := c.rateLimiter.RetryWithBackoff(ctx, func() error {
			var apiErr error
			output, apiErr = c.pricingClient.GetProducts(ctx, input)
			return apiErr
		})

		if err != nil {
			return nil, fmt.Errorf("failed to get products: %w", err)
		}

		// Append this page's products to the results.
		allProducts = append(allProducts, output.PriceList...)

		// Check if there are more pages to fetch.
		// NextToken is nil when we've reached the last page.
		if output.NextToken == nil {
			break
		}
		nextToken = output.NextToken
	}

	return allProducts, nil
}

// GetProducts retrieves a single page of products matching the filter.
// This is a lower-level method that returns one page of results. For most use cases,
// GetProductsPaginated is preferred as it handles pagination automatically.
//
// The maxResults parameter controls how many products to return (max 100, AWS API limit).
// If maxResults is 0, it defaults to 100. The nextToken parameter is used for pagination.
func (c *Client) GetProducts(ctx context.Context, filter ServiceFilter, maxResults int32, nextToken *string) (*pricing.GetProductsOutput, error) {
	input := &pricing.GetProductsInput{
		ServiceCode: aws.String(filter.ServiceCode),
		Filters:     BuildFilterExpression(filter),
	}

	if maxResults > 0 {
		input.MaxResults = aws.Int32(maxResults)
	} else {
		input.MaxResults = aws.Int32(100) // Default to maximum
	}

	if nextToken != nil {
		input.NextToken = nextToken
	}

	// Throttle requests to avoid rate limits.
	if err := c.rateLimiter.Throttle(ctx); err != nil {
		return nil, fmt.Errorf("throttle failed: %w", err)
	}

	var output *pricing.GetProductsOutput
	err := c.rateLimiter.RetryWithBackoff(ctx, func() error {
		var apiErr error
		output, apiErr = c.pricingClient.GetProducts(ctx, input)
		return apiErr
	})

	if err != nil {
		return nil, fmt.Errorf("failed to get products: %w", err)
	}

	return output, nil
}

// GetProductsByService retrieves all products for a specific AWS service with automatic pagination.
// This is a convenience method that fetches all pricing data for a service across all regions.
// The serviceCode should be an AWS service code like "AmazonEC2", "AmazonRDS", "AmazonS3".
func (c *Client) GetProductsByService(ctx context.Context, serviceCode string) ([]string, error) {
	return c.GetProductsPaginated(ctx, ServiceFilter{
		ServiceCode: serviceCode,
	})
}

// GetProductsByServiceAndRegion retrieves all products for a specific AWS service and region.
// This is a convenience method that fetches pricing data for a service in a specific region.
// The region should be an AWS region code like "us-east-1", "eu-west-1", etc.
func (c *Client) GetProductsByServiceAndRegion(ctx context.Context, serviceCode, region string) ([]string, error) {
	return c.GetProductsPaginated(ctx, ServiceFilter{
		ServiceCode: serviceCode,
		Region:      region,
	})
}

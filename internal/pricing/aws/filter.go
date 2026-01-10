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
}

// BuildFilterExpression builds a filter expression for the AWS Pricing API GetProducts call.
func BuildFilterExpression(filter ServiceFilter) []types.Filter {
	var filters []types.Filter

	// Service code filter (required)
	if filter.ServiceCode != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("ServiceCode"),
			Value: aws.String(filter.ServiceCode),
		})
	}

	// Region filter
	if filter.Region != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("location"),
			Value: aws.String(filter.Region),
		})
	}

	// Product family filter
	if filter.ProductFamily != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("productFamily"),
			Value: aws.String(filter.ProductFamily),
		})
	}

	// Location filter
	if filter.Location != "" {
		filters = append(filters, types.Filter{
			Type:  types.FilterType("TERM_MATCH"),
			Field: aws.String("location"),
			Value: aws.String(filter.Location),
		})
	}

	return filters
}

// GetProductsPaginated retrieves all products matching the filter with automatic pagination.
// This function handles pagination automatically and returns all results.
// Products are returned as JSON strings (PriceList from AWS API).
func (c *Client) GetProductsPaginated(ctx context.Context, filter ServiceFilter) ([]string, error) {
	var allProducts []string
	var nextToken *string

	for {
		// Throttle requests to avoid rate limits
		if err := c.rateLimiter.Throttle(ctx); err != nil {
			return nil, fmt.Errorf("throttle failed: %w", err)
		}

		input := &pricing.GetProductsInput{
			ServiceCode: aws.String(filter.ServiceCode),
			Filters:     BuildFilterExpression(filter),
			MaxResults:  aws.Int32(100), // AWS API maximum
		}

		if nextToken != nil {
			input.NextToken = nextToken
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

		allProducts = append(allProducts, output.PriceList...)

		// Check if there are more pages
		if output.NextToken == nil {
			break
		}
		nextToken = output.NextToken
	}

	return allProducts, nil
}

// GetProducts retrieves a single page of products matching the filter.
// Use GetProductsPaginated for automatic pagination.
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

	// Throttle requests to avoid rate limits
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
func (c *Client) GetProductsByService(ctx context.Context, serviceCode string) ([]string, error) {
	return c.GetProductsPaginated(ctx, ServiceFilter{
		ServiceCode: serviceCode,
	})
}

// GetProductsByServiceAndRegion retrieves all products for a specific AWS service and region.
func (c *Client) GetProductsByServiceAndRegion(ctx context.Context, serviceCode, region string) ([]string, error) {
	return c.GetProductsPaginated(ctx, ServiceFilter{
		ServiceCode: serviceCode,
		Region:      region,
	})
}

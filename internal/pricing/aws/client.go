// Package aws provides AWS Pricing API integration for terraquote.
package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
)

// Client wraps the AWS Pricing API client and configuration.
type Client struct {
	pricingClient *pricing.Client
	region        string
	rateLimiter   *RateLimiter
}

// Config holds configuration for the AWS client.
type Config struct {
	// Region is the AWS region to use for the Pricing API.
	// The AWS Pricing API is only available in us-east-1 and ap-south-1.
	// Defaults to us-east-1 if not specified.
	Region string

	// Profile is the AWS profile name to use for credentials.
	// If empty, uses default credential chain (env vars, IAM role, default profile).
	Profile string

	// AccessKeyID is the AWS access key ID.
	// If provided, StaticCredentials will be used.
	AccessKeyID string

	// SecretAccessKey is the AWS secret access key.
	// Required if AccessKeyID is provided.
	SecretAccessKey string

	// RateLimitConfig is the rate limiting configuration.
	// If nil, uses default rate limit configuration.
	RateLimitConfig *RateLimitConfig
}

// NewClient creates a new AWS Pricing API client with the given configuration.
// The client uses the AWS SDK's default credential chain:
// 1. Environment variables (AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)
// 2. IAM role (if running on EC2)
// 3. AWS credentials file (~/.aws/credentials)
// 4. AWS config file (~/.aws/config)
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	// Set default region if not specified.
	region := cfg.Region
	if region == "" {
		region = "us-east-1" // AWS Pricing API default region
	}

	// Build AWS config options.
	opts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}

	// Use static credentials if provided.
	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" {
		opts = append(opts, config.WithCredentialsProvider(
			aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(
				cfg.AccessKeyID,
				cfg.SecretAccessKey,
				"",
			)),
		))
	} else if cfg.Profile != "" {
		// Use specific profile.
		opts = append(opts, config.WithSharedConfigProfile(cfg.Profile))
	}

	// Load AWS config.
	awsCfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Create Pricing API client.
	pricingClient := pricing.NewFromConfig(awsCfg)

	// Set up rate limiter.
	var rateLimiter *RateLimiter
	if cfg.RateLimitConfig != nil {
		rateLimiter = NewRateLimiter(*cfg.RateLimitConfig)
	} else {
		rateLimiter = NewRateLimiter(DefaultRateLimitConfig())
	}

	return &Client{
		pricingClient: pricingClient,
		region:        region,
		rateLimiter:   rateLimiter,
	}, nil
}

// GetPricingClient returns the underlying AWS Pricing API client.
// This provides direct access to the AWS SDK client for advanced use cases.
// that require functionality not exposed by the Client wrapper.
func (c *Client) GetPricingClient() *pricing.Client {
	return c.pricingClient
}

// GetRegion returns the AWS region being used for Pricing API calls.
// The AWS Pricing API is only available in us-east-1 and ap-south-1,.
// so this typically returns "us-east-1" (the default).
func (c *Client) GetRegion() string {
	return c.region
}

// GetRateLimiter returns the rate limiter instance.
// This provides access to the rate limiting configuration and methods.
// for custom rate limiting logic if needed.
func (c *Client) GetRateLimiter() *RateLimiter {
	return c.rateLimiter
}

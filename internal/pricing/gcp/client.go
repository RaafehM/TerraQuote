// Package gcp provides GCP Cloud Billing API integration for terraquote.
package gcp

import (
	"context"
	"fmt"
	"os"

	billing "cloud.google.com/go/billing/apiv1"
	"cloud.google.com/go/billing/apiv1/billingpb"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// Client wraps the GCP Cloud Billing API client and configuration.
type Client struct {
	cloudCatalogClient *billing.CloudCatalogClient
	projectID          string
	billingAccountID   string
}

// Config holds configuration for the GCP client.
type Config struct {
	// ProjectID is the GCP project ID.
	// Required for listing SKUs.
	ProjectID string

	// BillingAccountID is the GCP billing account ID.
	// Optional, used for billing account-specific operations.
	BillingAccountID string

	// ServiceAccountKeyPath is the path to a service account key JSON file.
	// If provided, uses this for authentication instead of application default credentials.
	ServiceAccountKeyPath string

	// ServiceAccountKeyJSON is the service account key JSON content.
	// If provided, uses this for authentication instead of application default credentials.
	// Takes precedence over ServiceAccountKeyPath.
	ServiceAccountKeyJSON []byte
}

// NewClient creates a new GCP Cloud Billing API client with the given configuration.
// The client uses Google Cloud's default credential chain:
// 1. Service account key (if ServiceAccountKeyJSON or ServiceAccountKeyPath provided)
// 2. Environment variable (GOOGLE_APPLICATION_CREDENTIALS)
// 3. Application Default Credentials (ADC) - for GCP-hosted environments
// 4. User credentials (gcloud auth application-default login)
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.ProjectID == "" {
		return nil, fmt.Errorf("project ID is required")
	}

	var opts []option.ClientOption

	// Use service account key if provided.
	// NOTE: WithCredentialsJSON and WithCredentialsFile are deprecated but still functional.
	// They will be replaced with a more secure alternative in a future version.
	if len(cfg.ServiceAccountKeyJSON) > 0 {
		opts = append(opts, option.WithCredentialsJSON(cfg.ServiceAccountKeyJSON)) //nolint:staticcheck // SA1019: deprecated but still functional
	} else if cfg.ServiceAccountKeyPath != "" {
		opts = append(opts, option.WithCredentialsFile(cfg.ServiceAccountKeyPath)) //nolint:staticcheck // SA1019: deprecated but still functional
	} else {
		// Try environment variable.
		if credPath := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"); credPath != "" {
			opts = append(opts, option.WithCredentialsFile(credPath)) //nolint:staticcheck // SA1019: deprecated but still functional
		}
		// Otherwise, use Application Default Credentials (ADC).
		// No explicit option needed - ADC is the default.
	}

	// Create Cloud Catalog client.
	client, err := billing.NewCloudCatalogClient(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create Cloud Catalog client: %w", err)
	}

	return &Client{
		cloudCatalogClient: client,
		projectID:          cfg.ProjectID,
		billingAccountID:   cfg.BillingAccountID,
	}, nil
}

// Close closes the Cloud Catalog client and releases all resources.
// This should be called when the client is no longer needed to properly.
// clean up connections and resources.
func (c *Client) Close() error {
	if c.cloudCatalogClient != nil {
		return c.cloudCatalogClient.Close()
	}
	return nil
}

// GetCloudCatalogClient returns the underlying Cloud Catalog client.
// This provides direct access to the GCP SDK client for advanced use cases.
// that require functionality not exposed by the Client wrapper.
func (c *Client) GetCloudCatalogClient() *billing.CloudCatalogClient {
	return c.cloudCatalogClient
}

// GetProjectID returns the GCP project ID being used.
// The project ID is required for listing services and SKUs in the Cloud Billing Catalog.
func (c *Client) GetProjectID() string {
	return c.projectID
}

// GetBillingAccountID returns the GCP billing account ID if configured.
// The billing account ID is optional and used for billing account-specific operations.
func (c *Client) GetBillingAccountID() string {
	return c.billingAccountID
}

// ListServices lists all services available in the Cloud Billing Catalog.
// This returns all GCP services that have pricing information available.
// Services are returned as an iterator, which is converted to a slice for convenience.
func (c *Client) ListServices(ctx context.Context) ([]*billingpb.Service, error) {
	req := &billingpb.ListServicesRequest{}
	it := c.cloudCatalogClient.ListServices(ctx, req)

	var services []*billingpb.Service
	for {
		service, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to list services: %w", err)
		}
		services = append(services, service)
	}

	return services, nil
}

// ListSKUs lists all SKUs for a specific service.
func (c *Client) ListSKUs(ctx context.Context, serviceID string) ([]*billingpb.Sku, error) {
	parent := fmt.Sprintf("services/%s", serviceID)
	req := &billingpb.ListSkusRequest{
		Parent: parent,
	}
	it := c.cloudCatalogClient.ListSkus(ctx, req)

	var skus []*billingpb.Sku
	for {
		sku, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to list SKUs for service %s: %w", serviceID, err)
		}
		skus = append(skus, sku)
	}

	return skus, nil
}

// ListAllSKUs lists all SKUs across all services.
// This may take a while as it iterates through all services.
func (c *Client) ListAllSKUs(ctx context.Context) ([]*billingpb.Sku, error) {
	services, err := c.ListServices(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}

	var allSKUs []*billingpb.Sku
	for _, service := range services {
		skus, err := c.ListSKUs(ctx, service.ServiceId)
		if err != nil {
			// Log error but continue with other services.
			continue
		}
		allSKUs = append(allSKUs, skus...)
	}

	return allSKUs, nil
}

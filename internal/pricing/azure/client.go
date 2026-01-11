// Package azure provides Azure Retail Prices API integration for terraquote.
package azure

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

const (
	// DefaultBaseURL is the base URL for Azure Retail Prices API.
	DefaultBaseURL = "https://prices.azure.com/api/retail/prices"
)

// Client wraps the Azure Retail Prices API HTTP client and configuration.
// The Azure Retail Prices API is a public API that doesn't require authentication,.
// but we provide authentication support for future extensibility.
type Client struct {
	httpClient *http.Client
	baseURL    string
	credential azcore.TokenCredential
}

// Config holds configuration for the Azure client.
type Config struct {
	// BaseURL is the base URL for the Azure Retail Prices API.
	// Defaults to https://prices.azure.com/api/retail/prices if not specified.
	BaseURL string

	// ClientID is the Azure client ID for service principal authentication.
	// If provided, ClientSecret and TenantID must also be provided.
	ClientID string

	// ClientSecret is the Azure client secret for service principal authentication.
	// Required if ClientID is provided.
	ClientSecret string

	// TenantID is the Azure tenant ID for service principal authentication.
	// Required if ClientID is provided.
	TenantID string

	// UseManagedIdentity enables managed identity authentication.
	// This is useful when running on Azure-hosted environments.
	UseManagedIdentity bool

	// HTTPTimeout is the timeout for HTTP requests.
	// Defaults to 30 seconds if not specified.
	HTTPTimeout time.Duration
}

// NewClient creates a new Azure Retail Prices API client with the given configuration.
// The Azure Retail Prices API is public and doesn't require authentication,.
// but authentication can be configured for future extensibility.
//
// Authentication methods (in order of precedence):
// 1. Service Principal (if ClientID, ClientSecret, TenantID are provided)
// 2. Managed Identity (if UseManagedIdentity is true)
// 3. Environment variables (AZURE_CLIENT_ID, AZURE_CLIENT_SECRET, AZURE_TENANT_ID)
// 4. Default credential chain (if Azure SDK is available)
// 5. No authentication (public API)
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	// Set default base URL if not specified.
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	// Set default HTTP timeout.
	timeout := cfg.HTTPTimeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	// Create HTTP client.
	httpClient := &http.Client{
		Timeout: timeout,
	}

	var credential azcore.TokenCredential
	var err error

	// Try authentication methods in order of precedence.
	// The Azure Retail Prices API is public and doesn't require authentication,.
	// but we support it for future extensibility and consistency with other providers.
	if cfg.ClientID != "" && cfg.ClientSecret != "" && cfg.TenantID != "" {
		// Method 1: Service Principal authentication (explicit credentials).
		credential, err = azidentity.NewClientSecretCredential(
			cfg.TenantID,
			cfg.ClientID,
			cfg.ClientSecret,
			nil,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create service principal credential: %w", err)
		}
	} else if cfg.UseManagedIdentity {
		// Method 2: Managed Identity authentication (for Azure-hosted environments).
		credential, err = azidentity.NewManagedIdentityCredential(nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create managed identity credential: %w", err)
		}
	} else {
		// Method 3: Try environment variables for service principal.
		clientID := os.Getenv("AZURE_CLIENT_ID")
		clientSecret := os.Getenv("AZURE_CLIENT_SECRET")
		tenantID := os.Getenv("AZURE_TENANT_ID")

		if clientID != "" && clientSecret != "" && tenantID != "" {
			credential, err = azidentity.NewClientSecretCredential(
				tenantID,
				clientID,
				clientSecret,
				nil,
			)
			if err != nil {
				// Log error but continue without authentication (public API).
				// Authentication failures don't prevent using the public API.
				credential = nil
			}
		} else {
			// Method 4: Try default credential chain (Azure CLI, etc.).
			credential, err = azidentity.NewDefaultAzureCredential(nil)
			if err != nil {
				// No authentication available, but that's OK for public API.
				// The API works without authentication, so we continue.
				credential = nil
			}
		}
	}

	return &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
		credential: credential,
	}, nil
}

// GetHTTPClient returns the underlying HTTP client.
func (c *Client) GetHTTPClient() *http.Client {
	return c.httpClient
}

// GetBaseURL returns the base URL being used.
func (c *Client) GetBaseURL() string {
	return c.baseURL
}

// GetCredential returns the Azure credential if configured.
func (c *Client) GetCredential() azcore.TokenCredential {
	return c.credential
}

// GetToken retrieves an access token if authentication is configured.
// Returns an error if no credential is configured.
func (c *Client) GetToken(ctx context.Context, opts *policy.TokenRequestOptions) (azcore.AccessToken, error) {
	if c.credential == nil {
		return azcore.AccessToken{}, fmt.Errorf("no credential configured")
	}
	if opts == nil {
		opts = &policy.TokenRequestOptions{}
	}
	return c.credential.GetToken(ctx, *opts)
}

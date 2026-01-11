// Package offline provides functionality for detecting and handling offline operation mode.
package offline

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"
)

// Detector detects whether the system is in offline mode.
// It can check network connectivity and cache the result for the session.
type Detector struct {
	// timeout is the timeout for connectivity checks.
	timeout time.Duration

	// cachedResult stores the last detection result.
	cachedResult *bool

	// mu protects cachedResult.
	mu sync.RWMutex
}

// Config holds configuration for the offline detector.
type Config struct {
	// Timeout is the timeout for connectivity checks.
	// Defaults to 5 seconds if not specified.
	Timeout time.Duration
}

// NewDetector creates a new offline detector with the given configuration.
func NewDetector(config Config) *Detector {
	timeout := config.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	return &Detector{
		timeout: timeout,
	}
}

// IsOffline checks if the system is in offline mode.
// It attempts to connect to cloud provider APIs to determine connectivity.
// The result is cached for the session to avoid repeated checks.
//
// If explicitOffline is true, returns true immediately without checking connectivity.
func (d *Detector) IsOffline(ctx context.Context, explicitOffline bool) (bool, error) {
	// If explicitly offline, return immediately.
	if explicitOffline {
		return true, nil
	}

	// Check cached result first.
	d.mu.RLock()
	if d.cachedResult != nil {
		result := *d.cachedResult
		d.mu.RUnlock()
		return result, nil
	}
	d.mu.RUnlock()

	// Perform connectivity check.
	offline, err := d.checkConnectivity(ctx)
	if err != nil {
		// If check fails, assume offline to be safe.
		offline = true
	}

	// Cache result.
	d.mu.Lock()
	d.cachedResult = &offline
	d.mu.Unlock()

	return offline, nil
}

// checkConnectivity attempts to connect to cloud provider APIs to determine if we're online.
// It tries to connect to AWS, Azure, and GCP endpoints with a short timeout.
func (d *Detector) checkConnectivity(ctx context.Context) (bool, error) {
	// Create a context with timeout.
	checkCtx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	// Test endpoints for each provider.
	endpoints := []string{
		"https://api.pricing.us-east-1.amazonaws.com", // AWS Pricing API
		"https://prices.azure.com",                    // Azure Retail Prices API
		"https://cloudbilling.googleapis.com",         // GCP Cloud Billing API
	}

	// Try to connect to at least one endpoint.
	// We use a simple TCP connection test first (faster than HTTP).
	for _, endpoint := range endpoints {
		if d.testConnection(checkCtx, endpoint) {
			return false, nil // Online
		}
	}

	// If all endpoints failed, we're likely offline.
	return true, nil // Offline
}

// testConnection attempts a quick TCP connection to the given endpoint.
func (d *Detector) testConnection(ctx context.Context, endpoint string) bool {
	// Parse the endpoint URL to get hostname.
	host, _, err := net.SplitHostPort(endpoint)
	if err != nil {
		// If no port, try to extract host from URL.
		// For simplicity, we'll try common ports.
		host = endpoint
		if len(host) > 8 && host[:8] == "https://" {
			host = host[8:]
		}
	}

	// Try connecting to port 443 (HTTPS).
	dialer := &net.Dialer{
		Timeout: d.timeout,
	}

	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, "443"))
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// Reset clears the cached detection result, forcing a new check on the next call.
func (d *Detector) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cachedResult = nil
}

// TestHTTPConnectivity performs a more thorough HTTP-based connectivity test.
// This is slower but more accurate than TCP connection tests.
func (d *Detector) TestHTTPConnectivity(ctx context.Context) (bool, error) {
	checkCtx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	// Test with a lightweight HTTP request.
	client := &http.Client{
		Timeout: d.timeout,
	}

	// Try Azure endpoint (public, no auth required).
	req, err := http.NewRequestWithContext(checkCtx, "GET", "https://prices.azure.com/api/retail/prices?$top=1", nil)
	if err != nil {
		return true, nil // Assume offline on error
	}

	resp, err := client.Do(req)
	if err != nil {
		return true, nil // Offline
	}
	defer resp.Body.Close()

	// If we got a response (even an error response), we're online.
	return false, nil // Online
}

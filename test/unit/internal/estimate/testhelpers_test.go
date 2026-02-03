//go:build unit

// Package estimate_test provides test utilities for estimate tests.
package estimate_test

import (
	"context"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
	"github.com/raafeh/terraquote/internal/pricing/ondemand"
)

// MockPricingBackend is a mock implementation of ondemand.QueryBackend for testing.
type MockPricingBackend struct {
	provider pricing.Provider
	prices   map[string]pricing.Price
}

// NewMockPricingBackend creates a new mock pricing backend for the given provider.
func NewMockPricingBackend(provider pricing.Provider) *MockPricingBackend {
	return &MockPricingBackend{
		provider: provider,
		prices:   make(map[string]pricing.Price),
	}
}

// AddPrice adds a price to the mock backend.
func (m *MockPricingBackend) AddPrice(p pricing.Price) {
	key := p.Service + ":" + p.SKU + ":" + p.Region
	m.prices[key] = p
}

// Provider returns the provider for this backend.
func (m *MockPricingBackend) Provider() pricing.Provider {
	return m.provider
}

// Query queries for a price.
func (m *MockPricingBackend) Query(_ context.Context, req ondemand.QueryRequest) (*ondemand.QueryResult, error) {
	key := req.Service + ":" + req.SKU + ":" + req.Region
	if price, ok := m.prices[key]; ok {
		return &ondemand.QueryResult{
			Price:  price,
			Source: ondemand.SourceAPI,
		}, nil
	}
	return nil, nil
}

// QueryBatch queries for multiple prices.
func (m *MockPricingBackend) QueryBatch(ctx context.Context, requests []ondemand.QueryRequest) (map[ondemand.QueryRequest]*ondemand.QueryResult, map[ondemand.QueryRequest]error) {
	results := make(map[ondemand.QueryRequest]*ondemand.QueryResult)
	for _, req := range requests {
		result, _ := m.Query(ctx, req)
		if result != nil {
			results[req] = result
		}
	}
	return results, nil
}

// SupportsProvider checks if this backend supports the given provider.
func (m *MockPricingBackend) SupportsProvider(provider pricing.Provider) bool {
	return m.provider == provider
}

// NewTestLookupEngine creates a lookup engine for testing with optional mock backends.
func NewTestLookupEngine(backends ...*MockPricingBackend) (lookup.Engine, error) {
	queryBackends := make([]ondemand.QueryBackend, len(backends))
	for i, b := range backends {
		queryBackends[i] = b
	}

	queryEngine := ondemand.NewQueryEngine(queryBackends, nil)

	return lookup.NewLiveEngine(lookup.LiveConfig{
		QueryEngine: queryEngine,
	})
}

// NewEmptyTestLookupEngine creates an empty lookup engine for testing (no prices).
func NewEmptyTestLookupEngine() (lookup.Engine, error) {
	queryEngine := ondemand.NewQueryEngine(nil, nil)
	return lookup.NewLiveEngine(lookup.LiveConfig{
		QueryEngine: queryEngine,
	})
}

// NewAWSTestLookupEngine creates a lookup engine with a pre-configured AWS mock backend.
// Optionally pass prices to pre-populate the backend.
func NewAWSTestLookupEngine(prices ...pricing.Price) (lookup.Engine, error) {
	backend := NewMockPricingBackend(pricing.ProviderAWS)
	for _, p := range prices {
		backend.AddPrice(p)
	}
	return NewTestLookupEngine(backend)
}

// NewAzureTestLookupEngine creates a lookup engine with a pre-configured Azure mock backend.
// Optionally pass prices to pre-populate the backend.
func NewAzureTestLookupEngine(prices ...pricing.Price) (lookup.Engine, error) {
	backend := NewMockPricingBackend(pricing.ProviderAzure)
	for _, p := range prices {
		backend.AddPrice(p)
	}
	return NewTestLookupEngine(backend)
}

// NewGCPTestLookupEngine creates a lookup engine with a pre-configured GCP mock backend.
// Optionally pass prices to pre-populate the backend.
func NewGCPTestLookupEngine(prices ...pricing.Price) (lookup.Engine, error) {
	backend := NewMockPricingBackend(pricing.ProviderGCP)
	for _, p := range prices {
		backend.AddPrice(p)
	}
	return NewTestLookupEngine(backend)
}

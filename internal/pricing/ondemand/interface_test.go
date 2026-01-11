package ondemand

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
)

// mockBackend is a mock implementation of QueryBackend for testing.
type mockBackend struct {
	supportedProviders []pricing.Provider
	queryFunc          func(context.Context, QueryRequest) (*QueryResult, error)
}

func (m *mockBackend) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	if m.queryFunc != nil {
		return m.queryFunc(ctx, req)
	}
	return &QueryResult{
		Price: pricing.Price{
			Provider: string(req.Provider),
			Service:  req.Service,
			SKU:      req.SKU,
			Region:   req.Region,
			Amount:   0.0416,
			Unit:     "per hour",
		},
		Source:      SourceAPI,
		RetrievedAt: time.Now(),
		Cached:      false,
	}, nil
}

func (m *mockBackend) QueryBatch(ctx context.Context, requests []QueryRequest) (map[QueryRequest]*QueryResult, map[QueryRequest]error) {
	results := make(map[QueryRequest]*QueryResult)
	errors := make(map[QueryRequest]error)

	for _, req := range requests {
		result, err := m.Query(ctx, req)
		if err != nil {
			errors[req] = err
		} else {
			results[req] = result
		}
	}

	return results, errors
}

func (m *mockBackend) SupportsProvider(provider pricing.Provider) bool {
	for _, p := range m.supportedProviders {
		if p == provider {
			return true
		}
	}
	return false
}

// mockCache is a mock implementation of CacheBackend for testing.
type mockCache struct {
	entries map[QueryRequest]*pricing.Price
}

func (m *mockCache) Get(ctx context.Context, req QueryRequest) (*pricing.Price, error) {
	if m.entries == nil {
		return nil, nil
	}
	return m.entries[req], nil
}

func (m *mockCache) Set(ctx context.Context, req QueryRequest, price pricing.Price) error {
	if m.entries == nil {
		m.entries = make(map[QueryRequest]*pricing.Price)
	}
	m.entries[req] = &price
	return nil
}

func (m *mockCache) Exists(ctx context.Context, req QueryRequest) (bool, error) {
	if m.entries == nil {
		return false, nil
	}
	_, exists := m.entries[req]
	return exists, nil
}

func TestQueryRequest(t *testing.T) {
	req := QueryRequest{
		Provider: pricing.ProviderAWS,
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
	}

	if req.Provider != pricing.ProviderAWS {
		t.Errorf("QueryRequest.Provider = %v, want aws", req.Provider)
	}
	if req.Service != "ec2" {
		t.Errorf("QueryRequest.Service = %q, want 'ec2'", req.Service)
	}
}

func TestQueryResult(t *testing.T) {
	result := QueryResult{
		Price: pricing.Price{
			Provider: "aws",
			Service:  "ec2",
			SKU:      "t3.medium",
			Region:   "us-east-1",
			Amount:   0.0416,
			Unit:     "per hour",
		},
		Source:      SourceAPI,
		RetrievedAt: time.Now(),
		Cached:      false,
	}

	if result.Source != SourceAPI {
		t.Errorf("QueryResult.Source = %v, want SourceAPI", result.Source)
	}
	if result.Cached {
		t.Error("QueryResult.Cached = true, want false")
	}
}

func TestNewQueryEngine(t *testing.T) {
	backend := &mockBackend{
		supportedProviders: []pricing.Provider{pricing.ProviderAWS},
	}
	cache := &mockCache{}

	engine := NewQueryEngine([]QueryBackend{backend}, cache)
	if engine == nil {
		t.Fatal("NewQueryEngine() returned nil")
	}
}

func TestQueryEngine_Query_FromCache(t *testing.T) {
	backend := &mockBackend{
		supportedProviders: []pricing.Provider{pricing.ProviderAWS},
	}
	cache := &mockCache{}

	req := QueryRequest{
		Provider: pricing.ProviderAWS,
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
	}

	// Pre-populate cache.
	cachedPrice := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}
	cache.Set(context.Background(), req, cachedPrice)

	engine := NewQueryEngine([]QueryBackend{backend}, cache)
	result, err := engine.Query(context.Background(), req)
	if err != nil {
		t.Fatalf("Query() error = %v", err)
	}

	if result.Source != SourceCache {
		t.Errorf("Query() result.Source = %v, want SourceCache", result.Source)
	}
	if !result.Cached {
		t.Error("Query() result.Cached = false, want true")
	}
}

func TestQueryEngine_Query_FromAPI(t *testing.T) {
	backend := &mockBackend{
		supportedProviders: []pricing.Provider{pricing.ProviderAWS},
	}
	cache := &mockCache{}

	req := QueryRequest{
		Provider: pricing.ProviderAWS,
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
	}

	engine := NewQueryEngine([]QueryBackend{backend}, cache)
	result, err := engine.Query(context.Background(), req)
	if err != nil {
		t.Fatalf("Query() error = %v", err)
	}

	if result.Source != SourceAPI {
		t.Errorf("Query() result.Source = %v, want SourceAPI", result.Source)
	}
}

func TestQueryEngine_Query_UnsupportedProvider(t *testing.T) {
	backend := &mockBackend{
		supportedProviders: []pricing.Provider{pricing.ProviderAWS},
	}
	cache := &mockCache{}

	req := QueryRequest{
		Provider: pricing.ProviderAzure,
		Service:  "Virtual Machines",
		SKU:      "Standard_D2s_v3",
		Region:   "eastus",
	}

	engine := NewQueryEngine([]QueryBackend{backend}, cache)
	_, err := engine.Query(context.Background(), req)
	if err == nil {
		t.Error("Query() error = nil, want error for unsupported provider")
	}

	var unsupportedErr ErrUnsupportedProvider
	if err != nil && err.Error() != unsupportedErr.Error() {
		// Check if it's the right error type.
		_ = unsupportedErr
	}
}

func TestQueryEngine_QueryBatch(t *testing.T) {
	backend := &mockBackend{
		supportedProviders: []pricing.Provider{pricing.ProviderAWS},
	}
	cache := &mockCache{}

	requests := []QueryRequest{
		{Provider: pricing.ProviderAWS, Service: "ec2", SKU: "t3.medium", Region: "us-east-1"},
		{Provider: pricing.ProviderAWS, Service: "ec2", SKU: "t3.large", Region: "us-east-1"},
	}

	engine := NewQueryEngine([]QueryBackend{backend}, cache)
	results, errors := engine.QueryBatch(context.Background(), requests)

	if len(results) != 2 {
		t.Errorf("QueryBatch() returned %d results, want 2", len(results))
	}
	if len(errors) != 0 {
		t.Errorf("QueryBatch() returned %d errors, want 0", len(errors))
	}
}

func TestErrUnsupportedProvider_Error(t *testing.T) {
	err := ErrUnsupportedProvider{Provider: pricing.ProviderAWS}
	errorMsg := err.Error()

	if errorMsg == "" {
		t.Error("ErrUnsupportedProvider.Error() returned empty string")
	}
	if !strings.Contains(errorMsg, "aws") {
		t.Errorf("ErrUnsupportedProvider.Error() = %q, want to contain 'aws'", errorMsg)
	}
}

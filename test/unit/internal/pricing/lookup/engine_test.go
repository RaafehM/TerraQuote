//go:build unit
// +build unit

package pricing_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
	"github.com/raafeh/terraquote/internal/pricing/ondemand"
)

// mockBackend is a simple mock for testing.
type mockBackend struct {
	provider pricing.Provider
	results  map[string]ondemand.QueryResult
}

func (m *mockBackend) Provider() pricing.Provider {
	return m.provider
}

func (m *mockBackend) Query(ctx context.Context, req ondemand.QueryRequest) (*ondemand.QueryResult, error) {
	key := req.Service + ":" + req.SKU + ":" + req.Region
	if result, ok := m.results[key]; ok {
		return &result, nil
	}
	return nil, nil
}

func (m *mockBackend) QueryBatch(ctx context.Context, requests []ondemand.QueryRequest) (map[ondemand.QueryRequest]*ondemand.QueryResult, map[ondemand.QueryRequest]error) {
	results := make(map[ondemand.QueryRequest]*ondemand.QueryResult)
	for _, req := range requests {
		result, _ := m.Query(ctx, req)
		if result != nil {
			results[req] = result
		}
	}
	return results, nil
}

func (m *mockBackend) SupportsProvider(provider pricing.Provider) bool {
	return m.provider == provider
}

func TestNewLiveEngine(t *testing.T) {
	tests := []struct {
		name    string
		config  lookup.LiveConfig
		wantErr bool
	}{
		{
			name: "valid config with query engine",
			config: lookup.LiveConfig{
				QueryEngine: ondemand.NewQueryEngine(nil, nil),
			},
			wantErr: false,
		},
		{
			name: "missing query engine",
			config: lookup.LiveConfig{
				QueryEngine: nil,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine, err := lookup.NewLiveEngine(tt.config)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if engine == nil {
				t.Fatal("engine is nil")
			}
		})
	}
}

func TestLiveEngine_Lookup(t *testing.T) {
	ctx := context.Background()

	// Create mock backend with test data.
	mockAWS := &mockBackend{
		provider: pricing.ProviderAWS,
		results: map[string]ondemand.QueryResult{
			"ec2:t3.micro:us-east-1": {
				Price: pricing.Price{
					Provider: "aws",
					Service:  "ec2",
					SKU:      "t3.micro",
					Region:   "us-east-1",
					Amount:   0.0104,
					Unit:     "Hrs",
				},
				Source: ondemand.SourceAPI,
			},
		},
	}

	queryEngine := ondemand.NewQueryEngine([]ondemand.QueryBackend{mockAWS}, nil)

	tests := []struct {
		name       string
		config     lookup.LiveConfig
		req        lookup.Request
		wantFound  bool
		wantSource lookup.Source
		wantErr    bool
	}{
		{
			name: "found via API",
			config: lookup.LiveConfig{
				QueryEngine: queryEngine,
			},
			req: lookup.Request{
				Provider: pricing.ProviderAWS,
				Service:  "ec2",
				SKU:      "t3.micro",
				Region:   "us-east-1",
			},
			wantFound:  true,
			wantSource: lookup.SourceAPI,
			wantErr:    false,
		},
		{
			name: "not found",
			config: lookup.LiveConfig{
				QueryEngine: queryEngine,
			},
			req: lookup.Request{
				Provider: pricing.ProviderAWS,
				Service:  "ec2",
				SKU:      "t3.large",
				Region:   "us-east-1",
			},
			wantFound:  false,
			wantSource: lookup.SourceUnknown,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine, err := lookup.NewLiveEngine(tt.config)
			if err != nil {
				t.Fatalf("failed to create engine: %v", err)
			}

			result, err := engine.Lookup(ctx, tt.req)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result == nil {
				t.Fatal("result is nil")
			}

			if result.Found != tt.wantFound {
				t.Errorf("Found = %v, want %v", result.Found, tt.wantFound)
			}

			if result.Source != tt.wantSource {
				t.Errorf("lookup.Source = %v, want %v", result.Source, tt.wantSource)
			}

			if tt.wantFound && result.Price.Amount != 0.0104 {
				t.Errorf("Price.Amount = %v, want %v", result.Price.Amount, 0.0104)
			}
		})
	}
}

func TestLiveEngine_LookupBatch(t *testing.T) {
	ctx := context.Background()

	// Create mock backend with test data.
	mockAWS := &mockBackend{
		provider: pricing.ProviderAWS,
		results: map[string]ondemand.QueryResult{
			"ec2:t3.micro:us-east-1": {
				Price: pricing.Price{
					Provider: "aws",
					Service:  "ec2",
					SKU:      "t3.micro",
					Region:   "us-east-1",
					Amount:   0.0104,
					Unit:     "Hrs",
				},
				Source: ondemand.SourceAPI,
			},
			"ec2:t3.small:us-east-1": {
				Price: pricing.Price{
					Provider: "aws",
					Service:  "ec2",
					SKU:      "t3.small",
					Region:   "us-east-1",
					Amount:   0.0208,
					Unit:     "Hrs",
				},
				Source: ondemand.SourceAPI,
			},
		},
	}

	queryEngine := ondemand.NewQueryEngine([]ondemand.QueryBackend{mockAWS}, nil)

	engine, err := lookup.NewLiveEngine(lookup.LiveConfig{QueryEngine: queryEngine})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}

	requests := []lookup.Request{
		{
			Provider: pricing.ProviderAWS,
			Service:  "ec2",
			SKU:      "t3.micro",
			Region:   "us-east-1",
		},
		{
			Provider: pricing.ProviderAWS,
			Service:  "ec2",
			SKU:      "t3.small",
			Region:   "us-east-1",
		},
		{
			Provider: pricing.ProviderAWS,
			Service:  "ec2",
			SKU:      "t3.large",
			Region:   "us-east-1",
		},
	}

	results, err := engine.LookupBatch(ctx, requests)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != len(requests) {
		t.Errorf("results length = %v, want %v", len(results), len(requests))
	}

	// Check first request (should be found).
	req1 := requests[0]
	if result, ok := results[req1]; ok {
		if !result.Found {
			t.Error("first request should be found")
		}
		if result.Source != lookup.SourceAPI {
			t.Errorf("first request source = %v, want %v", result.Source, lookup.SourceAPI)
		}
		if result.Price.Amount != 0.0104 {
			t.Errorf("first request amount = %v, want %v", result.Price.Amount, 0.0104)
		}
	} else {
		t.Error("first request not in results")
	}

	// Check second request (should be found).
	req2 := requests[1]
	if result, ok := results[req2]; ok {
		if !result.Found {
			t.Error("second request should be found")
		}
		if result.Source != lookup.SourceAPI {
			t.Errorf("second request source = %v, want %v", result.Source, lookup.SourceAPI)
		}
	} else {
		t.Error("second request not in results")
	}

	// Check third request (should not be found).
	req3 := requests[2]
	if result, ok := results[req3]; ok {
		if result.Found {
			t.Error("third request should not be found")
		}
		if result.Source != lookup.SourceUnknown {
			t.Errorf("third request source = %v, want %v", result.Source, lookup.SourceUnknown)
		}
	} else {
		t.Error("third request not in results")
	}
}

package lookup

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/ondemand"
)

func TestNewEngine(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config with DB",
			config: Config{
				DB: func() *cache.DB {
					db, _ := cache.NewDB(cache.Config{})
					return db
				}(),
			},
			wantErr: false,
		},
		{
			name: "valid config with DB and query engine",
			config: Config{
				DB: func() *cache.DB {
					db, _ := cache.NewDB(cache.Config{})
					return db
				}(),
				QueryEngine: ondemand.NewQueryEngine(nil, nil),
			},
			wantErr: false,
		},
		{
			name: "missing DB",
			config: Config{
				DB: nil,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine, err := NewEngine(tt.config)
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

			if engine.db == nil {
				t.Error("engine.db is nil")
			}
		})
	}
}

func TestEngine_Lookup(t *testing.T) {
	ctx := context.Background()

	// Create test database.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing entry.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.micro",
		Region:   "us-east-1",
		Amount:   0.0104,
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	tests := []struct {
		name       string
		config     Config
		req        Request
		wantFound  bool
		wantSource Source
		wantErr    bool
	}{
		{
			name: "found in cache",
			config: Config{
				DB: db,
			},
			req: Request{
				Provider: pricing.ProviderAWS,
				Service:  "ec2",
				SKU:      "t3.micro",
				Region:   "us-east-1",
			},
			wantFound:  true,
			wantSource: SourceCache,
			wantErr:    false,
		},
		{
			name: "not found in cache",
			config: Config{
				DB: db,
			},
			req: Request{
				Provider: pricing.ProviderAWS,
				Service:  "ec2",
				SKU:      "t3.large",
				Region:   "us-east-1",
			},
			wantFound:  false,
			wantSource: SourceUnknown,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine, err := NewEngine(tt.config)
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
				t.Errorf("Source = %v, want %v", result.Source, tt.wantSource)
			}

			if tt.wantFound && result.Price.Amount != testPrice.Amount {
				t.Errorf("Price.Amount = %v, want %v", result.Price.Amount, testPrice.Amount)
			}
		})
	}
}

func TestEngine_LookupBatch(t *testing.T) {
	ctx := context.Background()

	// Create test database.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing entries.
	testPrices := []pricing.Price{
		{
			Provider: "aws",
			Service:  "ec2",
			SKU:      "t3.micro",
			Region:   "us-east-1",
			Amount:   0.0104,
			Unit:     "Hrs",
		},
		{
			Provider: "aws",
			Service:  "ec2",
			SKU:      "t3.small",
			Region:   "us-east-1",
			Amount:   0.0208,
			Unit:     "Hrs",
		},
	}

	for _, price := range testPrices {
		if err := db.InsertPricingEntry(price); err != nil {
			t.Fatalf("failed to insert test price: %v", err)
		}
	}

	engine, err := NewEngine(Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}

	requests := []Request{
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
		if result.Source != SourceCache {
			t.Errorf("first request source = %v, want %v", result.Source, SourceCache)
		}
		if result.Price.Amount != testPrices[0].Amount {
			t.Errorf("first request amount = %v, want %v", result.Price.Amount, testPrices[0].Amount)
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
		if result.Source != SourceCache {
			t.Errorf("second request source = %v, want %v", result.Source, SourceCache)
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
		if result.Source != SourceUnknown {
			t.Errorf("third request source = %v, want %v", result.Source, SourceUnknown)
		}
	} else {
		t.Error("third request not in results")
	}
}

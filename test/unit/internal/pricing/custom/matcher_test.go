//go:build unit
// +build unit

package pricing_test

import (
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/custom"
)

func TestMatcher_Match(t *testing.T) {
	file := &custom.PricingFile{
		Overrides: map[string]map[string][]custom.Override{
			"aws": {
				"ec2": {
					{
						SKU:    "t3.medium",
						Region: "us-east-1",
						Price:  0.0416,
						Unit:   "Hrs",
					},
					{
						SKU:    "t3.small",
						Region: "*",
						Price:  0.0208,
						Unit:   "Hrs",
					},
				},
			},
		},
		EnterpriseDiscounts: map[string]map[string]float64{
			"aws": {
				"rds": 20,
			},
		},
		PartnerPricing: &custom.PartnerPricing{
			Provider: "aws",
			Partner:  "reseller",
			Discounts: map[string]float64{
				"s3": 25,
			},
			Overrides: []custom.Override{
				{
					SKU:    "t3.micro",
					Region: "us-east-1",
					Price:  0.0075,
					Unit:   "Hrs",
				},
			},
		},
	}

	matcher := custom.NewMatcher(file)

	tests := []struct {
		name      string
		req       custom.MatchRequest
		listPrice float64
		want      *custom.MatchResult
	}{
		{
			name: "exact region match",
			req: custom.MatchRequest{
				Provider: pricing.ProviderAWS,
				Service:  "ec2",
				SKU:      "t3.medium",
				Region:   "us-east-1",
			},
			listPrice: 0.0416,
			want: &custom.MatchResult{
				Price:  0.0416,
				Unit:   "Hrs",
				Source: custom.SourceCustomOverride,
				Found:  true,
			},
		},
		{
			name: "wildcard region match",
			req: custom.MatchRequest{
				Provider: pricing.ProviderAWS,
				Service:  "ec2",
				SKU:      "t3.small",
				Region:   "eu-west-1",
			},
			listPrice: 0.0208,
			want: &custom.MatchResult{
				Price:  0.0208,
				Unit:   "Hrs",
				Source: custom.SourceCustomOverride,
				Found:  true,
			},
		},
		{
			name: "partner override match",
			req: custom.MatchRequest{
				Provider: pricing.ProviderAWS,
				Service:  "ec2",
				SKU:      "t3.micro",
				Region:   "us-east-1",
			},
			listPrice: 0.0104,
			want: &custom.MatchResult{
				Price:  0.0075,
				Unit:   "Hrs",
				Source: custom.SourcePartnerOverride,
				Found:  true,
			},
		},
		{
			name: "enterprise discount",
			req: custom.MatchRequest{
				Provider: pricing.ProviderAWS,
				Service:  "rds",
				SKU:      "db.t3.micro",
				Region:   "us-east-1",
			},
			listPrice: 0.017,
			want: &custom.MatchResult{
				Price:  0.0136, // 0.017 * (1 - 0.20)
				Unit:   "",
				Source: custom.SourceEnterpriseDiscount,
				Found:  true,
			},
		},
		{
			name: "partner discount",
			req: custom.MatchRequest{
				Provider: pricing.ProviderAWS,
				Service:  "s3",
				SKU:      "Standard",
				Region:   "us-east-1",
			},
			listPrice: 0.023,
			want: &custom.MatchResult{
				Price:  0.01725, // 0.023 * (1 - 0.25)
				Unit:   "",
				Source: custom.SourcePartnerDiscount,
				Found:  true,
			},
		},
		{
			name: "no match - use list price",
			req: custom.MatchRequest{
				Provider: pricing.ProviderAWS,
				Service:  "ec2",
				SKU:      "t3.large",
				Region:   "us-east-1",
			},
			listPrice: 0.0832,
			want: &custom.MatchResult{
				Found:  false,
				Source: custom.SourceList,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matcher.Match(tt.req, tt.listPrice)
			if result.Found != tt.want.Found {
				t.Errorf("Match() Found = %v, want %v", result.Found, tt.want.Found)
			}
			if result.Source != tt.want.Source {
				t.Errorf("Match() Source = %v, want %v", result.Source, tt.want.Source)
			}
			if result.Found {
				// Use approximate comparison for floating point
				diff := result.Price - tt.want.Price
				if diff < 0 {
					diff = -diff
				}
				if diff > 0.0001 {
					t.Errorf("Match() Price = %f, want %f (diff: %f)", result.Price, tt.want.Price, diff)
				}
				if result.Unit != tt.want.Unit {
					t.Errorf("Match() Unit = %s, want %s", result.Unit, tt.want.Unit)
				}
			}
		})
	}
}

func TestMatcher_Match_TimeBasedPricing(t *testing.T) {
	file := &custom.PricingFile{
		Overrides: map[string]map[string][]custom.Override{
			"aws": {
				"ec2": {
					{
						SKU:    "t3.micro",
						Region: "us-east-1",
						Unit:   "Hrs",
						PricingSchedule: []custom.PricingScheduleEntry{
							{
								Start: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
								End:   timePtr(time.Date(2025, 6, 30, 23, 59, 59, 0, time.UTC)),
								Price: 0.008,
							},
							{
								Start: time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
								Price: 0.0104,
							},
						},
					},
				},
			},
		},
	}

	matcher := custom.NewMatcher(file)

	tests := []struct {
		name      string
		date      time.Time
		wantPrice float64
	}{
		{
			name:      "matches promotional rate",
			date:      time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC),
			wantPrice: 0.008,
		},
		{
			name:      "matches standard rate",
			date:      time.Date(2025, 8, 15, 0, 0, 0, 0, time.UTC),
			wantPrice: 0.0104,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := custom.MatchRequest{
				Provider: pricing.ProviderAWS,
				Service:  "ec2",
				SKU:      "t3.micro",
				Region:   "us-east-1",
				Date:     &tt.date,
			}

			result := matcher.Match(req, 0.0104)
			if !result.Found {
				t.Fatal("expected match to be found")
			}
			if result.Price != tt.wantPrice {
				t.Errorf("Match() Price = %f, want %f", result.Price, tt.wantPrice)
			}
		})
	}
}

func TestApplyDiscount(t *testing.T) {
	tests := []struct {
		name      string
		listPrice float64
		discount  float64
		wantPrice float64
		wantErr   bool
	}{
		{
			name:      "15% discount",
			listPrice: 0.0104,
			discount:  15,
			wantPrice: 0.00884,
			wantErr:   false,
		},
		{
			name:      "20% discount",
			listPrice: 0.017,
			discount:  20,
			wantPrice: 0.0136,
			wantErr:   false,
		},
		{
			name:      "0% discount",
			listPrice: 0.0104,
			discount:  0,
			wantPrice: 0.0104,
			wantErr:   false,
		},
		{
			name:      "100% discount",
			listPrice: 0.0104,
			discount:  100,
			wantPrice: 0.0,
			wantErr:   false,
		},
		{
			name:      "negative discount - error",
			listPrice: 0.0104,
			discount:  -10,
			wantErr:   true,
		},
		{
			name:      "discount > 100 - error",
			listPrice: 0.0104,
			discount:  150,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price, err := custom.ApplyDiscount(tt.listPrice, tt.discount)
			if (err != nil) != tt.wantErr {
				t.Errorf("custom.ApplyDiscount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				// Use approximate comparison for floating point
				diff := price - tt.wantPrice
				if diff < 0 {
					diff = -diff
				}
				if diff > 0.0001 {
					t.Errorf("custom.ApplyDiscount() price = %f, want %f (diff: %f)", price, tt.wantPrice, diff)
				}
			}
		})
	}
}

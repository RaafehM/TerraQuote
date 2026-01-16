package custom

import (
	"testing"
	"time"
)

func TestParser_ParseYAML(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		wantErr  bool
		validate func(*testing.T, *PricingFile)
	}{
		{
			name: "valid YAML with overrides",
			data: `
overrides:
  aws:
    ec2:
      - sku: "t3.medium"
        region: "us-east-1"
        price: 0.0416
        unit: "Hrs"
      - sku: "t3.small"
        region: "*"
        price: 0.0208
        unit: "Hrs"
`,
			wantErr: false,
			validate: func(t *testing.T, file *PricingFile) {
				if file.Overrides == nil {
					t.Fatal("overrides should not be nil")
				}
				if file.Overrides["aws"] == nil {
					t.Fatal("aws overrides should not be nil")
				}
				if len(file.Overrides["aws"]["ec2"]) != 2 {
					t.Fatalf("expected 2 ec2 overrides, got %d", len(file.Overrides["aws"]["ec2"]))
				}
			},
		},
		{
			name: "valid YAML with enterprise discounts",
			data: `
enterprise_discounts:
  aws:
    ec2: 15
    rds: 20
  azure:
    virtual_machines: 10
`,
			wantErr: false,
			validate: func(t *testing.T, file *PricingFile) {
				if file.EnterpriseDiscounts == nil {
					t.Fatal("enterprise_discounts should not be nil")
				}
				if file.EnterpriseDiscounts["aws"]["ec2"] != 15 {
					t.Fatalf("expected ec2 discount 15, got %f", file.EnterpriseDiscounts["aws"]["ec2"])
				}
			},
		},
		{
			name: "valid YAML with partner pricing",
			data: `
partner_pricing:
  provider: "aws"
  partner: "reseller-name"
  discounts:
    ec2: 25
    s3: 20
  overrides:
    - sku: "t3.micro"
      region: "us-east-1"
      price: 0.0075
      unit: "Hrs"
`,
			wantErr: false,
			validate: func(t *testing.T, file *PricingFile) {
				if file.PartnerPricing == nil {
					t.Fatal("partner_pricing should not be nil")
				}
				if file.PartnerPricing.Provider != "aws" {
					t.Fatalf("expected provider aws, got %s", file.PartnerPricing.Provider)
				}
				if file.PartnerPricing.Partner != "reseller-name" {
					t.Fatalf("expected partner reseller-name, got %s", file.PartnerPricing.Partner)
				}
			},
		},
		{
			name: "invalid YAML - negative price",
			data: `
overrides:
  aws:
    ec2:
      - sku: "t3.medium"
        region: "us-east-1"
        price: -0.0416
        unit: "Hrs"
`,
			wantErr: true,
		},
		{
			name: "invalid YAML - discount > 100",
			data: `
enterprise_discounts:
  aws:
    ec2: 150
`,
			wantErr: true,
		},
		{
			name: "invalid YAML - empty SKU",
			data: `
overrides:
  aws:
    ec2:
      - sku: ""
        region: "us-east-1"
        price: 0.0416
        unit: "Hrs"
`,
			wantErr: true,
		},
		{
			name: "valid YAML with time-based pricing",
			data: `
overrides:
  aws:
    ec2:
      - sku: "t3.micro"
        region: "us-east-1"
        unit: "Hrs"
        pricing_schedule:
          - start: "2025-01-01T00:00:00Z"
            end: "2025-06-30T23:59:59Z"
            price: 0.008
          - start: "2025-07-01T00:00:00Z"
            price: 0.0104
`,
			wantErr: false,
			validate: func(t *testing.T, file *PricingFile) {
				override := file.Overrides["aws"]["ec2"][0]
				if len(override.PricingSchedule) != 2 {
					t.Fatalf("expected 2 schedule entries, got %d", len(override.PricingSchedule))
				}
			},
		},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := parser.ParseYAML([]byte(tt.data))
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseYAML() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.validate != nil {
				tt.validate(t, file)
			}
		})
	}
}

func TestParser_ParseJSON(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		wantErr  bool
		validate func(*testing.T, *PricingFile)
	}{
		{
			name: "valid JSON with overrides",
			data: `{
  "overrides": {
    "aws": {
      "ec2": [
        {
          "sku": "t3.medium",
          "region": "us-east-1",
          "price": 0.0416,
          "unit": "Hrs"
        }
      ]
    }
  }
}`,
			wantErr: false,
			validate: func(t *testing.T, file *PricingFile) {
				if file.Overrides == nil {
					t.Fatal("overrides should not be nil")
				}
				if len(file.Overrides["aws"]["ec2"]) != 1 {
					t.Fatalf("expected 1 ec2 override, got %d", len(file.Overrides["aws"]["ec2"]))
				}
			},
		},
		{
			name: "invalid JSON - negative price",
			data: `{
  "overrides": {
    "aws": {
      "ec2": [
        {
          "sku": "t3.medium",
          "region": "us-east-1",
          "price": -0.0416,
          "unit": "Hrs"
        }
      ]
    }
  }
}`,
			wantErr: true,
		},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := parser.ParseJSON([]byte(tt.data))
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.validate != nil {
				tt.validate(t, file)
			}
		})
	}
}

func TestParser_validateOverride(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name     string
		override Override
		wantErr  bool
	}{
		{
			name: "valid override",
			override: Override{
				SKU:    "t3.medium",
				Region: "us-east-1",
				Price:  0.0416,
				Unit:   "Hrs",
			},
			wantErr: false,
		},
		{
			name: "invalid - empty SKU",
			override: Override{
				SKU:    "",
				Region: "us-east-1",
				Price:  0.0416,
				Unit:   "Hrs",
			},
			wantErr: true,
		},
		{
			name: "invalid - empty region",
			override: Override{
				SKU:    "t3.medium",
				Region: "",
				Price:  0.0416,
				Unit:   "Hrs",
			},
			wantErr: true,
		},
		{
			name: "invalid - negative price",
			override: Override{
				SKU:    "t3.medium",
				Region: "us-east-1",
				Price:  -0.0416,
				Unit:   "Hrs",
			},
			wantErr: true,
		},
		{
			name: "invalid - empty unit",
			override: Override{
				SKU:    "t3.medium",
				Region: "us-east-1",
				Price:  0.0416,
				Unit:   "",
			},
			wantErr: true,
		},
		{
			name: "invalid - effective date after expiry date",
			override: Override{
				SKU:    "t3.medium",
				Region: "us-east-1",
				Price:  0.0416,
				Unit:   "Hrs",
				EffectiveDate: func() *time.Time {
					t := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
					return &t
				}(),
				ExpiryDate: func() *time.Time {
					t := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
					return &t
				}(),
			},
			wantErr: true,
		},
		{
			name: "invalid - schedule start after end",
			override: Override{
				SKU:    "t3.medium",
				Region: "us-east-1",
				Price:  0.0416,
				Unit:   "Hrs",
				PricingSchedule: []PricingScheduleEntry{
					{
						Start: time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
						End: func() *time.Time {
							t := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
							return &t
						}(),
						Price: 0.008,
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := &PricingFile{
				Overrides: map[string]map[string][]Override{
					"aws": {
						"ec2": {tt.override},
					},
				},
			}

			err := parser.validate(file)
			if (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

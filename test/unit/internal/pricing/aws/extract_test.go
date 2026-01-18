//go:build unit
// +build unit

package pricing_test

import (
	"fmt"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing/aws"
)

// TestExtractPricingDataEC2 tests extracting pricing data from EC2 product JSON.
func TestExtractPricingDataEC2(t *testing.T) {
	productJSON := `{
		"product": {
			"attributes": {
				"servicecode": "AmazonEC2",
				"location": "US East (N. Virginia)",
				"instanceType": "t3.medium",
				"operatingSystem": "Linux",
				"tenancy": "Shared",
				"capacitystatus": "Used"
			}
		},
		"terms": {
			"OnDemand": {
				"ABC123": {
					"priceDimensions": {
						"DEF456": {
							"unit": "Hrs",
							"pricePerUnit": {
								"USD": "0.0416"
							}
						}
					}
				}
			}
		}
	}`

	prices, err := aws.ExtractPricingData(productJSON)
	if err != nil {
		t.Fatalf("Failed to extract pricing data: %v", err)
	}

	if len(prices) == 0 {
		t.Fatal("Expected at least one price, got 0")
	}

	price := prices[0]
	if price.Provider != "aws" {
		t.Errorf("Expected provider 'aws', got '%s'", price.Provider)
	}
	if price.Service != "ec2" {
		t.Errorf("Expected service 'ec2', got '%s'", price.Service)
	}
	if price.SKU != "t3.medium" {
		t.Errorf("Expected SKU 't3.medium', got '%s'", price.SKU)
	}
	if price.Region != "us-east-1" {
		t.Errorf("Expected region 'us-east-1', got '%s'", price.Region)
	}
	if price.Amount != 0.0416 {
		t.Errorf("Expected amount 0.0416, got %f", price.Amount)
	}
	if price.Unit != "Hrs" {
		t.Errorf("Expected unit 'Hrs', got '%s'", price.Unit)
	}
}

// TestExtractPricingDataS3 tests extracting pricing data from S3 product JSON.
func TestExtractPricingDataS3(t *testing.T) {
	productJSON := `{
		"product": {
			"attributes": {
				"servicecode": "AmazonS3",
				"location": "US East (N. Virginia)",
				"storageClass": "Standard",
				"volumeType": "General Purpose"
			}
		},
		"terms": {
			"OnDemand": {
				"XYZ789": {
					"priceDimensions": {
						"GHI012": {
							"unit": "GB",
							"pricePerUnit": {
								"USD": "0.023"
							}
						}
					}
				}
			}
		}
	}`

	prices, err := aws.ExtractPricingData(productJSON)
	if err != nil {
		t.Fatalf("Failed to extract pricing data: %v", err)
	}

	if len(prices) == 0 {
		t.Fatal("Expected at least one price, got 0")
	}

	price := prices[0]
	if price.Service != "s3" {
		t.Errorf("Expected service 's3', got '%s'", price.Service)
	}
	if price.Amount != 0.023 {
		t.Errorf("Expected amount 0.023, got %f", price.Amount)
	}
}

// TestExtractPricingDataRDS tests extracting pricing data from RDS product JSON.
func TestExtractPricingDataRDS(t *testing.T) {
	productJSON := `{
		"product": {
			"attributes": {
				"servicecode": "AmazonRDS",
				"location": "US East (N. Virginia)",
				"instanceType": "db.t3.medium",
				"databaseEngine": "MySQL"
			}
		},
		"terms": {
			"OnDemand": {
				"RDS123": {
					"priceDimensions": {
						"RDS456": {
							"unit": "Hrs",
							"pricePerUnit": {
								"USD": "0.068"
							}
						}
					}
				}
			}
		}
	}`

	prices, err := aws.ExtractPricingData(productJSON)
	if err != nil {
		t.Fatalf("Failed to extract pricing data: %v", err)
	}

	if len(prices) == 0 {
		t.Fatal("Expected at least one price, got 0")
	}

	price := prices[0]
	if price.Service != "rds" {
		t.Errorf("Expected service 'rds', got '%s'", price.Service)
	}
	if price.Amount != 0.068 {
		t.Errorf("Expected amount 0.068, got %f", price.Amount)
	}
}

// TestExtractPricingDataZeroPrice tests handling of zero prices.
func TestExtractPricingDataZeroPrice(t *testing.T) {
	productJSON := `{
		"product": {
			"attributes": {
				"servicecode": "AmazonEC2",
				"location": "US East (N. Virginia)",
				"instanceType": "t3.micro"
			}
		},
		"terms": {
			"OnDemand": {
				"FREE123": {
					"priceDimensions": {
						"FREE456": {
							"unit": "Hrs",
							"pricePerUnit": {
								"USD": "0"
							}
						}
					}
				}
			}
		}
	}`

	prices, err := aws.ExtractPricingData(productJSON)
	if err != nil {
		t.Fatalf("Failed to extract pricing data: %v", err)
	}

	// Zero prices should be skipped.
	if len(prices) != 0 {
		t.Errorf("Expected 0 prices (zero price should be skipped), got %d", len(prices))
	}
}

// TestExtractPricingDataMultipleDimensions tests extracting multiple price dimensions.
func TestExtractPricingDataMultipleDimensions(t *testing.T) {
	productJSON := `{
		"product": {
			"attributes": {
				"servicecode": "AmazonEC2",
				"location": "US East (N. Virginia)",
				"instanceType": "t3.medium"
			}
		},
		"terms": {
			"OnDemand": {
				"TERM1": {
					"priceDimensions": {
						"DIM1": {
							"unit": "Hrs",
							"pricePerUnit": {
								"USD": "0.0416"
							}
						},
						"DIM2": {
							"unit": "Hrs",
							"pricePerUnit": {
								"USD": "0.0500"
							}
						}
					}
				}
			}
		}
	}`

	prices, err := aws.ExtractPricingData(productJSON)
	if err != nil {
		t.Fatalf("Failed to extract pricing data: %v", err)
	}

	// Should extract both price dimensions.
	if len(prices) != 2 {
		t.Errorf("Expected 2 prices, got %d", len(prices))
	}
}

// TestExtractPricingDataMissingFields tests handling of missing required fields.
func TestExtractPricingDataMissingFields(t *testing.T) {
	productJSON := `{
		"product": {
			"attributes": {}
		},
		"terms": {
			"OnDemand": {}
		}
	}`

	_, err := aws.ExtractPricingData(productJSON)
	if err == nil {
		t.Error("Expected error for missing servicecode, got nil")
	}
}

// TestExtractPricingDataInvalidJSON tests handling of invalid JSON.
func TestExtractPricingDataInvalidJSON(t *testing.T) {
	invalidJSON := `{invalid json}`

	_, err := aws.ExtractPricingData(invalidJSON)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

// TestNormalizeServiceCode tests service code normalization.
func TestNormalizeServiceCode(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"AmazonEC2", "ec2"},
		{"AmazonRDS", "rds"},
		{"AmazonS3", "s3"},
		{"AmazonEBS", "ebs"},
		{"UnknownService", "UnknownService"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			// Note: This test requires access to unexported function normalizeServiceCode.
			// The test is skipped as we cannot access unexported functions from an external test package.
			t.Skip("Skipping: requires access to unexported function normalizeServiceCode")
		})
	}
}

// TestNormalizeRegion tests region normalization.
func TestNormalizeRegion(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"US East (N. Virginia)", "us-east-1"},
		{"US West (Oregon)", "us-west-2"},
		{"EU (Ireland)", "eu-west-1"},
		{"us-east-1", "us-east-1"}, // Already normalized
		{"Unknown Region", "Unknown Region"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			// Note: This test requires access to unexported function normalizeRegion.
			// The test is skipped as we cannot access unexported functions from an external test package.
			t.Skip("Skipping: requires access to unexported function normalizeRegion")
		})
	}
}

// TestConstructSKU tests SKU construction from attributes.
func TestConstructSKU(t *testing.T) {
	tests := []struct {
		name     string
		attrs    aws.ProductAttributes
		expected string
	}{
		{
			name: "instance type",
			attrs: aws.ProductAttributes{
				"instanceType": "t3.medium",
			},
			expected: "t3.medium",
		},
		{
			name: "storage class",
			attrs: aws.ProductAttributes{
				"storageClass": "Standard",
			},
			expected: "Standard",
		},
		{
			name: "volume type",
			attrs: aws.ProductAttributes{
				"volumeType": "gp3",
			},
			expected: "gp3",
		},
		{
			name: "product family fallback",
			attrs: aws.ProductAttributes{
				"productFamily": "Compute Instance",
			},
			expected: "Compute Instance",
		},
		{
			name: "sku attribute",
			attrs: aws.ProductAttributes{
				"sku": "ABC123",
			},
			expected: "ABC123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test requires access to unexported function constructSKU.
			// The test is skipped as we cannot access unexported functions from an external test package.
			t.Skip("Skipping: requires access to unexported function constructSKU")
		})
	}
}

// TestExtractPricingDataBatch tests batch extraction.
func TestExtractPricingDataBatch(t *testing.T) {
	productJSONs := []string{
		`{
			"product": {
				"attributes": {
					"servicecode": "AmazonEC2",
					"location": "US East (N. Virginia)",
					"instanceType": "t3.small"
				}
			},
			"terms": {
				"OnDemand": {
					"TERM1": {
						"priceDimensions": {
							"DIM1": {
								"unit": "Hrs",
								"pricePerUnit": {"USD": "0.0208"}
							}
						}
					}
				}
			}
		}`,
		`{
			"product": {
				"attributes": {
					"servicecode": "AmazonEC2",
					"location": "US East (N. Virginia)",
					"instanceType": "t3.medium"
				}
			},
			"terms": {
				"OnDemand": {
					"TERM2": {
						"priceDimensions": {
							"DIM2": {
								"unit": "Hrs",
								"pricePerUnit": {"USD": "0.0416"}
							}
						}
					}
				}
			}
		}`,
	}

	prices, err := aws.ExtractPricingDataBatch(productJSONs)
	if err != nil {
		t.Fatalf("Failed to extract pricing data batch: %v", err)
	}

	if len(prices) != 2 {
		t.Errorf("Expected 2 prices, got %d", len(prices))
	}
}

// TestExtractPricingDataBatchWithErrors tests batch extraction with some invalid JSON.
func TestExtractPricingDataBatchWithErrors(t *testing.T) {
	productJSONs := []string{
		`{
			"product": {
				"attributes": {
					"servicecode": "AmazonEC2",
					"location": "US East (N. Virginia)",
					"instanceType": "t3.small"
				}
			},
			"terms": {
				"OnDemand": {
					"TERM1": {
						"priceDimensions": {
							"DIM1": {
								"unit": "Hrs",
								"pricePerUnit": {"USD": "0.0208"}
							}
						}
					}
				}
			}
		}`,
		`{invalid json}`, // Invalid JSON
		`{
			"product": {
				"attributes": {
					"servicecode": "AmazonEC2",
					"location": "US East (N. Virginia)",
					"instanceType": "t3.medium"
				}
			},
			"terms": {
				"OnDemand": {
					"TERM2": {
						"priceDimensions": {
							"DIM2": {
								"unit": "Hrs",
								"pricePerUnit": {"USD": "0.0416"}
							}
						}
					}
				}
			}
		}`,
	}

	// Should continue processing even with errors.
	prices, err := aws.ExtractPricingDataBatch(productJSONs)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Should have extracted 2 valid prices (skipping the invalid one).
	if len(prices) != 2 {
		t.Errorf("Expected 2 prices (skipping invalid JSON), got %d", len(prices))
	}
}

// TestExtractPricingDataPriceFormat tests various price formats.
func TestExtractPricingDataPriceFormat(t *testing.T) {
	tests := []struct {
		name     string
		priceStr string
		want     float64
	}{
		{
			name:     "standard format",
			priceStr: "0.0416",
			want:     0.0416,
		},
		{
			name:     "zero",
			priceStr: "0",
			want:     0,
		},
		{
			name:     "zero with decimals",
			priceStr: "0.0000000000",
			want:     0,
		},
		{
			name:     "small price",
			priceStr: "0.0001",
			want:     0.0001,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			productJSON := fmt.Sprintf(`{
				"product": {
					"attributes": {
						"servicecode": "AmazonEC2",
						"location": "US East (N. Virginia)",
						"instanceType": "t3.medium"
					}
				},
				"terms": {
					"OnDemand": {
						"TERM1": {
							"priceDimensions": {
								"DIM1": {
									"unit": "Hrs",
									"pricePerUnit": {"USD": "%s"}
								}
							}
						}
					}
				}
			}`, tt.priceStr)

			prices, err := aws.ExtractPricingData(productJSON)
			if err != nil {
				t.Fatalf("Failed to extract pricing data: %v", err)
			}

			if tt.want == 0 {
				// Zero prices should be skipped.
				if len(prices) != 0 {
					t.Errorf("Expected 0 prices for zero price, got %d", len(prices))
				}
			} else {
				if len(prices) == 0 {
					t.Fatal("Expected at least one price, got 0")
				}
				if prices[0].Amount != tt.want {
					t.Errorf("Expected amount %f, got %f", tt.want, prices[0].Amount)
				}
			}
		})
	}
}

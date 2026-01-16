package custom

import (
	"strings"
	"testing"
)

func TestCURImporter_ImportFromReader(t *testing.T) {
	tests := []struct {
		name     string
		csvData  string
		wantErr  bool
		validate func(*testing.T, *PricingFile)
	}{
		{
			name: "valid CUR with EC2 data",
			csvData: `identity/LineItemId,lineItem/ProductCode,lineItem/UsageType,pricing/unit,lineItem/UnblendedCost,lineItem/UsageAmount,product/region
12345,AmazonEC2,BoxUsage:t3.micro,Hrs,0.0104,1.0,us-east-1
12346,AmazonEC2,BoxUsage:t3.small,Hrs,0.0208,1.0,us-east-1
12347,AmazonRDS,InstanceUsage:db.t3.micro,Hrs,0.017,1.0,us-east-1`,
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
				if len(file.Overrides["aws"]["rds"]) != 1 {
					t.Fatalf("expected 1 rds override, got %d", len(file.Overrides["aws"]["rds"]))
				}
			},
		},
		{
			name: "missing required columns",
			csvData: `identity/LineItemId,lineItem/ProductCode
12345,AmazonEC2`,
			wantErr: true,
		},
		{
			name: "zero cost entries are skipped",
			csvData: `identity/LineItemId,lineItem/ProductCode,lineItem/UsageType,pricing/unit,lineItem/UnblendedCost,lineItem/UsageAmount,product/region
12345,AmazonEC2,BoxUsage:t3.micro,Hrs,0.0,1.0,us-east-1
12346,AmazonEC2,BoxUsage:t3.small,Hrs,0.0208,1.0,us-east-1`,
			wantErr: false,
			validate: func(t *testing.T, file *PricingFile) {
				if len(file.Overrides["aws"]["ec2"]) != 1 {
					t.Fatalf("expected 1 ec2 override (zero cost skipped), got %d", len(file.Overrides["aws"]["ec2"]))
				}
			},
		},
	}

	importer := NewCURImporter()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.csvData)
			file, err := importer.ImportFromReader(reader)
			if (err != nil) != tt.wantErr {
				t.Errorf("ImportFromReader() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.validate != nil {
				tt.validate(t, file)
			}
		})
	}
}

func TestCURImporter_normalizeServiceName(t *testing.T) {
	importer := NewCURImporter()

	tests := []struct {
		productCode string
		want        string
	}{
		{"AmazonEC2", "ec2"},
		{"AmazonRDS", "rds"},
		{"AmazonS3", "s3"},
		{"AmazonEBS", "ebs"},
		{"AWSLambda", "lambda"},
		{"UnknownService", "unknownservice"},
	}

	for _, tt := range tests {
		t.Run(tt.productCode, func(t *testing.T) {
			got := importer.normalizeServiceName(tt.productCode)
			if got != tt.want {
				t.Errorf("normalizeServiceName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCURImporter_extractSKUFromUsageType(t *testing.T) {
	importer := NewCURImporter()

	tests := []struct {
		usageType string
		service   string
		want      string
	}{
		{"BoxUsage:t3.micro", "ec2", "t3.micro"},
		{"BoxUsage:t3.small", "ec2", "t3.small"},
		{"InstanceUsage:db.t3.micro", "rds", "db.t3.micro"},
		{"DataTransfer-Out-Bytes", "s3", "datatransfer-out-bytes"},
		{"", "ec2", ""},
	}

	for _, tt := range tests {
		t.Run(tt.usageType, func(t *testing.T) {
			got := importer.extractSKUFromUsageType(tt.usageType, tt.service)
			if got != tt.want {
				t.Errorf("extractSKUFromUsageType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCURImporter_normalizeRegion(t *testing.T) {
	importer := NewCURImporter()

	tests := []struct {
		region string
		want   string
	}{
		{"us-east-1", "us-east-1"},
		{"us-east-1a", "us-east-1"},
		{"eu-west-1b", "eu-west-1"},
		{"ap-southeast-1", "ap-southeast-1"},
	}

	for _, tt := range tests {
		t.Run(tt.region, func(t *testing.T) {
			got := importer.normalizeRegion(tt.region)
			if got != tt.want {
				t.Errorf("normalizeRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

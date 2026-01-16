package custom

import (
	"strings"
	"testing"
)

func TestAzureBillingImporter_ImportFromCSVReader(t *testing.T) {
	tests := []struct {
		name     string
		csvData  string
		wantErr  bool
		validate func(*testing.T, *PricingFile)
	}{
		{
			name: "valid Azure billing CSV",
			csvData: `MeterId,MeterName,UnitOfMeasure,UnitPrice,ResourceLocation
abc123,Standard_D2s_v3 - Compute,1 Hour,0.096,eastus
def456,Standard_D4s_v3 - Compute,1 Hour,0.192,eastus
ghi789,Standard Storage - LRS,1 GB,0.0184,eastus`,
			wantErr: false,
			validate: func(t *testing.T, file *PricingFile) {
				if file.Overrides == nil {
					t.Fatal("overrides should not be nil")
				}
				if file.Overrides["azure"] == nil {
					t.Fatal("azure overrides should not be nil")
				}
				if len(file.Overrides["azure"]["virtual_machines"]) < 2 {
					t.Fatalf("expected at least 2 VM overrides, got %d", len(file.Overrides["azure"]["virtual_machines"]))
				}
			},
		},
		{
			name: "missing required columns",
			csvData: `MeterId,MeterName
abc123,Standard_D2s_v3`,
			wantErr: true,
		},
		{
			name: "zero price entries are skipped",
			csvData: `MeterId,MeterName,UnitOfMeasure,UnitPrice,ResourceLocation
abc123,Standard_D2s_v3,1 Hour,0.0,eastus
def456,Standard_D4s_v3,1 Hour,0.192,eastus`,
			wantErr: false,
			validate: func(t *testing.T, file *PricingFile) {
				if len(file.Overrides["azure"]["virtual_machines"]) != 1 {
					t.Fatalf("expected 1 VM override (zero price skipped), got %d", len(file.Overrides["azure"]["virtual_machines"]))
				}
			},
		},
	}

	importer := NewAzureBillingImporter()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.csvData)
			file, err := importer.ImportFromCSVReader(reader)
			if (err != nil) != tt.wantErr {
				t.Errorf("ImportFromCSVReader() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.validate != nil {
				tt.validate(t, file)
			}
		})
	}
}

func TestAzureBillingImporter_ImportFromJSONReader(t *testing.T) {
	tests := []struct {
		name     string
		jsonData string
		wantErr  bool
		validate func(*testing.T, *PricingFile)
	}{
		{
			name: "valid Azure billing JSON",
			jsonData: `[
				{
					"MeterId": "abc123",
					"MeterName": "Standard_D2s_v3 - Compute",
					"UnitOfMeasure": "1 Hour",
					"UnitPrice": 0.096,
					"ResourceLocation": "eastus"
				},
				{
					"MeterId": "def456",
					"MeterName": "Standard_D4s_v3 - Compute",
					"UnitOfMeasure": "1 Hour",
					"UnitPrice": 0.192,
					"ResourceLocation": "eastus"
				}
			]`,
			wantErr: false,
			validate: func(t *testing.T, file *PricingFile) {
				if file.Overrides == nil {
					t.Fatal("overrides should not be nil")
				}
				if file.Overrides["azure"] == nil {
					t.Fatal("azure overrides should not be nil")
				}
				if len(file.Overrides["azure"]["virtual_machines"]) < 2 {
					t.Fatalf("expected at least 2 VM overrides, got %d", len(file.Overrides["azure"]["virtual_machines"]))
				}
			},
		},
	}

	importer := NewAzureBillingImporter()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.jsonData)
			file, err := importer.ImportFromJSONReader(reader)
			if (err != nil) != tt.wantErr {
				t.Errorf("ImportFromJSONReader() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.validate != nil {
				tt.validate(t, file)
			}
		})
	}
}

func TestAzureBillingImporter_normalizeAzureService(t *testing.T) {
	importer := NewAzureBillingImporter()

	tests := []struct {
		meterName string
		meterID   string
		want      string
	}{
		{"Standard_D2s_v3 - Virtual Machine", "abc123", "virtual_machines"},
		{"Storage - LRS", "def456", "storage"},
		{"SQL Database", "ghi789", "sql_database"},
		{"Cosmos DB", "jkl012", "cosmos_db"},
		{"App Service", "mno345", "app_service"},
		{"", "unknown", "virtual_machines"},
	}

	for _, tt := range tests {
		t.Run(tt.meterName, func(t *testing.T) {
			got := importer.normalizeAzureService(tt.meterName, tt.meterID)
			if got != tt.want {
				t.Errorf("normalizeAzureService() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAzureBillingImporter_normalizeAzureRegion(t *testing.T) {
	importer := NewAzureBillingImporter()

	tests := []struct {
		region string
		want   string
	}{
		{"eastus", "eastus"},
		{"West US 2", "west us 2"},
		{"  EASTUS  ", "eastus"},
	}

	for _, tt := range tests {
		t.Run(tt.region, func(t *testing.T) {
			got := importer.normalizeAzureRegion(tt.region)
			if got != tt.want {
				t.Errorf("normalizeAzureRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

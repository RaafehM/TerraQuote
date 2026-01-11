package gcp

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewCloudSQLHandler(t *testing.T) {
	handler := NewCloudSQLHandler()

	if handler == nil {
		t.Fatal("NewCloudSQLHandler() returned nil")
	}

	if handler.ResourceType() != "google_sql_database_instance" {
		t.Errorf("ResourceType() = %v, want google_sql_database_instance", handler.ResourceType())
	}
}

func TestCloudSQLHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	// Insert test pricing data for Cloud SQL.
	testPrice := pricing.Price{
		Provider: "gcp",
		Service:  "sql",
		SKU:      "db-f1-micro",
		Region:   "us-central1",
		Amount:   0.007, // $0.007 per hour
		Unit:     "h",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewCloudSQLHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Cloud SQL with tier",
			resourceConfig: map[string]interface{}{
				"settings": map[string]interface{}{
					"tier": "db-f1-micro",
				},
				"region": "us-central1",
			},
			wantFound:      true,
			wantCost:       0.007 * 730, // Monthly cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Cloud SQL with database version and tier",
			resourceConfig: map[string]interface{}{
				"database_version": "POSTGRES_13",
				"settings": map[string]interface{}{
					"tier": "db-f1-micro",
				},
				"region": "us-central1",
			},
			wantFound:      false, // Will try POSTGRES-db-f1-micro but not found
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Cloud SQL without tier",
			resourceConfig: map[string]interface{}{
				"region": "us-central1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Cloud SQL with pricing not found",
			resourceConfig: map[string]interface{}{
				"settings": map[string]interface{}{
					"tier": "db-n1-standard-1",
				},
				"region": "us-central1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate == nil {
				t.Fatal("EstimateCost() returned nil")
			}

			if (estimate.Cost > 0) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", estimate.Cost > 0, tt.wantFound)
			}

			if tt.wantFound {
				// Allow small floating point differences.
				if estimate.Cost < tt.wantCost*0.99 || estimate.Cost > tt.wantCost*1.01 {
					t.Errorf("EstimateCost() Cost = %v, want approximately %v", estimate.Cost, tt.wantCost)
				}
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestCloudSQLHandler_extractTier(t *testing.T) {
	handler := NewCloudSQLHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "tier in settings",
			resourceConfig: map[string]interface{}{
				"settings": map[string]interface{}{
					"tier": "db-f1-micro",
				},
			},
			want: "db-f1-micro",
		},
		{
			name: "machine_type in settings",
			resourceConfig: map[string]interface{}{
				"settings": map[string]interface{}{
					"machine_type": "db-n1-standard-1",
				},
			},
			want: "db-n1-standard-1",
		},
		{
			name: "no settings",
			resourceConfig: map[string]interface{}{
				"region": "us-central1",
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractTier(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractTier() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCloudSQLHandler_extractDatabaseVersion(t *testing.T) {
	handler := NewCloudSQLHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "MySQL version",
			resourceConfig: map[string]interface{}{
				"database_version": "MYSQL_8_0",
			},
			want: "MYSQL",
		},
		{
			name: "PostgreSQL version",
			resourceConfig: map[string]interface{}{
				"database_version": "POSTGRES_13",
			},
			want: "POSTGRES",
		},
		{
			name: "SQL Server version",
			resourceConfig: map[string]interface{}{
				"database_version": "SQLSERVER_2019_STANDARD",
			},
			want: "SQLSERVER",
		},
		{
			name: "no database version",
			resourceConfig: map[string]interface{}{
				"region": "us-central1",
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractDatabaseVersion(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractDatabaseVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

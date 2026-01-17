//go:build unit
// +build unit

package pricing_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing/azure"
)

func TestServiceSyncConfig_Validation(t *testing.T) {
	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	_, err = client.SyncService(ctx, azure.ServiceSyncConfig{})
	if err == nil {
		t.Error("SyncService() error = nil, want error for missing service name")
	}
}

func TestSyncService_SinglePage(t *testing.T) {
	// Create a mock HTTP server.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := `{
			"BillingCurrency": "USD",
			"Items": [
				{
					"currencyCode": "USD",
					"retailPrice": 0.096,
					"armRegionName": "eastus",
					"serviceName": "Virtual Machines",
					"skuName": "D2s v3",
					"type": "Consumption"
				}
			],
			"NextPageLink": "",
			"Count": 1
		}`
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	prices, err := client.SyncService(ctx, azure.ServiceSyncConfig{
		ServiceName: "Virtual Machines",
		Region:      "eastus",
		Type:        "Consumption",
	})
	if err != nil {
		t.Fatalf("SyncService() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("SyncService() returned %d prices, want 1", len(prices))
	}

	if prices[0].Service != "vm" {
		t.Errorf("Price.Service = %v, want vm", prices[0].Service)
	}
}

func TestSyncService_Pagination(t *testing.T) {
	pageCount := 0
	var serverURL string
	// Create a mock HTTP server with pagination.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pageCount++
		var response string
		if pageCount == 1 {
			response = fmt.Sprintf(`{
				"BillingCurrency": "USD",
				"Items": [
					{
						"currencyCode": "USD",
						"retailPrice": 0.096,
						"armRegionName": "eastus",
						"serviceName": "Virtual Machines",
						"skuName": "D2s v3",
						"type": "Consumption"
					}
				],
				"NextPageLink": "%s?$skip=1",
				"Count": 2
			}`, serverURL)
		} else {
			response = `{
				"BillingCurrency": "USD",
				"Items": [
					{
						"currencyCode": "USD",
						"retailPrice": 0.192,
						"armRegionName": "eastus",
						"serviceName": "Virtual Machines",
						"skuName": "D4s v3",
						"type": "Consumption"
					}
				],
				"NextPageLink": "",
				"Count": 2
			}`
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	defer server.Close()
	serverURL = server.URL

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	prices, err := client.SyncService(ctx, azure.ServiceSyncConfig{
		ServiceName: "Virtual Machines",
		Type:        "Consumption",
	})
	if err != nil {
		t.Fatalf("SyncService() error = %v", err)
	}

	if len(prices) != 2 {
		t.Fatalf("SyncService() returned %d prices, want 2", len(prices))
	}

	if pageCount != 2 {
		t.Errorf("Expected 2 page requests, got %d", pageCount)
	}
}

func TestSyncService_HTTPError(t *testing.T) {
	// Create a mock HTTP server that returns an error.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	_, err = client.SyncService(ctx, azure.ServiceSyncConfig{
		ServiceName: "Virtual Machines",
		Type:        "Consumption",
	})
	if err == nil {
		t.Error("SyncService() error = nil, want error for HTTP error")
	}
}

func TestSyncVirtualMachines(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := `{
			"BillingCurrency": "USD",
			"Items": [
				{
					"currencyCode": "USD",
					"retailPrice": 0.096,
					"armRegionName": "eastus",
					"serviceName": "Virtual Machines",
					"skuName": "D2s v3",
					"type": "Consumption"
				}
			],
			"Count": 1
		}`
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	prices, err := client.SyncVirtualMachines(ctx, "eastus")
	if err != nil {
		t.Fatalf("SyncVirtualMachines() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("SyncVirtualMachines() returned %d prices, want 1", len(prices))
	}

	if prices[0].Service != "vm" {
		t.Errorf("Price.Service = %v, want vm", prices[0].Service)
	}
}

func TestSyncStorage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := `{
			"BillingCurrency": "USD",
			"Items": [
				{
					"currencyCode": "USD",
					"retailPrice": 0.018,
					"armRegionName": "westus2",
					"serviceName": "Storage",
					"skuName": "Standard LRS",
					"type": "Consumption"
				}
			],
			"Count": 1
		}`
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	prices, err := client.SyncStorage(ctx, "westus2")
	if err != nil {
		t.Fatalf("SyncStorage() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("SyncStorage() returned %d prices, want 1", len(prices))
	}

	if prices[0].Service != "storage" {
		t.Errorf("Price.Service = %v, want storage", prices[0].Service)
	}
}

func TestSyncSQL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := `{
			"BillingCurrency": "USD",
			"Items": [
				{
					"currencyCode": "USD",
					"retailPrice": 0.115,
					"armRegionName": "eastus",
					"serviceName": "SQL Database",
					"skuName": "Basic",
					"type": "Consumption"
				}
			],
			"Count": 1
		}`
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	prices, err := client.SyncSQL(ctx, "eastus")
	if err != nil {
		t.Fatalf("SyncSQL() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("SyncSQL() returned %d prices, want 1", len(prices))
	}

	if prices[0].Service != "sql" {
		t.Errorf("Price.Service = %v, want sql", prices[0].Service)
	}
}

func TestSyncCosmosDB(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := `{
			"BillingCurrency": "USD",
			"Items": [
				{
					"currencyCode": "USD",
					"retailPrice": 0.008,
					"armRegionName": "eastus",
					"serviceName": "Azure Cosmos DB",
					"skuName": "Standard",
					"type": "Consumption"
				}
			],
			"Count": 1
		}`
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	prices, err := client.SyncCosmosDB(ctx, "eastus")
	if err != nil {
		t.Fatalf("SyncCosmosDB() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("SyncCosmosDB() returned %d prices, want 1", len(prices))
	}

	if prices[0].Service != "cosmosdb" {
		t.Errorf("Price.Service = %v, want cosmosdb", prices[0].Service)
	}
}

func TestSyncAKS(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := `{
			"BillingCurrency": "USD",
			"Items": [
				{
					"currencyCode": "USD",
					"retailPrice": 0.10,
					"armRegionName": "eastus",
					"serviceName": "Azure Kubernetes Service",
					"skuName": "Standard",
					"type": "Consumption"
				}
			],
			"Count": 1
		}`
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	prices, err := client.SyncAKS(ctx, "eastus")
	if err != nil {
		t.Fatalf("SyncAKS() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("SyncAKS() returned %d prices, want 1", len(prices))
	}

	if prices[0].Service != "aks" {
		t.Errorf("Price.Service = %v, want aks", prices[0].Service)
	}
}

func TestSyncAppService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := `{
			"BillingCurrency": "USD",
			"Items": [
				{
					"currencyCode": "USD",
					"retailPrice": 0.013,
					"armRegionName": "eastus",
					"serviceName": "App Service",
					"skuName": "Basic",
					"type": "Consumption"
				}
			],
			"Count": 1
		}`
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	prices, err := client.SyncAppService(ctx, "eastus")
	if err != nil {
		t.Fatalf("SyncAppService() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("SyncAppService() returned %d prices, want 1", len(prices))
	}

	if prices[0].Service != "appservice" {
		t.Errorf("Price.Service = %v, want appservice", prices[0].Service)
	}
}

func TestSyncAllServices(t *testing.T) {
	serviceCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serviceCount++
		response := `{
			"BillingCurrency": "USD",
			"Items": [
				{
					"currencyCode": "USD",
					"retailPrice": 0.096,
					"armRegionName": "eastus",
					"serviceName": "Virtual Machines",
					"skuName": "D2s v3",
					"type": "Consumption"
				}
			],
			"Count": 1
		}`
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	prices, err := client.SyncAllServices(ctx, "eastus")
	if err != nil {
		t.Fatalf("SyncAllServices() error = %v", err)
	}

	// Should have called multiple services.
	if serviceCount < 1 {
		t.Errorf("Expected at least 1 service call, got %d", serviceCount)
	}

	// Should have prices from multiple services.
	if len(prices) < serviceCount {
		t.Errorf("Expected at least %d prices, got %d", serviceCount, len(prices))
	}
}

func TestSyncService_WithRegionFilter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify that the region filter is in the query.
		if !r.URL.Query().Has("$filter") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		filter := r.URL.Query().Get("$filter")
		if filter == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		response := `{
			"BillingCurrency": "USD",
			"Items": [
				{
					"currencyCode": "USD",
					"retailPrice": 0.096,
					"armRegionName": "eastus",
					"serviceName": "Virtual Machines",
					"skuName": "D2s v3",
					"type": "Consumption"
				}
			],
			"Count": 1
		}`
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(response))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := azure.NewClient(ctx, azure.Config{
		BaseURL: server.URL,
	})
	if err != nil {
		t.Fatalf("azure.NewClient() error = %v", err)
	}

	prices, err := client.SyncService(ctx, azure.ServiceSyncConfig{
		ServiceName: "Virtual Machines",
		Region:      "eastus",
		Type:        "Consumption",
	})
	if err != nil {
		t.Fatalf("SyncService() error = %v", err)
	}

	if len(prices) != 1 {
		t.Fatalf("SyncService() returned %d prices, want 1", len(prices))
	}
}

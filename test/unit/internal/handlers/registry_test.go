//go:build unit
// +build unit

package handlers_test

import (
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
)

func TestNewRegistry(t *testing.T) {
	registry := handlers.NewRegistry()

	if registry == nil {
		t.Fatal("NewRegistry() returned nil")
	}

	if registry.Count() != 0 {
		t.Errorf("NewRegistry() count = %v, want 0", registry.Count())
	}

	if len(registry.List()) != 0 {
		t.Errorf("NewRegistry() list length = %v, want 0", len(registry.List()))
	}
}

func TestRegistry_Register(t *testing.T) {
	registry := handlers.NewRegistry()

	handler := &mockHandler{
		BaseHandler: handlers.NewBaseHandler("aws_instance", []string{"instance_type", "region"}),
	}

	// Register handler.
	err := registry.Register(handler)
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	// Verify handler is registered.
	if registry.Count() != 1 {
		t.Errorf("Count() = %v, want 1", registry.Count())
	}

	// Retrieve handler.
	retrieved, ok := registry.Get("aws_instance")
	if !ok {
		t.Error("Get() returned false for registered handler")
	}

	if retrieved != handler {
		t.Error("Get() returned different handler instance")
	}

	if retrieved.ResourceType() != "aws_instance" {
		t.Errorf("Retrieved handler ResourceType() = %v, want aws_instance", retrieved.ResourceType())
	}
}

func TestRegistry_Register_ErrorCases(t *testing.T) {
	registry := handlers.NewRegistry()

	tests := []struct {
		name    string
		handler handlers.ResourceHandler
		wantErr bool
	}{
		{
			name:    "nil handler",
			handler: nil,
			wantErr: true,
		},
		{
			name: "empty resource type",
			handler: &mockHandler{
				BaseHandler: handlers.NewBaseHandler("", []string{}),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := registry.Register(tt.handler)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestRegistry_Register_Replace(t *testing.T) {
	registry := handlers.NewRegistry()

	handler1 := &mockHandler{
		BaseHandler: handlers.NewBaseHandler("aws_instance", []string{"instance_type"}),
	}

	handler2 := &mockHandler{
		BaseHandler: handlers.NewBaseHandler("aws_instance", []string{"instance_type", "region"}),
	}

	// Register first handler.
	if err := registry.Register(handler1); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	// Register second handler (should replace first).
	if err := registry.Register(handler2); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	// Verify only one handler is registered.
	if registry.Count() != 1 {
		t.Errorf("Count() = %v, want 1", registry.Count())
	}

	// Verify second handler is the one registered.
	retrieved, ok := registry.Get("aws_instance")
	if !ok {
		t.Fatal("Get() returned false")
	}

	if retrieved != handler2 {
		t.Error("Get() returned first handler instead of second")
	}
}

func TestRegistry_RegisterBatch(t *testing.T) {
	registry := handlers.NewRegistry()

	handlerList := []handlers.ResourceHandler{
		&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_instance", []string{"instance_type"})},
		&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_s3_bucket", []string{"region"})},
		&mockHandler{BaseHandler: handlers.NewBaseHandler("azurerm_virtual_machine", []string{"vm_size"})},
	}

	// Register all handlers.
	err := registry.RegisterBatch(handlerList)
	if err != nil {
		t.Fatalf("RegisterBatch() error = %v", err)
	}

	// Verify all handlers are registered.
	if registry.Count() != 3 {
		t.Errorf("Count() = %v, want 3", registry.Count())
	}

	// Verify each handler.
	for _, handler := range handlerList {
		retrieved, ok := registry.Get(handler.ResourceType())
		if !ok {
			t.Errorf("Get() returned false for %v", handler.ResourceType())
		}
		if retrieved != handler {
			t.Errorf("Get() returned different handler for %v", handler.ResourceType())
		}
	}
}

func TestRegistry_RegisterBatch_ErrorCases(t *testing.T) {
	registry := handlers.NewRegistry()

	tests := []struct {
		name        string
		handlerList []handlers.ResourceHandler
		wantErr     bool
	}{
		{
			name: "nil handler in batch",
			handlerList: []handlers.ResourceHandler{
				&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_instance", nil)},
				nil,
			},
			wantErr: true,
		},
		{
			name: "empty resource type in batch",
			handlerList: []handlers.ResourceHandler{
				&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_instance", nil)},
				&mockHandler{BaseHandler: handlers.NewBaseHandler("", nil)},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := registry.RegisterBatch(tt.handlerList)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
				// Verify no handlers were registered on error.
				if registry.Count() != 0 {
					t.Errorf("Count() = %v, want 0 (no handlers should be registered on error)", registry.Count())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestRegistry_GetWithFallback(t *testing.T) {
	registry := handlers.NewRegistry()

	// Register a default AWS handler.
	defaultHandler := &mockHandler{
		BaseHandler: handlers.NewBaseHandler("aws_default", nil),
	}
	if err := registry.Register(defaultHandler); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	tests := []struct {
		name         string
		resourceType string
		wantFound    bool
		wantHandler  handlers.ResourceHandler
	}{
		{
			name:         "exact match found",
			resourceType: "aws_default",
			wantFound:    true,
			wantHandler:  defaultHandler,
		},
		{
			name:         "fallback to provider default",
			resourceType: "aws_instance",
			wantFound:    true,
			wantHandler:  defaultHandler,
		},
		{
			name:         "no fallback available",
			resourceType: "azurerm_virtual_machine",
			wantFound:    false,
			wantHandler:  nil,
		},
		{
			name:         "invalid resource type format",
			resourceType: "invalid",
			wantFound:    false,
			wantHandler:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, found := registry.GetWithFallback(tt.resourceType)

			if found != tt.wantFound {
				t.Errorf("GetWithFallback() found = %v, want %v", found, tt.wantFound)
			}

			if found && handler != tt.wantHandler {
				t.Errorf("GetWithFallback() handler = %v, want %v", handler, tt.wantHandler)
			}
		})
	}
}

func TestRegistry_List(t *testing.T) {
	registry := handlers.NewRegistry()

	// Register multiple handlers.
	handlerList := []handlers.ResourceHandler{
		&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_instance", nil)},
		&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_s3_bucket", nil)},
		&mockHandler{BaseHandler: handlers.NewBaseHandler("azurerm_virtual_machine", nil)},
	}

	for _, handler := range handlerList {
		if err := registry.Register(handler); err != nil {
			t.Fatalf("Register() error = %v", err)
		}
	}

	list := registry.List()

	if len(list) != 3 {
		t.Errorf("List() length = %v, want 3", len(list))
	}

	// Verify all registered types are in the list.
	expectedTypes := map[string]bool{
		"aws_instance":            true,
		"aws_s3_bucket":           true,
		"azurerm_virtual_machine": true,
	}

	for _, resourceType := range list {
		if !expectedTypes[resourceType] {
			t.Errorf("List() contains unexpected type: %v", resourceType)
		}
		delete(expectedTypes, resourceType)
	}

	if len(expectedTypes) > 0 {
		t.Errorf("List() missing types: %v", expectedTypes)
	}
}

func TestRegistry_Count(t *testing.T) {
	registry := handlers.NewRegistry()

	if registry.Count() != 0 {
		t.Errorf("Count() = %v, want 0", registry.Count())
	}

	// Register handlers.
	handlerList := []handlers.ResourceHandler{
		&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_instance", nil)},
		&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_s3_bucket", nil)},
	}

	for i, handler := range handlerList {
		if err := registry.Register(handler); err != nil {
			t.Fatalf("Register() error = %v", err)
		}

		wantCount := i + 1
		if registry.Count() != wantCount {
			t.Errorf("Count() = %v, want %v", registry.Count(), wantCount)
		}
	}
}

func TestDefaultMetadata(t *testing.T) {
	meta := handlers.DefaultMetadata()

	if meta.Version == "" {
		t.Error("DefaultMetadata() Version should not be empty")
	}

	if meta.Description == "" {
		t.Error("DefaultMetadata() Description should not be empty")
	}

	if meta.CoverageInfo == "" {
		t.Error("DefaultMetadata() CoverageInfo should not be empty")
	}
}

func TestRegistry_RegisterWithMetadata(t *testing.T) {
	registry := handlers.NewRegistry()

	handler := &mockHandler{
		BaseHandler: handlers.NewBaseHandler("aws_instance", []string{"instance_type", "region"}),
	}

	customMetadata := handlers.HandlerMetadata{
		Version:      "2.0.0",
		Description:  "Custom EC2 handler",
		CoverageInfo: "Full EC2 instance cost estimation",
	}

	// Register handler with metadata.
	err := registry.RegisterWithMetadata(handler, customMetadata)
	if err != nil {
		t.Fatalf("RegisterWithMetadata() error = %v", err)
	}

	// Verify handler is registered.
	if registry.Count() != 1 {
		t.Errorf("Count() = %v, want 1", registry.Count())
	}

	// Verify metadata is stored.
	metadata, found := registry.GetMetadata("aws_instance")
	if !found {
		t.Error("GetMetadata() returned false for registered handler")
	}

	if metadata.Version != customMetadata.Version {
		t.Errorf("GetMetadata() Version = %v, want %v", metadata.Version, customMetadata.Version)
	}

	if metadata.Description != customMetadata.Description {
		t.Errorf("GetMetadata() Description = %v, want %v", metadata.Description, customMetadata.Description)
	}

	if metadata.CoverageInfo != customMetadata.CoverageInfo {
		t.Errorf("GetMetadata() CoverageInfo = %v, want %v", metadata.CoverageInfo, customMetadata.CoverageInfo)
	}
}

func TestRegistry_RegisterWithMetadata_ErrorCases(t *testing.T) {
	registry := handlers.NewRegistry()

	tests := []struct {
		name     string
		handler  handlers.ResourceHandler
		metadata handlers.HandlerMetadata
		wantErr  bool
	}{
		{
			name:     "nil handler",
			handler:  nil,
			metadata: handlers.DefaultMetadata(),
			wantErr:  true,
		},
		{
			name: "empty resource type",
			handler: &mockHandler{
				BaseHandler: handlers.NewBaseHandler("", []string{}),
			},
			metadata: handlers.DefaultMetadata(),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := registry.RegisterWithMetadata(tt.handler, tt.metadata)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestRegistry_Register_DefaultMetadata(t *testing.T) {
	registry := handlers.NewRegistry()

	handler := &mockHandler{
		BaseHandler: handlers.NewBaseHandler("aws_instance", []string{"instance_type"}),
	}

	// Register handler without explicit metadata (should use default).
	err := registry.Register(handler)
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	// Verify default metadata is stored.
	metadata, found := registry.GetMetadata("aws_instance")
	if !found {
		t.Error("GetMetadata() returned false for registered handler")
	}

	// Should have default metadata values.
	if metadata.Version == "" {
		t.Error("GetMetadata() Version should not be empty")
	}

	if metadata.Description == "" {
		t.Error("GetMetadata() Description should not be empty")
	}
}

func TestRegistry_GetMetadata_NotFound(t *testing.T) {
	registry := handlers.NewRegistry()

	// Try to get metadata for non-existent handler.
	metadata, found := registry.GetMetadata("nonexistent_resource")
	if found {
		t.Error("GetMetadata() should return false for non-existent handler")
	}

	// Should return default metadata.
	if metadata.Version == "" {
		t.Error("GetMetadata() should return default metadata with non-empty Version")
	}
}

func TestRegistry_RegisterBatchWithMetadata(t *testing.T) {
	registry := handlers.NewRegistry()

	handlerList := []handlers.ResourceHandler{
		&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_instance", nil)},
		&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_s3_bucket", nil)},
		&mockHandler{BaseHandler: handlers.NewBaseHandler("azurerm_virtual_machine", nil)},
	}

	metadataMap := map[string]handlers.HandlerMetadata{
		"aws_instance": {
			Version:      "2.0.0",
			Description:  "EC2 instance handler",
			CoverageInfo: "Full EC2 cost estimation",
		},
		"aws_s3_bucket": {
			Version:      "1.5.0",
			Description:  "S3 bucket handler",
			CoverageInfo: "Storage and request costs",
		},
		// azurerm_virtual_machine will use default metadata
	}

	// Register handlers with metadata.
	err := registry.RegisterBatchWithMetadata(handlerList, metadataMap)
	if err != nil {
		t.Fatalf("RegisterBatchWithMetadata() error = %v", err)
	}

	// Verify all handlers are registered.
	if registry.Count() != 3 {
		t.Errorf("Count() = %v, want 3", registry.Count())
	}

	// Verify metadata for aws_instance.
	meta, found := registry.GetMetadata("aws_instance")
	if !found {
		t.Fatal("GetMetadata() returned false for aws_instance")
	}
	if meta.Version != "2.0.0" {
		t.Errorf("GetMetadata() Version = %v, want 2.0.0", meta.Version)
	}

	// Verify metadata for aws_s3_bucket.
	meta, found = registry.GetMetadata("aws_s3_bucket")
	if !found {
		t.Fatal("GetMetadata() returned false for aws_s3_bucket")
	}
	if meta.Version != "1.5.0" {
		t.Errorf("GetMetadata() Version = %v, want 1.5.0", meta.Version)
	}

	// Verify default metadata for azurerm_virtual_machine.
	meta, found = registry.GetMetadata("azurerm_virtual_machine")
	if !found {
		t.Fatal("GetMetadata() returned false for azurerm_virtual_machine")
	}
	// Should have default version (1.0.0).
	if meta.Version != "1.0.0" {
		t.Errorf("GetMetadata() Version = %v, want 1.0.0 (default)", meta.Version)
	}
}

func TestRegistry_RegisterBatchWithMetadata_ErrorCases(t *testing.T) {
	registry := handlers.NewRegistry()

	tests := []struct {
		name        string
		handlerList []handlers.ResourceHandler
		metadataMap map[string]handlers.HandlerMetadata
		wantErr     bool
	}{
		{
			name: "nil handler in batch",
			handlerList: []handlers.ResourceHandler{
				&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_instance", nil)},
				nil,
			},
			metadataMap: map[string]handlers.HandlerMetadata{},
			wantErr:     true,
		},
		{
			name: "empty resource type in batch",
			handlerList: []handlers.ResourceHandler{
				&mockHandler{BaseHandler: handlers.NewBaseHandler("aws_instance", nil)},
				&mockHandler{BaseHandler: handlers.NewBaseHandler("", nil)},
			},
			metadataMap: map[string]handlers.HandlerMetadata{},
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := registry.RegisterBatchWithMetadata(tt.handlerList, tt.metadataMap)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
				// Verify no handlers were registered on error.
				if registry.Count() != 0 {
					t.Errorf("Count() = %v, want 0 (no handlers should be registered on error)", registry.Count())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

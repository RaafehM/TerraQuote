package handlers

import (
	"testing"
)

func TestNewRegistry(t *testing.T) {
	registry := NewRegistry()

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
	registry := NewRegistry()

	handler := &mockHandler{
		BaseHandler: NewBaseHandler("aws_instance", []string{"instance_type", "region"}),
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
	registry := NewRegistry()

	tests := []struct {
		name    string
		handler ResourceHandler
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
				BaseHandler: NewBaseHandler("", []string{}),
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
	registry := NewRegistry()

	handler1 := &mockHandler{
		BaseHandler: NewBaseHandler("aws_instance", []string{"instance_type"}),
	}

	handler2 := &mockHandler{
		BaseHandler: NewBaseHandler("aws_instance", []string{"instance_type", "region"}),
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
	registry := NewRegistry()

	handlers := []ResourceHandler{
		&mockHandler{BaseHandler: NewBaseHandler("aws_instance", []string{"instance_type"})},
		&mockHandler{BaseHandler: NewBaseHandler("aws_s3_bucket", []string{"region"})},
		&mockHandler{BaseHandler: NewBaseHandler("azurerm_virtual_machine", []string{"vm_size"})},
	}

	// Register all handlers.
	err := registry.RegisterBatch(handlers)
	if err != nil {
		t.Fatalf("RegisterBatch() error = %v", err)
	}

	// Verify all handlers are registered.
	if registry.Count() != 3 {
		t.Errorf("Count() = %v, want 3", registry.Count())
	}

	// Verify each handler.
	for _, handler := range handlers {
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
	registry := NewRegistry()

	tests := []struct {
		name     string
		handlers []ResourceHandler
		wantErr  bool
	}{
		{
			name: "nil handler in batch",
			handlers: []ResourceHandler{
				&mockHandler{BaseHandler: NewBaseHandler("aws_instance", nil)},
				nil,
			},
			wantErr: true,
		},
		{
			name: "empty resource type in batch",
			handlers: []ResourceHandler{
				&mockHandler{BaseHandler: NewBaseHandler("aws_instance", nil)},
				&mockHandler{BaseHandler: NewBaseHandler("", nil)},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := registry.RegisterBatch(tt.handlers)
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
	registry := NewRegistry()

	// Register a default AWS handler.
	defaultHandler := &mockHandler{
		BaseHandler: NewBaseHandler("aws_default", nil),
	}
	if err := registry.Register(defaultHandler); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	tests := []struct {
		name         string
		resourceType string
		wantFound    bool
		wantHandler  ResourceHandler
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
	registry := NewRegistry()

	// Register multiple handlers.
	handlers := []ResourceHandler{
		&mockHandler{BaseHandler: NewBaseHandler("aws_instance", nil)},
		&mockHandler{BaseHandler: NewBaseHandler("aws_s3_bucket", nil)},
		&mockHandler{BaseHandler: NewBaseHandler("azurerm_virtual_machine", nil)},
	}

	for _, handler := range handlers {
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
	registry := NewRegistry()

	if registry.Count() != 0 {
		t.Errorf("Count() = %v, want 0", registry.Count())
	}

	// Register handlers.
	handlers := []ResourceHandler{
		&mockHandler{BaseHandler: NewBaseHandler("aws_instance", nil)},
		&mockHandler{BaseHandler: NewBaseHandler("aws_s3_bucket", nil)},
	}

	for i, handler := range handlers {
		if err := registry.Register(handler); err != nil {
			t.Fatalf("Register() error = %v", err)
		}

		wantCount := i + 1
		if registry.Count() != wantCount {
			t.Errorf("Count() = %v, want %v", registry.Count(), wantCount)
		}
	}
}

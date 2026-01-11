package handlers

import (
	"fmt"
	"strings"
	"sync"
)

// Registry manages resource handlers for cost estimation.
// It provides thread-safe registration and lookup of handlers by resource type.
type Registry struct {
	// mu protects access to the handlers map for thread-safe concurrent operations.
	mu sync.RWMutex

	// handlers maps resource types to their handlers.
	// The key is the resource type (e.g., "aws_instance", "azurerm_virtual_machine").
	handlers map[string]ResourceHandler
}

// NewRegistry creates a new handler registry.
// The registry is initialized with an empty handlers map, ready for handler registration.
func NewRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]ResourceHandler),
	}
}

// Register registers a handler for a resource type.
// If a handler for the same resource type already exists, it will be replaced.
// This operation is thread-safe.
func (r *Registry) Register(handler ResourceHandler) error {
	if handler == nil {
		return fmt.Errorf("handler cannot be nil")
	}

	resourceType := handler.ResourceType()
	if resourceType == "" {
		return fmt.Errorf("handler resource type cannot be empty")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.handlers[resourceType] = handler
	return nil
}

// RegisterBatch registers multiple handlers at once.
// This is more efficient than calling Register individually for each handler.
// If any handler is invalid, the function returns an error and no handlers are registered.
func (r *Registry) RegisterBatch(handlers []ResourceHandler) error {
	// Validate all handlers first.
	for _, handler := range handlers {
		if handler == nil {
			return fmt.Errorf("handler cannot be nil")
		}
		if handler.ResourceType() == "" {
			return fmt.Errorf("handler resource type cannot be empty")
		}
	}

	// All handlers are valid, register them.
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, handler := range handlers {
		r.handlers[handler.ResourceType()] = handler
	}

	return nil
}

// Get retrieves a handler for the given resource type.
// Returns the handler and true if found, or nil and false if not found.
// This operation is thread-safe.
func (r *Registry) Get(resourceType string) (ResourceHandler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handler, ok := r.handlers[resourceType]
	return handler, ok
}

// GetWithFallback retrieves a handler for the given resource type, with provider fallback.
// If an exact match is not found, it tries to find a handler for the provider's default resource type.
// For example, if "aws_instance" is not found, it might try "aws_default" or similar.
//
// This is useful when a provider has a generic handler that can handle multiple resource types.
// The fallback logic is provider-specific and may vary.
func (r *Registry) GetWithFallback(resourceType string) (ResourceHandler, bool) {
	// First, try exact match.
	handler, ok := r.Get(resourceType)
	if ok {
		return handler, true
	}

	// Extract provider from resource type (format: "provider_resource")
	// For example: "aws_instance" -> provider: "aws"
	parts := strings.SplitN(resourceType, "_", 2)
	if len(parts) < 2 {
		return nil, false
	}

	provider := parts[0]

	// Try provider-specific fallback patterns.
	// This is a simple implementation - can be extended based on provider conventions.
	fallbackTypes := []string{
		fmt.Sprintf("%s_default", provider),
		fmt.Sprintf("%s_resource", provider),
	}

	for _, fallbackType := range fallbackTypes {
		if handler, ok := r.Get(fallbackType); ok {
			return handler, true
		}
	}

	return nil, false
}

// List returns all registered resource types.
// This is useful for debugging or displaying available handlers.
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	types := make([]string, 0, len(r.handlers))
	for resourceType := range r.handlers {
		types = append(types, resourceType)
	}

	return types
}

// Count returns the number of registered handlers.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.handlers)
}

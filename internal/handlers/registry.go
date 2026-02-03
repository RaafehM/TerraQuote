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

	// metadata maps resource types to their metadata.
	// The key is the resource type, matching the handlers map.
	metadata map[string]HandlerMetadata
}

// NewRegistry creates a new handler registry.
// The registry is initialized with an empty handlers map, ready for handler registration.
func NewRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]ResourceHandler),
		metadata: make(map[string]HandlerMetadata),
	}
}

// Register registers a handler for a resource type.
// If a handler for the same resource type already exists, it will be replaced.
// Default metadata will be used if no metadata is provided.
// This operation is thread-safe.
func (r *Registry) Register(handler ResourceHandler) error {
	return r.RegisterWithMetadata(handler, DefaultMetadata())
}

// RegisterWithMetadata registers a handler for a resource type with explicit metadata.
// If a handler for the same resource type already exists, it will be replaced.
// This operation is thread-safe.
func (r *Registry) RegisterWithMetadata(handler ResourceHandler, metadata HandlerMetadata) error {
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
	r.metadata[resourceType] = metadata
	return nil
}

// RegisterBatch registers multiple handlers at once.
// This is more efficient than calling Register individually for each handler.
// Default metadata will be used for each handler.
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
		resourceType := handler.ResourceType()
		r.handlers[resourceType] = handler
		r.metadata[resourceType] = DefaultMetadata()
	}

	return nil
}

// RegisterBatchWithMetadata registers multiple handlers at once with explicit metadata.
// The metadata map should have the same keys as the handlers (resource types).
// If a handler doesn't have metadata in the map, default metadata will be used.
// This is more efficient than calling RegisterWithMetadata individually for each handler.
// If any handler is invalid, the function returns an error and no handlers are registered.
func (r *Registry) RegisterBatchWithMetadata(handlers []ResourceHandler, metadataMap map[string]HandlerMetadata) error {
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
		resourceType := handler.ResourceType()
		r.handlers[resourceType] = handler

		// Use provided metadata or default.
		if meta, ok := metadataMap[resourceType]; ok {
			r.metadata[resourceType] = meta
		} else {
			r.metadata[resourceType] = DefaultMetadata()
		}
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

// resourceTypeAliases maps Terraform provider legacy/alias resource types to the
// canonical resource type that has a registered handler (e.g. aws_alb -> aws_lb).
var resourceTypeAliases = map[string]string{
	"aws_alb": "aws_lb", // Terraform AWS provider: aws_alb is alias for aws_lb (application)
}

// GetWithFallback retrieves a handler for the given resource type, with provider fallback.
// It first tries exact match, then known Terraform aliases (e.g. aws_alb -> aws_lb),
// then provider-specific fallback patterns.
func (r *Registry) GetWithFallback(resourceType string) (ResourceHandler, bool) {
	// First, try exact match.
	handler, ok := r.Get(resourceType)
	if ok {
		return handler, true
	}

	// Try known Terraform provider aliases (HCL often uses legacy names).
	if alias, hasAlias := resourceTypeAliases[resourceType]; hasAlias {
		if handler, ok := r.Get(alias); ok {
			return handler, true
		}
	}

	// Extract provider from resource type (format: "provider_resource")
	parts := strings.SplitN(resourceType, "_", 2)
	if len(parts) < 2 {
		return nil, false
	}

	provider := parts[0]

	// Try provider-specific fallback patterns.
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

// GetMetadata retrieves metadata for a handler by resource type.
// Returns the metadata and true if found, or default metadata and false if not found.
// This operation is thread-safe.
func (r *Registry) GetMetadata(resourceType string) (HandlerMetadata, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	metadata, ok := r.metadata[resourceType]
	if !ok {
		return DefaultMetadata(), false
	}

	return metadata, true
}

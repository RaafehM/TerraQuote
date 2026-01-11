// Package handlers provides resource handlers for cost estimation.
package handlers

// HandlerMetadata contains metadata about a resource handler.
// This includes version information, coverage details, and descriptions
// that can be used for reporting and extensibility.
type HandlerMetadata struct {
	// Version is the version of the handler implementation.
	// This can be used to track handler updates and compatibility.
	Version string

	// Description provides a human-readable description of what the handler does.
	Description string

	// CoverageInfo contains information about what aspects of the resource
	// are covered by this handler (e.g., "provisioned capacity only",
	// "includes usage-based costs").
	CoverageInfo string
}

// DefaultMetadata returns default metadata for a handler.
// This is used when no explicit metadata is provided during registration.
func DefaultMetadata() HandlerMetadata {
	return HandlerMetadata{
		Version:      "1.0.0",
		Description:  "Resource handler for cost estimation",
		CoverageInfo: "Basic cost estimation",
	}
}

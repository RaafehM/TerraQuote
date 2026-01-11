package parser

import (
	"fmt"
	"strings"
)

// ExtractResourceChanges extracts all resource changes from a parsed plan.
// It returns a slice of ResourceChange structs, one for each change in the plan.
func ExtractResourceChanges(plan *Plan) []ResourceChange {
	if plan == nil {
		return nil
	}
	return plan.ResourceChanges
}

// ParseResourceAddress parses a Terraform resource address and extracts the provider and resource type.
// Resource addresses are in the format: "provider_resource_type.name" or "module.path::provider_resource_type.name"
//
// Examples:
//   - "aws_instance.example" -> provider: "aws", resourceType: "aws_instance"
//   - "azurerm_virtual_machine.vm" -> provider: "azurerm", resourceType: "azurerm_virtual_machine"
//   - "module.vpc.aws_instance.web" -> provider: "aws", resourceType: "aws_instance"
func ParseResourceAddress(address string) (provider string, resourceType string, err error) {
	if address == "" {
		return "", "", fmt.Errorf("empty resource address")
	}

	// Handle module addresses (e.g., "module.vpc.aws_instance.web")
	// Extract the last resource part.
	parts := strings.Split(address, ".")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid resource address format: %s", address)
	}

	// Find the provider_resource_type part.
	// It's typically the second-to-last part before the resource name.
	// For "module.vpc.aws_instance.web", we want "aws_instance"
	var resourceTypePart string
	for i := len(parts) - 2; i >= 0; i-- {
		part := parts[i]
		// Check if this part looks like a resource type (contains underscore).
		if strings.Contains(part, "_") {
			resourceTypePart = part
			break
		}
	}

	if resourceTypePart == "" {
		return "", "", fmt.Errorf("could not extract resource type from address: %s", address)
	}

	// Extract provider from resource type.
	// Resource types are in format: "provider_resource_type"
	// e.g., "aws_instance" -> provider: "aws"
	// e.g., "azurerm_virtual_machine" -> provider: "azurerm"
	// e.g., "google_compute_instance" -> provider: "google"
	underscoreIndex := strings.Index(resourceTypePart, "_")
	if underscoreIndex == -1 {
		return "", "", fmt.Errorf("invalid resource type format (no underscore): %s", resourceTypePart)
	}

	provider = resourceTypePart[:underscoreIndex]
	resourceType = resourceTypePart

	return provider, resourceType, nil
}

// IsCreateAction returns true if the actions array contains a "create" action.
func IsCreateAction(actions []string) bool {
	for _, action := range actions {
		if action == "create" {
			return true
		}
	}
	return false
}

// IsUpdateAction returns true if the actions array contains an "update" action.
func IsUpdateAction(actions []string) bool {
	for _, action := range actions {
		if action == "update" {
			return true
		}
	}
	return false
}

// IsDeleteAction returns true if the actions array contains a "delete" action.
func IsDeleteAction(actions []string) bool {
	for _, action := range actions {
		if action == "delete" {
			return true
		}
	}
	return false
}

// IsReplaceAction returns true if the actions array contains both "create" and "delete" actions.
// This indicates a replace operation (destroy and recreate).
func IsReplaceAction(actions []string) bool {
	hasCreate := false
	hasDelete := false
	for _, action := range actions {
		if action == "create" {
			hasCreate = true
		}
		if action == "delete" {
			hasDelete = true
		}
	}
	return hasCreate && hasDelete
}

// IsNoOpAction returns true if the actions array contains only "no-op" or is empty.
func IsNoOpAction(actions []string) bool {
	if len(actions) == 0 {
		return true
	}
	for _, action := range actions {
		if action != "no-op" {
			return false
		}
	}
	return true
}

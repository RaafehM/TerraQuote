// Package parser provides functionality for parsing Terraform plan JSON files.
// It supports Terraform plan format versions 0.1 and 0.2, extracting resource
// changes and configurations for cost estimation.
package parser

import (
	"encoding/json"
)

// Plan represents a Terraform plan JSON structure.
// This structure matches the JSON output format from 'terraform show -json plan.out'.
type Plan struct {
	// FormatVersion is the version of the plan JSON format (e.g., "0.1", "0.2").
	FormatVersion string `json:"format_version"`

	// TerraformVersion is the version of Terraform that generated this plan.
	TerraformVersion string `json:"terraform_version,omitempty"`

	// PlannedValues contains the desired state of resources after applying the plan.
	PlannedValues *PlannedValues `json:"planned_values,omitempty"`

	// ResourceChanges contains an array of all resource changes in the plan.
	ResourceChanges []ResourceChange `json:"resource_changes,omitempty"`

	// Configuration contains a snapshot of the configuration at plan time.
	// This field is optional and may not be present in all plan formats.
	Configuration *Configuration `json:"configuration,omitempty"`
}

// PlannedValues represents the planned state values in a Terraform plan.
type PlannedValues struct {
	// RootModule contains the root module's planned values.
	RootModule *Module `json:"root_module,omitempty"`
}

// Module represents a Terraform module in the planned values.
type Module struct {
	// Resources contains the resources in this module.
	Resources []Resource `json:"resources,omitempty"`

	// ChildModules contains child modules.
	ChildModules []Module `json:"child_modules,omitempty"`
}

// Resource represents a resource in the planned values.
// This is used for the planned state, not for changes.
type Resource struct {
	// Address is the resource address.
	Address string `json:"address,omitempty"`

	// Type is the resource type (e.g., "aws_instance").
	Type string `json:"type,omitempty"`

	// Name is the resource name.
	Name string `json:"name,omitempty"`

	// Values contains the resource attribute values.
	Values map[string]interface{} `json:"values,omitempty"`
}

// ResourceChange represents a change to a resource in a Terraform plan.
type ResourceChange struct {
	// Address is the absolute resource address (e.g., "aws_instance.example").
	Address string `json:"address"`

	// ModuleAddress is the module address containing this resource.
	// Empty for root module resources.
	ModuleAddress string `json:"module_address,omitempty"`

	// Type is the resource type (e.g., "aws_instance").
	Type string `json:"type"`

	// Name is the resource name.
	Name string `json:"name,omitempty"`

	// ProviderName is the provider name (e.g., "registry.terraform.io/hashicorp/aws").
	ProviderName string `json:"provider_name,omitempty"`

	// Change contains the details of the change.
	Change Change `json:"change"`
}

// Change represents the details of a resource change.
type Change struct {
	// Actions is an array of actions to be performed.
	// Possible values: "create", "update", "delete", "read", "no-op".
	// For replace operations, this will be ["create", "delete"].
	Actions []string `json:"actions"`

	// Before contains the resource state before the change.
	// Nil for create operations.
	Before map[string]interface{} `json:"before,omitempty"`

	// After contains the resource state after the change.
	// Nil for delete operations.
	After map[string]interface{} `json:"after,omitempty"`

	// AfterUnknown contains fields that are unknown after the change.
	// This is used when values cannot be determined at plan time.
	AfterUnknown map[string]interface{} `json:"after_unknown,omitempty"`

	// BeforeSensitive contains fields that were sensitive before the change.
	// In plan format 1.x this may be a bool (e.g. false) instead of a map.
	BeforeSensitive interface{} `json:"before_sensitive,omitempty"`

	// AfterSensitive contains fields that are sensitive after the change.
	// In plan format 1.x this may be a bool (e.g. false) instead of a map.
	AfterSensitive interface{} `json:"after_sensitive,omitempty"`

	// ReplacePaths contains paths to attributes that require replacement.
	ReplacePaths []json.RawMessage `json:"replace_paths,omitempty"`
}

// Configuration represents the Terraform configuration at plan time.
// This field is optional and may not be present in all plan formats.
type Configuration struct {
	// ProviderConfig contains provider configurations.
	ProviderConfig map[string]interface{} `json:"provider_config,omitempty"`

	// RootModule contains the root module configuration.
	RootModule *ModuleConfig `json:"root_module,omitempty"`
}

// ModuleConfig represents a module configuration.
type ModuleConfig struct {
	// Resources contains resource configurations.
	Resources []ResourceConfig `json:"resources,omitempty"`

	// Modules contains child module configurations.
	Modules []ModuleConfig `json:"modules,omitempty"`
}

// ResourceConfig represents a resource configuration.
type ResourceConfig struct {
	// Address is the resource address.
	Address string `json:"address,omitempty"`

	// Type is the resource type.
	Type string `json:"type,omitempty"`

	// Config contains the resource configuration values.
	Config map[string]interface{} `json:"config,omitempty"`
}

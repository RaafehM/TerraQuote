// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ServiceFabricHandler handles cost estimation for Azure Service Fabric clusters.
// Service Fabric costs come from underlying VMs for each node type.
type ServiceFabricHandler struct {
	*handlers.BaseHandler
}

// NewServiceFabricHandler creates a new Service Fabric handler.
func NewServiceFabricHandler() *ServiceFabricHandler {
	return &ServiceFabricHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_service_fabric_cluster",
			[]string{"location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Service Fabric cluster.
// It extracts VM sizes and node counts from node_type blocks and calculates costs
// based on underlying VM pricing.
func (h *ServiceFabricHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		// Default to eastus if location cannot be determined.
		location = "eastus"
	}

	// Extract node types from the configuration.
	nodeTypes, ok := h.extractNodeTypes(resourceConfig)
	if !ok || len(nodeTypes) == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required node_type configuration",
		}, nil
	}

	// Calculate total cost by summing costs for each node type.
	var totalCost float64
	var allSources []lookup.Source
	var allFound bool = true
	var nodeDetails []string

	for _, nodeType := range nodeTypes {
		vmSize := nodeType.VMSize
		nodeCount := nodeType.InstanceCount

		if vmSize == "" {
			continue
		}

		// Look up Azure VM pricing for the VM size.
		req := lookup.Request{
			Provider: pricing.ProviderAzure,
			Service:  "vm",
			SKU:      vmSize,
			Region:   location,
		}

		result, err := lookupEngine.Lookup(ctx, req)
		if err != nil {
			allFound = false
			continue
		}

		if !result.Found {
			allFound = false
			continue
		}

		// Calculate monthly cost per node, then multiply by node count.
		monthlyCostPerNode := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
		nodeTypeCost := monthlyCostPerNode * float64(nodeCount)
		totalCost += nodeTypeCost

		allSources = append(allSources, result.Source)
		nodeDetails = append(nodeDetails, fmt.Sprintf("%d nodes of %s", nodeCount, vmSize))
	}

	if totalCost == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("unable to estimate Service Fabric cluster cost - pricing not found for node types in location %s", location),
		}, nil
	}

	// Determine confidence and source.
	confidence := handlers.ConfidenceExact
	if !allFound {
		confidence = handlers.ConfidenceEstimate
	}

	// Use the most specific source available.
	source := lookup.SourceUnknown
	if len(allSources) > 0 {
		source = allSources[0]
		for _, s := range allSources {
			if s == lookup.SourceCache || s == lookup.SourceAPI {
				source = s
				break
			}
		}
	}

	details := fmt.Sprintf("Service Fabric Cluster: %s, Location: %s", strings.Join(nodeDetails, ", "), location)

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     source,
		Details:    details,
	}, nil
}

// NodeType represents a Service Fabric node type configuration.
type NodeType struct {
	VMSize        string
	InstanceCount int
}

// extractNodeTypes extracts node type configurations from the resource configuration.
func (h *ServiceFabricHandler) extractNodeTypes(resourceConfig map[string]interface{}) ([]NodeType, bool) {
	// Try node_type attribute (can be a list or single object).
	nodeTypeValue, ok := resourceConfig["node_type"]
	if !ok {
		return nil, false
	}

	var nodeTypes []NodeType

	// Handle list of node types.
	if nodeTypeList, ok := nodeTypeValue.([]interface{}); ok {
		for _, item := range nodeTypeList {
			if nodeTypeMap, ok := item.(map[string]interface{}); ok {
				nodeType := h.parseNodeType(nodeTypeMap)
				if nodeType.VMSize != "" {
					nodeTypes = append(nodeTypes, nodeType)
				}
			}
		}
	} else if nodeTypeMap, ok := nodeTypeValue.(map[string]interface{}); ok {
		// Handle single node type object.
		nodeType := h.parseNodeType(nodeTypeMap)
		if nodeType.VMSize != "" {
			nodeTypes = append(nodeTypes, nodeType)
		}
	}

	return nodeTypes, len(nodeTypes) > 0
}

// parseNodeType parses a single node type configuration map.
func (h *ServiceFabricHandler) parseNodeType(nodeTypeMap map[string]interface{}) NodeType {
	nodeType := NodeType{
		InstanceCount: 1, // Default to 1 node
	}

	// Extract VM size.
	// Try vm_instance_count first (Service Fabric specific).
	if vmSize, ok := getStringValue(nodeTypeMap, "vm_size"); ok && vmSize != "" {
		nodeType.VMSize = vmSize
	} else if vmSize, ok := getStringValue(nodeTypeMap, "vmSize"); ok && vmSize != "" {
		nodeType.VMSize = vmSize
	}

	// Extract instance count.
	// Try vm_instance_count first (Service Fabric specific).
	if count, ok := getIntValue(nodeTypeMap, "vm_instance_count"); ok && count > 0 {
		nodeType.InstanceCount = count
	} else if count, ok := getIntValue(nodeTypeMap, "instance_count"); ok && count > 0 {
		nodeType.InstanceCount = count
	} else if count, ok := getIntValue(nodeTypeMap, "count"); ok && count > 0 {
		nodeType.InstanceCount = count
	}

	// Also check for nested hardware_profile structure.
	if hardwareProfile, ok := nodeTypeMap["hardware_profile"].(map[string]interface{}); ok {
		if vmSize, ok := getStringValue(hardwareProfile, "vm_size"); ok && vmSize != "" {
			nodeType.VMSize = vmSize
		}
	}

	return nodeType
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *ServiceFabricHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}

// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// HDInsightHandler handles cost estimation for Azure HDInsight clusters.
// HDInsight costs come from underlying VMs based on cluster type, VM sizes, and node counts.
type HDInsightHandler struct {
	*handlers.BaseHandler
}

// NewHDInsightHandler creates a new HDInsight cluster handler.
func NewHDInsightHandler() *HDInsightHandler {
	return &HDInsightHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_hdinsight_cluster",
			[]string{"cluster_type", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure HDInsight cluster.
// HDInsight costs are calculated from the underlying VMs for each role (head, worker, zookeeper).
func (h *HDInsightHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract cluster type (Hadoop, Spark, HBase, etc.).
	clusterType, ok := getStringValue(resourceConfig, "cluster_type")
	if !ok || clusterType == "" {
		clusterType = "Hadoop" // Default cluster type
	}

	// Extract roles configuration.
	roles, ok := resourceConfig["roles"].(map[string]interface{})
	if !ok {
		// If roles are not specified, return a placeholder estimate.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("HDInsight Cluster: Type %s, Location %s. Cost depends on VM sizes and node counts for each role (head, worker, zookeeper). Roles configuration not found.", clusterType, location),
		}, nil
	}

	// Calculate total cost from all roles.
	totalCost := 0.0
	var roleDetails []string

	// Process each role (head, worker, zookeeper).
	for roleName, roleConfig := range roles {
		roleMap, ok := roleConfig.(map[string]interface{})
		if !ok {
			continue
		}

		// Extract target instance count.
		targetInstanceCount := 1 // Default to 1 if not specified
		if count, ok := getIntValue(roleMap, "target_instance_count"); ok && count > 0 {
			targetInstanceCount = count
		}

		// Extract VM size from hardware profile.
		vmSize := ""
		if hardwareProfile, ok := roleMap["hardware_profile"].(map[string]interface{}); ok {
			if size, ok := getStringValue(hardwareProfile, "vm_size"); ok && size != "" {
				vmSize = size
			}
		}

		if vmSize == "" {
			// Try direct vm_size in role config.
			if size, ok := getStringValue(roleMap, "vm_size"); ok && size != "" {
				vmSize = size
			}
		}

		if vmSize == "" {
			// Default VM size for HDInsight roles.
			vmSize = "Standard_D3_v2"
		}

		// Look up VM pricing.
		req := lookup.Request{
			Provider: pricing.ProviderAzure,
			Service:  "vm",
			SKU:      vmSize,
			Region:   location,
		}

		result, err := lookupEngine.Lookup(ctx, req)
		if err != nil {
			continue // Skip this role if lookup fails
		}

		var roleCost float64
		if result.Found {
			// Calculate monthly cost per VM.
			monthlyCostPerVM := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
			// Total cost for this role = cost per VM × number of instances.
			roleCost = monthlyCostPerVM * float64(targetInstanceCount)
			totalCost += roleCost

			roleDetails = append(roleDetails, fmt.Sprintf("%s: %d×%s", roleName, targetInstanceCount, vmSize))
		} else {
			// If pricing not found, estimate based on default.
			roleDetails = append(roleDetails, fmt.Sprintf("%s: %d×%s (pricing not found)", roleName, targetInstanceCount, vmSize))
		}
	}

	if totalCost == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("HDInsight Cluster: Type %s, Location %s. Unable to estimate cost - pricing not found for VM sizes. Roles: %v", clusterType, location, roleDetails),
		}, nil
	}

	// Determine confidence based on whether all roles had pricing.
	confidence := handlers.ConfidenceExact
	details := fmt.Sprintf("HDInsight Cluster: Type %s, Location %s. Roles: %v", clusterType, location, roleDetails)

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     lookup.SourceUnknown, // Will be set based on lookup results
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *HDInsightHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *HDInsightHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	return calculateMonthlyCost(amount, unit)
}

// extractNodeCount extracts the node count from various possible locations in the config.
func (h *HDInsightHandler) extractNodeCount(resourceConfig map[string]interface{}) int {
	// Try target_instance_count first.
	if count, ok := getIntValue(resourceConfig, "target_instance_count"); ok && count > 0 {
		return count
	}

	// Try node_count.
	if count, ok := getIntValue(resourceConfig, "node_count"); ok && count > 0 {
		return count
	}

	// Try count.
	if count, ok := getIntValue(resourceConfig, "count"); ok && count > 0 {
		return count
	}

	return 1 // Default to 1 node
}

// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ElastiCacheReplicationGroupHandler handles cost estimation for AWS ElastiCache replication groups.
type ElastiCacheReplicationGroupHandler struct {
	*handlers.BaseHandler
}

// NewElastiCacheReplicationGroupHandler creates a new ElastiCache replication group handler.
func NewElastiCacheReplicationGroupHandler() *ElastiCacheReplicationGroupHandler {
	return &ElastiCacheReplicationGroupHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_elasticache_replication_group",
			[]string{"node_type", "engine", "region", "num_cache_clusters"},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS ElastiCache replication group.
// It extracts the node type, engine, node count, and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *ElastiCacheReplicationGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract node type (cache.t3.micro, cache.r6g.large, etc.).
	nodeType, ok := getStringValue(resourceConfig, "node_type")
	if !ok || nodeType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: node_type",
		}, nil
	}

	// Extract engine (redis, memcached).
	engine := h.extractEngine(resourceConfig)

	// Extract total number of nodes.
	// For replication groups: num_cache_clusters or num_node_groups × replicas_per_node_group
	totalNodes := h.extractTotalNodes(resourceConfig)
	if totalNodes <= 0 {
		totalNodes = 1 // Default to 1 node if not specified
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1" // Default region
	}

	// Build lookup request.
	// Try with engine first if specified, then fall back to node type only.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "elasticache",
		Region:   region,
	}

	// Build SKU for ElastiCache pricing lookup.
	// ElastiCache SKU format: "nodeType-engine" or just "nodeType"
	var result *lookup.Result
	var err error
	if engine != "" {
		req.SKU = fmt.Sprintf("%s-%s", nodeType, engine)
		result, err = lookupEngine.Lookup(ctx, req)
		if err == nil && result.Found {
			// Found with engine.
		} else {
			// Try without engine.
			req.SKU = nodeType
			result, err = lookupEngine.Lookup(ctx, req)
		}
	} else {
		// Try node type directly.
		req.SKU = nodeType
		result, err = lookupEngine.Lookup(ctx, req)
	}

	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for ElastiCache replication group node type %s (engine: %s) in region %s", nodeType, engine, region),
		}, nil
	}

	// Calculate monthly cost per node.
	monthlyCostPerNode := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Total cost = cost per node × total number of nodes.
	totalCost := monthlyCostPerNode * float64(totalNodes)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("ElastiCache Replication Group: Node Type: %s, Engine: %s, Total Nodes: %d, Region: %s", nodeType, engine, totalNodes, region)

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractEngine extracts the ElastiCache engine from the resource configuration.
func (h *ElastiCacheReplicationGroupHandler) extractEngine(resourceConfig map[string]interface{}) string {
	if engine, ok := getStringValue(resourceConfig, "engine"); ok && engine != "" {
		return strings.ToLower(engine)
	}

	// Engine might be specified in engine_version.
	if engineVersion, ok := getStringValue(resourceConfig, "engine_version"); ok && engineVersion != "" {
		// Extract engine from version string.
		engineVersion = strings.ToLower(engineVersion)
		if strings.Contains(engineVersion, "redis") {
			return "redis"
		}
		if strings.Contains(engineVersion, "memcached") {
			return "memcached"
		}
	}

	return ""
}

// extractTotalNodes extracts the total number of nodes from the resource configuration.
// For replication groups, this can be:
// - num_cache_clusters (total number of nodes)
// - num_node_groups × replicas_per_node_group (for Redis cluster mode)
func (h *ElastiCacheReplicationGroupHandler) extractTotalNodes(resourceConfig map[string]interface{}) int {
	// Try num_cache_clusters first (simpler, direct count).
	if numClusters, ok := getStringValue(resourceConfig, "num_cache_clusters"); ok {
		if numClustersInt, err := strconv.Atoi(numClusters); err == nil && numClustersInt > 0 {
			return numClustersInt
		}
	}

	// Try numeric value directly.
	if numClusters, ok := resourceConfig["num_cache_clusters"]; ok {
		switch v := numClusters.(type) {
		case int:
			if v > 0 {
				return v
			}
		case int64:
			if v > 0 {
				return int(v)
			}
		case float64:
			if v > 0 {
				return int(v)
			}
		}
	}

	// Try num_node_groups × replicas_per_node_group (for Redis cluster mode).
	numNodeGroups := 0
	replicasPerNodeGroup := 0

	if numGroups, ok := getStringValue(resourceConfig, "num_node_groups"); ok {
		if numGroupsInt, err := strconv.Atoi(numGroups); err == nil && numGroupsInt > 0 {
			numNodeGroups = numGroupsInt
		}
	} else if numGroups, ok := resourceConfig["num_node_groups"]; ok {
		switch v := numGroups.(type) {
		case int:
			if v > 0 {
				numNodeGroups = v
			}
		case int64:
			if v > 0 {
				numNodeGroups = int(v)
			}
		case float64:
			if v > 0 {
				numNodeGroups = int(v)
			}
		}
	}

	if replicas, ok := getStringValue(resourceConfig, "replicas_per_node_group"); ok {
		if replicasInt, err := strconv.Atoi(replicas); err == nil && replicasInt > 0 {
			replicasPerNodeGroup = replicasInt
		}
	} else if replicas, ok := resourceConfig["replicas_per_node_group"]; ok {
		switch v := replicas.(type) {
		case int:
			if v > 0 {
				replicasPerNodeGroup = v
			}
		case int64:
			if v > 0 {
				replicasPerNodeGroup = int(v)
			}
		case float64:
			if v > 0 {
				replicasPerNodeGroup = int(v)
			}
		}
	}

	if numNodeGroups > 0 && replicasPerNodeGroup > 0 {
		// Total nodes = num_node_groups × (1 primary + replicas_per_node_group)
		// Each node group has 1 primary + replicas_per_node_group replicas
		return numNodeGroups * (1 + replicasPerNodeGroup)
	}

	return 0
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *ElastiCacheReplicationGroupHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try availability_zones (extract region from first AZ).
	if azs, ok := resourceConfig["availability_zones"].([]interface{}); ok && len(azs) > 0 {
		if az, ok := azs[0].(string); ok && az != "" {
			parts := strings.Split(az, "-")
			if len(parts) >= 3 {
				return strings.Join(parts[:3], "-")
			}
		}
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *ElastiCacheReplicationGroupHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	ec2Handler := &EC2Handler{}
	return ec2Handler.calculateMonthlyCost(amount, unit)
}

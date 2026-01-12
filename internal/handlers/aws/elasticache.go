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

// ElastiCacheHandler handles cost estimation for AWS ElastiCache clusters.
type ElastiCacheHandler struct {
	*handlers.BaseHandler
}

// NewElastiCacheHandler creates a new ElastiCache handler.
func NewElastiCacheHandler() *ElastiCacheHandler {
	return &ElastiCacheHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_elasticache_cluster",
			[]string{"node_type", "engine", "region"},
			[]string{"data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS ElastiCache cluster.
// It extracts the node type, engine, node count, and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *ElastiCacheHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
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

	// Extract number of cache nodes.
	numCacheNodes := h.extractNumCacheNodes(resourceConfig)
	if numCacheNodes <= 0 {
		numCacheNodes = 1 // Default to 1 node if not specified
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
			Details:    fmt.Sprintf("pricing not found for ElastiCache node type %s (engine: %s) in region %s", nodeType, engine, region),
		}, nil
	}

	// Calculate monthly cost per node.
	monthlyCostPerNode := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Total cost = cost per node × number of nodes.
	totalCost := monthlyCostPerNode * float64(numCacheNodes)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("ElastiCache Cluster: Node Type: %s, Engine: %s, Node Count: %d, Region: %s", nodeType, engine, numCacheNodes, region)

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractEngine extracts the ElastiCache engine from the resource configuration.
func (h *ElastiCacheHandler) extractEngine(resourceConfig map[string]interface{}) string {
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

// extractNumCacheNodes extracts the number of cache nodes from the resource configuration.
func (h *ElastiCacheHandler) extractNumCacheNodes(resourceConfig map[string]interface{}) int {
	// Try num_cache_nodes attribute.
	if numNodes, ok := getStringValue(resourceConfig, "num_cache_nodes"); ok {
		if numNodesInt, err := strconv.Atoi(numNodes); err == nil && numNodesInt > 0 {
			return numNodesInt
		}
	}

	// Try numeric value directly.
	if numNodes, ok := resourceConfig["num_cache_nodes"]; ok {
		switch v := numNodes.(type) {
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

	return 0
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *ElastiCacheHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try availability_zones (extract region from first AZ).
	if azs, ok := resourceConfig["availability_zones"].([]interface{}); ok && len(azs) > 0 {
		if az, ok := azs[0].(string); ok && az != "" {
			az = strings.TrimSpace(az)
			// Extract region from availability zone (e.g., "us-east-1a" -> "us-east-1").
			lastDash := strings.LastIndex(az, "-")
			if lastDash > 0 {
				for i := lastDash + 1; i < len(az); i++ {
					if az[i] < '0' || az[i] > '9' {
						return az[:i]
					}
				}
				// No letter found, return the full string up to last dash + number.
				parts := strings.Split(az, "-")
				if len(parts) >= 3 {
					return strings.Join(parts[:3], "-")
				}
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
func (h *ElastiCacheHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	ec2Handler := &EC2Handler{}
	return ec2Handler.calculateMonthlyCost(amount, unit)
}

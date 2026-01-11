# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-database.md`

## Overview

This plan covers implementation of AWS Database Resources handlers for cost estimation. This is part of a larger implementation plan split by resource category.

## Context

AWS has the largest number of resources to support. Resources are categorized by their primary function to enable parallel development and logical grouping. Each handler must:

- Extract required attributes from Terraform plan JSON
- Look up pricing from the pricing engine
- Calculate monthly costs (fixed + usage-based)
- Return estimates with appropriate confidence levels
- Support usage-based cost modeling where applicable

## Dependencies

- **Requires:** Core estimation framework (US-1.1), Pricing data sync (US-5.1), Usage-based cost modeling (US-1.4)
- **Blocks:** None (can be developed incrementally)
- **Can parallel with:** Azure and GCP handler implementations

## Cost Calculation Approaches

### Fixed Cost Resources

- **Instance-based:** EC2, RDS, ElastiCache - Calculate: (instance_price × hours_per_month)
- **Storage-based:** EBS, S3, EFS - Calculate: (storage_gb × price_per_gb_month)
- **Service-based:** EKS cluster, NAT Gateway - Calculate: (service_hourly_rate × hours_per_month)

### Usage-Based Resources

- **Request-based:** Lambda, API Gateway, SQS - Requires usage profile with request counts
- **Data transfer:** CloudFront, NAT Gateway - Requires usage profile with data transfer GB
- **Storage operations:** S3, EFS - Requires usage profile with operation counts

### Hybrid Resources

- **Load Balancers:** Fixed hourly cost + LCU/data transfer usage costs
- **Databases:** Instance cost + storage cost + backup cost (if applicable)


## Implementation Phase

### Phase 3: Database Resources (High Priority)

#### Task 3.1: RDS Cluster Handler

- [ ] Create `internal/handlers/aws/rds_cluster.go`
- [ ] Extract engine, instance class, and region
- [ ] **Cost Calculation:**
  - Extract `engine` (aurora, aurora-mysql, aurora-postgresql)
  - Extract `engine_version`
  - Extract `instance_class` from cluster instances
  - Lookup RDS pricing: service="rds", SKU=instance_class, engine-specific
  - Calculate: (instance_price × instance_count) × hours_per_month
  - Add storage costs if applicable
- [ ] **Usage Keys:** `engine`, `instance_class`, `region`
- [ ] **Write Tests:** Unit tests for RDS cluster
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document RDS cluster pricing

#### Task 3.2: RDS Cluster Instance Handler

- [ ] Create `internal/handlers/aws/rds_cluster_instance.go`
- [ ] Extract instance class, engine, and region
- [ ] **Cost Calculation:** Similar to RDS instance but for cluster
- [ ] **Write Tests:** Unit tests for cluster instance
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document cluster instance pricing

#### Task 3.3: DynamoDB Global Table Handler

- [ ] Create `internal/handlers/aws/dynamodb_global_table.go`
- [ ] Extract replication regions
- [ ] **Cost Calculation:**
  - Extract `replica` blocks to get regions
  - Calculate base table cost + replication costs
  - Replication adds ~20% cost per additional region
- [ ] **Usage Keys:** `region`, `replica_regions`
- [ ] **Write Tests:** Unit tests for global table
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document global table replication costs

#### Task 3.4: ElastiCache Cluster Handler

- [ ] Create `internal/handlers/aws/elasticache.go`
- [ ] Extract node type, engine, and region
- [ ] **Cost Calculation:**
  - Extract `node_type` (cache.t3.micro, cache.r6g.large, etc.)
  - Extract `engine` (redis, memcached)
  - Extract `num_cache_nodes`
  - Lookup ElastiCache pricing: service="elasticache", SKU=node_type
  - Calculate: (node_price × num_nodes) × hours_per_month
- [ ] **Usage Keys:** `node_type`, `engine`, `region`
- [ ] **Write Tests:** Unit tests for ElastiCache
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document ElastiCache pricing

#### Task 3.5: ElastiCache Replication Group Handler

- [ ] Create `internal/handlers/aws/elasticache_replication_group.go`
- [ ] Extract node type, engine, node count, and replication
- [ ] **Cost Calculation:**
  - Similar to ElastiCache cluster
  - Extract `num_cache_clusters` or `num_node_groups` × `replicas_per_node_group`
  - Calculate: (node_price × total_nodes) × hours_per_month
- [ ] **Usage Keys:** `node_type`, `engine`, `region`, `num_cache_clusters`
- [ ] **Write Tests:** Unit tests for replication group
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document replication group pricing

#### Task 3.6: Redshift Cluster Handler

- [ ] Create `internal/handlers/aws/redshift.go`
- [ ] Extract node type, node count, and region
- [ ] **Cost Calculation:**
  - Extract `node_type` (dc2.large, ra3.xlplus, etc.)
  - Extract `number_of_nodes`
  - Lookup Redshift pricing: service="redshift", SKU=node_type
  - Calculate: (node_price × number_of_nodes) × hours_per_month
  - Add storage costs for managed storage (ra3 nodes)
- [ ] **Usage Keys:** `node_type`, `region`, `number_of_nodes`
- [ ] **Usage Cost Keys:** `storage_gb` (for ra3 nodes)
- [ ] **Write Tests:** Unit tests for Redshift
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Redshift pricing model

#### Task 3.7: DocumentDB Cluster Handler

- [ ] Create `internal/handlers/aws/docdb.go`
- [ ] Extract instance class and region
- [ ] **Cost Calculation:**
  - Extract `instance_class` from cluster instances
  - Extract `engine_version`
  - Lookup DocumentDB pricing: service="docdb", SKU=instance_class
  - Calculate: (instance_price × instance_count) × hours_per_month
- [ ] **Usage Keys:** `instance_class`, `region`
- [ ] **Write Tests:** Unit tests for DocumentDB
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document DocumentDB pricing

#### Task 3.8: DocumentDB Cluster Instance Handler

- [ ] Create `internal/handlers/aws/docdb_instance.go`
- [ ] Extract instance class and region
- [ ] **Cost Calculation:** Similar to DocumentDB cluster
- [ ] **Write Tests:** Unit tests for DocumentDB instance
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document DocumentDB instance pricing

#### Task 3.9: Neptune Cluster Handler

- [ ] Create `internal/handlers/aws/neptune.go`
- [ ] Extract instance class and region
- [ ] **Cost Calculation:**
  - Extract `instance_class` from cluster instances
  - Extract `engine_version`
  - Lookup Neptune pricing: service="neptune", SKU=instance_class
  - Calculate: (instance_price × instance_count) × hours_per_month
- [ ] **Usage Keys:** `instance_class`, `region`
- [ ] **Write Tests:** Unit tests for Neptune
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Neptune pricing

#### Task 3.10: Neptune Cluster Instance Handler

- [ ] Create `internal/handlers/aws/neptune_instance.go`
- [ ] Extract instance class and region
- [ ] **Cost Calculation:** Similar to Neptune cluster
- [ ] **Write Tests:** Unit tests for Neptune instance
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Neptune instance pricing

#### Task 3.11: OpenSearch Domain Handler

- [ ] Create `internal/handlers/aws/opensearch.go`
- [ ] Extract instance type, instance count, and storage
- [ ] **Cost Calculation:**
  - Extract `cluster_config.instance_type` and `cluster_config.instance_count`
  - Extract `ebs_options.volume_type` and `ebs_options.volume_size`
  - Lookup OpenSearch pricing: service="opensearch", SKU=instance_type
  - Calculate: (instance_price × instance_count) × hours_per_month + (storage_gb × storage_price)
- [ ] **Usage Keys:** `instance_type`, `instance_count`, `region`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for OpenSearch
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document OpenSearch pricing model

**Phase 3 Implementation Notes:**

- All database resources follow similar pattern: instance_price × instance_count × hours
- Cluster resources need to aggregate costs from multiple instances
- Storage costs are separate for some databases (Redshift ra3, OpenSearch)
- Global tables and replication groups add replication costs


## Success Criteria

- [ ] All tasks in this phase completed with handlers implemented
- [ ] All unit tests passing (minimum 80% coverage)
- [ ] All handlers registered in `cmd/terraquote/estimate.go` and `cmd/terraquote/check.go`
- [ ] All exported functions/types have godoc comments
- [ ] Documentation updated (code, plans, guides)
- [ ] Cost calculation approaches documented for each resource type
- [ ] Usage cost keys properly defined for usage-based resources
## Files to Create/Modify

### New Handler Files

- `internal/handlers/aws/docdb.go` and `*_test.go`
- `internal/handlers/aws/docdb_instance.go` and `*_test.go`
- `internal/handlers/aws/dynamodb_global_table.go` and `*_test.go`
- `internal/handlers/aws/elasticache.go` and `*_test.go`
- `internal/handlers/aws/elasticache_replication_group.go` and `*_test.go`
- `internal/handlers/aws/neptune.go` and `*_test.go`
- `internal/handlers/aws/neptune_instance.go` and `*_test.go`
- `internal/handlers/aws/opensearch.go` and `*_test.go`
- `internal/handlers/aws/rds_cluster.go` and `*_test.go`
- `internal/handlers/aws/rds_cluster_instance.go` and `*_test.go`
- `internal/handlers/aws/redshift.go` and `*_test.go`

### Modified Files

- `cmd/terraquote/estimate.go` - Register new handlers
- `cmd/terraquote/check.go` - Register new handlers
- `cmd/terraquote-action/main.go` - Register new handlers

## Related

- Other AWS Resource Handler Plans: See `docs/context/plans/resource-handlers/aws/` for other categories
- [Free Resources Handler Plan](../common/plan-free-resources-handlers.md)
- Handler Development Guide: `docs/guides/development/handlers.md`
- Coding Style Guide: `docs/guides/coding-style.md`

---

**Last Updated:** 2025-01-11  
**Status:** Not Started

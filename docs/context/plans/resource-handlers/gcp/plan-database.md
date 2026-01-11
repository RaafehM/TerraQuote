# GCP Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/gcp/plan-database.md`

## Overview

This plan covers implementation of GCP Database Resources handlers for cost estimation. This is part of a larger implementation plan split by resource category.

## Context

GCP resources are managed through the Google Cloud Resource Manager API. GCP pricing is typically structured around:
- Machine type-based pricing for compute
- Per-second billing (with minimum 1-minute charges)
- Sustained use discounts (automatic discounts for long-running instances)
- Committed use discounts (prepaid discounts)
- Pay-per-GB for storage
- Pay-per-operation for many services

Each handler must:
- Extract required attributes from Terraform plan JSON
- Look up pricing from the pricing engine (GCP Cloud Billing Catalog API - requires service account credentials)
- Calculate monthly costs (fixed + usage-based)
- Return estimates with appropriate confidence levels
- Support usage-based cost modeling where applicable

## Dependencies

- **Requires:** Core estimation framework (US-1.1), Pricing data sync (US-5.1), Usage-based cost modeling (US-1.4)
- **Blocks:** None (can be developed incrementally)
- **Can parallel with:** AWS and Azure handler implementations

## Cost Calculation Approaches

### Fixed Cost Resources
- **Machine-based:** Compute Engine, GKE nodes - Calculate: (machine_type_price × hours_per_month)
- **Storage-based:** Cloud Storage, Persistent Disks - Calculate: (storage_gb × price_per_gb_month)
- **Instance-based:** Cloud SQL, Bigtable - Calculate: (instance_price × hours_per_month)

### Usage-Based Resources
- **Request-based:** Cloud Functions, Cloud Run, API Gateway - Requires usage profile with request counts
- **Data transfer:** Cloud CDN, Load Balancers - Requires usage profile with data transfer GB
- **Query-based:** BigQuery, Firestore - Requires usage profile with query/operation counts

### Hybrid Resources
- **Databases:** Instance cost + storage cost + backup cost
- **Container Services:** Base service cost + compute costs from underlying VMs


## Implementation Phase

### Phase 3: Database Resources (High Priority)

#### Task 3.1: SQL Database Handler
- [ ] Create `internal/handlers/gcp/sql_database.go` or extend cloudsql.go
- [ ] Extract database instance reference
- [ ] **Cost Calculation:**
  - Database is included with Cloud SQL instance (no additional cost)
  - Return $0 with note about instance costs
- [ ] **Usage Keys:** `instance`, `region`
- [ ] **Write Tests:** Unit tests for SQL Database
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that database has no additional cost

#### Task 3.2: Spanner Instance Handler
- [ ] Create `internal/handlers/gcp/spanner.go`
- [ ] Extract config, node count, and region
- [ ] **Cost Calculation:**
  - Extract `config` (regional vs multi-regional)
  - Extract `num_nodes`
  - Extract `region` or determine from config
  - Lookup Spanner pricing: service="Cloud Spanner", SKU=config, region=region
  - Calculate: (node_price × num_nodes × hours_per_month) + (storage_gb × storage_price)
- [ ] **Usage Keys:** `config`, `num_nodes`, `region`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for Spanner Instance
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Spanner pricing model

#### Task 3.3: Spanner Database Handler
- [ ] Create `internal/handlers/gcp/spanner_database.go` or extend spanner.go
- [ ] Extract instance reference
- [ ] **Cost Calculation:**
  - Storage costs come from instance
  - Return estimate noting instance dependency
- [ ] **Usage Keys:** `instance`, `region`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for Spanner Database
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Spanner Database pricing

#### Task 3.4: Firestore Database Handler
- [ ] Create `internal/handlers/gcp/firestore.go`
- [ ] Extract location ID and database mode
- [ ] **Cost Calculation:**
  - Extract `location_id`
  - Extract `database_type` (FIRESTORE_NATIVE, DATASTORE_MODE)
  - Lookup Firestore pricing: service="Cloud Firestore", SKU=database_type, location=location_id
  - Calculate: (operations × operation_price) + (storage_gb × storage_price)
  - Note: Most Firestore costs are usage-based
- [ ] **Usage Keys:** `location_id`, `database_type`
- [ ] **Usage Cost Keys:** `operations`, `storage_gb`
- [ ] **Write Tests:** Unit tests for Firestore
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Firestore pricing model

#### Task 3.5: Datastore Index Handler
- [ ] Create `internal/handlers/gcp/datastore_index.go` or extend firestore.go
- [ ] Extract project and location
- [ ] **Cost Calculation:**
  - Lookup Datastore pricing: service="Cloud Datastore", SKU="Index", location=location
  - Calculate: indexes × price_per_index_month
- [ ] **Usage Keys:** `project`, `location`
- [ ] **Usage Cost Keys:** `indexes`
- [ ] **Write Tests:** Unit tests for Datastore Index
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Datastore Index pricing

#### Task 3.6: Bigtable Instance Handler
- [ ] Create `internal/handlers/gcp/bigtable.go`
- [ ] Extract instance type, cluster configuration, and location
- [ ] **Cost Calculation:**
  - Extract `instance_type` (PRODUCTION, DEVELOPMENT)
  - Extract `cluster[].num_nodes` and `cluster[].zone`
  - Extract `cluster[].storage_type` (SSD, HDD)
  - Lookup Bigtable pricing: service="Cloud Bigtable", SKU=instance_type, region=region
  - Calculate: (node_price × total_nodes × hours_per_month) + (storage_gb × storage_price)
- [ ] **Usage Keys:** `instance_type`, `location`
- [ ] **Usage Cost Keys:** `nodes`, `storage_gb`
- [ ] **Write Tests:** Unit tests for Bigtable Instance
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Bigtable pricing model

#### Task 3.7: Bigtable Table Handler
- [ ] Create `internal/handlers/gcp/bigtable_table.go` or extend bigtable.go
- [ ] Extract instance reference
- [ ] **Cost Calculation:**
  - Storage costs come from instance
  - Return estimate noting instance dependency
- [ ] **Usage Keys:** `instance_name`, `location`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for Bigtable Table
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Bigtable Table pricing

#### Task 3.8: Redis Instance Handler
- [ ] Create `internal/handlers/gcp/redis.go`
- [ ] Extract tier, memory size, and region
- [ ] **Cost Calculation:**
  - Extract `tier` (BASIC, STANDARD_HA)
  - Extract `memory_size_gb`
  - Extract `region`
  - Lookup Redis pricing: service="Cloud Memorystore for Redis", SKU=tier, region=region
  - Calculate: (instance_price × hours_per_month) + (memory_gb × memory_price)
- [ ] **Usage Keys:** `tier`, `memory_size_gb`, `region`
- [ ] **Write Tests:** Unit tests for Redis Instance
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Redis pricing model

**Phase 3 Implementation Notes:**
- Cloud SQL already implemented
- Spanner uses node-based pricing + storage
- Firestore/Datastore are primarily usage-based (operations + storage)
- Bigtable uses node-based pricing + storage
- Redis uses tier-based pricing with memory size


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

- `internal/handlers/gcp/bigtable.go` and `*_test.go`
- `internal/handlers/gcp/bigtable_table.go` and `*_test.go`
- `internal/handlers/gcp/datastore_index.go` and `*_test.go`
- `internal/handlers/gcp/firestore.go` and `*_test.go`
- `internal/handlers/gcp/redis.go` and `*_test.go`
- `internal/handlers/gcp/spanner.go` and `*_test.go`
- `internal/handlers/gcp/spanner_database.go` and `*_test.go`
- `internal/handlers/gcp/sql_database.go` and `*_test.go`

### Modified Files

- `cmd/terraquote/estimate.go` - Register new handlers
- `cmd/terraquote/check.go` - Register new handlers
- `cmd/terraquote-action/main.go` - Register new handlers

## Related

- Other GCP Resource Handler Plans: See `docs/context/plans/resource-handlers/gcp/` for other categories
- [Free Resources Handler Plan](../common/plan-free-resources-handlers.md)
- Handler Development Guide: `docs/guides/development/handlers.md`
- Coding Style Guide: `docs/guides/coding-style.md`

---

**Last Updated:** 2025-01-11  
**Status:** Not Started

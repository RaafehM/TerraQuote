# GCP Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/gcp/plan-analytics-big-data.md`

## Overview

This plan covers implementation of GCP Analytics & Big Data handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 6: Analytics & Big Data (Medium Priority)

#### Task 6.1: BigQuery Dataset Handler
- [ ] Create `internal/handlers/gcp/bigquery_dataset.go` or extend bigquery.go
- [ ] Extract location
- [ ] **Cost Calculation:**
  - Extract `location`
  - Lookup BigQuery pricing: service="BigQuery", SKU="Storage", location=location
  - Calculate: storage_gb × price_per_gb_month
  - Note: Query costs are usage-based
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `storage_gb`, `queries_tb`
- [ ] **Write Tests:** Unit tests for BigQuery Dataset
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document BigQuery Dataset pricing

#### Task 6.2: BigQuery Table Handler
- [ ] Create `internal/handlers/gcp/bigquery_table.go` or extend bigquery.go
- [ ] Extract dataset reference and location
- [ ] **Cost Calculation:**
  - Extract `dataset_id` and `location`
  - Lookup BigQuery pricing: service="BigQuery", SKU="Storage" and "Query", location=location
  - Calculate: (storage_gb × storage_price) + (queries_tb × query_price)
  - First 10 GB storage/month and 1 TB queries/month are free
- [ ] **Usage Keys:** `dataset_id`, `location`
- [ ] **Usage Cost Keys:** `storage_gb`, `queries_tb`
- [ ] **Write Tests:** Unit tests for BigQuery Table
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document BigQuery Table pricing

#### Task 6.3: BigQuery Job Handler
- [ ] Create `internal/handlers/gcp/bigquery_job.go` or extend bigquery.go
- [ ] Extract project and location
- [ ] **Cost Calculation:**
  - Extract `project_id` and `location`
  - Lookup BigQuery pricing: service="BigQuery", SKU="Query", location=location
  - Calculate: data_scanned_tb × price_per_tb
  - First 1 TB scanned/month is free
- [ ] **Usage Keys:** `project_id`, `location`
- [ ] **Usage Cost Keys:** `data_scanned_tb`
- [ ] **Write Tests:** Unit tests for BigQuery Job
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document BigQuery Job pricing

#### Task 6.4: BigQuery Dataset IAM Binding Handler
- [ ] Create `internal/handlers/gcp/bigquery_iam.go` or extend bigquery.go
- [ ] **Cost Calculation:** No direct cost (IAM binding)
- [ ] **Write Tests:** Unit tests for BigQuery IAM
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that IAM binding has no cost

#### Task 6.5: Dataflow Job Handler
- [ ] Create `internal/handlers/gcp/dataflow.go`
- [ ] Extract region and template
- [ ] **Cost Calculation:**
  - Extract `region`
  - Extract `template_gcs_path` to determine job type
  - Lookup Dataflow pricing: service="Dataflow", SKU="Worker Hour", region=region
  - Calculate: worker_hours × price_per_worker_hour
  - Note: Actual cost depends on job execution (usage-based)
- [ ] **Usage Keys:** `region`, `template_gcs_path`
- [ ] **Usage Cost Keys:** `worker_hours`
- [ ] **Write Tests:** Unit tests for Dataflow
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Dataflow pricing

#### Task 6.6: Dataproc Cluster Handler
- [ ] Create `internal/handlers/gcp/dataproc.go`
- [ ] Extract cluster configuration, VM sizes, and region
- [ ] **Cost Calculation:**
  - Extract `cluster_config.master_config.machine_type` and `master_config.num_instances`
  - Extract `cluster_config.worker_config.machine_type` and `worker_config.num_instances`
  - Extract `cluster_config.secondary_worker_config` if present
  - Extract `region`
  - Calculate: Sum of (vm_price × instance_count) for master + workers + secondary workers × hours_per_month
- [ ] **Usage Keys:** `region`, `cluster_config`
- [ ] **Write Tests:** Unit tests for Dataproc
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Dataproc pricing

#### Task 6.7: Dataproc Job Handler
- [ ] Create `internal/handlers/gcp/dataproc_job.go` or extend dataproc.go
- [ ] Extract cluster reference
- [ ] **Cost Calculation:**
  - Costs come from cluster (VMs)
  - Return estimate noting cluster dependency
- [ ] **Usage Keys:** `region`
- [ ] **Write Tests:** Unit tests for Dataproc Job
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that job cost depends on cluster

#### Task 6.8: Bigtable Cluster Handler
- [ ] Create `internal/handlers/gcp/bigtable_cluster.go` or extend bigtable.go
- [ ] Extract instance reference, zone, and node count
- [ ] **Cost Calculation:**
  - Extract `instance_id`, `zone`, and `num_nodes`
  - Extract `storage_type` (SSD, HDD)
  - Extract `region` from zone
  - Lookup Bigtable pricing: service="Cloud Bigtable", SKU=storage_type, region=region
  - Calculate: (node_price × num_nodes × hours_per_month) + (storage_gb × storage_price)
- [ ] **Usage Keys:** `instance_id`, `zone`, `num_nodes`
- [ ] **Usage Cost Keys:** `nodes`, `storage_gb`
- [ ] **Write Tests:** Unit tests for Bigtable Cluster
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Bigtable Cluster pricing

**Phase 6 Implementation Notes:**
- BigQuery has storage + query costs (both usage-based)
- Dataflow is primarily usage-based (per-worker-hour)
- Dataproc costs come from underlying VMs
- Bigtable uses node-based pricing + storage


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

- `internal/handlers/gcp/bigquery_dataset.go` and `*_test.go`
- `internal/handlers/gcp/bigquery_iam.go` and `*_test.go`
- `internal/handlers/gcp/bigquery_job.go` and `*_test.go`
- `internal/handlers/gcp/bigquery_table.go` and `*_test.go`
- `internal/handlers/gcp/bigtable_cluster.go` and `*_test.go`
- `internal/handlers/gcp/dataflow.go` and `*_test.go`
- `internal/handlers/gcp/dataproc.go` and `*_test.go`
- `internal/handlers/gcp/dataproc_job.go` and `*_test.go`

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

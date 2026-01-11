# Azure Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/azure/plan-analytics-big-data.md`

## Overview

This plan covers implementation of AZURE Analytics & Big Data handlers for cost estimation. This is part of a larger implementation plan split by resource category.

## Context

Azure resources are managed through the Azure Resource Manager (ARM) API. Azure pricing is typically structured around:
- Service tiers (Basic, Standard, Premium)
- vCore/DTU-based pricing for databases
- Consumption-based pricing for serverless services
- Pay-per-GB for storage
- Pay-per-operation for many services

Each handler must:
- Extract required attributes from Terraform plan JSON
- Look up pricing from the pricing engine (Azure Retail Prices API - public, no credentials needed)
- Calculate monthly costs (fixed + usage-based)
- Return estimates with appropriate confidence levels
- Support usage-based cost modeling where applicable

## Dependencies

- **Requires:** Core estimation framework (US-1.1), Pricing data sync (US-5.1), Usage-based cost modeling (US-1.4)
- **Blocks:** None (can be developed incrementally)
- **Can parallel with:** AWS and GCP handler implementations

## Cost Calculation Approaches

### Fixed Cost Resources
- **VM-based:** Virtual Machines, VM Scale Sets - Calculate: (vm_size_price × hours_per_month)
- **Storage-based:** Storage Accounts, Managed Disks - Calculate: (storage_gb × price_per_gb_month)
- **Service-tier-based:** App Service Plans, SQL Databases - Calculate: (tier_monthly_price)

### Usage-Based Resources
- **Request-based:** Functions, Logic Apps, Event Grid - Requires usage profile with request/execution counts
- **Data transfer:** CDN, Load Balancers - Requires usage profile with data transfer GB
- **Storage operations:** Storage Accounts - Requires usage profile with operation counts

### Hybrid Resources
- **Databases:** Instance cost (DTU/vCore) + storage cost + backup cost
- **Container Services:** Base service cost + compute costs from underlying VMs


## Implementation Phase

### Phase 7: Analytics & Big Data (Medium Priority)

#### Task 7.1: Data Factory Handler
- [ ] Create `internal/handlers/azure/data_factory.go`
- [ ] Extract location
- [ ] **Cost Calculation:**
  - Lookup Data Factory pricing: service="Data Factory", SKU="Activity"
  - Calculate: activity_runs × price_per_activity
  - Note: Most costs are usage-based
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `activity_runs`
- [ ] **Write Tests:** Unit tests for Data Factory
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Data Factory pricing

#### Task 7.2: Databricks Workspace Handler
- [ ] Create `internal/handlers/azure/databricks.go`
- [ ] Extract SKU and location
- [ ] **Cost Calculation:**
  - Extract `sku` (standard, premium)
  - Extract `location`
  - Lookup Databricks pricing: service="Azure Databricks", SKU=sku, location=location
  - Calculate: dbus × price_per_dbu
  - Note: DBU (Databricks Unit) pricing is complex and usage-based
- [ ] **Usage Keys:** `sku`, `location`
- [ ] **Usage Cost Keys:** `dbus`
- [ ] **Write Tests:** Unit tests for Databricks
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Databricks DBU pricing model

#### Task 7.3: Synapse Workspace Handler
- [ ] Create `internal/handlers/azure/synapse.go`
- [ ] Extract location
- [ ] **Cost Calculation:**
  - Lookup Synapse pricing: service="Azure Synapse Analytics", SKU based on compute type
  - Calculate: (compute_hours × compute_price) + (storage_gb × storage_price)
  - Note: Complex pricing with dedicated SQL pools, serverless SQL, Spark pools
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `compute_hours`, `storage_gb`
- [ ] **Write Tests:** Unit tests for Synapse
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Synapse pricing model

#### Task 7.4: HDInsight Cluster Handler
- [ ] Create `internal/handlers/azure/hdinsight.go`
- [ ] Extract cluster type, VM sizes, and node counts
- [ ] **Cost Calculation:**
  - Extract `cluster_type` (Hadoop, Spark, HBase, etc.)
  - Extract `roles[].target_instance_count` and `roles[].hardware_profile.vm_size`
  - Extract `location`
  - Calculate: Sum of (vm_price × node_count) for each role × hours_per_month
- [ ] **Usage Keys:** `cluster_type`, `location`
- [ ] **Write Tests:** Unit tests for HDInsight
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document HDInsight pricing

#### Task 7.5: Stream Analytics Job Handler
- [ ] Create `internal/handlers/azure/stream_analytics.go`
- [ ] Extract streaming units and location
- [ ] **Cost Calculation:**
  - Extract `streaming_units` or `compatibility_level`
  - Extract `location`
  - Lookup Stream Analytics pricing: service="Stream Analytics", SKU="Streaming Unit", location=location
  - Calculate: streaming_units × su_price × hours_per_month
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `streaming_units`
- [ ] **Write Tests:** Unit tests for Stream Analytics
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Stream Analytics pricing

**Phase 7 Implementation Notes:**
- Data Factory is primarily usage-based (per-activity-run)
- Databricks uses DBU (Databricks Unit) pricing - complex and usage-based
- Synapse has multiple compute types with different pricing
- HDInsight costs come from underlying VMs
- Stream Analytics uses streaming units pricing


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

- `internal/handlers/azure/data_factory.go` and `*_test.go`
- `internal/handlers/azure/databricks.go` and `*_test.go`
- `internal/handlers/azure/hdinsight.go` and `*_test.go`
- `internal/handlers/azure/stream_analytics.go` and `*_test.go`
- `internal/handlers/azure/synapse.go` and `*_test.go`

### Modified Files

- `cmd/terraquote/estimate.go` - Register new handlers
- `cmd/terraquote/check.go` - Register new handlers
- `cmd/terraquote-action/main.go` - Register new handlers

## Related

- Other AZURE Resource Handler Plans: See `docs/context/plans/resource-handlers/azure/` for other categories
- [Free Resources Handler Plan](../common/plan-free-resources-handlers.md)
- Handler Development Guide: `docs/guides/development/handlers.md`
- Coding Style Guide: `docs/guides/coding-style.md`

---

**Last Updated:** 2025-01-11  
**Status:** Not Started

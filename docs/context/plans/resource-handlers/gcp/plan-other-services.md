# GCP Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/gcp/plan-other-services.md`

## Overview

This plan covers implementation of GCP Other Services handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 11: Other Services (Lower Priority)

#### Task 11.1: Cloud IoT Registry Handler
- [ ] Create `internal/handlers/gcp/cloud_iot.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup Cloud IoT pricing: service="Cloud IoT Core", SKU="Device" and "Message", region=region
  - Calculate: (devices × device_price) + (messages × message_price)
  - Note: Cloud IoT Core is being deprecated
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `devices`, `messages`
- [ ] **Write Tests:** Unit tests for Cloud IoT
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud IoT pricing (deprecated service)

#### Task 11.2: Cloud Composer Environment Handler (Apache Airflow)
- [ ] Create `internal/handlers/gcp/composer.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup Cloud Composer pricing: service="Cloud Composer", SKU="Environment" and "Worker", region=region
  - Calculate: (environment_price × hours_per_month) + (worker_nodes × worker_price × hours_per_month)
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `environment_hours`, `worker_nodes`
- [ ] **Write Tests:** Unit tests for Cloud Composer
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud Composer pricing model

#### Task 11.3: Apigee Organization Handler
- [ ] Create `internal/handlers/gcp/apigee.go`
- [ ] Extract project ID
- [ ] **Cost Calculation:**
  - Extract `project_id`
  - Lookup Apigee pricing: service="Apigee", SKU="API Call"
  - Calculate: api_calls × price_per_million
  - Note: Apigee has different pricing tiers
- [ ] **Usage Keys:** `project_id`
- [ ] **Usage Cost Keys:** `api_calls`
- [ ] **Write Tests:** Unit tests for Apigee Organization
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Apigee pricing

#### Task 11.4: Apigee Environment Handler
- [ ] Create `internal/handlers/gcp/apigee_environment.go` or extend apigee.go
- [ ] Extract organization reference
- [ ] **Cost Calculation:**
  - Costs come from organization (API calls)
- [ ] **Usage Keys:** `org_id`, `project_id`
- [ ] **Usage Cost Keys:** `api_calls`
- [ ] **Write Tests:** Unit tests for Apigee Environment
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that environment has no additional cost

**Phase 11 Implementation Notes:**
- Cloud IoT Core is being deprecated
- Cloud Composer has environment + worker node costs
- Apigee has API call-based pricing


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

- `internal/handlers/gcp/apigee.go` and `*_test.go`
- `internal/handlers/gcp/apigee_environment.go` and `*_test.go`
- `internal/handlers/gcp/cloud_iot.go` and `*_test.go`
- `internal/handlers/gcp/composer.go` and `*_test.go`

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

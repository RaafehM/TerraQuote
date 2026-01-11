# GCP Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/gcp/plan-serverless-event-driven.md`

## Overview

This plan covers implementation of GCP Serverless & Event-Driven handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 5: Serverless & Event-Driven (Medium Priority)

#### Task 5.1: Cloud Functions Function Handler
- [ ] Create `internal/handlers/gcp/cloudfunctions.go`
- [ ] Extract region, runtime, and memory
- [ ] **Cost Calculation:**
  - Extract `region`
  - Extract `runtime` (python, nodejs, go, etc.)
  - Extract `available_memory_mb`
  - Lookup Cloud Functions pricing: service="Cloud Functions", SKU="Invocation" and "Execution", region=region
  - Calculate: (invocations × price_per_invocation) + (execution_time_ms × price_per_ms)
  - First 2M invocations/month are free
- [ ] **Usage Keys:** `region`, `runtime`, `available_memory_mb`
- [ ] **Usage Cost Keys:** `invocations`, `execution_time_ms`
- [ ] **Write Tests:** Unit tests for Cloud Functions
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud Functions pricing model

#### Task 5.2: Cloud Functions2 Function Handler (2nd gen)
- [ ] Create `internal/handlers/gcp/cloudfunctions2.go` or extend cloudfunctions.go
- [ ] Extract location, runtime, and min instance count
- [ ] **Cost Calculation:**
  - Extract `location`
  - Extract `runtime`
  - Extract `service_config.min_instance_count` (always-on instances)
  - Similar to Cloud Functions but with always-on instance costs
  - Calculate: (invocations × price_per_invocation) + (execution_time_ms × price_per_ms) + (min_instances × instance_price × hours_per_month)
- [ ] **Usage Keys:** `location`, `runtime`
- [ ] **Usage Cost Keys:** `invocations`, `execution_time_ms`, `min_instances`
- [ ] **Write Tests:** Unit tests for Cloud Functions2
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud Functions2 pricing (includes always-on instances)

#### Task 5.3: Cloud Scheduler Job Handler
- [ ] Create `internal/handlers/gcp/cloud_scheduler.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup Cloud Scheduler pricing: service="Cloud Scheduler", SKU="Job Execution", region=region
  - Calculate: job_executions × price_per_execution
  - First 3 jobs/month are free
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `job_executions`
- [ ] **Write Tests:** Unit tests for Cloud Scheduler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud Scheduler pricing

#### Task 5.4: Pub/Sub Topic Handler
- [ ] Create `internal/handlers/gcp/pubsub.go`
- [ ] Extract project
- [ ] **Cost Calculation:**
  - Extract `project`
  - Lookup Pub/Sub pricing: service="Cloud Pub/Sub", SKU="Message"
  - Calculate: messages × price_per_million
  - First 10 GB/month are free
- [ ] **Usage Keys:** `project`
- [ ] **Usage Cost Keys:** `messages`
- [ ] **Write Tests:** Unit tests for Pub/Sub Topic
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Pub/Sub pricing

#### Task 5.5: Pub/Sub Subscription Handler
- [ ] Create `internal/handlers/gcp/pubsub_subscription.go` or extend pubsub.go
- [ ] Extract topic reference
- [ ] **Cost Calculation:**
  - Costs come from topic (messages)
- [ ] **Usage Cost Keys:** `messages`
- [ ] **Write Tests:** Unit tests for Pub/Sub Subscription
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that subscription has no additional cost

#### Task 5.6: Cloud Tasks Queue Handler
- [ ] Create `internal/handlers/gcp/cloud_tasks.go`
- [ ] Extract location
- [ ] **Cost Calculation:**
  - Extract `location`
  - Lookup Cloud Tasks pricing: service="Cloud Tasks", SKU="Operation", location=location
  - Calculate: operations × price_per_million
  - First 1M operations/month are free
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `operations`
- [ ] **Write Tests:** Unit tests for Cloud Tasks
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud Tasks pricing

#### Task 5.7: Cloud Endpoints Service Handler
- [ ] Create `internal/handlers/gcp/cloud_endpoints.go`
- [ ] Extract project
- [ ] **Cost Calculation:**
  - Extract `project`
  - Lookup Cloud Endpoints pricing: service="Cloud Endpoints", SKU="Request"
  - Calculate: requests × price_per_million
  - First 2M requests/month are free
- [ ] **Usage Keys:** `project`
- [ ] **Usage Cost Keys:** `requests`
- [ ] **Write Tests:** Unit tests for Cloud Endpoints
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud Endpoints pricing

**Phase 5 Implementation Notes:**
- All serverless resources are primarily usage-based
- Most have free tiers (first N requests/messages/operations free)
- Cloud Functions2 has always-on instance costs in addition to usage costs
- Pub/Sub has free tier (first 10 GB/month)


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

- `internal/handlers/gcp/cloud_endpoints.go` and `*_test.go`
- `internal/handlers/gcp/cloud_scheduler.go` and `*_test.go`
- `internal/handlers/gcp/cloud_tasks.go` and `*_test.go`
- `internal/handlers/gcp/cloudfunctions.go` and `*_test.go`
- `internal/handlers/gcp/cloudfunctions2.go` and `*_test.go`
- `internal/handlers/gcp/pubsub.go` and `*_test.go`
- `internal/handlers/gcp/pubsub_subscription.go` and `*_test.go`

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

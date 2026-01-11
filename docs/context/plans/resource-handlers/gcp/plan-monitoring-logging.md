# GCP Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/gcp/plan-monitoring-logging.md`

## Overview

This plan covers implementation of GCP Monitoring & Logging handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 8: Monitoring & Logging (Lower Priority)

#### Task 8.1: Logging Project Sink Handler
- [ ] Create `internal/handlers/gcp/logging_sink.go` or extend logging.go
- [ ] Extract project
- [ ] **Cost Calculation:**
  - Extract `project`
  - Lookup Cloud Logging pricing: service="Cloud Logging", SKU="Ingestion"
  - Calculate: ingestion_gb × price_per_gb
  - First 50 GB ingestion/month is free
- [ ] **Usage Keys:** `project`
- [ ] **Usage Cost Keys:** `ingestion_gb`
- [ ] **Write Tests:** Unit tests for Logging Sink
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Cloud Logging pricing

#### Task 8.2: Logging Metric Handler
- [ ] Create `internal/handlers/gcp/logging_metric.go` or extend logging.go
- [ ] Extract project
- [ ] **Cost Calculation:**
  - Similar to Logging Sink (ingestion costs)
- [ ] **Usage Keys:** `project`
- [ ] **Usage Cost Keys:** `ingestion_gb`
- [ ] **Write Tests:** Unit tests for Logging Metric
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Logging Metric pricing

#### Task 8.3: Monitoring Alert Policy Handler
- [ ] Create `internal/handlers/gcp/monitoring_alert.go` or extend monitoring.go
- [ ] Extract project
- [ ] **Cost Calculation:**
  - Basic metrics: Free
  - Custom metrics: $0.258 per metric per month
  - Calculate: custom_metrics × price_per_metric
- [ ] **Usage Keys:** `project`
- [ ] **Usage Cost Keys:** `custom_metrics`
- [ ] **Write Tests:** Unit tests for Monitoring Alert
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Monitoring Alert pricing

#### Task 8.4: Monitoring Notification Channel Handler
- [ ] Create `internal/handlers/gcp/monitoring_notification.go` or extend monitoring.go
- [ ] Extract project
- [ ] **Cost Calculation:**
  - Notification channels are free
  - Return $0 with ConfidenceExact
- [ ] **Usage Keys:** `project`
- [ ] **Write Tests:** Unit tests for Notification Channel
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that notification channel is free

**Phase 8 Implementation Notes:**
- Cloud Logging has ingestion costs (first 50 GB/month free)
- Monitoring alerts are free for basic metrics, paid for custom metrics
- Notification channels are free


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

- `internal/handlers/gcp/logging_metric.go` and `*_test.go`
- `internal/handlers/gcp/logging_sink.go` and `*_test.go`
- `internal/handlers/gcp/monitoring_alert.go` and `*_test.go`
- `internal/handlers/gcp/monitoring_notification.go` and `*_test.go`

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

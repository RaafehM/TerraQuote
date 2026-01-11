# GCP Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/gcp/plan-ai-ml.md`

## Overview

This plan covers implementation of GCP AI/ML Services handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 9: AI/ML Services (Lower Priority)

#### Task 9.1: Vertex AI Dataset Handler
- [ ] Create `internal/handlers/gcp/vertex_ai.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup Vertex AI pricing: service="Vertex AI", SKU="Storage", region=region
  - Calculate: storage_gb × price_per_gb_month
  - Note: Training and prediction costs are usage-based
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `storage_gb`, `training_hours`, `predictions`
- [ ] **Write Tests:** Unit tests for Vertex AI Dataset
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Vertex AI pricing

#### Task 9.2: Vertex AI Model Handler
- [ ] Create `internal/handlers/gcp/vertex_ai_model.go` or extend vertex_ai.go
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup Vertex AI pricing: service="Vertex AI", SKU="Training" and "Prediction", region=region
  - Calculate: (training_hours × training_price) + (predictions × prediction_price)
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `training_hours`, `predictions`
- [ ] **Write Tests:** Unit tests for Vertex AI Model
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Vertex AI Model pricing

#### Task 9.3: Vertex AI Endpoint Handler
- [ ] Create `internal/handlers/gcp/vertex_ai_endpoint.go` or extend vertex_ai.go
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Extract `region`
  - Lookup Vertex AI pricing: service="Vertex AI", SKU="Prediction", region=region
  - Calculate: predictions × price_per_prediction
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `predictions`
- [ ] **Write Tests:** Unit tests for Vertex AI Endpoint
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Vertex AI Endpoint pricing

#### Task 9.4: ML Engine Model Handler (deprecated, use Vertex AI)
- [ ] Create `internal/handlers/gcp/ml_engine.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Similar to Vertex AI (training + prediction)
  - Note: ML Engine is deprecated, recommend using Vertex AI
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `training_hours`, `predictions`
- [ ] **Write Tests:** Unit tests for ML Engine
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document ML Engine pricing (deprecated)

**Phase 9 Implementation Notes:**
- Vertex AI has storage + training + prediction costs
- ML Engine is deprecated but still used in some configurations
- All AI/ML services are primarily usage-based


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

- `internal/handlers/gcp/ml_engine.go` and `*_test.go`
- `internal/handlers/gcp/vertex_ai.go` and `*_test.go`
- `internal/handlers/gcp/vertex_ai_endpoint.go` and `*_test.go`
- `internal/handlers/gcp/vertex_ai_model.go` and `*_test.go`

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

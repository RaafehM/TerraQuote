# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-ai-ml.md`

## Overview

This plan covers implementation of AWS AI/ML Services handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 11: AI/ML Services (Lower Priority)

#### Task 11.1: SageMaker Notebook Instance Handler

- [ ] Create `internal/handlers/aws/sagemaker.go`
- [ ] Extract instance type and region
- [ ] **Cost Calculation:**
  - Extract `instance_type`
  - Lookup SageMaker pricing: service="sagemaker", SKU=instance_type
  - Calculate: instance_price × hours_per_month
- [ ] **Usage Keys:** `instance_type`, `region`
- [ ] **Write Tests:** Unit tests for SageMaker notebook
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document SageMaker notebook pricing

#### Task 11.2: SageMaker Training Job Handler

- [ ] Create `internal/handlers/aws/sagemaker_training.go` or extend sagemaker.go
- [ ] Extract instance type and training duration
- [ ] **Cost Calculation:**
  - Extract `resource_config.instance_type` and `resource_config.instance_count`
  - Extract estimated training duration (usage-based)
  - Calculate: (instance_price × instance_count) × training_hours
- [ ] **Usage Keys:** `instance_type`, `region`
- [ ] **Usage Cost Keys:** `training_hours`
- [ ] **Write Tests:** Unit tests for SageMaker training
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document SageMaker training pricing

#### Task 11.3: SageMaker Endpoint Handler

- [ ] Create `internal/handlers/aws/sagemaker_endpoint.go` or extend sagemaker.go
- [ ] Extract instance type and inference duration
- [ ] **Cost Calculation:**
  - Extract instance configuration from endpoint
  - Calculate: (instance_price × instance_count) × inference_hours
- [ ] **Usage Keys:** `instance_type`, `region`
- [ ] **Usage Cost Keys:** `inference_hours`
- [ ] **Write Tests:** Unit tests for SageMaker endpoint
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document SageMaker endpoint pricing

#### Task 11.4: Comprehend Document Classifier Handler

- [ ] Create `internal/handlers/aws/comprehend.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Comprehend pricing: service="comprehend", SKU="document"
  - Calculate: documents × price_per_document
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `documents`
- [ ] **Write Tests:** Unit tests for Comprehend
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Comprehend pricing

#### Task 11.5: Rekognition Collection Handler

- [ ] Create `internal/handlers/aws/rekognition.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Rekognition pricing: service="rekognition", SKU="image"
  - Calculate: images × price_per_image
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `images`
- [ ] **Write Tests:** Unit tests for Rekognition
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Rekognition pricing

#### Task 11.6: Transcribe Vocabulary Handler

- [ ] Create `internal/handlers/aws/transcribe.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Transcribe pricing: service="transcribe", SKU="minute"
  - Calculate: transcription_minutes × price_per_minute
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `transcription_minutes`
- [ ] **Write Tests:** Unit tests for Transcribe
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Transcribe pricing

#### Task 11.7: Polly Voice Handler

- [ ] Create `internal/handlers/aws/polly.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Polly pricing: service="polly", SKU="character"
  - Calculate: characters × price_per_character
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `characters`
- [ ] **Write Tests:** Unit tests for Polly
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Polly pricing

**Phase 11 Implementation Notes:**

- SageMaker has instance-based pricing (notebook, training, endpoint)
- AI services are primarily usage-based (per document, image, minute, character)
- Training and inference costs depend on duration (usage-based)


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

- `internal/handlers/aws/comprehend.go` and `*_test.go`
- `internal/handlers/aws/polly.go` and `*_test.go`
- `internal/handlers/aws/rekognition.go` and `*_test.go`
- `internal/handlers/aws/sagemaker.go` and `*_test.go`
- `internal/handlers/aws/sagemaker_endpoint.go` and `*_test.go`
- `internal/handlers/aws/sagemaker_training.go` and `*_test.go`
- `internal/handlers/aws/transcribe.go` and `*_test.go`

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

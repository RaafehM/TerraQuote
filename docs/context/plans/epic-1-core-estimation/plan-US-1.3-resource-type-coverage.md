# Resource Type Coverage - Implementation Plan

**Story ID:** US-1.3  
**Epic:** Epic 1 - Core Cost Estimation  
**Status:** In Progress (Phase 1 & 2 Complete)  
**Priority:** Medium  
**Related Story:** [US-1.3: Resource Type Coverage](../../story-artifacts/epic-1-core-estimation/US-1.3-resource-type-coverage.md)  
**Related Epic:** [Epic 1 README](README.md)

## Overview

Extend resource handler coverage to support 80%+ of common resource types across AWS, Azure, and GCP, ensuring the tool is production-ready for most real-world infrastructure patterns.

## Context

For production use, the tool must support the majority of resources that organizations commonly deploy. While 100% coverage is unrealistic, covering 80%+ ensures the tool is useful for most scenarios.

## Dependencies

- **Requires:** US-1.1 (Terraform Plan Cost Estimation) for core estimation framework
- **Blocks:** US-1.4 (Usage-Based Cost Modeling) - requires handler support
- **Can be developed incrementally:** Handlers can be added one at a time

## Implementation Tasks

### Phase 1: Handler Registry Extensibility

- [x] Task 1.1: Enhance handler registry for extensibility
  - [x] Create `internal/handlers/metadata.go` with metadata structures
  - [x] Add handler metadata support (version, coverage info, description)
  - [x] Add `RegisterWithMetadata()` and `GetMetadata()` methods
  - [x] Add `RegisterBatchWithMetadata()` for batch registration with metadata
  - [x] Support default metadata when not explicitly provided
  - [x] **Write Tests:** Write unit tests and integration tests
    - [x] Unit tests for metadata functionality
    - [x] Tests for RegisterWithMetadata, GetMetadata, RegisterBatchWithMetadata
  - [x] **Run All Tests:** Execute complete test suite
    - [x] Run `go test ./...` to execute all tests
    - [x] Verify all tests pass (no failures)
    - [x] All handler tests passing
  - [x] **Documentation:** Document changes and update affected documents
    - [x] Update code documentation (comments, docstrings)
    - [x] All exported functions/types have godoc comments
    - [x] Update this plan file with implementation notes
    - [x] Update epic README

**Implementation Notes (Phase 1):**
- Created `HandlerMetadata` struct with Version, Description, and CoverageInfo fields
- Added metadata map to Registry struct for storing handler metadata
- Implemented `RegisterWithMetadata()` and `RegisterBatchWithMetadata()` methods
- Added `GetMetadata()` method to retrieve handler metadata
- `Register()` now uses default metadata automatically
- Comprehensive test suite with all tests passing

### Phase 2: AWS Comprehensive Handlers

- [x] Task 2.1: Implement EBS handler
  - [x] Create `internal/handlers/aws/ebs.go` with EBS handler
  - [x] Extract volume type (gp3, gp2, io1, io2, st1, sc1) and size
  - [x] Calculate volume costs based on type and size
  - [x] **Write Tests:** Comprehensive test suite
  - [x] **Run All Tests:** All tests passing
  - [x] **Documentation:** All exported functions/types documented

- [x] Task 2.2: Implement Lambda handler
  - [x] Create `internal/handlers/aws/lambda.go` with Lambda handler
  - [x] Extract memory allocation
  - [x] Calculate base costs (usage-based costs in US-1.4)
  - [x] **Write Tests:** Comprehensive test suite
  - [x] **Run All Tests:** All tests passing
  - [x] **Documentation:** All exported functions/types documented

- [x] Task 2.3: Implement DynamoDB handler
  - [x] Create `internal/handlers/aws/dynamodb.go` with DynamoDB handler
  - [x] Extract billing mode (on-demand vs provisioned)
  - [x] Extract read/write capacity for provisioned mode
  - [x] Calculate table costs
  - [x] **Write Tests:** Comprehensive test suite
  - [x] **Run All Tests:** All tests passing
  - [x] **Documentation:** All exported functions/types documented

- [x] Task 2.4: Implement ELB handlers (ALB, NLB, CLB)
  - [x] Create `internal/handlers/aws/elb.go` with ELB handlers
  - [x] Handle Application Load Balancer (aws_lb with type=application)
  - [x] Handle Network Load Balancer (aws_lb with type=network)
  - [x] Handle Classic Load Balancer (aws_elb)
  - [x] Calculate load balancer costs
  - [x] **Write Tests:** Comprehensive test suite
  - [x] **Run All Tests:** All tests passing
  - [x] **Documentation:** All exported functions/types documented

- [x] Task 2.5: Implement CloudFront handler
  - [x] Create `internal/handlers/aws/cloudfront.go` with CloudFront handler
  - [x] Extract distribution configuration
  - [x] Note: Base distribution cost is $0 (all costs are usage-based)
  - [x] **Write Tests:** Comprehensive test suite
  - [x] **Run All Tests:** All tests passing
  - [x] **Documentation:** All exported functions/types documented

- [x] Task 2.6: Implement EKS handler
  - [x] Create `internal/handlers/aws/eks.go` with EKS handler
  - [x] Extract cluster configuration
  - [x] Extract node group configurations
  - [x] Calculate cluster and node costs
  - [x] **Write Tests:** Write unit tests and integration tests
    - [x] Unit tests for EKS cost calculation
    - [x] Integration tests with pricing data
  - [x] **Run All Tests:** Execute complete test suite
    - [x] Run `go test ./...` to execute all tests
    - [x] Verify all tests pass (no failures)
    - [x] All tests passing successfully
    - [x] Tests cover both cluster and node group scenarios
  - [x] **Documentation:** Document changes and update affected documents
    - [x] Update code documentation (comments, docstrings)
    - [x] All exported functions/types have godoc comments
    - [x] Update this plan file with implementation notes
    - [x] Update epic README

**Implementation Notes (Phase 2):**
- EBS Handler: Supports all volume types (gp3, gp2, io1, io2, st1, sc1), extracts size and region
- Lambda Handler: Estimates base costs based on memory allocation (usage costs in US-1.4)
- DynamoDB Handler: Supports provisioned capacity mode, estimates read/write capacity costs
- ELB Handler: Single handler supporting ALB, NLB, and CLB with type detection
- CloudFront Handler: Notes that distributions have no base cost (all usage-based)
- EKS Handler: 
  - Two handler constructors: `NewEKSClusterHandler()` for `aws_eks_cluster` and `NewEKSNodeGroupHandler()` for `aws_eks_node_group`
  - Single handler implementation that routes to cluster or node group estimation based on resource type
  - Cluster handler (`estimateClusterCost`): Estimates EKS cluster management cost (~$73/month per cluster, $0.10/hour)
  - Node group handler (`estimateNodeGroupCost`): Extracts instance types, scaling configuration, and calculates costs based on EC2 instance pricing
  - Instance type extraction: Supports both `instance_types` (array) and `instance_type` (single value) attributes
  - Scaling configuration: Extracts `desired_size`, `min_size`, `max_size` from direct attributes or `scaling_config` block
  - Node count logic: Uses `desired_size` if available, falls back to `min_size`, defaults to 1 node
  - Cost calculation: For node groups, calculates total cost as (EC2 cost per node × node count)
  - Region extraction: Supports region from direct attribute or provider config
  - Comprehensive error handling for missing configurations
  - Test coverage: Tests cover both cluster and node group scenarios, including edge cases
- All handlers registered in `cmd/terraquote/estimate.go` and `cmd/terraquote/check.go`
- All handlers follow existing patterns with comprehensive error handling
- All tests passing with good coverage
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

### Phase 3: Azure Comprehensive Handlers

- [ ] Task 3.1: Implement AKS handler
  - [ ] Create `internal/handlers/azure/aks.go` with AKS handler
  - [ ] Extract cluster configuration
  - [ ] Extract node pool configurations
  - [ ] Calculate cluster and node costs
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for AKS cost calculation
    - [ ] Integration tests with pricing data
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update AKS handler documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

- [ ] Task 3.2: Implement App Service handler
  - [ ] Create `internal/handlers/azure/appservice.go` with App Service handler
  - [ ] Extract App Service plan configuration
  - [ ] Calculate App Service costs
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for App Service cost calculation
    - [ ] Integration tests with pricing data
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update App Service handler documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

- [ ] Task 3.3: Implement SQL Database handler
  - [ ] Create `internal/handlers/azure/sql.go` with SQL Database handler
  - [ ] Extract service tier
  - [ ] Calculate SQL Database costs
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for SQL Database cost calculation
    - [ ] Integration tests with pricing data
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update SQL Database handler documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

- [ ] Task 3.4: Implement Cosmos DB handler
  - [ ] Create `internal/handlers/azure/cosmosdb.go` with Cosmos DB handler
  - [ ] Extract API type and consistency level
  - [ ] Calculate Cosmos DB costs
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for Cosmos DB cost calculation
    - [ ] Integration tests with pricing data
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update Cosmos DB handler documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

### Phase 4: GCP Comprehensive Handlers

- [ ] Task 4.1: Implement GKE handler
  - [ ] Create `internal/handlers/gcp/gke.go` with GKE handler
  - [ ] Extract cluster configuration
  - [ ] Extract node pool configurations
  - [ ] Calculate cluster and node costs
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for GKE cost calculation
    - [ ] Integration tests with pricing data
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update GKE handler documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

- [ ] Task 4.2: Implement Cloud Run handler
  - [ ] Create `internal/handlers/gcp/cloudrun.go` with Cloud Run handler
  - [ ] Extract CPU and memory allocation
  - [ ] Calculate Cloud Run costs
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for Cloud Run cost calculation
    - [ ] Integration tests with pricing data
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update Cloud Run handler documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

- [ ] Task 4.3: Implement Cloud SQL handler
  - [ ] Create `internal/handlers/gcp/cloudsql.go` with Cloud SQL handler
  - [ ] Extract instance tier and database engine
  - [ ] Calculate Cloud SQL costs
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for Cloud SQL cost calculation
    - [ ] Integration tests with pricing data
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update Cloud SQL handler documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

- [ ] Task 4.4: Implement BigQuery handler
  - [ ] Create `internal/handlers/gcp/bigquery.go` with BigQuery handler
  - [ ] Extract dataset and table configuration
  - [ ] Calculate BigQuery costs (storage and queries)
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for BigQuery cost calculation
    - [ ] Integration tests with pricing data
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update BigQuery handler documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

### Phase 5: Unsupported Resource Handling

- [ ] Task 5.1: Enhance unknown resource handling
  - [ ] Create `internal/handlers/unknown.go` with enhanced unknown handler
  - [ ] Show clear warnings for unsupported resources
  - [ ] Include resource type in warning
  - [ ] Provide contribution link
  - [ ] Continue processing other resources
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for unknown resource handling
    - [ ] Integration tests with unsupported resources
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update unknown resource handling documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

### Phase 6: Coverage Reporting

- [ ] Task 6.1: Implement coverage reporting
  - [ ] Create `internal/handlers/coverage.go` with coverage logic
  - [ ] Track supported vs unsupported resources
  - [ ] Calculate coverage percentage
  - [ ] Generate coverage report
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for coverage calculation
    - [ ] Integration tests with coverage reporting
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update coverage reporting documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

- [ ] Task 6.2: Implement CLI command for coverage
  - [ ] Create `cmd/terraquote/coverage.go` with coverage command
  - [ ] Implement `terraquote coverage` command
  - [ ] Add `--plan` flag to analyze plan file
  - [ ] Display coverage report
  - [ ] **Write Tests:** Write unit tests and integration tests
    - [ ] Unit tests for command parsing
    - [ ] Integration tests with CLI execution
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update code documentation (comments, docstrings)
    - [ ] Update CLI documentation
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

### Phase 7: Documentation for Handler Development

- [ ] Task 7.1: Create handler development guide
  - [ ] Create `docs/guides/development/handlers.md` with handler guide
  - [ ] Document handler interface
  - [ ] Provide example handler implementation
  - [ ] Document testing requirements
  - [ ] Document contribution process
  - [ ] **Write Tests:** N/A (documentation task)
  - [ ] **Run All Tests:** Execute complete test suite
    - [ ] Run `go test ./...` to execute all tests
    - [ ] Verify all tests pass (no failures)
    - [ ] Check test coverage (minimum 80%, aim higher where possible)
    - [ ] If tests fail: identify root cause and fix issues
    - [ ] Re-run tests until all pass
  - [ ] **Documentation:** Document changes and update affected documents
    - [ ] Update handler development guide
    - [ ] Update this plan file with implementation notes
    - [ ] Update epic README if needed
    - [ ] Update main progress tracker if needed

## Success Criteria

- [ ] All tasks completed
- [ ] All unit tests passing (minimum 80% coverage, higher where possible)
- [ ] All integration tests passing
- [ ] All tests in complete test suite passing
- [ ] Documentation updated (code, plans, epics, progress tracker)
- [ ] 80%+ resource type coverage achieved
- [ ] All major resource types supported (AWS, Azure, GCP)
- [ ] Unsupported resources handled gracefully
- [ ] Coverage reporting working
- [ ] Handler development guide complete
- [ ] Code reviewed

## Files Changed

### Phase 1: Handler Registry Extensibility

**New Files:**
- `internal/handlers/metadata.go` - Handler metadata structures and default metadata

**Modified Files:**
- `internal/handlers/registry.go` - Added metadata support (metadata map, RegisterWithMetadata, GetMetadata, RegisterBatchWithMetadata)
- `internal/handlers/registry_test.go` - Added comprehensive tests for metadata functionality

### Phase 2: AWS Comprehensive Handlers

**New Files:**
- `internal/handlers/aws/ebs.go` - EBS volume handler
- `internal/handlers/aws/ebs_test.go` - EBS handler tests
- `internal/handlers/aws/lambda.go` - Lambda function handler
- `internal/handlers/aws/lambda_test.go` - Lambda handler tests
- `internal/handlers/aws/dynamodb.go` - DynamoDB table handler
- `internal/handlers/aws/dynamodb_test.go` - DynamoDB handler tests
- `internal/handlers/aws/elb.go` - ELB handlers (ALB, NLB, CLB)
- `internal/handlers/aws/elb_test.go` - ELB handler tests
- `internal/handlers/aws/cloudfront.go` - CloudFront distribution handler
- `internal/handlers/aws/cloudfront_test.go` - CloudFront handler tests
- `internal/handlers/aws/eks.go` - EKS cluster and node group handler
- `internal/handlers/aws/eks_test.go` - EKS handler tests

**Modified Files:**
- `cmd/terraquote/estimate.go` - Registered all new AWS handlers
- `cmd/terraquote/check.go` - Registered all new AWS handlers

## Related

- User Story: [US-1.3: Resource Type Coverage](../../story-artifacts/epic-1-core-estimation/US-1.3-resource-type-coverage.md)
- Epic: [Epic 1: Core Cost Estimation](README.md)
- MVP Progress Tracker: [../../mvp_progress_tracker.md](../../mvp_progress_tracker.md)

---

**Last Updated:** 2025-01-11

**Implementation Status:**
- Phase 1: ✅ Complete (2025-01-11) - Handler Registry Extensibility
- Phase 2: ✅ Complete (2025-01-11) - AWS Comprehensive Handlers (EBS, Lambda, DynamoDB, ELB, CloudFront, EKS)

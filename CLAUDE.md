# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**terraquote** is a Go-based CLI tool that parses Terraform plans and estimates cloud infrastructure costs across AWS, Azure, and GCP. The tool integrates with CI/CD pipelines to provide cost visibility before infrastructure deployment, preventing cost surprises.

**Status:** Core features implemented - Epic 1 (Core Cost Estimation) complete, Epic 5 (Pricing Data Management) in progress.

## Documentation Hub

All project documentation is centralized in the `docs/` directory:

```
docs/
├── overview/              - High-level project information
├── architecture/          - Architecture decisions, system design, ADRs
│   └── adr/             - Architectural Decision Records
├── context/               - Planning, strategy, and decision history
│   └── archive/          - Historical documents (completed plans)
├── guides/                - Step-by-step guides
│   ├── development/      - Developer guides and setup instructions
│   ├── user/             - End-user documentation
│   └── coding-style.md   - Code style, patterns, and best practices
├── operations/           - Deployment, security, and operations runbooks
├── reference/             - API specs, testing guides, and canonical docs
├── ai/                    - AI assistant guidelines
├── STATUS.md              - Document status system
├── GETTING-STARTED.md     - Role-based onboarding guide
└── README.md              - Main documentation index
```

### Key Documentation Files

- **`docs/architecture/product-specification.md`** - Product specifications, architecture decisions, system design
- **`docs/guides/development/`** - Environment setup, development workflow, debugging guides
- **`docs/guides/coding-style.md`** - Go style guide, naming conventions, code review checklist
- **`docs/reference/unit-testing.md`** - Unit testing philosophy and practices
- **`docs/context/`** - Active implementation plans, feature breakdowns, task tracking
- **`docs/guides/user/`** - CLI usage, CI/CD integration, configuration reference
- **`docs/ai/assistant-handbook.md`** - AI assistant guidelines and workflow

### Before Starting Work

1. Check `docs/context/` for current implementation tasks and priorities
2. Review `docs/guides/coding-style.md` for code style guidelines
3. Refer to `docs/architecture/` for architectural context
4. Follow `docs/reference/unit-testing.md` for testing requirements
5. Read `docs/ai/assistant-handbook.md` if you're an AI assistant

## Technology Stack

- **Language:** Go 1.21+
- **HCL Parsing:** hashicorp/hcl/v2 (official HashiCorp library)
- **Pricing Cache:** SQLite3
- **CLI Framework:** cobra (github.com/spf13/cobra)
- **Cloud SDKs:** AWS SDK, Azure SDK, GCP SDK for pricing APIs

## Development Commands

### Initial Setup (when code exists)
```bash
# Install dependencies
go mod download

# Build binary
go build -o bin/terraquote ./cmd/terraquote

# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run integration tests
go test -tags=integration ./test/integration/...

# Build for current platform
make build

# Build for all platforms
make build-all
```

### Working with Terraform Plans
```bash
# Generate a test plan
cd test/fixtures/plans/aws-simple
terraform init
terraform plan -out=plan.out
terraform show -json plan.out > plan.json

# Run cost estimation
terraquote estimate plan.json

# Run cost estimation with usage-based modeling
terraquote estimate plan.json --usage-profile medium

# Compare usage scenarios
terraquote estimate plan.json --compare-usage low,medium,high

# Use custom usage profile
terraquote estimate plan.json --usage-file usage-profile.yaml --usage-profile production
```

### Pricing Data Management
```bash
# Initialize local pricing cache
terraquote pricing sync --providers aws,azure,gcp

# Update pricing for specific provider
terraquote pricing sync --providers aws

# View cache status
terraquote pricing status
```

## Project Structure

Current structure (core features implemented):

```
terraquote/
├── cmd/
│   ├── terraquote/          - Main CLI application
│   └── terraquote-action/   - GitHub Actions binary for PR comments
├── internal/
│   ├── parser/              - Terraform plan JSON and HCL parsing
│   ├── handlers/            - Resource-specific cost estimators
│   │   ├── aws/            - AWS resource handlers (EC2, S3, RDS, EBS, Lambda, DynamoDB, ELB, CloudFront, EKS)
│   │   ├── azure/          - Azure resource handlers (VM, Storage, AKS, App Service, SQL, Cosmos DB)
│   │   ├── gcp/            - GCP resource handlers (Compute, Storage, GKE, Cloud Run, Cloud SQL, BigQuery)
│   │   └── registry.go     - Handler registration
│   ├── pricing/             - Pricing data management and caching
│   │   ├── aws/            - AWS Pricing API integration
│   │   ├── azure/           - Azure Retail Prices API integration
│   │   ├── gcp/             - GCP Cloud Billing API integration
│   │   ├── bundled/         - Bundled pricing data (embedded in binary)
│   │   ├── cache/           - SQLite cache implementation
│   │   ├── lookup/          - Pricing lookup engine
│   │   ├── offline/        - Offline operation support
│   │   ├── sync/            - Sync orchestration
│   │   ├── storage/         - Artifact storage backends
│   │   └── ondemand/        - On-demand API queries
│   ├── estimate/            - Cost calculation engine
│   ├── output/              - Output formatters (table, JSON, detailed, GitHub, GitLab, Azure DevOps, Bitbucket, Jenkins)
│   ├── github/              - GitHub API integration
│   ├── gitlab/              - GitLab API integration
│   ├── azuredevops/         - Azure DevOps API integration
│   ├── bitbucket/           - Bitbucket API integration
│   ├── jenkins/             - Jenkins integration
│   ├── threshold/           - Cost threshold enforcement
│   ├── usage/               - Usage-based cost modeling
│   └── config/              - Configuration management
├── scripts/                 - Build and utility scripts
├── test/
│   ├── fixtures/           - Sample Terraform plans and HCL files
│   └── integration/        - Integration tests
└── docs/                    - All documentation (see above)
```

## Key Architectural Principles

1. **Use Official Parsers:** Use hashicorp/hcl/v2 - the exact same parser Terraform uses ✅
2. **Hybrid Pricing Strategy:** Fetch from APIs, cache locally, bundle snapshots ✅
3. **Confidence Levels:** All estimates include confidence (exact/estimate/unknown) ✅
4. **Handler Pattern:** Each resource type has a dedicated handler ✅
5. **Graceful Degradation:** Unknown resources generate warnings, not errors ✅
6. **Usage-Based Cost Modeling:** Support for variable costs via usage profiles ✅
7. **Extensible Handler Registry:** Metadata support, version tracking, coverage reporting ✅

## Working with Plans

The `docs/context/` directory contains implementation plans as markdown files. Each plan file:

- Describes a feature or component to implement
- Breaks down tasks into actionable items
- Tracks completion status
- Documents design decisions made during implementation
- Links to related code and tests

**Plan file naming:** Use descriptive names like `001-core-parser.md`, `002-aws-ec2-handler.md`

**Plan file format:** Include sections for Context, Tasks, Implementation Notes, Testing, and Status

Completed plans are archived in `docs/context/archive/` (see `docs/STATUS.md` for document status system)

## Coding Standards Summary

Detailed guidelines are in `docs/guides/coding-style.md`. Key points:

- Follow standard Go conventions (gofmt, golint, go vet)
- Use meaningful variable names (avoid single-letter except loop counters)
- Keep functions small and focused (single responsibility)
- Write table-driven tests
- **MANDATORY: Document all exported functions and types** (enforced by CI - missing docs will fail PRs)
- Handle errors explicitly; never ignore errors
- Use context.Context for cancellation and timeouts

### Documentation Requirements

**All exported functions, types, methods, and struct fields MUST have godoc comments.**

This is non-negotiable and enforced by:
- golangci-lint with `godot` and `revive` linters (runs in CI)
- Pre-commit hook that blocks commits without documentation
- CI/CD pipeline that fails PRs if documentation is missing

**Before committing code, run:**
```bash
make check-docs  # Check for missing documentation
make lint-docs   # Run documentation linters
```

See `docs/guides/development/documentation-template.md` for examples and templates.

## Testing Requirements

Detailed in `docs/reference/unit-testing.md`. Key requirements:

### Core Principles

1. **Test Correctness, Not Implementation** - Test what the code does, not how it does it
2. **Test Contracts, Not Internals** - Focus on public API behavior
3. **Use Independent Validators** - Don't duplicate production logic in tests
4. **Tests Should Survive Refactoring** - If only implementation changes, tests shouldn't break

- Unit tests for all handlers and calculators
- Integration tests for end-to-end estimation
- Fixture-based testing with real Terraform plans
- Test both happy path and error cases
- Aim for >80% code coverage
- Mock external API calls in unit tests
- Use `-tags=integration` for tests requiring network/credentials

## CI/CD Integration

terraquote is designed to run in CI/CD pipelines:

```yaml
# Example GitHub Actions usage
- name: Cost Estimate
  run: |
    terraform plan -out=plan.out
    terraform show -json plan.out > plan.json
    terraquote estimate plan.json --format github >> $GITHUB_STEP_SUMMARY
```

Exit codes:
- `0` - Success (under threshold)
- `1` - Cost exceeds threshold (when enforcement enabled)
- `2` - Estimation error

## Getting Help

- Check `docs/guides/development/` for development setup and troubleshooting
- Review `docs/context/` to see what's currently in progress
- See `docs/architecture/` for architectural context and decisions
- Refer to `docs/guides/user/` for CLI usage examples
- Read `docs/GETTING-STARTED.md` for role-based onboarding
- See `docs/README.md` for complete documentation index

## Contributing

Before making changes:

1. Read relevant documentation in `docs/`
2. Check `docs/context/` for related work
3. Follow guidelines in `docs/guides/coding-style.md`
4. Ensure tests pass per `docs/reference/unit-testing.md`
5. Update documentation as needed
6. Follow document status system in `docs/STATUS.md`
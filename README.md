# terraquote

**Terraform cost estimation tool for AWS, Azure, and GCP**

terraquote is a CLI tool that parses Terraform plans and estimates cloud infrastructure costs across AWS, Azure, and GCP. The tool integrates with CI/CD pipelines to provide cost visibility before infrastructure deployment, preventing cost surprises.

## Status

**Current Version:** 0.1.0  
**Status:** Early Development

### Completed Features

✅ **Pricing Data Sync (US-5.1)** - Complete
- SQLite-based pricing cache with version tracking
- AWS, Azure, and GCP API integration
- Sync orchestration with parallel execution
- Incremental sync capabilities
- Data validation system
- Artifact storage (local, S3, GitHub Releases)
- Cache upload/download for CI/CD
- On-demand API query fallback
- CLI commands: `pricing sync`, `pricing status`, `pricing download`, `pricing upload`

✅ **Core Cost Estimation (US-1.1)** - Complete
- Terraform plan JSON parsing (format versions 0.1 and 0.2)
- Resource change extraction
- Pricing lookup engine with cache and API fallback
- Resource handler framework with registry
- AWS handlers: EC2, S3, RDS
- Azure handlers: VM, Storage
- GCP handlers: Compute Engine, Cloud Storage
- Cost calculation and aggregation
- Output formatters: table, JSON, detailed
- Unknown resource handling (graceful degradation)
- Comprehensive error handling with structured error types
- CLI command: `estimate [plan-file]` with `--format`, `--output`, `--verbose` flags

✅ **Pre-Commit Cost Check (US-1.2)** - Complete
- HCL v2 parser integration for direct Terraform file parsing
- Variable resolution engine with precedence (overrides > .tfvars > defaults)
- Expression evaluation (variables, arithmetic, conditionals, count, for_each)
- Local module parsing with cycle detection
- HCL to ResourceChange conversion integrated with estimation engine
- Confidence level calculation based on variable resolution
- CLI command: `check [path]` with `--var-file`, `--var`, `--include-modules`, `--format`, `--output` flags

✅ **Resource Type Coverage (US-1.3)** - Complete
- Handler registry extensibility with metadata support
- AWS handlers: EBS, Lambda, DynamoDB, ELB (ALB/NLB/CLB), CloudFront, EKS
- Azure handlers: AKS, App Service, SQL Database (MSSQL and legacy), Cosmos DB
- GCP handlers: GKE, Cloud Run, Cloud SQL, BigQuery
- Enhanced unknown resource handling with contribution links
- Coverage reporting with CLI command (`coverage [plan-file]`)
- Handler development guide

✅ **Usage-Based Cost Modeling (US-1.4)** - Complete
- YAML/JSON usage profile parsing with validation
- Preset profiles (low, medium, high) with reasonable defaults
- Usage cost calculation engine integrated with pricing lookup
- Handler interface extended with `UsageCostKeys()` method
- Four AWS handlers support usage keys (S3, Lambda, DynamoDB, RDS)
- Calculator integrates usage costs with fixed costs
- All output formatters show fixed vs usage cost breakdown
- CLI commands support usage modeling with preset and custom profiles
- Scenario comparison functionality

✅ **GitHub PR Comment (US-2.1)** - Complete
- GitHub Actions binary (`cmd/terraquote-action`) for automated PR comments
- GitHub API client with OAuth2 authentication
- Comment creation, update, and duplicate prevention
- GitHub-flavored markdown formatting with collapsible sections
- Significant change detection (> $50/month or > 10%)
- Error handling with exponential backoff retry
- Rate limiting with automatic retry
- Separate binary: `terraquote-action` for GitHub Actions integration

✅ **Offline Operation (US-5.3)** - Complete
- Bundled pricing data in binary with automatic extraction
- Offline mode detection (automatic and explicit)
- Export/import pricing data for air-gapped environments
- Freshness tracking and warnings
- Graceful degradation with clear error messages
- CLI commands: `pricing export`, `pricing import`, `pricing info`, `--offline` flag

✅ **Custom Pricing (US-5.2)** - Complete
- Custom pricing file format (YAML/JSON) with overrides and discounts
- Enterprise discount support (service-level and provider-level)
- Partner/reseller pricing support
- Time-based pricing schedules
- AWS CUR importer for extracting pricing from Cost and Usage Reports
- Azure billing export importer (CSV and JSON formats)
- GCP billing export importer (CSV format)
- Integration with pricing lookup engine (automatic precedence)
- CLI commands: `pricing import-cur`, `pricing import-azure`, `pricing import-gcp`, `--pricing-override` flag on estimate

✅ **Cost Threshold Enforcement (US-2.2)** - Complete
- Configurable monthly and percentage cost increase thresholds
- Environment and path-based threshold rules
- Baseline cost comparison for percentage calculations
- Override mechanism with approval commands
- Integration with GitHub PR comments
- CLI flags: `--threshold-monthly`, `--threshold-percentage`, `--threshold-action`, `--threshold-baseline`

✅ **Multi-Platform CI/CD Support (US-2.3)** - Complete
- GitHub Actions integration (US-2.1)
- GitLab CI integration with MR comments
- Azure DevOps integration with PR comments
- Bitbucket Pipelines integration with PR comments
- Jenkins integration with console output
- Platform-specific output formatters
- Unified output format across platforms

## Quick Start

### Installation

```bash
# Build from source
go build -o bin/terraquote ./cmd/terraquote
```

### Usage

```bash
# Sync pricing data from cloud provider APIs
terraquote pricing sync --providers aws,azure,gcp

# Check pricing cache status
terraquote pricing status

# Download pricing cache from artifact storage
terraquote pricing download --storage-type local

# Upload pricing cache to artifact storage
terraquote pricing upload --storage-type local

# Estimate costs from a Terraform plan
terraform plan -out=plan.out
terraform show -json plan.out > plan.json
terraquote estimate plan.json

# Estimate with different output formats
terraquote estimate plan.json --format json
terraquote estimate plan.json --format detailed
terraquote estimate plan.json --output costs.txt

# Estimate costs directly from Terraform HCL files (no terraform plan needed)
terraquote check .

# Check with variable files
terraquote check . --var-file=production.tfvars

# Check with variable overrides
terraquote check . --var="instance_type=t3.large" --var="region=us-west-2"

# Check with different output formats
terraquote check . --format json
terraquote check . --format detailed --output costs.txt

# Generate coverage report from Terraform plan
terraquote coverage plan.json

# Generate coverage report in JSON format
terraquote coverage plan.json --format json --output coverage.json

# GitHub Actions integration (automatically posts PR comments)
# Build the action binary: go build -o bin/terraquote-action ./cmd/terraquote-action
# Use in GitHub Actions workflow (see docs/guides/user/github-actions.md)
```

## Project Structure

```
terraquote/
├── .github/
│   └── workflows/            # CI/CD workflows
├── cmd/
│   ├── terraquote/          # Main CLI application
│   └── terraquote-action/   # GitHub Actions binary for PR comments
├── internal/
│   ├── pricing/             # Pricing data management
│   │   ├── aws/             # AWS Pricing API integration
│   │   ├── azure/           # Azure Retail Prices API integration
│   │   ├── gcp/             # GCP Cloud Billing API integration
│   │   ├── bundled/         # Bundled pricing data (embedded in binary)
│   │   ├── cache/           # SQLite cache implementation
│   │   ├── lookup/          # Pricing lookup engine
│   │   ├── offline/         # Offline operation support
│   │   ├── sync/            # Sync orchestration
│   │   ├── storage/         # Artifact storage backends
│   │   └── ondemand/        # On-demand API queries
│   ├── parser/              # Terraform plan and HCL file parsing
│   ├── handlers/            # Resource cost estimation handlers
│   │   ├── aws/             # AWS resource handlers (EC2, S3, RDS, EBS, Lambda, DynamoDB, ELB, CloudFront, EKS)
│   │   ├── azure/           # Azure resource handlers (VM, Storage, AKS, App Service, SQL, Cosmos DB)
│   │   ├── gcp/             # GCP resource handlers (Compute, Storage, GKE, Cloud Run, Cloud SQL, BigQuery)
│   │   └── unknown.go       # Unknown resource handler
│   ├── estimate/            # Cost calculation and aggregation
│   ├── output/              # Output formatters (table, JSON, detailed, GitHub, GitLab, Azure DevOps, Bitbucket, Jenkins)
│   ├── github/              # GitHub API integration for PR comments
│   ├── gitlab/              # GitLab API integration for MR comments
│   ├── azuredevops/         # Azure DevOps API integration
│   ├── bitbucket/           # Bitbucket API integration
│   ├── jenkins/             # Jenkins integration
│   ├── threshold/           # Cost threshold enforcement
│   ├── usage/               # Usage-based cost modeling
│   └── config/              # Configuration management
├── scripts/                 # Build and utility scripts
├── test/                    # Test fixtures and integration tests
└── docs/                    # Documentation
```

## Development

### Prerequisites

- Go 1.21 or later
- AWS credentials (for AWS sync)
- Azure credentials (optional, for Azure sync)
- GCP credentials (for GCP sync)

### Building

```bash
# Build binary
go build -o bin/terraquote ./cmd/terraquote

# Run tests
go test ./...

# Run tests with coverage
go test ./... -cover
```

### Testing

```bash
# Run all tests
go test ./...

# Run integration tests
go test ./test/integration/... -tags=integration

# Run tests with coverage
go test ./... -cover
```

### Code Quality and Documentation

```bash
# Install development tools (golangci-lint, goimports)
make install-tools

# Run all linters (including documentation checks)
make lint

# Check for missing documentation
make check-docs

# Run only documentation linters
make lint-docs

# Format code
make format
```

**Note:** Documentation is mandatory. All exported functions, types, and methods must have godoc comments. Missing documentation will cause CI to fail. See `docs/guides/development/documentation-template.md` for examples.

## Documentation

- [Project Documentation](docs/README.md)
- [Getting Started Guide](docs/GETTING-STARTED.md)
- [Development Guide](docs/guides/development/)
- [Architecture Documentation](docs/architecture/)

## License

See [LICENSE](LICENSE) file for details.

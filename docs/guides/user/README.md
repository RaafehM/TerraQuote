# User Guides

This directory contains end-user documentation for terraquote.

## Overview

terraquote is a CLI tool that estimates cloud infrastructure costs from Terraform plans. User guides help you install, configure, and use terraquote effectively.

## Available Guides

User guides will be added as features are implemented.

## Planned Guides

### Getting Started
- **`installation.md`** - Installing terraquote
- **`quick-start.md`** - Your first cost estimate in 5 minutes
- **`basic-usage.md`** - Core CLI commands and options

### Configuration
- **`configuration.md`** - Configuration file reference
- **`pricing-setup.md`** - Setting up pricing data and cache
- **`custom-rates.md`** - Using custom/negotiated pricing
- **`usage-profiles.md`** - Configuring usage assumptions (✅ Available - see US-1.4)

### Cloud Providers
- **`aws-guide.md`** - AWS-specific features and resources
- **`azure-guide.md`** - Azure-specific features and resources
- **`gcp-guide.md`** - GCP-specific features and resources

### Integration
- **`github-actions.md`** - Using terraquote in GitHub Actions
- **`gitlab-ci.md`** - Using terraquote in GitLab CI
- **`ci-cd-general.md`** - CI/CD integration patterns
- **`cost-thresholds.md`** - Setting up cost gates

### Advanced Usage
- **`output-formats.md`** - JSON, console, and comment formats
- **`cost-optimization.md`** - Understanding optimization suggestions
- **`troubleshooting.md`** - Common issues and solutions

### Reference
- **`cli-reference.md`** - Complete CLI command reference
- **`resource-coverage.md`** - List of supported resource types
- **`accuracy.md`** - Understanding estimate accuracy and limitations

## Quick Examples

### Basic Cost Estimation

```bash
# Generate Terraform plan
terraform plan -out=plan.out
terraform show -json plan.out > plan.json

# Estimate costs
terraquote estimate plan.json
```

### CI/CD Integration

```yaml
# GitHub Actions
- name: Cost Estimate
  run: |
    terraform plan -out=plan.out
    terraform show -json plan.out > plan.json
    terraquote estimate plan.json --format github >> $GITHUB_STEP_SUMMARY
```

### With Cost Threshold

```bash
# Fail if monthly cost increase exceeds $500
terraquote estimate plan.json --threshold 500
```

## Getting Help

- Check this directory for detailed guides
- See `docs/architecture/product-specification.md` for feature overview
- Visit the project repository for examples and issues
- Run `terraquote --help` for CLI help

## Contributing to Documentation

User documentation should be:
- Clear and concise
- Example-driven
- Tested with real commands
- Updated when features change
- Accessible to non-experts

When adding a guide, include:
1. Purpose and use case
2. Prerequisites
3. Step-by-step instructions
4. Example commands with output
5. Common pitfalls and solutions

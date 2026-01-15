# User Guides

Practical, scenario-driven guides for running terraquote. Each section includes runnable examples and references to sample Terraform definitions.

## Navigation

- [Getting Started](getting-started.md) — Standalone usage and first estimate.
- [Cloud Provider Credentials](credentials.md) — How to generate and configure AWS, Azure, and GCP credentials.
- [Resource Handlers Reference](resource-handlers.md) — Complete list of implemented handlers and their requirements.
- Standalone scenarios: [standalone/README.md](standalone/README.md)
- Air-gapped environments: [air-gapped/README.md](air-gapped/README.md)
- CI/CD integrations: [ci-cd/README.md](ci-cd/README.md)
- Pricing cache management: [pricing-cache/README.md](pricing-cache/README.md)
- Single-cloud workflows: [single-cloud/README.md](single-cloud/README.md)
- Multicloud workflows: [multicloud/README.md](multicloud/README.md)

## Prerequisites

- Go 1.21+ installed if building from source.
- Access to Terraform plans or `.tf` files.
- Cloud provider credentials configured (see [Credentials Guide](credentials.md)) for pricing data sync.
- Pricing cache available (synced or downloaded) for best accuracy.


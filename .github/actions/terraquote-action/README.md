# TerraQuote GitHub Action

Automatically post Terraform cost estimates as comments on GitHub pull requests.

## Usage

### Basic Example

```yaml
name: Cost Estimate
on: [pull_request]

jobs:
  estimate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: hashicorp/setup-terraform@v3
      
      - name: Terraform Plan
        run: |
          terraform plan -out=plan.out
          terraform show -json plan.out > plan.json
      
      - name: Cost Estimate
        uses: ./.github/actions/terraquote-action
        with:
          plan-file: plan.json
          github-token: ${{ secrets.GITHUB_TOKEN }}
```

### With Pricing Cache Download

```yaml
      - name: Download Pricing Cache
        run: |
          terraquote pricing download --from s3://terraquote-pricing/cache.db || echo "Cache download failed"
        continue-on-error: true
      
      - name: Cost Estimate
        uses: ./.github/actions/terraquote-action
        with:
          plan-file: plan.json
          github-token: ${{ secrets.GITHUB_TOKEN }}
          pricing-cache-url: s3://terraquote-pricing/cache.db
```

### With Cost Threshold

```yaml
      - name: Cost Estimate
        uses: ./.github/actions/terraquote-action
        with:
          plan-file: plan.json
          github-token: ${{ secrets.GITHUB_TOKEN }}
          threshold: 1000
```

## Inputs

| Input | Description | Required | Default |
|-------|-------------|----------|---------|
| `plan-file` | Path to Terraform plan JSON file | Yes | - |
| `github-token` | GitHub token for API access | Yes | - |
| `format` | Output format (github, table, json) | No | `github` |
| `threshold` | Cost threshold in dollars for warnings | No | - |
| `pricing-cache-url` | URL to download pricing cache | No | - |
| `comment-id` | ID of existing comment to update | No | Auto-detected |

## Outputs

| Output | Description |
|--------|-------------|
| `total-cost` | Total monthly cost change in dollars |
| `exit-code` | Exit code (0 for success, 1 for threshold exceeded) |

## Features

- Automatically posts cost estimates as PR comments
- Updates existing comments instead of creating duplicates
- Shows cost breakdown by provider (AWS, Azure, GCP)
- Highlights significant cost changes (> 10% or > $50/month)
- Collapsible detailed breakdown
- Handles no infrastructure changes gracefully
- Respects GitHub API rate limits

## Requirements

- Terraform plan JSON file (generated with `terraform show -json plan.out > plan.json`)
- GitHub token with `repo` scope (use `${{ secrets.GITHUB_TOKEN }}` for public repos)

## Notes

- The action automatically finds and updates existing comments to prevent spam
- If no infrastructure changes are detected, a friendly message is posted
- Pricing cache is optional - falls back to bundled data or on-demand API queries

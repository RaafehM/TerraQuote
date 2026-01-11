# Azure DevOps

## Workflow Highlights

- Uses `--format azure-devops` for pipeline-friendly output.
- Can run on self-hosted or Microsoft-hosted agents.
- Supports downloading pricing cache from artifact storage before estimation.

## Example Outline

```yaml
steps:
  - task: GoTool@0
    inputs:
      version: '1.21'

  - script: go build -o bin/terraquote ./cmd/terraquote
    displayName: Build terraquote

  - script: |
      terraform plan -out=plan.out
      terraform show -json plan.out > plan.json
      ./bin/terraquote estimate plan.json --format azure-devops --threshold-monthly 500
    displayName: Run terraquote
```

## Tips

- Use secure files or variable groups for storage configs (S3/GitHub).
- Publish `plan.json` and estimation outputs as build artifacts for traceability.
- Apply `--threshold-action warn` when you want visibility without failing the build.


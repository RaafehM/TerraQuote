# Bitbucket Pipelines

## Workflow Highlights

- Uses `--format bitbucket` for pipeline-friendly output.
- Runs inside a Docker image with Go and Terraform available.
- Can download pricing cache before estimation to reduce runtime.

## Example Outline

```yaml
pipelines:
  default:
    - step:
        name: terraquote
        image: golang:1.21
        script:
          - go build -o bin/terraquote ./cmd/terraquote
          - terraform plan -out=plan.out
          - terraform show -json plan.out > plan.json
          - ./bin/terraquote estimate plan.json --format bitbucket --threshold-monthly 400
```

## Tips

- Cache the Go module directory to speed up builds.
- Store or download pricing cache artifacts between runs to avoid re-syncing.
- Keep the plan and estimation in the same step to avoid file path issues.


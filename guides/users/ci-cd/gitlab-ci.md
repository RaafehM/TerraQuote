# GitLab CI

## Workflow Highlights

- Runs terraquote inside a job stage (typically `test` or `verify`).
- Uses `--format gitlab` for MR-friendly output.
- Optionally downloads cached pricing data before estimation.

## Example

See `examples/gitlab-ci/.gitlab-ci.yml`.

Key job snippet:

```yaml
terraquote:
  image: golang:1.21
  stage: test
  script:
    - go build -o bin/terraquote ./cmd/terraquote
    - terraform plan -out=plan.out
    - terraform show -json plan.out > plan.json
    - ./bin/terraquote estimate plan.json --format gitlab --threshold-percentage 10 --threshold-action fail
```

## Tips

- Store cache artifacts using GitLab's cache/artifacts to avoid repeated syncs.
- Use variables for thresholds to vary behavior by branch or environment.
- Keep plan generation and estimation in the same job to avoid path issues.


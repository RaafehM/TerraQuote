# GitHub Actions

## Workflow Highlights

- Uses `terraquote estimate` with `--format github` for PR-friendly output.
- Downloads pricing cache from artifact storage if available.
- Fails the job when thresholds are exceeded.

## Example Workflow

See `examples/github-actions/.github/workflows/cost-check.yml`.

Key steps:

```yaml
- name: Build terraquote
  run: go build -o bin/terraquote ./cmd/terraquote

- name: Estimate costs
  run: |
    terraform plan -out=plan.out
    terraform show -json plan.out > plan.json
    ./bin/terraquote estimate plan.json --format github --threshold-monthly 500 >> $GITHUB_STEP_SUMMARY
```

## Tips

- Cache `plan.json` and pricing cache artifacts to speed up runs.
- Use `--threshold-action warn` when you want visibility without failing the build.
- Combine with GitHub PR comments by using the platform formatter.


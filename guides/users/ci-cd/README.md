# CI/CD Integrations

Integrate terraquote into your pipelines for automated cost checks and PR-friendly output.

- [GitHub Actions](github-actions.md)
- [GitLab CI](gitlab-ci.md)
- [Azure DevOps](azure-devops.md)
- [Bitbucket Pipelines](bitbucket-pipelines.md)
- [Jenkins](jenkins.md)

Examples live in `examples/` with ready-to-use pipeline definitions.

## General Tips

- Use cached pricing data to avoid long sync times in CI.
- Prefer platform-specific formats: `--format github|gitlab|azure-devops|bitbucket|jenkins`.
- Set thresholds to fail builds when costs exceed limits.
- Store cache artifacts (S3, GitHub Releases, or local workspace) between runs.


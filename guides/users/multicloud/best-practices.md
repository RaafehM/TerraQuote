# Best Practices (Multicloud)

- Keep provider credentials isolated per environment.
- Use `--usage-profile` or `--usage-file` to model realistic usage; multicloud stacks often have different traffic patterns per provider.
- Store pricing cache artifacts centrally and download in CI to avoid long syncs.
- Prefer platform-specific output when running in CI (`--format github|gitlab|azure-devops|bitbucket|jenkins`).
- Use thresholds per environment/path to avoid surprises in shared modules.


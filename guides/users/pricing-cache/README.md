# Pricing Cache Management

Manage pricing data for online and air-gapped workflows. Use these guides to sync, export/import, and store cache artifacts.

- [Initial Sync](initial-sync.md)
- [Cache Management](cache-management.md)
- [Artifact Storage](artifact-storage.md)
- Examples live in `examples/`.

## Quick Commands

```bash
# Sync all providers
./bin/terraquote pricing sync --providers aws,azure,gcp --verbose

# Check cache status and freshness
./bin/terraquote pricing status --freshness-tolerance-days 45

# Export for air-gapped use
./bin/terraquote pricing export --file pricing-cache.tar.gz --compress

# Import on another machine
./bin/terraquote pricing import --file pricing-cache.tar.gz --force
```


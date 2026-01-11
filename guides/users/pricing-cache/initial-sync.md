# Initial Sync

Sync pricing data from cloud provider APIs to seed the local cache.

> **Before syncing**: Ensure you have configured credentials for the providers you want to sync. See the [Cloud Provider Credentials](../credentials.md) guide for detailed setup instructions.

## Steps

```bash
./bin/terraquote pricing sync --providers aws,azure,gcp --verbose
./bin/terraquote pricing status --freshness-tolerance-days 30
```

### Single Provider

```bash
./bin/terraquote pricing sync --providers aws --region us-east-1 --incremental
```

### Force Full Refresh

```bash
./bin/terraquote pricing sync --providers gcp --force-full
```

## Tips

- Run sync on a connected machine; export for air-gapped targets.
- Use `--incremental` for faster refreshes after the first sync.
- Set `GCP_PROJECT_ID` when syncing GCP (see [Credentials Guide](../credentials.md)).
- Azure sync works without credentials (public API).
- AWS sync requires IAM credentials with Pricing API permissions.


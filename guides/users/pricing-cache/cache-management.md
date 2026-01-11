# Cache Management

Keep pricing data fresh and ready for estimations.

## Check Freshness

```bash
./bin/terraquote pricing status --freshness-tolerance-days 45
```

## Download/Upload via Artifact Storage

```bash
# Download latest
./bin/terraquote pricing download --storage-type s3 --storage-config s3-config.json

# Upload with explicit version
./bin/terraquote pricing upload --storage-type github --storage-config github-config.json --version v2025-01-15
```

## Export/Import

```bash
./bin/terraquote pricing export --file pricing-cache.tar.gz --compress
./bin/terraquote pricing import --file pricing-cache.tar.gz --force
```

## Troubleshooting

- If counts are zero, ensure sync completed and credentials are valid.
- Use `--verbose` on sync for diagnostic output.
- Re-download or re-sync if freshness is marked stale.


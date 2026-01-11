# Export and Import Pricing Cache

## Online: Export Cache

```bash
./bin/terraquote pricing sync --providers aws,azure,gcp --verbose
./bin/terraquote pricing export --file pricing-cache.tar.gz --compress --version v$(date +%Y%m%d)
ls pricing-cache.tar.gz pricing-cache.tar.gz.metadata.json
```

## Transfer

- Move both the archive and metadata to the air-gapped environment.
- Verify checksums if your process requires it.

## Air-Gapped: Import Cache

```bash
./bin/terraquote pricing import --file pricing-cache.tar.gz --force
./bin/terraquote pricing status --freshness-tolerance-days 60
```

## Offline Estimation

```bash
./bin/terraquote estimate plan.json --offline --format detailed
```

If your plan depends on custom pricing or usage assumptions, transfer those files too:

```bash
./bin/terraquote estimate plan.json \
  --pricing-override discounts.yaml \
  --usage-file usage-profiles.yaml --usage-profile production \
  --offline
```


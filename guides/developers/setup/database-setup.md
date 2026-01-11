# Database Setup (Pricing Cache)

Terraquote uses SQLite for the pricing cache. The default path is created automatically.

## Initialize

```bash
./bin/terraquote pricing sync --providers aws,azure,gcp
```

## Location

Use `pricing status` to confirm the active cache path.

## Backup/Restore

- Export: `./bin/terraquote pricing export --file pricing-cache.tar.gz --compress`
- Import: `./bin/terraquote pricing import --file pricing-cache.tar.gz --force`


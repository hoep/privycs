# Privycs database migrations

## Layout

- `000_baseline_<date>.up.sql` -- canonical schema baseline derived
  from `pg_dump -s` of the live Privycs database. Tolerant of
  environment-specific extensions (pg_cron, pg_repack, pgcrypto,
  pgstattuple) so it applies on any vanilla PostgreSQL 16+. This is
  the fresh-install path. `*.down.sql` drops `public` -- destructive,
  CI-teardown only.
- New migrations go here as `<NNN>_<name>.up.sql` /
  `<NNN>_<name>.down.sql`, with `NNN` strictly higher than the
  baseline (`001_`, `002_`, ...). Apply order is `sort -V`.
- `historical/` -- the 123-file pre-baseline sequence (kept for the
  audit trail; not in the apply path). See
  `docs/production_readiness_plan.md` §3.5 for why those files were
  archived instead of fixed individually.

## Filename convention

`<version>_<name>.up.sql` and (optionally) `<version>_<name>.down.sql`
-- the golang-migrate convention. `scripts/migrate.sh` uses
golang-migrate and expects this layout.

## Applying

### Fresh install

```bash
./scripts/migrate.sh up
```

This applies the baseline (creating ~263 tables) plus any
post-baseline migrations.

### Existing install (production)

Production databases already have the baseline schema -- they were
built incrementally by applying the historical sequence over time.
**Do not re-apply the baseline to production.** Instead, mark the
baseline as applied without running it:

```bash
./scripts/migrate.sh force 0
```

After that, `./scripts/migrate.sh up` applies only post-baseline
migrations.

### CI

`.github/workflows/ci.yml` has a non-blocking `migrations` job that
spins up a fresh PostgreSQL 16 container and applies
`migrations/*.sql` (excluding `*.down.sql`) in `sort -V` order. It is
the canary for new ordering breakage.

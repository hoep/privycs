# Privycs database migrations

## Layout

- `000_baseline_<date>.sql` -- a schema-only dump of the live Privycs
  PostgreSQL database. This is the canonical fresh-install path.
- New migrations are added here as `001_<name>.sql`, `002_<name>.sql`, ...
- `historical/` -- the 123-file pre-baseline migration sequence, kept
  for the audit trail. Not in the apply path: those files had real
  ordering conflicts and duplicate `CREATE TABLE` statements that
  prevented a clean fresh-install apply. The schema they collectively
  built is captured in the baseline.

## Apply order

`sort -V migrations/*.sql` -- baseline first, then any post-baseline
migrations in numeric order.

## CI

`.github/workflows/ci.yml` has a non-blocking `migrations` job that
spins up a fresh PostgreSQL and applies `migrations/*.sql` in order.
The job stays SOFT (`continue-on-error: true`) so any future ordering
breakage in new migrations surfaces immediately without blocking the
build.

## Live production

Live production databases already have this schema (the baseline is
*derived* from them). They do NOT re-apply this baseline. They only
apply newer migrations added after the baseline.

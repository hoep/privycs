# Database migrations

Privycs uses the [golang-migrate](https://github.com/golang-migrate/migrate)
CLI (not embedded in the gateway). `scripts/migrate.sh` is a thin wrapper.
This document describes the discipline that keeps server **updates** actually
upgrading the DB schema.

## The model ("approach A": frozen baseline + incremental migrations)

- `migrations/000_baseline_<date>.up.sql` is the **baseline** — a full
  `pg_dump -s` snapshot of the schema. It maps to golang-migrate **version 0**.
  It is only valid on an empty database (plain `CREATE TABLE`s, not idempotent).
- Every schema change after the baseline is a **new incremental migration**:
  a timestamped `<ts>_<name>.up.sql` + `<ts>_<name>.down.sql` pair. The
  timestamp version sorts *after* the baseline, so `migrate up` applies it and
  skips the baseline.
- `schema_migrations` (a golang-migrate table) records the current version.

## Golden rule

**Every DB schema change = one new incremental migration.** Never edit existing
applied migrations, and never hand-edit the baseline to sneak in a change.

```bash
./scripts/migrate.sh create add_transit_subnet_to_s2s
# edit the generated <ts>_add_transit_subnet_to_s2s.up.sql  (ALTER ...)
# edit the matching .down.sql                                (reverse it)
./scripts/migrate.sh up        # apply locally to verify
```

Both `.up.sql` and `.down.sql` must be filled in. The down must cleanly reverse
the up (use `IF EXISTS` / `IF NOT EXISTS` so reverses are idempotent).

## The baseline is frozen

Do **not** regenerate `000_baseline_*.up.sql` casually. It is recorded as
version 0 on every box (`migrate force 0`), and changing its content does not
re-run it on existing boxes — it only breaks the assumption that "version 0 ==
this exact schema". New changes always go into a new incremental migration.

### Re-baselining (rare, deliberate)

Squashing the accumulated incremental migrations back into a fresh baseline is
an occasional housekeeping act, not a routine one. When it happens:

1. Generate a new baseline dump and replace `000_baseline_*`.
2. Every **already-installed** box must do a one-time catch-up so its
   `schema_migrations` version matches the new baseline:
   `./scripts/migrate.sh force 0` (then `up`).
3. Coordinate/announce it — an uncoordinated re-baseline desyncs every box.

## How install.sh and update.sh use migrations

Both scripts share an `ensure_migrate_cli()` helper (pinned `MIGRATE_VERSION`,
downloads the golang-migrate binary for the box arch if missing).

### Fresh install (`install.sh`)

1. Apply `schema.sql` (the published baseline) via `psql`.
2. `migrate ... force 0` — record the baseline as applied (creates
   `schema_migrations` at version 0).
3. `migrate ... up` — apply any incremental migrations after the baseline.

This avoids the old bug where a later `migrate up` would try to re-apply the
baseline (version 0) and fail because the tables already exist.

### Update (`update.sh`)

The old step ("run the gateway for 20s and grep its output") did **not** run any
migration — which is why old boxes never upgraded their schema. It is replaced
by a real migration step (`run_db_migrations`):

1. Ensure the migrate CLI.
2. Download + extract `migrations-latest.tar.gz`.
3. Build `DATABASE_URL` from the box's own `config/privycs.json`.
4. Probe `migrate version`:
   - **unset** (no `schema_migrations`): `force 0`, then `up`.
   - **0** or a **legacy numeric** version: `up` only.
5. `migrate ... up`. "no change" is treated as success; a real error is logged
   loudly (schema left as-is, never silently passed). It never runs `down` and
   never drops anything.

### Behaviour by existing `schema_migrations` state (important)

Already-installed boxes have an unknown `schema_migrations` state. `update.sh`
handles all three:

| Recorded version | What `update.sh` does | Why it's safe |
| --- | --- | --- |
| **unset** (table/row absent — boxes provisioned from `schema.sql`) | `force 0` then `up` | Without `force 0`, a naive `up` tries to re-apply the baseline dump (which contains psql meta-commands) and fails. `force 0` says "you're already at the baseline". |
| **0** | `up` only | Already on the recorded baseline; only incrementals apply. |
| **legacy numeric** (e.g. `125` from the old historical sequence) | `up` only | golang-migrate applies only migrations with a version higher than the current one; timestamped incrementals are `>` any legacy number, and the baseline (0) is skipped. |

If `schema_migrations` is **dirty** (a prior migration half-applied),
golang-migrate refuses to run and the error is surfaced loudly — resolve it
manually (`./scripts/migrate.sh` + a `force <version>` to the known-good
version) before retrying.

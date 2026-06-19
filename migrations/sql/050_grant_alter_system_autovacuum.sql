-- 050: Grant least-privilege ALTER SYSTEM on the tunable autovacuum parameters to the
-- privycs role, so the Database Maintenance UI (POST /api/v1/maintenance/db/autovacuum,
-- which runs ALTER SYSTEM + pg_reload_conf) can adjust autovacuum WITHOUT the gateway
-- connecting as a PostgreSQL superuser.
--
-- PostgreSQL 15+ feature (production is 17). Only these 5 parameters become settable;
-- everything else (e.g. shared_buffers) stays denied -- verified: ALTER SYSTEM SET
-- shared_buffers still returns "permission denied" for privycs after this grant.
--
-- NOTE: must be applied by a superuser (run as the postgres role); the gateway does not
-- auto-apply SQL migrations.
GRANT ALTER SYSTEM ON PARAMETER
    autovacuum_vacuum_threshold,
    autovacuum_analyze_threshold,
    autovacuum_vacuum_scale_factor,
    autovacuum_analyze_scale_factor,
    autovacuum_naptime
  TO privycs;

-- ALTER SYSTEM only WRITES postgresql.auto.conf; the values take effect on a config
-- reload. The handler calls pg_reload_conf(), which is superuser-only by default, so the
-- role also needs EXECUTE on it (otherwise the save errors with
-- "permission denied for function pg_reload_conf" and the change never applies).
GRANT EXECUTE ON FUNCTION pg_reload_conf() TO privycs;

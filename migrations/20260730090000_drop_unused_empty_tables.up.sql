-- Dead-code audit (2026-07-30), Phase 1: drop three tables that no code reads or
-- writes, that nothing in the database depends on, and that are empty.
--
-- Verification performed before writing this migration:
--   * 0 references in non-test Go across cmd/, internal/, pkg/
--   * 0 references in scripts/, frontend/src/, migrations/ (outside the baseline)
--   * 0 incoming foreign keys, no view and no plpgsql function mentions them
--   * row count 0 in production at the time of writing
--
-- Deliberately NOT dropped, although the audit listed them:
--   * sla_rules / sla_config / v_active_sla_alerts -- sla_alerts (a table we keep)
--     has a foreign key onto sla_rules, and both tables still hold rows (8 / 6).
--   * threat_subcategories -- holds 38 rows that exist in no seed file.
-- Those need an explicit owner decision and a data-migration plan first.

DROP TABLE IF EXISTS public.overlay_import_jobs;
DROP TABLE IF EXISTS public.openvpn_connections;
DROP TABLE IF EXISTS public.suricata_rules;

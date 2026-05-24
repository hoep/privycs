-- 003_agent_ip_rules.down.sql
--
-- Rollback for 003_agent_ip_rules.up.sql.
-- DROP TABLE removes the indexes and comments transitively.

BEGIN;

DROP TABLE IF EXISTS agent_ip_rules;

COMMIT;

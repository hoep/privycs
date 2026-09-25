-- Index the foreign key column suricata_auto_bans.alert_id.
--
-- suricata_auto_bans.alert_id references suricata_alerts, and the referencing
-- column had no index. PostgreSQL does not create one for a foreign key -- only
-- the referenced side gets an index automatically -- so every row deleted from
-- suricata_alerts required a full scan of suricata_auto_bans to prove no ban still
-- pointed at it.
--
-- The cost was not theoretical. When suricata_alerts retention was first enforced,
-- a batch of 100000 deletions ran for more than eleven minutes without finishing,
-- while the plan showed a correct index scan for the rows themselves: the time was
-- entirely in the foreign-key check. suricata_auto_bans holds 327351 rows over
-- 233 MB, scanned once per deleted row.
--
-- This is also why the table had accumulated 344 days of alerts against a 90-day
-- policy even once its cleanup function was reachable: enforcing retention on a
-- table this size was effectively unable to complete.
--
-- Built without CONCURRENTLY deliberately. golang-migrate runs each migration in a
-- transaction, which CONCURRENTLY forbids; the table is 233 MB, so the build takes
-- seconds, and a migration that cannot run inside a transaction is a worse trade
-- for a table this size.

CREATE INDEX IF NOT EXISTS idx_suricata_auto_bans_alert_id
    ON suricata_auto_bans (alert_id);

COMMENT ON INDEX idx_suricata_auto_bans_alert_id IS
'Foreign-key support for suricata_auto_bans.alert_id -> suricata_alerts. Without it every delete from suricata_alerts scans this table in full.';

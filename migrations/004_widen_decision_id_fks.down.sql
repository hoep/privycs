-- 004_widen_decision_id_fks.down.sql
--
-- Reverses 004_widen_decision_id_fks.up.sql. UNSAFE in any environment
-- where crowdsec_decisions.id has produced values >= 2^31, because the
-- CAST back to INTEGER will fail for those rows. Only use to roll back
-- on a fresh DB where the sequence has not yet crossed the boundary.

BEGIN;

ALTER TABLE suricata_alerts
    ALTER COLUMN crowdsec_decision_id TYPE INTEGER;

ALTER TABLE suricata_auto_bans
    ALTER COLUMN crowdsec_decision_id TYPE INTEGER;

COMMIT;

-- 004_widen_decision_id_fks.up.sql
--
-- Followup to the 2026-05-28 crowdsec_decisions.id INTEGER -> BIGINT
-- migration. The parent column was widened, but two dependent
-- crowdsec_decision_id FK columns were left as INTEGER:
--
--   suricata_auto_bans.crowdsec_decision_id  (INTEGER)
--   suricata_alerts.crowdsec_decision_id     (INTEGER)
--
-- Both reference crowdsec_decisions.id, which is now generating
-- values past 2^31. The first overflow surfaced in production on
-- 2026-05-30:
--
--   ERROR: Auto-ban processing failed: failed to insert auto-ban
--   record: pq: value "2347995088" is out of range for type integer
--
-- Symptom: brand-new Suricata-triggered bans silently dropped from
-- the suricata_auto_bans audit trail (and from the suricata_alerts
-- correlation column) once decision IDs crossed 2^31. The
-- crowdsec_decisions parent row still got written, so the ban itself
-- worked, but the audit/correlation linkage was lost.
--
-- Widening to BIGINT is non-destructive (just a type widening with no
-- data rewrite needed on small numeric values).

BEGIN;

ALTER TABLE suricata_auto_bans
    ALTER COLUMN crowdsec_decision_id TYPE BIGINT;

ALTER TABLE suricata_alerts
    ALTER COLUMN crowdsec_decision_id TYPE BIGINT;

COMMIT;

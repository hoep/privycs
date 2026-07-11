-- Stop crowdsec_decisions churn: one row per (agent_id, ip_address), revived on re-ban.
--
-- BACKGROUND: the full-sync upsert used ON CONFLICT (agent_id, ip_address)
-- WHERE is_active = true (partial unique index unique_active_decision). When the
-- reconciliation step deactivated a row (expired / orphaned) and the same IP
-- reappeared in a later sync, the partial conflict target could no longer see the
-- deactivated row, so a brand-new row was INSERTed instead of reviving the old
-- one. Over weeks this accumulated millions of duplicate inactive rows (same
-- decision_id repeated) -- 2.6M rows / 1.2 GB observed, 98% inactive -- inflating
-- every insert (9 indexes maintained), the is_active COUNT/UPDATE scans, and
-- autovacuum. Per-event history is unaffected: it lives in crowdsec_alerts.
--
-- FIX: collapse to exactly one row per (agent_id, ip_address) -- the active row
-- if present, else the most recent -- then replace the partial unique index with a
-- full unique index so the upsert (updated in crowdsec_repository_batch.go) can
-- revive a deactivated row via ON CONFLICT (agent_id, ip_address) DO UPDATE
-- SET is_active = TRUE instead of inserting a duplicate.
--
-- NOTE: the collapse DELETE is a one-way data change (the down migration cannot
-- restore removed duplicate rows). Active bans are never removed.

-- 1. Collapse duplicates: keep the active row (or the most recent) per (agent,ip).
DELETE FROM crowdsec_decisions c
USING (
    SELECT id,
           row_number() OVER (
               PARTITION BY agent_id, ip_address
               ORDER BY is_active DESC, created_at DESC, id DESC
           ) AS rn
    FROM crowdsec_decisions
) t
WHERE c.id = t.id
  AND t.rn > 1;

-- 2. Swap the partial unique index for a full one on (agent_id, ip_address).
DROP INDEX IF EXISTS unique_active_decision;
CREATE UNIQUE INDEX IF NOT EXISTS unique_agent_ip_decision
    ON crowdsec_decisions (agent_id, ip_address);

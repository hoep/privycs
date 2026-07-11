-- Revert to the partial unique index on active decisions only.
-- The collapse DELETE in the up migration is NOT reversible: removed duplicate
-- rows cannot be restored. This only restores the index shape so the old
-- partial-conflict upsert would function again.

DROP INDEX IF EXISTS unique_agent_ip_decision;
CREATE UNIQUE INDEX IF NOT EXISTS unique_active_decision
    ON crowdsec_decisions (agent_id, ip_address)
    WHERE (is_active = true);

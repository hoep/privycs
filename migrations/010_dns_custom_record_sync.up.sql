-- Custom DNS record sync from per-agent AdGuard Home / Pi-hole servers.
--
-- Two new tables let the Gateway pull custom DNS rewrites/aliases from
-- external DNS servers running on (or near) a site's agent, store them
-- centrally, and push the merged, precedence-resolved set down to the
-- agent's dnsmasq inside the existing dns_config_sync message.
--
-- dns_sync_sources     -- one row per configured AdGuard/Pi-hole source for an
--                         agent. The source credential (app-password / admin
--                         password) is stored AES-256-GCM encrypted with the
--                         Gateway master key (NOT the agent-scoped key) so the
--                         Gateway pull worker can decrypt it to authenticate.
-- dns_synced_records   -- the records pulled from each source. Replaced wholesale
--                         per source on every successful pull. The merged view
--                         (precedence-resolved, domain-routing-excluded) is built
--                         at read time, not stored.
--
-- Owned by `postgres` like the other dns_* tables; the migration runner
-- (golang-migrate via scripts/migrate.sh) applies this as a standard
-- CREATE/ALTER. Defaults are conservative so existing behaviour is unchanged
-- until an operator configures a source.

BEGIN;

-- ---------------------------------------------------------------------------
-- dns_sync_sources
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS dns_sync_sources (
    id                    SERIAL PRIMARY KEY,
    agent_id              TEXT        NOT NULL,
    type                  TEXT        NOT NULL CHECK (type IN ('adguard', 'pihole')),
    url                   TEXT        NOT NULL,
    username              TEXT,
    -- AES-256-GCM (master key) base64; NULL/'' = no stored credential.
    credential_encrypted  TEXT,
    priority              INTEGER     NOT NULL DEFAULT 100,
    enabled               BOOLEAN     NOT NULL DEFAULT true,
    sync_interval_seconds INTEGER     NOT NULL DEFAULT 900,
    last_sync_at          TIMESTAMPTZ,
    last_sync_status      TEXT,
    last_error            TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_dns_sync_sources_agent_id
    ON dns_sync_sources(agent_id);

COMMENT ON TABLE dns_sync_sources IS
    'External DNS servers (AdGuard Home / Pi-hole) the Gateway pulls custom DNS records from, per agent. credential_encrypted is AES-256-GCM with the Gateway master key.';
COMMENT ON COLUMN dns_sync_sources.priority IS
    'Lower number wins. When two sources define the same domain the lowest-priority-number source is kept in the merged set.';
COMMENT ON COLUMN dns_sync_sources.credential_encrypted IS
    'AdGuard/Pi-hole password (app-password) encrypted with the Gateway master key (AgentKeyManager.EncryptKey). Never returned via the API.';

-- ---------------------------------------------------------------------------
-- dns_synced_records
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS dns_synced_records (
    id          SERIAL PRIMARY KEY,
    agent_id    TEXT        NOT NULL,
    source_id   INTEGER     NOT NULL REFERENCES dns_sync_sources(id) ON DELETE CASCADE,
    domain      TEXT        NOT NULL,
    record_type TEXT,
    value       TEXT,
    is_wildcard BOOLEAN     DEFAULT false,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_dns_synced_records_agent_id
    ON dns_synced_records(agent_id);
CREATE INDEX IF NOT EXISTS idx_dns_synced_records_source_id
    ON dns_synced_records(source_id);

COMMENT ON TABLE dns_synced_records IS
    'Custom DNS records pulled from a dns_sync_sources source. Replaced wholesale per source on each successful pull. The merged/precedence-resolved view is computed at read time.';

COMMIT;

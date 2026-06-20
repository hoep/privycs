-- Bulk exit-point import jobs.
--
-- A bulk import takes a homogeneous ZIP of VPN profiles (all WireGuard .conf,
-- all OpenVPN .ovpn, or all IPSec .sswan), creates one exit point per file and
-- provisions a namespace interface on the agent, strictly one at a time. These
-- tables track the job and its per-file progress so the UI can poll status and
-- failed items can be retried later.

CREATE TABLE IF NOT EXISTS bulk_exit_import_jobs (
    id                    BIGSERIAL PRIMARY KEY,
    protocol              VARCHAR(20)  NOT NULL,            -- wireguard | openvpn | ipsec (detected from the ZIP)
    provider_interface_id INTEGER      NOT NULL,            -- parent provider interface the exits attach to
    agent_id              VARCHAR(255) NOT NULL,            -- resolved from the provider interface
    total                 INTEGER      NOT NULL DEFAULT 0,
    succeeded             INTEGER      NOT NULL DEFAULT 0,
    failed                INTEGER      NOT NULL DEFAULT 0,
    status                VARCHAR(20)  NOT NULL DEFAULT 'pending', -- pending | running | done | error
    error                 TEXT,
    created_by            VARCHAR(255),
    created_at            TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS bulk_exit_import_job_items (
    id          BIGSERIAL PRIMARY KEY,
    job_id      BIGINT       NOT NULL REFERENCES bulk_exit_import_jobs(id) ON DELETE CASCADE,
    file_name   VARCHAR(512) NOT NULL,
    exit_name   VARCHAR(255),
    exit_id     INTEGER,                                   -- created exit row id (once created)
    status      VARCHAR(20)  NOT NULL DEFAULT 'pending',   -- pending | running | done | failed
    error       TEXT,
    started_at  TIMESTAMPTZ,
    finished_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_bulk_exit_import_job_items_job ON bulk_exit_import_job_items(job_id);
CREATE INDEX IF NOT EXISTS idx_bulk_exit_import_jobs_status ON bulk_exit_import_jobs(status);

-- Migration 136: interface digital-twin relationship store
--
-- Records that a clone interface is a managed digital twin of a source
-- interface (any protocol), with an optional autosync flag and last
-- sync status surfaced in the UI.
--
-- No cross-table FK: interface ids live in three protocol-specific
-- tables (wireguard_interfaces / openvpn_interfaces / ipsec_interfaces),
-- so the row carries `protocol` to disambiguate and orphan cleanup is
-- handled in application code on interface delete + the backstop worker.
-- NOT auto-applied: psql -f this file before running the new gateway.

BEGIN;

CREATE TABLE IF NOT EXISTS interface_twins (
    id                  SERIAL PRIMARY KEY,
    source_interface_id INTEGER     NOT NULL,
    clone_interface_id  INTEGER     NOT NULL,
    protocol            VARCHAR(16) NOT NULL,           -- wireguard | openvpn | ipsec
    autosync            BOOLEAN     NOT NULL DEFAULT false,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_sync_at        TIMESTAMPTZ NULL,
    last_sync_status    VARCHAR(32) NULL,               -- ok | drift | error | ''
    last_sync_detail    TEXT        NULL
);

-- A given interface can be the clone of exactly one source.
CREATE UNIQUE INDEX IF NOT EXISTS idx_interface_twins_clone
    ON interface_twins (protocol, clone_interface_id);

CREATE INDEX IF NOT EXISTS idx_interface_twins_source
    ON interface_twins (protocol, source_interface_id);

COMMENT ON TABLE interface_twins IS
    'Digital-twin links: clone_interface_id is a managed read-only mirror of source_interface_id (per protocol). autosync drives event-driven + backstop convergence.';

COMMIT;

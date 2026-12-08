-- Provider accounts (read-only device inventory) for overlay provider exits.
--
-- An owner can register the accounts of a commercial VPN provider (Mullvad).
-- The gateway reads, never changes, the account's devices: name, WireGuard
-- public key and the tunnel address the provider assigned to that key, plus
-- the account's expiry. With that the provider catalog can
--   - flag exits whose tunnel address is not the one of their key (some
--     servers drop such traffic) and, when catalog_auto_fix_address is on,
--     correct it,
--   - flag exits whose key is in none of the registered accounts,
--   - count a key's exits across all agents,
--   - warn before an account expires.
--
-- provider_accounts.account_number_encrypted: AES-256-GCM (master key); the
-- number is never returned by the API, only account_hint (last 4 digits).

CREATE TABLE IF NOT EXISTS provider_accounts (
    id                        SERIAL PRIMARY KEY,
    provider                  VARCHAR(32)  NOT NULL,
    label                     VARCHAR(64)  NOT NULL,
    account_number_encrypted  TEXT         NOT NULL,
    account_hint              VARCHAR(8)   NOT NULL DEFAULT '',
    expiry                    TIMESTAMPTZ,
    expiry_warned_days        INTEGER      NOT NULL DEFAULT 0,
    last_sync_at              TIMESTAMPTZ,
    last_error                TEXT         NOT NULL DEFAULT '',
    created_at                TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at                TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (provider, label)
);

CREATE TABLE IF NOT EXISTS provider_account_devices (
    id            SERIAL PRIMARY KEY,
    account_id    INTEGER      NOT NULL REFERENCES provider_accounts(id) ON DELETE CASCADE,
    name          VARCHAR(128) NOT NULL DEFAULT '',
    public_key    VARCHAR(64)  NOT NULL,
    ipv4_address  VARCHAR(64)  NOT NULL DEFAULT '',
    ipv6_address  VARCHAR(64)  NOT NULL DEFAULT '',
    created       TIMESTAMPTZ,
    synced_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (account_id, public_key)
);

CREATE INDEX IF NOT EXISTS idx_provider_account_devices_public_key
    ON provider_account_devices (public_key);

ALTER TABLE wireguard_interfaces
    ADD COLUMN IF NOT EXISTS catalog_auto_fix_address BOOLEAN NOT NULL DEFAULT false;

-- 005_tv_device_enrollment.up.sql
--
-- TV device-code enrollment ("Link a TV"), the OAuth 2.0 Device Authorization
-- Grant (RFC 8628) trimmed to our needs. TVs have no camera (no QR scan) and a
-- hostile on-screen keyboard, so the TV shows a short user_code, the user enters
-- it on their phone (already logged in at www.privycs.com/link), and the TV is
-- authorized and handed a scoped, revocable per-device token.
--
-- The issued token itself is a normal row in api_keys (scope 'tv', read-only,
-- revocable) -- this table only tracks the short-lived pending handshake.

BEGIN;

CREATE TABLE IF NOT EXISTS tv_device_codes (
    -- Opaque, >=256-bit CSPRNG, server-side only, NEVER shown to the user.
    device_code   TEXT PRIMARY KEY,
    -- Short, human-enterable code shown on the TV, e.g. "WDJB-MJHT".
    user_code     VARCHAR(9)  NOT NULL,
    -- Which TV client started the flow: 'appletv' | 'androidtv'.
    client        VARCHAR(16) NOT NULL,
    app_version   VARCHAR(32),
    -- pending -> approved -> consumed; or expired.
    status        VARCHAR(16) NOT NULL DEFAULT 'pending',
    -- Bound to the approving user (NULL until approve). FK to users.id (varchar).
    user_id       VARCHAR REFERENCES users(id) ON DELETE CASCADE,
    -- Plaintext API key, stashed only between approve and the single poll that
    -- consumes it; cleared (set NULL) when status flips to 'consumed'.
    issued_token  TEXT,
    -- Human label stored on the issued api_keys row ("Apple TV - 2026-06-07").
    label         VARCHAR(64),
    -- Client IP of the /start call, for rate-limiting and audit.
    client_ip     VARCHAR(64),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at    TIMESTAMPTZ NOT NULL,
    last_poll_at  TIMESTAMPTZ
);

-- user_code must be unique among LIVE (still pending) codes; once a code is
-- approved/consumed/expired its value may be reused by a fresh handshake.
CREATE UNIQUE INDEX IF NOT EXISTS idx_tv_device_codes_user_code_live
    ON tv_device_codes (user_code) WHERE status = 'pending';

-- Sweep of expired rows scans by expires_at.
CREATE INDEX IF NOT EXISTS idx_tv_device_codes_expires_at
    ON tv_device_codes (expires_at);

COMMENT ON TABLE  tv_device_codes IS 'Short-lived RFC 8628 device-code handshakes for TV (Apple TV / Android TV) enrollment. The issued credential lives in api_keys (scope tv).';
COMMENT ON COLUMN tv_device_codes.issued_token IS 'Plaintext api_key stashed between approve and the single consuming poll; cleared on consume.';

COMMIT;

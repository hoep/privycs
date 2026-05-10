-- 134_interface_obfuscation.sql
--
-- Per-interface AmneziaWG (AWG) obfuscation support — DPI-bypass extension
-- on top of vanilla WireGuard. Schema additions only; the default state is
-- byte-identical to pre-migration behaviour (obfuscation_enabled=false,
-- obfuscation_config=NULL, obfuscation_overrides=NULL, awg_capable=false).
--
-- Background: in censored networks (Russia, Iran, China and others) DPI
-- boxes reliably fingerprint vanilla WireGuard handshakes by their fixed
-- 4-byte magic headers (0x01..0x04 followed by three null bytes). Once
-- detected the tunnel is dropped or rate-limited. AmneziaWG keeps the
-- WireGuard cryptography intact (Curve25519 / ChaCha20-Poly1305 / bidir
-- key rotation) but adds three transport-layer obfuscation layers that
-- defeat signature-based DPI:
--
--   * Junk packets (Jc / Jmin / Jmax) — random-sized noise sent before
--     the handshake to blur the start-of-session signature.
--   * Padding (S1..S4) — random bytes appended to handshake / data
--     packets so per-packet length distribution stops looking like WG.
--   * Dynamic magic headers (H1..H4) — replace the fixed 4-byte
--     identifiers at the start of each WG message type.
--   * Optional mimicry packets (I1..I5) — hex-encoded blobs that imitate
--     QUIC / DNS / SIP framing to confuse protocol-classification DPI.
--
-- The AWG specification mandates that all parameters match between
-- server and clients EXCEPT Jc / Jmin / Jmax which may legitimately
-- differ per peer. We model that asymmetry directly:
--
--   wireguard_interfaces.obfuscation_config       — full param set,
--                                                   tunnel-wide.
--   wireguard_peers.obfuscation_overrides         — optional per-peer
--                                                   override of Jc /
--                                                   Jmin / Jmax only.
--                                                   App-layer rejects
--                                                   any other key.
--
-- Capability flag: AWG requires the amneziawg kernel module + tools on
-- the agent host. Older agents and agents whose host has no DKMS build
-- cannot serve AWG interfaces. The agent reports its capability on
-- WebSocket-reconnect; the gateway stores it here for UI gating.
--
-- Storage choice — JSONB:
-- We follow the existing repo convention (migrations 018, 058, 065)
-- and store the parameter set as JSONB rather than as 16 separate
-- columns. Sparse data, schema-future-proof (new AWG fields drop in
-- without a migration), and partial-index on the boolean keeps filter
-- queries cheap. App-layer Go validation on AWGObfuscationConfig
-- guarantees the shape; the DB only enforces presence of the boolean.

ALTER TABLE wireguard_interfaces
    ADD COLUMN IF NOT EXISTS obfuscation_enabled BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE wireguard_interfaces
    ADD COLUMN IF NOT EXISTS obfuscation_config JSONB NULL;

-- Partial index — most interfaces are vanilla WG (obfuscation_enabled=false),
-- so a partial index keeps the index small while still letting the gateway
-- quickly enumerate AWG-enabled interfaces for capability checks.
CREATE INDEX IF NOT EXISTS idx_wireguard_interfaces_obfuscation_enabled
    ON wireguard_interfaces (obfuscation_enabled)
    WHERE obfuscation_enabled = true;

ALTER TABLE wireguard_peers
    ADD COLUMN IF NOT EXISTS obfuscation_overrides JSONB NULL;

ALTER TABLE agent_configurations
    ADD COLUMN IF NOT EXISTS awg_capable BOOLEAN NOT NULL DEFAULT false;

COMMENT ON COLUMN wireguard_interfaces.obfuscation_enabled IS
    'When true, this interface uses AmneziaWG (awg-quick@<iface>) instead of vanilla WireGuard (wg-quick@<iface>). Both client and server must support AWG.';

COMMENT ON COLUMN wireguard_interfaces.obfuscation_config IS
    'AmneziaWG parameter set as JSONB. Schema: { jc int 0-128, jmin int 0-1280, jmax int 0-1280, s1 int 0-64, s2 int 0-64, s3 int 0-64, s4 int 0-32, h1..h4 uint32, i1..i5 hex-string }. NULL when obfuscation_enabled=false. App-layer (cmd/gateway/amneziawg_types.go) validates ranges.';

COMMENT ON COLUMN wireguard_peers.obfuscation_overrides IS
    'Optional per-peer override of Jc/Jmin/Jmax only. Schema: { jc int?, jmin int?, jmax int? }. Other AWG fields (h1-h4, s1-s4, i1-i5) are tunnel-wide per AWG specification and cannot be overridden per peer; app-layer rejects any other key. NULL means peer inherits the parent interfaces obfuscation_config unchanged.';

COMMENT ON COLUMN agent_configurations.awg_capable IS
    'Reported by the agent on WebSocket-registration. True when the host has the amneziawg kernel module loaded and awg/awg-quick binaries on PATH. Used by the gateway to gate the UI obfuscation toggle and to refuse AWG config pushes to non-capable agents.';

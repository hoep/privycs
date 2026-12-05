-- Post-quantum protection (RFC 8784 PPK) for IPSec, one key per client.
--
-- ipsec_interfaces.pq_safe switches PPKs on for an interface. ppk_required
-- decides whether a client without a PPK is refused (true) or still connects
-- with the classical key exchange only (false). Windows IKEv2 and older Apple
-- clients cannot use a PPK, so "optional" is the transition mode.
--
-- Every client (ipsec_connections row) gets its own PPK. strongSwan as
-- responder looks the key up by the PPK identity the client sends, so one
-- leaked client profile exposes only that client's traffic. The secret is
-- sealed with the gateway master key (AES-256-GCM), like the WireGuard PSKs.
--
-- The interface-level ppk_id/ppk_secret_encrypted columns are no longer read.

ALTER TABLE ipsec_interfaces
    ADD COLUMN IF NOT EXISTS ppk_required BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE ipsec_connections
    ADD COLUMN IF NOT EXISTS ppk_id VARCHAR(64);
ALTER TABLE ipsec_connections
    ADD COLUMN IF NOT EXISTS ppk_secret_encrypted TEXT;

-- Migration 130: Post-Quantum Safe IPSec via RFC 8784 PPK
--
-- Adds an opt-in pq_safe flag to ipsec_interfaces. When enabled, the
-- interface gets a 256-bit Postquantum Preshared Key (PPK) that strongSwan
-- mixes into the IKE_AUTH exchange alongside the classical (EC)DH key
-- agreement. Tunnels created under a PQ-Safe interface stay confidential
-- as long as either the classical key agreement OR the PPK remains
-- unbroken — the same defence-in-depth pattern already used for
-- WireGuard peers via Noise IKpsk2.
--
-- Existing interfaces keep pq_safe=false and behave exactly as before.
-- The flag is intended for strongSwan-to-strongSwan deployments;
-- iOS NEVPN and Windows IKEv2 do not currently support PPK and would
-- be incompatible with a PPK-required interface.
--
-- ppk_id is the public identifier sent in the IKE_AUTH PPK_IDENTITY
-- notify; ppk_secret_encrypted is the actual 256-bit secret encrypted
-- with the gateway master key (same AES-256-GCM scheme used for
-- wireguard_peers.private_key_encrypted).

ALTER TABLE ipsec_interfaces
    ADD COLUMN IF NOT EXISTS pq_safe BOOLEAN DEFAULT false;

ALTER TABLE ipsec_interfaces
    ADD COLUMN IF NOT EXISTS ppk_id VARCHAR(64);

ALTER TABLE ipsec_interfaces
    ADD COLUMN IF NOT EXISTS ppk_secret_encrypted TEXT;

CREATE INDEX IF NOT EXISTS idx_ipsec_iface_ppk
    ON ipsec_interfaces(ppk_id) WHERE ppk_id IS NOT NULL;

COMMENT ON COLUMN ipsec_interfaces.pq_safe IS
    'When true, this interface uses RFC 8784 PPK for post-quantum protection. Requires strongSwan >= 5.9.6 on both ends.';
COMMENT ON COLUMN ipsec_interfaces.ppk_id IS
    'RFC 8784 Postquantum Preshared Key identifier; null when pq_safe is false.';
COMMENT ON COLUMN ipsec_interfaces.ppk_secret_encrypted IS
    'AES-256-GCM encrypted 256-bit PPK; decrypted server-side before swanctl.conf push to the agent.';

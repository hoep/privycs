-- Record when the agent last saw a peer's endpoint alternate between devices.
--
-- WireGuard keeps one endpoint per public key. When two devices use the same
-- peer config, the endpoint flips between them and both lose packets. The
-- agent detects the alternation (peer_endpoint_conflict) and the gateway
-- stores the time here so the peer list can show a warning. NULL = never seen.

ALTER TABLE wireguard_peers
    ADD COLUMN IF NOT EXISTS endpoint_conflict_at TIMESTAMPTZ;

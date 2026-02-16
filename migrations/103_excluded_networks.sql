-- Migration 103: Add network_type to peer_bypass_networks for excluded networks (client-side local routing)
--
-- Excluded networks use OpenVPN's net_gateway directive to route traffic via the client's
-- original local default gateway, bypassing the VPN tunnel entirely. This differs from
-- bypass networks which use server-side ip rule routing (traffic enters tunnel, then routes back).
--
-- network_type = 'bypass'   -> server-side ip rule routing (existing behavior)
-- network_type = 'excluded' -> client-side net_gateway routing (new feature)

-- Step 1: Add network_type column with default 'bypass' (preserves existing rows)
ALTER TABLE peer_bypass_networks
    ADD COLUMN IF NOT EXISTS network_type VARCHAR(20) NOT NULL DEFAULT 'bypass';

-- Step 2: Add CHECK constraint for valid network types
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'check_network_type'
    ) THEN
        ALTER TABLE peer_bypass_networks
            ADD CONSTRAINT check_network_type CHECK (network_type IN ('bypass', 'excluded'));
    END IF;
END $$;

-- Step 3: Drop existing unique constraints and recreate with network_type included
-- This allows the same network CIDR to exist as both bypass and excluded for the same client

-- Drop old unique constraint for peer_id+network
ALTER TABLE peer_bypass_networks
    DROP CONSTRAINT IF EXISTS peer_bypass_networks_peer_id_network_key;

-- Drop old unique index for openvpn_client_id+network
DROP INDEX IF EXISTS peer_bypass_networks_openvpn_network_key;

-- Create new unique constraints that include network_type
CREATE UNIQUE INDEX IF NOT EXISTS peer_bypass_networks_peer_network_type_key
    ON peer_bypass_networks(peer_id, network, network_type)
    WHERE peer_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS peer_bypass_networks_openvpn_network_type_key
    ON peer_bypass_networks(openvpn_client_id, network, network_type)
    WHERE openvpn_client_id IS NOT NULL;

-- Step 4: Create index for network_type filtering
CREATE INDEX IF NOT EXISTS idx_peer_bypass_networks_type
    ON peer_bypass_networks(network_type);

COMMENT ON COLUMN peer_bypass_networks.network_type IS 'Type of network routing: bypass = server-side ip rule routing, excluded = client-side net_gateway local routing';

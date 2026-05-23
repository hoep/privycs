-- Migration: Add address column to ipsec_interfaces
-- This adds the Address field for IPSec interfaces, analogous to WireGuard/OpenVPN
-- The address field stores the server's VPN address in CIDR notation (e.g., "10.100.125.254/24")
-- which defines both the gateway IP and the internal network range

ALTER TABLE ipsec_interfaces
    ADD COLUMN IF NOT EXISTS address VARCHAR(45);

COMMENT ON COLUMN ipsec_interfaces.address IS 'Server VPN address in CIDR notation (e.g., 10.100.125.254/24), defines gateway IP and network range';

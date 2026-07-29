-- Connect router mode: let a privycs-connect client act as a route-only VPN
-- router that advertises a downstream LAN subnet (e.g. a Raspberry Pi making a
-- camera reachable over the overlay without the camera running a client).
--
--   router_mode        the token provisions a routing peer, not a plain host
--   advertised_routes  comma-separated downstream subnets behind the client
--                      (dual-stack: IPv4 and IPv6 CIDRs), added to the
--                      server-side peer AllowedIPs so crypto-routing sends that
--                      subnet's traffic to this peer
--   router_nat         false = pure route-only (default); true = the client
--                      MASQUERADEs VPN->LAN so the LAN device answers without a
--                      static return route on the home router
ALTER TABLE connect_enrollment_tokens
    ADD COLUMN IF NOT EXISTS router_mode       boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS advertised_routes  text    NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS router_nat         boolean NOT NULL DEFAULT false;

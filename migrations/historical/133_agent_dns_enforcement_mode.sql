-- 133_agent_dns_enforcement_mode.sql
--
-- Per-agent DNS enforcement mode for blocking client-side DoH/DoT bypass.
--
-- Background: shielded clients can bypass the gateway-pushed DNS server by
-- speaking DoH (TCP 443) directly to a public resolver (1.1.1.1, 8.8.8.8,
-- 9.9.9.9, ...) or DoT (TCP 853) to ditto. AdGuard / blocklists running
-- behind dnsmasq see none of those queries, so ad-blocking and policy
-- DNS-filtering can be silently defeated. Operators report "VPN ad-block
-- doesn't work on iOS/Android" — the cause is almost always a built-in
-- DoH endpoint in the OS or a Browser like Firefox/Chrome with TRR/Secure
-- DNS enabled.
--
-- This migration adds a per-agent toggle that the agent translates into
-- iptables rules to block these bypass paths. Three modes:
--
--   'off'                — current behaviour, no enforcement.
--   'block_bypass'       — DROP outbound TCP/UDP 853 from client subnets,
--                          DROP outbound TCP/UDP 443 to a curated ipset of
--                          well-known public DoH resolver IPs. Clients can
--                          still freely query their pushed DNS or any other
--                          plain-DNS server.
--   'force_via_redirect' — same DROPs PLUS nat-PREROUTING REDIRECT of any
--                          UDP/TCP 53 from client subnets to the agent's
--                          dns_ipv4_primary. Clients that hard-coded a
--                          public DNS in their config get force-routed to
--                          the agent's resolver regardless of intent.
--
-- DNS server IPs themselves reuse the existing agent_configurations
-- columns dns_ipv4_primary / dns_ipv6_primary; this migration only adds
-- the mode toggle.

ALTER TABLE agent_configurations
    ADD COLUMN IF NOT EXISTS dns_enforcement_mode VARCHAR(32) NOT NULL DEFAULT 'off';

-- Document the allowed values via CHECK so a misspelt mode never reaches
-- the agent. The agent itself also validates, but DB-level catch is the
-- earlier-failing layer.
ALTER TABLE agent_configurations
    DROP CONSTRAINT IF EXISTS agent_configurations_dns_enforcement_mode_check;
ALTER TABLE agent_configurations
    ADD CONSTRAINT agent_configurations_dns_enforcement_mode_check
    CHECK (dns_enforcement_mode IN ('off', 'block_bypass', 'force_via_redirect'));

COMMENT ON COLUMN agent_configurations.dns_enforcement_mode IS
    'Per-agent DNS bypass enforcement: off | block_bypass | force_via_redirect. Translated by the agent into iptables/ipset rules in chain PRIVYCS_DNS_ENFORCE.';

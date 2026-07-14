-- The dns_configurations column defaults still handed a NEW agent CoreDNS port 53 and
-- health port 8080. Port 53 is dnsmasq's (CoreDNS listens on 5353 and forwards to it),
-- and 8080 is the CrowdSec LAPI's. Whichever service lost the race at boot could not
-- bind and crash-looped -- observed as 272 CoreDNS restarts and 76 CrowdSec restarts,
-- with DNS dead for every VPN client on the host.
--
-- The Go defaults and a hard guard in GenerateCorefile were corrected on 2026-07-12,
-- but the DB defaults were not: any row created from them (an agent enrolled after
-- that date) would have reintroduced exactly the same conflict.
ALTER TABLE dns_configurations ALTER COLUMN coredns_port        SET DEFAULT 5353;
ALTER TABLE dns_configurations ALTER COLUMN coredns_health_port SET DEFAULT 8180;

-- Repair any row that still carries the conflicting values.
UPDATE dns_configurations SET coredns_port        = 5353 WHERE coredns_port        = 53;
UPDATE dns_configurations SET coredns_health_port = 8180 WHERE coredns_health_port = 8080;

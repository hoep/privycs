-- CoreDNS version the agent reports (registration and heartbeat); NULL until
-- an agent that reports it connects, '' when CoreDNS is not installed.
ALTER TABLE agent_configurations ADD COLUMN IF NOT EXISTS coredns_version varchar(32);

-- Migration 109: Add per-group layer control columns for domain routing
-- Allows administrators to configure which resolution mechanisms are active
-- for each routing group (DNS interception, auto-resolve, conntrack discovery).

ALTER TABLE domain_routing_groups
  ADD COLUMN IF NOT EXISTS dns_intercept_enabled BOOLEAN DEFAULT true,
  ADD COLUMN IF NOT EXISTS auto_resolve_enabled BOOLEAN DEFAULT true,
  ADD COLUMN IF NOT EXISTS conntrack_discovery_enabled BOOLEAN DEFAULT false;

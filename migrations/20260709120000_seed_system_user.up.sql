-- Seed the built-in 'system' user.
--
-- The system account owns infrastructure objects: site-to-site WireGuard peers
-- (SiteToSiteSQL.UpsertS2SPeer stamps user_id='system') and site-to-site IPSec
-- connections (resolveS2SConnectionOwner) carry user_id='system' so the
-- network-access ACL (PRIVYCS-ACCESS) resolves the site's network grants for
-- them instead of default-denying an unowned peer.
--
-- wireguard_peers.user_id / ipsec_connections.user_id are foreign keys to
-- users.id, so without this row a fresh install (schema-only baseline, no data)
-- violates wireguard_peers_user_id_fkey the moment an s2s peer is created. The
-- account existed ad-hoc on the original production database but was never
-- seeded by a migration; this closes that gap for fresh installs and the
-- integration harness.
--
-- Idempotent: inserts only when the row is absent, so existing installs (where
-- 'system' already exists, possibly with an operator-adjusted profile) are left
-- untouched.
INSERT INTO users (id, email, role, is_active, is_verified, first_name, last_name, created_at, updated_at)
SELECT 'system', 'system@privycs.com', 'system', true, false, 'System', 'Account', NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM users WHERE id = 'system');

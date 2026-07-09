-- Remove the seeded 'system' user, but ONLY if nothing references it -- never
-- orphan site-to-site peers or IPSec connections that carry user_id='system'
-- (that would strip their network-access ACL grants). In practice s2s objects
-- reference it, so this is typically a no-op.
DELETE FROM users
WHERE id = 'system'
  AND NOT EXISTS (SELECT 1 FROM wireguard_peers WHERE user_id = 'system')
  AND NOT EXISTS (SELECT 1 FROM ipsec_connections WHERE user_id = 'system');

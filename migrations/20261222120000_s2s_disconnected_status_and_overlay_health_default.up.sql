-- 0.9.6.56
--
-- 1. The site-to-site status reconcile sets 'disconnected' when a connected
--    link loses its handshake, but the CHECK constraint did not allow it: the
--    batch UPDATE failed, the dead link kept showing "connected", and other
--    links on the same agent stayed "deploying".
ALTER TABLE site_to_site_links DROP CONSTRAINT IF EXISTS site_to_site_links_status_check;
ALTER TABLE site_to_site_links ADD CONSTRAINT site_to_site_links_status_check
    CHECK (status IN ('pending', 'deploying', 'connected', 'disconnected', 'error', 'deleted'));

-- 2. New sites got an overlay health check every 5 minutes; the gateway's
--    defaults, the console's "reset to defaults" and every existing site use
--    1 minute (a dead exit is noticed 5 times later otherwise).
ALTER TABLE agent_configurations ALTER COLUMN overlay_health_check_interval SET DEFAULT '1m';

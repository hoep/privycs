-- Reverses 20261222120000. Links in 'disconnected' go back to 'connected'
-- (the old constraint has no other match for them).
UPDATE site_to_site_links SET status = 'connected' WHERE status = 'disconnected';
ALTER TABLE site_to_site_links DROP CONSTRAINT IF EXISTS site_to_site_links_status_check;
ALTER TABLE site_to_site_links ADD CONSTRAINT site_to_site_links_status_check
    CHECK (status IN ('pending', 'deploying', 'connected', 'error', 'deleted'));

ALTER TABLE agent_configurations ALTER COLUMN overlay_health_check_interval SET DEFAULT '5m';

-- 047: site-to-site server/client role
-- Each link designates one side as the SERVER (listens, no peer Endpoint) and the
-- other as the CLIENT (dials the server, PersistentKeepalive). Value is 'a' or 'b'.
-- Existing links default to 'a' (Site A is the server).
ALTER TABLE site_to_site_links ADD COLUMN IF NOT EXISTS server_side TEXT DEFAULT 'a';

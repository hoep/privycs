-- Categories that never trigger a Suricata auto-ban.
--
-- Auto-ban could only be narrowed by auto_ban_categories, an ALLOW list: empty
-- means "ban every category". Excluding two categories meant listing all the
-- others, and any category added later would then silently never be banned. All
-- five agents run with the allow list empty and every severity enabled, so every
-- alert of every kind became a ban -- including categories Suricata itself
-- describes as harmless.
--
-- Measured over the 30 days before this migration: 2,477 bans for
-- "Misc activity" (1,524 IPs) and 24 for "Not Suspicious Traffic". One external
-- host that pings a gateway once a second was banned 82 times, once every time
-- its ban expired, for a ping.
--
-- This adds a DENY list, checked before severity and the allow list. Its default
-- excludes exactly those two classtypes. The default also fills existing rows, so
-- it takes effect on every agent at once. An operator who wants them banned again
-- sets the list to [] in the Suricata settings.

ALTER TABLE suricata_config
    ADD COLUMN IF NOT EXISTS auto_ban_excluded_categories jsonb
        NOT NULL DEFAULT '["Not Suspicious Traffic", "Misc activity"]'::jsonb;

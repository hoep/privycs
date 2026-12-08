-- Exclude single exits of a catalog interface from the provider catalog check.
--
-- An overlay provider interface can carry exits to servers that are not in the
-- provider's list (an owner's own server next to Mullvad exits). Without an
-- exclusion the catalog reports them as "server removed". An excluded exit is
-- not compared, never re-pointed, not counted in the per-key load, and carries
-- catalog_status 'excluded'.

ALTER TABLE wireguard_peers
    ADD COLUMN IF NOT EXISTS catalog_excluded BOOLEAN NOT NULL DEFAULT false;

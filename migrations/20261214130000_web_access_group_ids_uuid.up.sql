-- Web Access: allowed_group_ids holds user_groups.id values, which are UUIDs.
-- The column was integer[], so no real group could ever be stored and the
-- proxy never evaluated groups. Existing integer values are kept as text:
-- they match no group, so such a resource stays closed to non-admins, as
-- before -- it does not open up to everyone.
ALTER TABLE web_access_resources
    ALTER COLUMN allowed_group_ids DROP DEFAULT,
    ALTER COLUMN allowed_group_ids TYPE text[] USING allowed_group_ids::text[],
    ALTER COLUMN allowed_group_ids SET DEFAULT '{}'::text[];

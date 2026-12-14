-- Back to integer[]. Group UUIDs cannot be represented as integers. A
-- resource that had groups gets {0}, a group that does not exist, so it stays
-- closed to non-admins instead of opening to every signed-in user.
ALTER TABLE web_access_resources
    ALTER COLUMN allowed_group_ids DROP DEFAULT,
    ALTER COLUMN allowed_group_ids TYPE integer[]
        USING CASE WHEN cardinality(allowed_group_ids) = 0 THEN '{}'::integer[] ELSE '{0}'::integer[] END,
    ALTER COLUMN allowed_group_ids SET DEFAULT '{}'::integer[];

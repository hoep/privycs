-- Removes the expired-partition cleanup.
--
-- Partitions then age out only through row-by-row deletion followed by
-- cleanup_empty_partitions, which on agent_logs meant 18 million deletions over
-- about 19 minutes per month, with the freed space staying inside a file that
-- nothing will reuse once the month has passed.
DROP FUNCTION IF EXISTS public.cleanup_expired_partitions();

DROP FUNCTION IF EXISTS public.cleanup_system_activity_events();
DELETE FROM data_retention_policies WHERE table_name = 'system_activity_events';

-- Reverting drops the record of which clients are still owed their routing.
-- Anything unapplied at that moment is forgotten, and delivery falls back to the
-- best-effort behaviour this table replaced.
DROP INDEX IF EXISTS public.client_routing_intents_outstanding_idx;
DROP INDEX IF EXISTS public.client_routing_intents_identity_idx;
DROP TABLE IF EXISTS public.client_routing_intents;

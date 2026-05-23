-- Migration 137: digital-twin autosync global settings
--
-- One authoritative row (id=1, CHECK enforced) holding the runtime-
-- tunable knobs for the digital-twin autosync subsystem:
--   - the event-engine master switch + debounce window
--   - the backstop reconcile worker enable + interval + per-tick cap
--   - delete_confirm_passes is PROVISIONED for the later, dedicated
--     delete-propagation increment (Option 2) and is NOT yet acted on
--     by the backstop worker, which today only adds/updates + flags.
--
-- Code constants remain the fallback when the row is unreadable; an
-- env kill-switch (PRIVYCS_TWIN_*_ENABLED) mirrors the existing worker
-- idiom for emergency disable without DB access.
-- NOT auto-applied: psql -f this file before running the new gateway.

BEGIN;

CREATE TABLE IF NOT EXISTS twin_autosync_settings (
    id                    INTEGER     PRIMARY KEY DEFAULT 1,
    autosync_enabled      BOOLEAN     NOT NULL DEFAULT true,
    backstop_enabled      BOOLEAN     NOT NULL DEFAULT true,
    backstop_interval_min INTEGER     NOT NULL DEFAULT 15,
    event_debounce_s      INTEGER     NOT NULL DEFAULT 10,
    max_per_tick          INTEGER     NOT NULL DEFAULT 25,
    delete_confirm_passes INTEGER     NOT NULL DEFAULT 2,
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT twin_autosync_settings_single   CHECK (id = 1),
    CONSTRAINT twin_autosync_interval_min      CHECK (backstop_interval_min >= 5),
    CONSTRAINT twin_autosync_debounce_min      CHECK (event_debounce_s >= 2),
    CONSTRAINT twin_autosync_max_per_tick_min  CHECK (max_per_tick >= 1),
    CONSTRAINT twin_autosync_confirm_min       CHECK (delete_confirm_passes >= 1)
);

-- Seed the single row with code-aligned defaults (idempotent).
INSERT INTO twin_autosync_settings (id) VALUES (1)
    ON CONFLICT (id) DO NOTHING;

COMMENT ON TABLE twin_autosync_settings IS
    'Global digital-twin autosync tunables (single row id=1). DB is the live source; code constants are the fallback.';
COMMENT ON COLUMN twin_autosync_settings.autosync_enabled IS
    'Master switch for the event-driven add/update engine (propagateToTwins). false = no event propagation.';
COMMENT ON COLUMN twin_autosync_settings.backstop_enabled IS
    'Enable the periodic backstop reconcile worker (safety-net for missed events). Stale-only, add/update + flag.';
COMMENT ON COLUMN twin_autosync_settings.backstop_interval_min IS
    'Backstop worker tick interval in minutes (min 5). Hot-tunable; the worker re-reads this each tick.';
COMMENT ON COLUMN twin_autosync_settings.event_debounce_s IS
    'Event-engine debounce window in seconds (min 2). Coalesces mutation bursts into one reconcile.';
COMMENT ON COLUMN twin_autosync_settings.max_per_tick IS
    'Max number of stale twins reconciled per backstop tick (min 1). Bounds load.';
COMMENT ON COLUMN twin_autosync_settings.delete_confirm_passes IS
    'PROVISIONED for the future delete-propagation increment. Not yet acted on: the backstop only adds/updates and flags clone-only entities.';

COMMIT;

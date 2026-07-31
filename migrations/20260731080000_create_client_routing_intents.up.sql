-- Durable routing intent per VPN client.
--
-- Until now a client's routing and access rules were an EVENT: when a client
-- connected, the gateway computed the desired set and fired one command at the
-- agent. If that command failed to reach the agent -- a gateway restart, a
-- websocket teardown, a reconnect backlog -- the intent was gone. Nothing
-- recorded that the client was still owed its rules, so the client kept running
-- with stale or absent routing while reporting as healthy.
--
-- This table turns the event into an obligation. A row says "agent A owes client
-- C this exact command", written BEFORE the command is dispatched and marked
-- applied only when the agent confirms it. Anything unapplied can therefore be
-- re-dispatched later, which is what makes delivery guaranteed rather than
-- best-effort.
--
-- One row per (agent, client, protocol, command): these commands are declarative
-- and carry the FULL desired set, and the agent clears the previous state before
-- applying, so only the newest intent for a given command is meaningful. Writing
-- a newer intent therefore replaces the older one instead of queueing behind it.

CREATE TABLE IF NOT EXISTS public.client_routing_intents (
    id              BIGSERIAL PRIMARY KEY,

    agent_id        TEXT        NOT NULL,
    client_id       INTEGER     NOT NULL,
    client_protocol TEXT        NOT NULL,
    command         TEXT        NOT NULL,

    -- The complete command arguments as dispatched. Re-dispatch replays this
    -- verbatim rather than recomputing, so a replay cannot silently differ from
    -- what was originally intended.
    args            JSONB       NOT NULL,
    -- Digest of args, so an unchanged intent can be recognised without comparing
    -- whole documents on every client connect.
    args_hash       TEXT        NOT NULL,

    desired_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    applied_at      TIMESTAMPTZ,
    attempts        INTEGER     NOT NULL DEFAULT 0,
    last_attempt_at TIMESTAMPTZ,
    last_error      TEXT,

    CONSTRAINT client_routing_intents_protocol_chk
        CHECK (client_protocol IN ('wireguard', 'openvpn', 'ipsec')),
    CONSTRAINT client_routing_intents_attempts_chk
        CHECK (attempts >= 0)
);

-- The identity of an intent. Re-stating the same intent updates the existing row.
CREATE UNIQUE INDEX IF NOT EXISTS client_routing_intents_identity_idx
    ON public.client_routing_intents (agent_id, client_id, client_protocol, command);

-- The reconciliation query: everything one agent still owes. Partial, because
-- applied rows are the overwhelming majority and are never scanned by it.
CREATE INDEX IF NOT EXISTS client_routing_intents_outstanding_idx
    ON public.client_routing_intents (agent_id, desired_at)
    WHERE applied_at IS NULL;

COMMENT ON TABLE public.client_routing_intents IS
    'Desired routing/access state per VPN client. Written before dispatch, marked applied on agent acknowledgement, re-dispatched on agent reconnect while unapplied.';
COMMENT ON COLUMN public.client_routing_intents.applied_at IS
    'NULL means the agent has not confirmed this intent. Such rows are re-dispatched when the agent reconnects.';
COMMENT ON COLUMN public.client_routing_intents.args IS
    'The command arguments as dispatched, replayed verbatim so a retry cannot differ from the original intent.';

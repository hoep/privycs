# ADR-008: Overlay-Client Routing Cleanup Worker

**Status:** Accepted
**Date:** 2026-04-21
**Deciders:** Privycs Engineering
**Related:** Commit bb378b45 (Iteration 3 Phase A), ADR-007 (parallel-running legacy-agent-token retirement — independent track)

---

## Context

Overlay-client routing on the agent creates three kernel-level artefacts per connected client:

- A policy rule at priority 1000: `from <client-IP> lookup <per-client-table>`
- A routing table named `overlay_client_<N>` (WireGuard peer_id + 100) or `xproto_client_<N>` (OpenVPN client_id + 5000) containing the default route into the exit namespace
- An IPv6 variant of each when dual-stack is configured

IPSec connections are cleaned up correctly when a client disconnects: a grace-period watchdog (5 min by default) expires and the gateway sends `remove_ipsec_overlay_client_routing` to the agent, which flushes both the rule and the table. See `cmd/gateway/websocket_ipsec_client_connected_handler.go:410`.

**WireGuard and OpenVPN have no equivalent.** Analysis on 2026-04-21 against the production agent:

- `cmd/gateway/websocket_peer_disconnected_handler.go:94` carries an explicit comment *"We intentionally do NOT remove routing rules on disconnect"* — the stated reason is to allow fast reconnect without re-setup.
- `cmd/gateway/websocket_openvpn_handlers.go:handleOpenVPNClientDisconnect` updates the DB `is_connected` flag, logs an event, broadcasts to the frontend, and returns — no routing-teardown command is sent.
- `grep 'remove_overlay_client_routing' cmd/gateway/` returns zero matches; the agent-side handler exists but the gateway never sends the command.
- Client-deletion paths (`peers_api.go:795`, `peer_clone_move_openvpn.go:594`, nine further DELETE sites) remove the DB row and rebuild nginx ACLs but do not send a routing-teardown command either.

### Observed drift (live production snapshot)

- 19 ip rules at priority 1000, 21 per-client routing tables.
- **Two orphan routing tables** on the live agent: `xproto_client_5021` and `xproto_client_5022` — OpenVPN clients 21 and 22 no longer exist in the database, the ip rules that referenced them have been removed by some other mechanism, but the routing tables themselves still contain a default route pointing at an exit-namespace veth that is now used by a different (or vanished) client. Content dump:
  ```
  table xproto_client_5021:  default via 10.200.5.146 dev v0-32904
  table xproto_client_5022:  default via 10.200.74.34 dev v0-32927
  ```
- For WireGuard the current agent has zero table-level orphans, but several ip rules exist for peers whose `is_connected=false` in the database — these rules would route traffic for a peer that is not currently connected but would instantly take effect again if the peer reconnects. That is the designed behaviour; it is not the orphan problem this ADR addresses.

### Why partial cleanup is worse than no cleanup

An orphaned routing table that still carries a default route can produce silent misrouting if:
1. The agent reuses the same numeric client ID for a new client (unlikely in practice — IDs are DB-serial — but not excluded by code).
2. An administrator manually inspects the tables and can no longer trust the ground truth.
3. A reconnect for an old client re-installs a rule pointing at a table whose default was set up by an older deployment and targets a namespace that has been rebuilt.

## Decision (Proposed)

Introduce a periodic cleanup worker that runs in the **gateway** process (not the agent), compares the expected set of overlay-client routing artefacts against a live inventory provided by the agent, and sends explicit removal commands for anything that has been in the "should-not-exist" state for longer than a configurable grace period. The grace period default is 10 minutes — sufficient to survive reconnect cycles, short enough that operational drift does not compound for days.

## Considered Options

| Option | Pro | Contra |
|---|---|---|
| **Gateway-side periodic worker + agent diff endpoint** (recommended) | Single source of truth. Gateway already tracks peer state in the DB, agent holds kernel state. Diff is a natural operation. Easy to add ENV-var kill-switch. | Requires a new agent WebSocket command to enumerate current overlay routing (`list_overlay_client_routing`). Requires grace-period state in the gateway. |
| **Agent-side self-GC** | Simpler RPC shape — agent decides what is stale | Agent does not know which peers are legitimately in `is_connected=false` (short disconnect) vs. deleted. Requires the agent to read the gateway DB — wrong direction of trust. |
| **On-event cleanup at DB DELETE time** | Deterministic, no worker needed | Fixes only the DB-delete case. Does not address the already-leaked orphans. Does not address clients that died ungracefully (agent missed disconnect). |
| **Manual admin endpoint only (extend existing `/api/v1/overlay/namespaces/cleanup` pattern)** | Zero automated risk | Requires operator awareness of the drift; the production snapshot above proves that drift accumulates silently. |
| **Status quo** | No effort | Orphans accumulate permanently between kernel reboots. |

## Criteria to Finalize

- [ ] Agreement on grace-period default (10 min proposed) and whether it is per-protocol or unified
- [ ] Signal definition per protocol:
  - WireGuard: `is_connected=false` AND `last_handshake < NOW() - grace` AND peer still in DB → stale rule
  - WireGuard: peer row deleted from DB → stale table AND rule
  - OpenVPN: `is_connected=false` AND client still in DB AND `last_connection < NOW() - grace` → stale rule
  - OpenVPN: client row deleted → stale table AND rule
  - IPSec: keep the existing grace-period path; worker does not touch IPSec
- [ ] Agent command shape: one new `list_overlay_client_routing` query (returns ip rules + table names with their target IPs) + reuse of existing `remove_overlay_client_routing` for WireGuard + extend for OpenVPN
- [ ] Worker run interval (5 min proposed; runs inside the scheduler that already drives `peer_expiry_worker`)
- [ ] Kill switch: `PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED` env var, default `true`, operator can disable with zero code change
- [ ] Metrics / telemetry: exactly which fields land in `routing_events` or a new `overlay_cleanup_events` table
- [ ] Safety: cleanup runs only for agents that have responded to a heartbeat within the past N minutes, to avoid trying to clean up state on an agent that is in the process of reconnecting with a different view
- [ ] Idempotency: multiple runs of the worker against the same stale entry must be safe — the agent's remove command already logs-and-continues if the rule is already gone
- [ ] Order-of-operations: rule first, then table (so a brief race window cannot leave a rule pointing at a flushed table)

## Reconnect behaviour — verified 2026-04-21

Post-acceptance question: does routing get correctly rebuilt when a
client cleaned up by the worker later reconnects? **Yes, for all
three protocols** — verified by code trace:

- WireGuard: `cmd/gateway/websocket_peer_connected_handler.go:279`
  and `:388` call `triggerRoutingUpdate`, which sends
  `setup_overlay_client_routing` followed by
  `update_peer_bypass_networks` on every peer-connect handshake.
  The agent's `setup_overlay_client_routing` handler recreates the
  routing table if it is missing.
- OpenVPN: `cmd/gateway/websocket_openvpn_client_connected_handler.go:194`
  and `:535` build `apply_cross_protocol_routing` via the unified
  routing engine. `cmd/agent/websocket_agent_cross_protocol_routing.go`
  handles it and calls `setupCrossProtocolRoutingTable`, which
  creates the `xproto_client_<N>` table and its default route
  fresh. `update_overlay_client_bypass_networks` follows.
- IPSec: existing grace-period + re-setup via
  `setup_ipsec_overlay_client_routing` on next IKE SA.

Remaining impact window: the few packets between the reconnect
handshake arriving at the gateway and the setup command completing
on the agent will miss overlay routing (fall through to main
table → wrong egress or blocked). This is the same blind-spot a
first connect has today; the cleanup worker does not introduce a
new class of issue, only one more instance of an existing one.
That is a tolerable cost for the orphan cleanup.

## Open Questions

- Should the worker's stale detection also flag **disconnected** peers as candidates for cleanup, or only **deleted** peers? The current design proposes "disconnected + 10 min" for rules and "deleted" for tables — which addresses the orphan-table problem without penalising slow-reconnect clients. Open for discussion.
- How does the worker handle a WebSocket hiccup during cleanup (partial success — rule gone, table still there)? Propose: a subsequent worker run re-detects the table as an orphan (because no corresponding client row exists) and re-sends the removal.
- Should cleanup events be visible to the frontend Activity dashboard (good for transparency, also may produce noise during incident response)?
- Do we need a manual "force cleanup now" admin endpoint, or is the worker cadence sufficient?
- WireGuard routes `overlay_client_1421314` for peer `connect-openclaw` (id=1421214) — confirmed live-connected. The same peer after a long outage would have `is_connected=false` but still be the legitimate owner of that table. The worker's grace-period logic must not misclassify a legitimately-offline peer as orphaned. This is the primary risk of the feature.

## Consequences (if accepted)

### Positive

- Orphan routing tables stop accumulating between kernel reboots. Operator debugging becomes more reliable because `ip rule list` reflects actual state.
- Deleted clients immediately stop having residual kernel state. Reduces the blast radius if a numeric client ID is ever reused.
- Foundation for the same pattern in other areas that currently rely on "reboot eventually fixes it" (e.g. orphaned veth pairs, orphan namespaces — partly addressed by `/api/v1/overlay/namespaces/cleanup`).

### Negative

- New code path runs periodically in production. A bug in the stale-detection logic that misclassifies a legitimately offline peer will disconnect them until they reconnect and routing is re-established. Mitigation: long grace-period default, ENV-var kill-switch, rollout behind the same log-first observation pattern used in Iteration 3 Phase A — a first release logs `WOULD-CLEANUP` markers without acting, a second release flips to enforcement.
- Requires a new agent command (`list_overlay_client_routing`). Keeps the agent WebSocket API surface growing.

### Neutral

- IPSec cleanup unchanged.

## Next Steps (if accepted)

1. Draft the `list_overlay_client_routing` agent command (returns `ip -j rule list` filtered to priority 1000 plus `ip route show table` for every `overlay_client_*` and `xproto_client_*` table name it can enumerate). One-shot query, no state kept on the agent side.
2. Draft gateway worker skeleton under `cmd/gateway/workers/` following the pattern already used by `peer_expiry_worker.go`.
3. Iteration-3-style log-first deploy: first release only logs `WOULD-CLEANUP[<protocol>][<client_id>]` markers; second release flips to enforcement after observation window.
4. Extend the two existing agent remove-command paths (`remove_overlay_client_routing`, `remove_openvpn_overlay_client_routing`) — or add a unified version — so the worker has a single target per protocol.
5. Add `docs/PHASE_A_OBSERVATION.md`-style review doc for the log-first window.

## References

- Live orphan evidence (2026-04-21): `xproto_client_5021`, `xproto_client_5022` on `agent-privycs-dev`
- `docs/Production_ready.md` Appendix A (rollout plan, log-first pattern)
- `cmd/gateway/websocket_peer_disconnected_handler.go:94` — the intentional non-cleanup comment
- `cmd/gateway/websocket_openvpn_handlers.go:161-241` — OpenVPN disconnect handler body
- `cmd/gateway/websocket_ipsec_client_connected_handler.go:395-440` — the working IPSec grace-period pattern to mirror
- `cmd/agent/websocket_agent_overlay_client_routing.go:2004` — existing `removeOverlayClientRoutingCommand` handler
- `cmd/agent/ipsec_overlay_client_routing.go:31` — `ipsecOverlayClientTableBase = 300` (IPSec tables, already cleaned up)

# Overlay-Client Routing Cleanup Worker — Operations Reference

**Implements:** [ADR-008](adr/ADR-008-overlay-client-routing-cleanup-worker.md)
**Component:** Gateway-side periodic reconciliation
**Shipped:** v0.8.1.143 (planned)

## What it does

Every 5 minutes the worker asks each connected agent for an inventory of its kernel-level overlay-client routing artefacts (priority-1000 ip rules plus per-client routing tables). It then diffs that inventory against the gateway database and sends `remove_orphan_routing_artefacts` to the agent for every rule or table that:

- has no matching peer/client row in the database (deleted case), **or**
- has a peer/client row that is `is_connected=false` AND whose last-activity timestamp is older than 10 minutes (disconnected case, the primary scenario).

IPSec connections are explicitly excluded — they have their own grace-period teardown in `websocket_ipsec_client_connected_handler.go` and run on a different cadence that this worker must not interfere with.

## What it does NOT do

- It does not touch tables whose name is not `overlay_client_*` or `xproto_client_*`. The agent-side handler enforces this whitelist as a safety net.
- It does not run against agents that are not currently connected on WebSocket. Offline agents are silently skipped and will be reconciled on their next heartbeat.
- It does not act on peers/clients within the 10-minute grace period. A disconnected client that reconnects within 10 minutes keeps its routing artefacts without re-setup churn.

## Reconnect safety

Cleaning up a routing table that a client later reconnects to is safe because the existing connect-event path rebuilds full routing state automatically:

- WireGuard: `websocket_peer_connected_handler.go:279/388` → `triggerRoutingUpdate` → `setup_overlay_client_routing` + `update_peer_bypass_networks`.
- OpenVPN: `websocket_openvpn_client_connected_handler.go:194/535` → `BuildRoutingCommand` → `apply_cross_protocol_routing` + `update_overlay_client_bypass_networks`.

The only observable window is the few packets between the reconnect handshake arriving at the gateway and the setup commands completing on the agent. This is the same blind-spot a first connect has today.

## Configuration

| Env var | Default | Effect |
|---|---|---|
| `PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED` | `true` | Set to `false`/`0`/`no`/`off` to disable the worker entirely for the next gateway start. Existing orphans are not touched. |

Cadence (5 min) and grace period (10 min) are compile-time constants. Changing them requires a rebuild; we did not expose env-var knobs to avoid accidental short-circuit configurations in production.

## Log patterns

Normal tick, clean agent (DEBUG level):
```
[OverlayCleanupWorker] agent=<id> reconciled clean: 0 orphans
```

Orphan detected, cleanup sent:
```
CLEANUP[<protocol>] agent=<id> table=<name> source=<ip> family=<ipv4|ipv6> — sending remove_orphan_routing_artefacts
[OverlayCleanupWorker] agent=<id> cleanup done: <n> cleaned, <m> failed, <total> total
```

Agent unreachable (DEBUG level, not an error):
```
[OverlayCleanupWorker] agent=<id> inventory unavailable: SendCommandAndWait: ...
```

## Troubleshooting

**Worker never runs.** Check for the startup line `[OverlayCleanupWorker] Started`. If missing, either the env-var killed it (`[OverlayCleanupWorker] Disabled via ...`) or the goroutine crashed silently — inspect the startup log block that follows `PeerExpiryWorker`.

**Worker runs but agent returns "Unknown command: list_overlay_client_routing".** The agent is on a version older than v0.8.1.143. Upgrade the agent binary and restart. Until then the gateway simply logs the `inventory unavailable` debug line and moves on.

**Worker runs but agent returns "Unknown command: remove_orphan_routing_artefacts".** Same root cause — agent needs v0.8.1.143.

**Worker cleans up a legitimate peer's routing.** This would be a bug in the expected-set query. Evidence: the peer is `is_connected=false` AND `last_handshake/last_connection > 10 minutes ago` AND still in the DB — in which case the worker correctly classifies it as stale. The peer will reconnect cleanly; its routing will be rebuilt by the connect-event path. If the reconnect setup window (a few packets) is itself problematic for a specific deployment, raise the grace-period constant or disable the worker via env-var.

**An IPSec table got cleaned up.** Bug. The IPSec exclusion is keyed on names `xproto_client_<ipsec_connection_id + 300>` derived from the `ipsec_connections` table; a mismatch would mean the base constant drifted between agent and gateway. File-path to check: `cmd/agent/ipsec_overlay_client_routing.go` (`ipsecOverlayClientTableBase`) and `cmd/gateway/overlay_cleanup_worker.go` (the `300` literal in the IPSec expected-set loop). Keep the two in lock-step.

## Manual cleanup without the worker

If the worker is disabled and you need to clean a table by hand:

```bash
# Verify the table is actually orphan — check the peer_id in DB
# overlay_client_<peer_id + 100>  for WireGuard
# xproto_client_<client_id + 5000> for OpenVPN
# xproto_client_<connection_id + 300> for IPSec (don't touch — has own cleanup)

# Flush the routing table
sudo ip route flush table <table_name>
sudo ip -6 route flush table <table_name>

# Drop the ip rule if it still exists
sudo ip rule del from <source_ip>/32 lookup <table_name> priority 1000
sudo ip -6 rule del from <source_ipv6>/128 lookup <table_name> priority 1000
```

## Related

- `docs/adr/ADR-008-overlay-client-routing-cleanup-worker.md` — design record
- `cmd/gateway/overlay_cleanup_worker.go` — worker implementation
- `cmd/gateway/peer_expiry_worker.go` — sibling worker, same lifecycle pattern
- Agent commands: `list_overlay_client_routing` (inventory), `remove_orphan_routing_artefacts` (enforce)

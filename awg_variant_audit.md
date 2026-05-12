# AmneziaWG Variant-Switch Audit — 2026-05-12

Systematic scan for hardcoded `/etc/wireguard/` paths, `wg-quick`,
`wg`, and `wg show` calls that don't have an AmneziaWG counterpart.
Live verification confirmed `wg show interfaces` does NOT list AWG
interfaces — they only appear under `awg show interfaces`. Same for
`wg show <name> dump` (returns "Unable to access interface: Operation
not supported" for AWG interfaces).

---

## Severity legend

- **Critical** — silent data loss (metrics drop, peer never bound)
- **High** — visible UX bug or wrong default
- **Medium** — works but inconsistent / cleanup
- **Low** — comment-only, no behaviour impact

## Already AWG-aware ✓

| File | Pattern |
|---|---|
| `cmd/agent/shield_metrics_collector.go` | tries wg first, fallback to awg |
| `cmd/agent/agent_self_update.go` | runs both wg show + awg show |
| `cmd/agent/infrastructure/timeseries/metrics_collector.go` | iterates `["wg", "awg"]` |
| `cmd/agent/wireguard_cache_manager.go` | calls both wg show all dump + awg show all dump |
| `cmd/agent/websocket_vpn_methods.go` | runs both wg show + awg show |
| `cmd/agent/websocket_agent_peer_add.go` | variant-aware (v0.8.4.20) |
| `cmd/agent/websocket_agent_wireguard.go::updateWireguardConfig` | variant-aware (v0.8.4.15) |

## Critical gaps — drop AWG-interface visibility entirely

### G-1: `cmd/agent/infrastructure/wireguard/monitor_metrics.go:133`
```go
cmd := exec.Command("sudo", "wg", "show", "interfaces")
```
This is the host-level interface enumeration for the monitor. AWG
interfaces never appear, so `monitor_metrics.go` reports them as
missing → triggers "disconnected" / "down" alerts on every awg
interface in the running monitor.

**Same file lines 152, 204, 208**: namespace + per-interface dump
calls. Once monitor doesn't see the awg interface, the per-iface
dumps are dead code anyway, but still need variant fallback.

**Fix**: iterate `["wg", "awg"]` like `metrics_collector.go` does, or
union the output of both.

### G-2: `cmd/agent/vpn_metrics_collector.go:93`
```go
output, err := runCommand("wg", "show", "all")
```
The agent's primary VPN-metrics ingest. Same gap — AWG interfaces
never appear in the metrics stream → no traffic/handshake/latency
data for any AWG peer.

**Fix**: also call `awg show all`, merge outputs.

### G-3: `cmd/agent/infrastructure/wireguard/monitor_utils.go:11`
```go
if exec.Command("sudo", "wg", "show", interfaceName).Run() == nil {
```
Used for "is this interface alive?" probe. Returns false for awg
interfaces even when they're up.

**Fix**: probe wg first, then awg, accept either.

### G-4: `cmd/agent/infrastructure/vpn/gateway_discovery.go:293`
```go
cmd := exec.Command("sudo", "wg", "show", interfaceName)
```
Discovery for gateway IP from peer endpoint. Fails on awg.

**Fix**: variant-aware lookup, or pass the InterfaceVariant in.

### G-5: `cmd/agent/infrastructure/vpn/metrics_vpn_interface.go:27`
```go
wgOut, _ := exec.Command("sudo", "wg", "show", "all").Output()
```
Another metrics path. Same gap.

**Fix**: also run awg, merge.

## High gaps — peer-lifecycle on AWG-interfaces

### G-6: `cmd/agent/websocket_agent_overlay_delete.go:78,360`
```go
configPath := fmt.Sprintf("/etc/wireguard/%s.conf", peerName)
```
Used by overlay-peer-delete flow. If a peer's parent is an AWG
overlay-provider interface, the delete tries to remove a vanilla-WG
conf that doesn't exist — silent no-op, peer remains in the awg conf.

**Note**: Overlay providers in the namespace pattern run inside their
own netns. Per peer the conf is at `/etc/wireguard/<peer>.conf` in the
namespace (vanilla-WG semantics). For overlay-providers themselves that
ARE AWG, this would matter — but overlay-providers usually point at
external VPN endpoints (Mullvad etc.) which are vanilla WG.

**Action**: gate AWG only when the parent interface is `overlay_clients`
or `server`+AWG; namespace peers stay vanilla.

### G-7: `cmd/agent/websocket_agent_overlay_rename.go:79-80`
Same pattern. Rename moves a vanilla-WG conf. Same caveat as G-6.

### G-8: `cmd/agent/overlay_health_recovery.go:410`
Same.

### G-9: `cmd/agent/shield_metrics_collector.go:350`
```go
configPath := fmt.Sprintf("/etc/wireguard/%s.conf", ifName)
```
Shield-metrics reads conf for static peer info. Same gap.

**Fix**: probe both paths.

### G-10: `cmd/agent/websocket_agent_autostart.go:327`
```go
configPath := fmt.Sprintf("/etc/wireguard/%s.conf", peerName)
```
Autostart on boot. AWG interfaces marked autostart=true would still
attempt `wg-quick up` from `/etc/wireguard/` → fails → interface
doesn't come up after reboot.

**Verify**: does `start_wireguard_interface` already handle variants?
Read line 327's context — it's the overlay-peer autostart loop, may
or may not apply to top-level awg interfaces.

### G-11: `cmd/agent/mtu_discovery.go:337,404`
MTU discovery writes a temporary conf and runs `wg-quick down`. Fails
on awg interfaces — MTU autodiscovery won't work for AWG.

**Fix**: pass variant through MTU discovery API.

## Medium gaps — gateway-side legacy

### G-12: `cmd/gateway/interfaces_handlers_crud.go:516,529,530,538,497`
Delete-interface cleanup hardcoded `/etc/wireguard/` paths and
`wg-quick down`. The actual interface delete is sent via WS to the
agent (variant-aware now), but the gateway-side cleanup of file
remnants and namespace-peer stop still uses vanilla paths.

**Risk**: agent successfully tears down the awg interface, but the
gateway thinks it's still around because it's trying to clean a
non-existent /etc/wireguard/ file. Cleanup is best-effort so this
doesn't break correctness, but it leaves stale state for ops review.

### G-13: `cmd/gateway/exit_recovery_worker.go:199`
```go
configPath := "/etc/wireguard/" + peerName + ".conf"
```
Recovery worker — overlay peer namespace.

### G-14: `cmd/gateway/direct_health_checker.go:323`
```go
cmd := exec.CommandContext(ctx, "sudo", "ip", "netns", "exec", namespace, "wg", "show")
```
Gateway-side health probe inside namespaces. Same as overlay
cluster: namespace peers are vanilla-WG even when parent is AWG, so
THIS one is actually correct. NO action needed.

### G-15: `cmd/agent/peer_health_reporter.go:486`
Same as G-14 — namespace context, vanilla is correct.

### G-16: `internal/vpn-service/infrastructure/system/interface_manager.go:117`
Domain layer reference to `/etc/wireguard/`. Probably unused (interface_manager is more design-doc than active code path). Verify if it's wired up; if yes, fix; if no, comment-flag.

## Low — comments / dead code

### G-17: `cmd/agent/exec_helper.go:39,52` — comment examples mentioning wg show
Just doc, no action.

### G-18: `cmd/agent/infrastructure/vpn/agent_vpn_manager_interface.go:22` — interface stub comment
Just doc, no action.

### G-19: `cmd/agent/websocket_agent_overlay.go:486` — `wg syncconf`
Used by overlay namespace setup. Vanilla is correct (namespace peers).

### G-20: `cmd/agent/overlay_dns_resolution.go:134` — `wg set` in namespace
Same — namespace context is vanilla.

### G-21: overlay_namespace / overlay_startup / overlay_state — all run inside namespaces
Vanilla WG is the correct toolchain inside per-peer namespaces. Out of scope.

## Frontend (skipped from this audit)

This audit focused on backend conf-path / binary-name hardcoding.
Frontend issues (icon/badge swap for AWG) are tracked in the v0.8.4.x
changelogs and audited in `audit_interface_dialogs.md`.

---

## Suggested fix order

1. **G-2** (`vpn_metrics_collector.go`) — biggest data-loss surface
2. **G-1** (`monitor_metrics.go`) — interface enumeration
3. **G-3, G-4, G-5** (small probe functions) — quick variant fallback
4. **G-9** (`shield_metrics_collector.go:350`) — conf path probe
5. **G-10** (`autostart.go`) — boot path
6. **G-11** (`mtu_discovery.go`) — UX bug
7. **G-12** (gateway cleanup) — operator hygiene
8. **G-13** — recovery worker
9. **G-16** (`interface_manager.go`) — verify dead, gate or fix

Estimated total: ~150-200 lines of code change across 9 files.
Most are 3-5 line additions (probe both binaries, accept either) so
this is a 1-2 hour batch.

---

## Test plan

After fixes:

1. Restart agent on host that runs both wg and awg interfaces.
2. Check VPN metrics endpoint includes awg interface stats.
3. Verify `awg show` peer appears in monitor's "alive" list.
4. Reboot agent, confirm awg interface autostart works.
5. Run MTU discovery on awg interface — should not error out.
6. Delete an awg interface via UI, verify no `/etc/wireguard/` errors
   in agent log.

# Agent Interface Resolver — eliminate hardcoded interface-name matching

**Goal (owner-set):** remove ALL hardcoded interface names from the Go codebase.
Decisions made from a name (role/protocol/s2s-egress/...) must come from an
**authoritative resolver**, never from `HasPrefix("wg")` / `"wgRouter1"` literals.

**Status:** design + plan. The throwaway `wgRouter+` MSS clamp was reverted —
`cmd/agent` is byte-identical to HEAD. The live agent (#1554) still carries the
old global MSS rule, so the shielded-client slowness stays fixed while this is
done properly; no source clamp exists yet (intentional — it lands name-agnostic).

## Inventory (fresh, non-test, whole Go tree): ~97 sites
- **53 concrete name literals** (`wg0`/`tun0`/`wgRouter1`/`wgShield1`/...) — T1, real latent bugs.
- **44 prefix/contains matches** (`HasPrefix(...,"wg")`, `Contains(...,"wgRouter")`) — T2/T3.

## Key finding: NO single interface inventory
Interface metadata (name, role, protocol, mtu) arrives **distributed** across ~20
config commands the agent dispatches in `websocket_agent_connection.go`:
`config`, `config_update`, `openvpn_create_interface` / `openvpn_update_interface` /
`openvpn_delete_interface`, `ipsec_create_interface` / `_update` / `_delete`,
`routing_sync`, `overlay_config_update`, plus per-interface WG config pushes
(`getInterfaceNameFromArgs` + `args["interface_role"]`).
=> The registry must be populated from EVERY create/update path and pruned on
every delete path. The agent's own code warns this is error-prone:
"the create paths are many and easy to miss" (`websocket_agent.go:138`).

Roles in use (count): server(16), overlay_clients(7), overlay(4), routing(3),
overlay_providers(2). Protocols: wireguard/amneziawg/openvpn/ipsec.

## Design: `InterfaceRegistry` (new `cmd/agent/interface_registry.go`)
```
type InterfaceMeta struct { Name, Protocol, Role string; MTU int }
type InterfaceRegistry struct { mu sync.RWMutex; byName map[string]InterfaceMeta }
  Upsert(InterfaceMeta) / Remove(name) / Resolve(name)(InterfaceMeta,bool)
  Filter(pred) []InterfaceMeta
```
Field on `WebSocketAgent` (`websocket_agent_types.go`), constructed at init.
Consumers query it instead of matching names. **Semantics live in the registry**,
one place: e.g. `IsS2SEgress()`, `IsWireGuard()`, `IsOverlayClient()` — each
confirmed against real config, not guessed. Unknown interface => caller's
explicit fallback (never a silent name-match).

## Open questions to confirm BEFORE writing consumer logic (must not guess)
1. Which role(s) = "s2s egress" for the MSS clamp? (`routing`? `server` acting as
   site gw?) — drives `IsS2SEgress`. Verify against `ensureBypassRoutingTable` /
   table-50 setup, which is what actually routes shielded traffic out the s2s link.
2. Does the WG `config` push carry `interface_role` + `mtu` per interface, or only
   the name? If not, the gateway side must include them (separate change).
3. Per-consumer: each of the ~97 sites encodes a slightly different intent
   (protocol detection vs s2s vs overlay vs metrics) — map each to a registry
   predicate; do NOT collapse them to one.

## Phased migration (incremental, each phase built + -race + live-verified)
- **P0 Registry + population + query API.** New file + Upsert/Remove wired into all
  create/update/delete config paths. No consumer changes yet. Build + unit tests
  for the registry. (Foundation; zero behavior change.)
- **P1 (T1) concrete-name literals (53).** Highest value — real bugs. Examples:
  `metrics_vpn_latency.go:59` `getSubnetGateways("wgRouter1")` -> iterate all
  registry routing interfaces (wgRouter2+ currently never measured);
  `tun0` across `ovpn_overlay_*` (5+ sites) -> actual OpenVPN iface from registry;
  `websocket_shield_handler.go:341` "wgShield1"; shield_provider_link "tun0"/"wg0".
  The **name-agnostic MSS clamp** lands here as the first real consumer
  (`registry.Filter(IsS2SEgress)` -> clamp per actual iface name).
- **P2 (T2) routing/firewall prefix decisions (44 → the routing-affecting ones).**
  `route_discovery.go` protocol-from-name, `websocket_agent_domain_routing.go`
  (5), `websocket_agent_network_access.go` (4), `config_firewall.go`,
  `isBypassSnatEligibleDevice`. Highest regression risk — one site per PR, live-verify.
- **P3 (T3) metrics/monitoring (benign).** Missed stats only, no routing break.
- **T4 self-owned names** (`ns-` namespaces, `wg-quick@`) — leave; agent authors them.

## Execution recommendation
This is a multi-day, high-risk refactor on live VPN routing. Execute it as a
FOCUSED effort with fresh context, per-increment PRs, each built + `-race` +
verified against the running system — NOT improvised. Commit target: **main**
(owner choice), kept merge-safe vs the test-coverage PR (separate file scope, so
no conflict; land the agent fix on main directly or cherry-pick).

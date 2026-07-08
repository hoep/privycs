# VPN Data-Plane Regression Index (Plan §3.1)

The VPN data plane has a set of recurring failure classes (namespace return
routes, xfrm reroute, cross-protocol routing, strongSwan split-brain, AllowedIPs
decomposition). This index maps each known failure class to the test(s) that
guard against its recurrence, so the coverage is auditable.

**Testing level.** These are Go unit tests, not a live-netns harness. The
shell-out paths (iptables/ip/swanctl) are pinned by **argv-assertion** tests:
the code's `execCommand`/`execCommandContext`/`runCommand` package vars are
swapped for stubs, and the tests assert the exact command lines the code would
run (see `cmd/agent/hermetic_testmain_test.go`, which neutralises the whole
agent test binary's host access). The pure IP/config math is pinned by direct
golden/invariant tests. A live-netns integration harness (root-required) is
deliberately out of scope — the argv assertions validate the generated commands
without the flakiness and root dependency of real namespace manipulation.

| # | Failure class | Generating function (file) | Guarding test |
|---|---|---|---|
| 1 | Exit-namespace return route + source rule missing (shielded client SYN-ACK retransmit forever) | `addClientRoutingRule` / `addClientRoutingRuleIPv6` / `ensureNATMasquerade[IPv6]` (`cmd/agent/websocket_agent_overlay_client_routing.go`) | `cmd/agent/uc3ovclroute_ultracov_test.go` (argv) |
| 2 | veth fe80 link-local sinkhole (IPv6 lost after `ip addr flush`) | `getVethLinkLocalIPv6` / `getNamespaceVethLinkLocalIPv6[ForExit]` — ensure-then-read (`cmd/agent/websocket_agent_overlay_client_routing.go`) | `cmd/agent/uc3ovclroute_ultracov_test.go`, `uc4crossproto_ultracov_test.go` |
| 3 | Cross-protocol IPv6 routing (WG/OpenVPN/IPSec share overlay helpers) | `setupCrossProtocolRoutingTable` / `ensureCrossProtocolNATMasquerade` / `resolveClientIPv6` (`cmd/agent/websocket_agent_cross_protocol_routing.go`) | `cmd/agent/uc4crossproto_ultracov_test.go`, `ws5_pure_extractors_test.go` |
| 4 | strongSwan split-brain / SA disconnect flap (3-consecutive-miss debounce) | `checkSAChanges` / `parseSAStates` (`cmd/agent/ipsec_sa_monitor.go`) | `cmd/agent/ipsec_sa_monitor_test.go`, `uc9samon_ultracov_test.go` |
| 5 | IPSec CA NULL crash (empty cacert / send_cert guard) | `buildSwanctlConfigFromRequest` (`cmd/agent/ipsec_commands.go`), emission in `ipsec_config_generator.go` | `cmd/agent/agent_pure_helpers5_test.go`, `uc5ipseccmd_ultracov_test.go`, `cmd/gateway/ipsec_validation_test.go` |
| 6 | **Overlapping AllowedIPs decomposition swallows default route (AppleTV no-internet)** | `SubtractCIDRShared` / `SubtractMultipleCIDRs` / `CalculateExcludedAllowedIPs` (`internal/gateway/services/cidr_service.go`) | **`internal/gateway/services/cidr_service_regression_test.go`** (NEW — exclusion + disjoint + address-space-balance invariants) |
| 7 | Table-100 missing VPN subnets (DNS/replies leak to eth0 default route) | `ensureVPNSubnetRoutesInTable100` (`cmd/agent/websocket_agent_domain_routing.go`) | `cmd/agent/uc3domroute_ultracov_test.go`, `uc5domroute_ultracov_test.go` |
| 8 | OverlayClients PostUp missing accept_local / route_localnet / table-100 route | `generateOverlayClientsRolePostUp` (`internal/vpn-service/infrastructure/config/interface_config_generator.go`) | `internal/vpn-service/infrastructure/config/overlay_role_ws5_test.go` (`TestWS5_OverlayClientsPostUp_LocalRoutingAndTable100` + `...PreDown_DeletesTable100Routes`) |
| 9 | swanctl xfrm reroute (`set_mark_in` output-mark) missing | `buildSwanctlConfigFromRequest` + `SetMarkIn` emission (`cmd/agent/ipsec_config_generator.go`) | `cmd/agent/ipsec_config_generator_test.go`, `agent_pure_helpers5_test.go`, `uc6ipseccfggen_ultracov_test.go` |
| 10 | **s2s peer with NULL `user_id` → PRIVYCS-ACCESS default-deny → site reaches NO internal network** (only auto-added overlay nets). The FORWARD-chain ACL resolves a peer's allowed-destination whitelist from its owner's grants; an unowned s2s peer is treated as unassigned. Fix: own s2s peers with the built-in `system` user (holds the site grants). | WG: `UpsertS2SPeer` (`internal/gateway/repository/site_to_site_sqlimpl.go`) stamps `user_id='system'` on INSERT + ON CONFLICT; IPSec: `resolveS2SConnectionOwner` (`cmd/gateway/ipsec_connections_api.go`) | `internal/gateway/repository/site_to_site_sqlimpl_test.go` (`TestSiteToSiteSQL_UpsertS2SPeer_AssignsSystemUser`, query-regexp), `cmd/gateway/ipsec_connections_api_test.go` (`TestResolveS2SConnectionOwner`, table-driven) |

## Gap closed 2026-07-04

Class #6 (the AppleTV AllowedIPs-decomposition path) was the only class whose
core math had no direct test — it was exercised only transitively through
`ApplyExcludedNetworksToAllowedIPs`. `cidr_service_regression_test.go` now pins
it with property-based invariants (a "swallow" breaks EXCLUSION; a gap/duplicate
breaks the IPv4 address-space BALANCE), which is a stronger guard than any fixed
golden string.

## Gap closed 2026-07-08

Class #10 (s2s peer ownership → network-access ACL) was a live production failure
this session: a site-to-site remote could reach the gateway host but no internal
network, because its WireGuard peer rows were created with a NULL `user_id`, and
the `PRIVYCS-ACCESS` FORWARD chain default-denies any source whose owner has no
network grants. The fix owns s2s peers with the `system` user (which holds the
site grants) on both the WG path (`UpsertS2SPeer`, INSERT + self-healing ON
CONFLICT) and the IPSec path (`resolveS2SConnectionOwner`, extracted as a pure
function specifically so it has a root-free regression guard). Both are now pinned
— the WG test asserts the `user_id='system'` literals survive in the query, the
IPSec test is table-driven over the owner-assignment rule.

## When adding a new data-plane behavior

Add its argv-assertion (shell-out) or golden/invariant (pure) regression test in
the same style, and add a row here. Keep the harness at the unit level; if a
future class genuinely cannot be validated by argv assertion (needs real kernel
routing), scope a separate `//go:build integration` netns harness rather than
weakening these fast, root-free tests.

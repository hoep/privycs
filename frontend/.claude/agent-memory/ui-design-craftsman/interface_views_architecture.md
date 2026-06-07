---
name: interface-views-architecture
description: Which file covers which VPN protocol interface list, and how cluster grouping is wired in each view.
metadata:
  type: project
---

## VPN Interface Views

| Protocol | File | Data shape | Cluster grouping call |
|---|---|---|---|
| WireGuard | `src/views/InterfacesView.vue` | `interfaces[]`, field names like `peer_count`, `connected_peers`, `interface_role`, `interface_mode` | `useClusterGrouping(filteredInterfaces, twinFor, () => 'wireguard')` → `tableClusters` |
| OpenVPN | `src/views/vpn/openvpn/OpenVPNInterfaces.vue` | `interfaces[]`, fields like `client_count`, `connected_clients`, `server_network` | `useClusterGrouping(sortedInterfaces, twinFor, () => 'openvpn')` → `tableClusters` |
| IPSec | `src/views/vpn/ipsec/IPSecInterfaces.vue` | `interfaces[]`, fields like `child_sa_count`, `connected_clients`, `ike_version` | `useClusterGrouping(filteredInterfaces, twinFor, () => 'ipsec')` → `tableClusters` |
| Unified (all protocols) | `src/views/vpn/unified/UnifiedInterfacesView.vue` | `interfaces[]` with `protocol` field | `useClusterGrouping(paginatedInterfaces, twinFor, (iface) => iface.protocol)` → `pagedClusters` |

## Twin Links Composable
`useTwinLinks()` from `src/composables/useTwinLinks.js` — provides `twinFor(protocol, id)` and `groupTwinsAdjacent()`. Both `useTwinLinks` and `useClusterGrouping` must be imported in each view that shows twin clusters.

## Notes
- WireGuard view is NOT `ServersView.vue` — that is the Sites/Agents management view. WireGuard interfaces are in `InterfacesView.vue`.
- WireGuard view uses TypeScript (`<script setup lang="ts">`); OpenVPN and IPSec use plain JS.
- Card views in all protocol-specific views use the cluster template loop pattern as of the Twin-Cluster UI sprint (2026-05-29).

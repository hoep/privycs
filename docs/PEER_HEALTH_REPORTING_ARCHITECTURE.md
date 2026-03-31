# Peer Health Reporting Architecture

**Version:** v0.7.7.69
**Date:** 2026-03-31
**Status:** Production

---

## Overview

VPN exit point health checking runs on each agent locally, replacing the previous
gateway-side DirectHealthChecker. Each agent checks its own namespaces and reports
results to the gateway via WebSocket.

## Architecture

```
Agent (local)                          Gateway (central)
+---------------------------+          +---------------------------+
| PeerHealthReporter        |          | handlePeerHealthReport()  |
|  - ping through namespace |  WS msg  |  - update wireguard_peers |
|  - check WG handshake     | -------> |  - update openvpn_exits   |
|  - measure latency        |          |  - update ipsec_exits     |
|  - discover live ns       |          |  - broadcast changes      |
+---------------------------+          +---------------------------+
```

### Why Agent-Side

- **Locality**: Agents have direct access to their network namespaces
- **Scalability**: Health check load distributed across N agents
- **Correctness**: Gateway cannot execute `ip netns exec` on remote agents

### Previous Architecture (Deprecated)

The gateway-side `DirectHealthChecker` ran `ip netns exec ns-PEER ping 8.8.8.8`
locally. This only worked for namespaces on the same machine as the gateway.
Remote agents (e.g., agent-privycs-edge2) always showed as "offline".

## WebSocket Message Protocol

### Agent -> Gateway: `peer_health_report`

```json
{
  "type": "peer_health_report",
  "data": {
    "peers": [
      {
        "peer_name": "AT-VIE-MV-V001",
        "peer_id": 1450683,
        "interface_id": 188701,
        "namespace": "ns-AT-VIE-MV-V001",
        "exit_type": "wireguard",
        "health_status": "healthy",
        "is_connected": true,
        "latency_ms": 34.2,
        "namespace_up": true,
        "wireguard_up": true,
        "has_recent_handshake": true
      }
    ],
    "timestamp": 1711900000
  }
}
```

### Supported exit_type values

| exit_type | Source | Health Check Method |
|-----------|--------|---------------------|
| wireguard | overlayState + live namespace scan | ICMP ping -> TLS connect -> TCP connect |
| openvpn | ovpnOverlayState | ICMP ping through namespace |
| ipsec | ipsecOverlayState | ICMP ping through namespace |

### Health Status Values

| Status | Meaning |
|--------|---------|
| healthy | Ping through namespace succeeds, handshake recent |
| offline | Namespace down, WireGuard down, or ping fails |
| unknown | Not yet checked |

## Namespace Discovery

The PeerHealthReporter discovers namespaces from two sources:

1. **overlayState** (populated via overlay_config_sync from gateway)
   - Has metadata: PeerID, InterfaceID, Autostart flag
   - Populated during agent authentication

2. **Live system scan** (`ip netns list` + `wg show`)
   - Finds namespaces not in overlayState (manually created, separate autostart paths)
   - Matched to DB by peer_name + agent_id

Deduplication via checked map prevents double-checking.

## Gateway Handler

`handlePeerHealthReport()` in `websocket_peer_health_handler.go`:

- Queries current health_status BEFORE update (for change detection)
- Updates `wireguard_peers`, `openvpn_overlay_exits`, or `ipsec_overlay_exits`
- Broadcasts `exit_health_change` event to frontend ONLY on status change
- Triggers `exitHealthRerouter.TriggerImmediateReroute()` on offline/unhealthy transitions

### Database Updates

```sql
-- WireGuard overlay peers
UPDATE wireguard_peers
SET health_status = $1,
    is_connected = $2,
    latency_ms = $3::double precision,
    last_health_check = NOW(),
    last_handshake = CASE WHEN $2 = true THEN NOW() ELSE last_handshake END
WHERE peer_name = $4
  AND interface_id IN (
      SELECT id FROM wireguard_interfaces
      WHERE agent_id = $5 AND interface_role = 'overlay_providers'
  )
```

## Configuration

The health check interval is controlled by `OverlayHealthCheckInterval` in the
agent runtime config (sent by gateway via `system_config` message). Default: 60s.

The PeerHealthReporter starts after a 2-minute delay (allows namespaces to start)
plus a 30-second initial delay.

## Related Changes (v0.7.7.69)

### Domain Routing Learned IPs Merge

Previously, `handleDomainRoutingLearnedIPs()` overwrote the entire `learned_ips`
JSON array on each agent report. After restart, the agent reports a partial set
(ipsets still filling), causing IP loss.

Fixed with UNION merge:
```sql
UPDATE domain_routing_groups
SET learned_ips = (
    SELECT jsonb_agg(DISTINCT val)
    FROM (
        SELECT val FROM jsonb_array_elements_text(COALESCE(learned_ips, '[]'::jsonb)) AS val
        UNION
        SELECT val FROM jsonb_array_elements_text($1::jsonb) AS val
    ) combined
)
WHERE id = $2 AND agent_id = $3
```

### Overlay Provider Autostart Fix

The autostart query was missing `overlay_veth_subnet`, `private_key_encrypted`,
`preshared_key_encrypted`, and `wg_interface_ip`. Without `veth_subnet`, the agent
cannot create the namespace veth pair.

The `overlay_config_sync` query was filtering `peer_type = 'vpn_exit'`, excluding
manually created peers with `peer_type = 'other'`. Changed to filter by
`interface_role = 'overlay_providers'`.

### Sites Overview Metrics Fix

- Per-agent connected clients chart used `FROM wg_bucket_totals` which produced
  no rows for agents without WG client timeseries data. Fixed with
  `generate_series` time buckets and LEFT JOIN.
- Namespace interface traffic (the only source for overlay providers) was excluded
  by `NOT LIKE '%@ns-%'` filter. Removed from bandwidth calculation query.
- WireGuard cache manager now preserves previous valid cache on empty
  `wg show all dump` output, preventing total_peers=0 flicker.

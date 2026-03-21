# WireGuard API

## Interfaces

### List Interfaces
`GET /api/v1/interfaces` (Auth)
Query: `agent_id`, `type`, `status`
Returns array of interfaces with peer counts.

### Get Interface
`GET /api/v1/interfaces/{id}` (Auth)
Returns interface with full peers array.

### Create Interface
`POST /api/v1/interfaces` (Admin)
Request body fields (with json tags, types, and descriptions):
- agent_id (string, required) - Target agent
- interface_name (string, required) - e.g. "wg0", max 15 chars
- interface_role (string) - server, routing, overlay, overlay_providers, overlay_clients
- interface_mode (string) - server, client, hybrid
- listen_port (int, required) - UDP port (1-65535)
- private_key (string) - Auto-generated if omitted
- public_key (string) - Derived from private_key if omitted
- address (string[], required) - CIDR addresses e.g. ["10.8.0.1/24"]
- dns (string[]) - DNS servers pushed to peers
- mtu (int) - Default 1420
- fw_mark (int) - Firewall mark for policy routing
- table (string) - Routing table name or number
- pre_up, post_up, pre_down, post_down (string) - Shell commands
- description (string) - Human-readable note
- autostart (bool) - Start on agent boot
- overlay_provider_interface_id (int) - Parent overlay interface
- overlay_routing_policy (string) - manual, geo, lowest_latency, round_robin

### Update Interface
`PUT /api/v1/interfaces/{id}` (Admin)
Same fields as create (all optional).

### Delete Interface
`DELETE /api/v1/interfaces/{id}` (Admin)

### Start/Stop/Restart
`POST /api/v1/interfaces/{id}/start` (Admin)
`POST /api/v1/interfaces/{id}/stop` (Admin)
`POST /api/v1/interfaces/{id}/restart` (Admin)

### Interface Status
`GET /api/v1/wireguard/interfaces/{interface_id}/status` (Admin)

### Interface Stats
`GET /api/v1/vpn/interfaces/stats` (Auth)

### Sync Peers
`POST /api/v1/wireguard/interfaces/{interface_id}/sync` (Admin)

## Peers

### List Peers
`GET /api/v1/interfaces/{id}/peers` (Auth)

### Create Peer
`POST /api/v1/interfaces/{id}/peers` (Admin)
Request body fields:
- peer_name (string) - Display name
- peer_type (string) - desktop, laptop, phone, tablet, server, router, iot, other
- public_key (string, required) - WireGuard public key (44 chars base64)
- private_key (string) - Stored encrypted (AES-256-GCM)
- wg_interface_ip (string) - Client IPv4 with CIDR e.g. "10.8.0.2/32"
- wg_interface_ipv6 (string) - Client IPv6
- tunnel_type (string) - "full" or "split"
- server_networks (string) - Comma-separated CIDRs for split tunnel
- peer_networks (string) - Networks behind this peer
- endpoint (string) - hostname:port for S2S/provider
- persistent_keepalive (int) - Seconds, 25 recommended for NAT
- preshared_key (string) - Optional symmetric key
- user_id (string) - Assign to user
- allowed_ips (string[]) - Legacy format
- provider_country_code (string) - ISO for overlay providers
- provider_city (string)
- overlay_autostart (bool)
- bypass_networks (string) - For overlay_clients
- routing_policy (string) - manual, geo, lowest_latency, round_robin
- round_robin_interval (int) - Minutes
- expires_at (ISO8601) - Time-limited access

### Update Peer
`PUT /api/v1/peers/{id}` (Admin)
Same fields as create (all optional).

### Delete Peer
`DELETE /api/v1/peers/{id}` (Admin)

### Next Free IP
`GET /api/v1/interfaces/{id}/next-free-ip` (Admin)
Returns: `{"ipv4": "10.8.0.2/32", "ipv6": "fd42::2/128"}`

### Generate Key Pair
`POST /api/v1/wireguard/keypair` (Admin)
Returns: `{"private_key": "base64", "public_key": "base64"}`

### Lookup Peer by Key
`GET /api/v1/vpn/peers/lookup` (System/Admin)
Query: `public_key=base64key`

## Peer Templates

### List Templates
`GET /api/v1/vpn/peer-templates` (Auth)
`GET /api/v1/vpn/interfaces/{id}/templates` (Auth)

### Create Template
`POST /api/v1/vpn/peer-templates` (Admin)
Request: `{"template_name": "string", "interface_id": int, "tunnel_type": "full|split", "server_networks": ["CIDR"], "peer_networks": ["CIDR"]}`

### Update Template
`PUT /api/v1/vpn/peer-templates/{id}` (Admin)

### Delete Template
`DELETE /api/v1/vpn/peer-templates/{id}` (Admin)

## Bypass Networks

### List
`GET /api/v1/peers/{id}/bypass-networks` (Auth)

### Add
`POST /api/v1/peers/{id}/bypass-networks` (Admin)
Request: `{"network": "CIDR"}`

### Delete
`DELETE /api/v1/peers/{id}/bypass-networks/{networkId}` (Admin)

## Bulk Operations
`POST /api/v1/vpn/interfaces/{id}/peers/bulk` (Admin)
`GET /api/v1/vpn/bulk-operations/{operation_id}/progress` (Admin)

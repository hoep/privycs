# WireGuard API

Manage WireGuard VPN interfaces, peers, and key pairs. All endpoints require authentication. Endpoints marked **(Admin)** require an administrative role.

---

## List Interfaces

Returns all WireGuard interfaces across all agents, including peer counts and current status.

**`GET /api/v1/interfaces`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/interfaces" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$ch = curl_init('YOUR_API_URL/api/v1/interfaces');
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
]);
$response = curl_exec($ch);
$data = json_decode($response, true);
curl_close($ch);
print_r($data);
```

```perl
use LWP::UserAgent;
use JSON;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');
$ua->default_header('Content-Type'  => 'application/json');

my $res = $ua->get('YOUR_API_URL/api/v1/interfaces');
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const response = await fetch('YOUR_API_URL/api/v1/interfaces', {
  method: 'GET',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
});
const data = await response.json();
console.log(data);
```

---

## Create Interface

Creates a new WireGuard interface on the specified agent.

**`POST /api/v1/interfaces`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `agent_id` | string | Target agent ID |
| `interface_name` | string | Interface name (e.g. `wg0`), max 15 characters |
| `listen_port` | integer | UDP listen port (1-65535) |
| `address` | string[] | CIDR addresses for the interface |
| `mtu` | integer | MTU value (default 1420) |
| `autostart` | boolean | Start interface on agent boot |

```bash
curl -s -X POST "YOUR_API_URL/api/v1/interfaces" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_id": "YOUR_AGENT_ID",
    "interface_name": "wg0",
    "listen_port": 51820,
    "address": ["10.0.0.1/24"],
    "mtu": 1420,
    "autostart": true
  }'
```

```php
<?php
$ch = curl_init('YOUR_API_URL/api/v1/interfaces');
$payload = json_encode([
    'agent_id'       => 'YOUR_AGENT_ID',
    'interface_name' => 'wg0',
    'listen_port'    => 51820,
    'address'        => ['10.0.0.1/24'],
    'mtu'            => 1420,
    'autostart'      => true,
]);
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_POSTFIELDS     => $payload,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
]);
$response = curl_exec($ch);
$data = json_decode($response, true);
curl_close($ch);
print_r($data);
```

```perl
use LWP::UserAgent;
use JSON;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');
$ua->default_header('Content-Type'  => 'application/json');

my $payload = encode_json({
    agent_id       => 'YOUR_AGENT_ID',
    interface_name => 'wg0',
    listen_port    => 51820,
    address        => ['10.0.0.1/24'],
    mtu            => 1420,
    autostart      => JSON::true,
});

my $res = $ua->post('YOUR_API_URL/api/v1/interfaces', Content => $payload);
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const response = await fetch('YOUR_API_URL/api/v1/interfaces', {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    agent_id: 'YOUR_AGENT_ID',
    interface_name: 'wg0',
    listen_port: 51820,
    address: ['10.0.0.1/24'],
    mtu: 1420,
    autostart: true,
  }),
});
const data = await response.json();
console.log(data);
```

---

## Get Interface

Returns full details for a single WireGuard interface, including its peer list and current status.

**`GET /api/v1/interfaces/{id}`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/interfaces/{id}" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$interfaceId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/interfaces/{$interfaceId}");
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
]);
$response = curl_exec($ch);
$data = json_decode($response, true);
curl_close($ch);
print_r($data);
```

```perl
use LWP::UserAgent;
use JSON;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');
$ua->default_header('Content-Type'  => 'application/json');

my $id = '{id}';
my $res = $ua->get("YOUR_API_URL/api/v1/interfaces/$id");
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const interfaceId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/interfaces/${interfaceId}`, {
  method: 'GET',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
});
const data = await response.json();
console.log(data);
```

---

## Start Interface

Brings up a WireGuard interface on the agent. The interface must already exist.

**`POST /api/v1/interfaces/{id}/start`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/interfaces/{id}/start" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$interfaceId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/interfaces/{$interfaceId}/start");
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_POSTFIELDS     => '',
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
]);
$response = curl_exec($ch);
$data = json_decode($response, true);
curl_close($ch);
print_r($data);
```

```perl
use LWP::UserAgent;
use JSON;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');
$ua->default_header('Content-Type'  => 'application/json');

my $id = '{id}';
my $res = $ua->post("YOUR_API_URL/api/v1/interfaces/$id/start");
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const interfaceId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/interfaces/${interfaceId}/start`, {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
});
const data = await response.json();
console.log(data);
```

---

## List Peers

Returns all peers configured on a specific WireGuard interface.

**`GET /api/v1/interfaces/{id}/peers`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/interfaces/{id}/peers" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$interfaceId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/interfaces/{$interfaceId}/peers");
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
]);
$response = curl_exec($ch);
$data = json_decode($response, true);
curl_close($ch);
print_r($data);
```

```perl
use LWP::UserAgent;
use JSON;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');
$ua->default_header('Content-Type'  => 'application/json');

my $id = '{id}';
my $res = $ua->get("YOUR_API_URL/api/v1/interfaces/$id/peers");
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const interfaceId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/interfaces/${interfaceId}/peers`, {
  method: 'GET',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
});
const data = await response.json();
console.log(data);
```

---

## Create Peer

Adds a new peer to a WireGuard interface.

**`POST /api/v1/interfaces/{id}/peers`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `peer_name` | string | Display name for the peer |
| `public_key` | string | WireGuard public key (44-character base64) |
| `private_key` | string | Optional: peer private key (plaintext on the wire, encrypted server-side before storage). If omitted, the peer is created without one and the admin must import it later for client-config download to work. |
| `preshared_key` | string | Optional: 256-bit base64 PSK. **Default behaviour is PQ-Safe**: if the field is omitted *and* the request comes from one of the create modals, the gateway auto-generates a fresh PSK. API consumers that want a PSK must either send one or generate one and pass it explicitly. |
| `wg_interface_ip` | string | IP address assigned to the peer (e.g. `10.0.0.2/32`) |
| `tunnel_type` | string | Tunnel type: `full` or `split` |
| `persistent_keepalive` | integer | Keepalive interval in seconds (25 recommended for NAT) |
| `dns_only` | bool | Optional: flag this peer as DNS-Only so it is excluded from overlay-routing auto-selection. Defaults to `false`. See the [Unified VPN API](api-vpn-unified.md#dns_only-field) for the cross-protocol semantics. |

```bash
curl -s -X POST "YOUR_API_URL/api/v1/interfaces/{id}/peers" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "peer_name": "laptop-alice",
    "public_key": "aBcDeFgHiJkLmNoPqRsTuVwXyZ0123456789+abc=",
    "wg_interface_ip": "10.0.0.2/32",
    "tunnel_type": "full",
    "persistent_keepalive": 25
  }'
```

```php
<?php
$interfaceId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/interfaces/{$interfaceId}/peers");
$payload = json_encode([
    'peer_name'            => 'laptop-alice',
    'public_key'           => 'aBcDeFgHiJkLmNoPqRsTuVwXyZ0123456789+abc=',
    'wg_interface_ip'      => '10.0.0.2/32',
    'tunnel_type'          => 'full',
    'persistent_keepalive' => 25,
]);
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_POSTFIELDS     => $payload,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
]);
$response = curl_exec($ch);
$data = json_decode($response, true);
curl_close($ch);
print_r($data);
```

```perl
use LWP::UserAgent;
use JSON;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');
$ua->default_header('Content-Type'  => 'application/json');

my $id = '{id}';
my $payload = encode_json({
    peer_name            => 'laptop-alice',
    public_key           => 'aBcDeFgHiJkLmNoPqRsTuVwXyZ0123456789+abc=',
    wg_interface_ip      => '10.0.0.2/32',
    tunnel_type          => 'full',
    persistent_keepalive => 25,
});

my $res = $ua->post("YOUR_API_URL/api/v1/interfaces/$id/peers", Content => $payload);
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const interfaceId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/interfaces/${interfaceId}/peers`, {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    peer_name: 'laptop-alice',
    public_key: 'aBcDeFgHiJkLmNoPqRsTuVwXyZ0123456789+abc=',
    wg_interface_ip: '10.0.0.2/32',
    tunnel_type: 'full',
    persistent_keepalive: 25,
  }),
});
const data = await response.json();
console.log(data);
```

---

## Generate Key Pair

Generates a new WireGuard private/public key pair on the server. The private key is returned once and is not stored.

**`POST /api/v1/wireguard/keypair`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/wireguard/keypair" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$ch = curl_init('YOUR_API_URL/api/v1/wireguard/keypair');
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_POSTFIELDS     => '',
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
]);
$response = curl_exec($ch);
$data = json_decode($response, true);
curl_close($ch);
// Returns: {"private_key": "base64...", "public_key": "base64..."}
print_r($data);
```

```perl
use LWP::UserAgent;
use JSON;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');
$ua->default_header('Content-Type'  => 'application/json');

my $res = $ua->post('YOUR_API_URL/api/v1/wireguard/keypair');
my $data = decode_json($res->decoded_content);
# Returns: {"private_key": "base64...", "public_key": "base64..."}
print $data;
```

```javascript
const response = await fetch('YOUR_API_URL/api/v1/wireguard/keypair', {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
});
const data = await response.json();
// Returns: { private_key: "base64...", public_key: "base64..." }
console.log(data);
```

---

## Get Peer by ID

Returns a single peer with the same field shape as the list endpoint
(`GET /api/v1/peers`). Lets clients fetch one row without scanning the
full list — useful when an edit dialog already knows the peer ID.

**`GET /api/v1/peers/{id}`** &mdash; Requires Admin

```bash
curl -s -X GET "YOUR_API_URL/api/v1/peers/42" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "id": 42,
  "peer_name": "laptop-alice",
  "peer_type": "laptop",
  "public_key": "aBcDeFgHiJkLmNoPqRsTuVwXyZ0123456789+abc=",
  "allowed_ips": ["10.0.0.2/32"],
  "wg_interface_ip": "10.0.0.2/32",
  "peer_networks": "",
  "server_networks": "",
  "endpoint": "",
  "persistent_keepalive": 25,
  "user_id": null,
  "interface_id": 7,
  "interface_name": "wg-overlay",
  "interface_role": "overlay_clients",
  "agent_id": "agent_a1b2c3",
  "is_connected": true,
  "last_handshake_time": "2026-05-04T07:54:11Z",
  "transfer_rx": 18234121,
  "transfer_tx": 9214083,
  "latency_ms": 12,
  "health_status": "healthy",
  "expires_at": null,
  "dns_only": false,
  "created_at": "2026-04-22T08:14:00Z",
  "updated_at": "2026-05-04T07:55:11Z"
}
```

Returns `404` if the peer does not exist or `400` if the path
parameter is not a positive integer.

---

## Update Peer

Updates peer metadata. The endpoint never updates cryptographic keys
(`public_key`, `preshared_key_encrypted`, private key) for security
reasons — to rotate keys, delete and recreate the peer.

**`PUT /api/v1/peers/{id}`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `peer_name` | string | New display name. **Note**: peers of type `vpn_exit` cannot be renamed via this endpoint — use `PUT /api/v1/peers/{id}/rename` instead, which routes the rename through the agent for namespace and config-file consistency. |
| `peer_type` | string | One of `mobile`, `laptop`, `desktop`, `server`, `router`, `iot`, `vpn_exit`, `connect_client`, `other` |
| `allowed_ips` | array | New AllowedIPs list |
| `peer_networks` | string | Comma-separated networks |
| `server_networks` | string | Comma-separated networks |
| `endpoint` | string | New endpoint host:port |
| `persistent_keepalive` | int | New keepalive interval |
| `user_id` | string | Assigned user ID, or null to unassign |
| `expires_at` | RFC3339 | New expiry; must be at least 15 minutes in the future |
| `clear_expiry` | bool | Set to true to make the peer permanent (clears `expires_at`) |
| `dns_only` | bool | Toggle DNS-Only flag. The endpoint takes a fast path when this is the *only* field sent — useful for the unified-view edit dialog. |

```bash
curl -s -X PUT "YOUR_API_URL/api/v1/peers/42" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"dns_only": true}'
```

---

## Delete Peer

Permanently removes a peer and its configuration from the interface.

**`DELETE /api/v1/peers/{id}`** &mdash; Requires Admin

```bash
curl -s -X DELETE "YOUR_API_URL/api/v1/peers/{id}" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$peerId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/peers/{$peerId}");
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_CUSTOMREQUEST  => 'DELETE',
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
]);
$response = curl_exec($ch);
$data = json_decode($response, true);
curl_close($ch);
print_r($data);
```

```perl
use LWP::UserAgent;
use HTTP::Request;
use JSON;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');
$ua->default_header('Content-Type'  => 'application/json');

my $id = '{id}';
my $req = HTTP::Request->new('DELETE', "YOUR_API_URL/api/v1/peers/$id");
my $res = $ua->request($req);
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const peerId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/peers/${peerId}`, {
  method: 'DELETE',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
});
const data = await response.json();
console.log(data);
```

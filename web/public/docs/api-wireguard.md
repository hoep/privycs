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
| `wg_interface_ip` | string | IP address assigned to the peer (e.g. `10.0.0.2/32`) |
| `tunnel_type` | string | Tunnel type: `full` or `split` |
| `persistent_keepalive` | integer | Keepalive interval in seconds (25 recommended for NAT) |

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

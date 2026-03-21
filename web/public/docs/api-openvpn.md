# OpenVPN API

Manage OpenVPN interfaces, clients, certificates, and configurations. All endpoints require authentication. Endpoints marked **(Admin)** require an administrative role.

---

## List Interfaces

Returns all OpenVPN interfaces across all agents.

**`GET /api/v1/openvpn/interfaces`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/openvpn/interfaces" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$ch = curl_init('YOUR_API_URL/api/v1/openvpn/interfaces');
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

my $res = $ua->get('YOUR_API_URL/api/v1/openvpn/interfaces');
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const response = await fetch('YOUR_API_URL/api/v1/openvpn/interfaces', {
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

Creates a new OpenVPN server interface on the specified agent.

**`POST /api/v1/openvpn/interfaces`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `agent_id` | string | Target agent ID |
| `interface_name` | string | Interface name (e.g. `tun0`) |
| `listen_port` | integer | Listen port (default 1194) |
| `protocol` | string | Protocol: `udp`, `tcp`, `udp6`, `tcp6` |
| `server_network` | string | Server subnet (e.g. `10.8.0.0/24`) |
| `cipher` | string | Encryption cipher (e.g. `AES-256-GCM`) |

```bash
curl -s -X POST "YOUR_API_URL/api/v1/openvpn/interfaces" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_id": "YOUR_AGENT_ID",
    "interface_name": "tun0",
    "listen_port": 1194,
    "protocol": "udp",
    "server_network": "10.8.0.0/24",
    "cipher": "AES-256-GCM"
  }'
```

```php
<?php
$ch = curl_init('YOUR_API_URL/api/v1/openvpn/interfaces');
$payload = json_encode([
    'agent_id'       => 'YOUR_AGENT_ID',
    'interface_name' => 'tun0',
    'listen_port'    => 1194,
    'protocol'       => 'udp',
    'server_network' => '10.8.0.0/24',
    'cipher'         => 'AES-256-GCM',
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
    interface_name => 'tun0',
    listen_port    => 1194,
    protocol       => 'udp',
    server_network => '10.8.0.0/24',
    cipher         => 'AES-256-GCM',
});

my $res = $ua->post('YOUR_API_URL/api/v1/openvpn/interfaces', Content => $payload);
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const response = await fetch('YOUR_API_URL/api/v1/openvpn/interfaces', {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    agent_id: 'YOUR_AGENT_ID',
    interface_name: 'tun0',
    listen_port: 1194,
    protocol: 'udp',
    server_network: '10.8.0.0/24',
    cipher: 'AES-256-GCM',
  }),
});
const data = await response.json();
console.log(data);
```

---

## List Clients

Returns all OpenVPN clients. Supports filtering by interface and user.

**`GET /api/v1/openvpn/clients`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/openvpn/clients" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$ch = curl_init('YOUR_API_URL/api/v1/openvpn/clients');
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

my $res = $ua->get('YOUR_API_URL/api/v1/openvpn/clients');
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const response = await fetch('YOUR_API_URL/api/v1/openvpn/clients', {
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

## Create Client

Creates a new OpenVPN client on the specified interface. A certificate is automatically issued.

**`POST /api/v1/openvpn/interfaces/{id}/clients`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `client_name` | string | Display name for the client (required) |

```bash
curl -s -X POST "YOUR_API_URL/api/v1/openvpn/interfaces/{id}/clients" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "client_name": "laptop-bob"
  }'
```

```php
<?php
$interfaceId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/openvpn/interfaces/{$interfaceId}/clients");
$payload = json_encode([
    'client_name' => 'laptop-bob',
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
    client_name => 'laptop-bob',
});

my $res = $ua->post("YOUR_API_URL/api/v1/openvpn/interfaces/$id/clients", Content => $payload);
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const interfaceId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/openvpn/interfaces/${interfaceId}/clients`, {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    client_name: 'laptop-bob',
  }),
});
const data = await response.json();
console.log(data);
```

---

## Download Client Config

Downloads the `.ovpn` configuration file for a client. The response is returned as `text/plain`.

**`GET /api/v1/openvpn/clients/{id}/config`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/openvpn/clients/{id}/config" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -o client.ovpn
```

```php
<?php
$clientId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/openvpn/clients/{$clientId}/config");
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$ovpnConfig = curl_exec($ch);
curl_close($ch);
file_put_contents('client.ovpn', $ovpnConfig);
echo "Config saved to client.ovpn\n";
```

```perl
use LWP::UserAgent;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');

my $id = '{id}';
my $res = $ua->get("YOUR_API_URL/api/v1/openvpn/clients/$id/config");

open(my $fh, '>', 'client.ovpn') or die "Cannot open file: $!";
print $fh $res->decoded_content;
close($fh);
print "Config saved to client.ovpn\n";
```

```javascript
const clientId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/openvpn/clients/${clientId}/config`, {
  method: 'GET',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
  },
});
const ovpnConfig = await response.text();
// Save or use the .ovpn configuration
console.log(ovpnConfig);
```

---

## Revoke Certificate

Revokes the client certificate and disconnects the client. This action is irreversible.

**`POST /api/v1/openvpn/clients/{id}/revoke`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/openvpn/clients/{id}/revoke" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$clientId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/openvpn/clients/{$clientId}/revoke");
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
my $res = $ua->post("YOUR_API_URL/api/v1/openvpn/clients/$id/revoke");
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const clientId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/openvpn/clients/${clientId}/revoke`, {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
});
const data = await response.json();
console.log(data);
```

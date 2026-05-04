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

---

## Interface Lifecycle

The interface CRUD endpoints above cover create / list. The
operational lifecycle is split across separate endpoints because
each command translates into a distinct agent-side action
(`systemctl start/stop/reload openvpn-server@<iface>`).

**`GET /api/v1/openvpn/interfaces/{id}`** &mdash; Requires Authentication. Returns a single interface with its current configuration and runtime state.

**`PUT /api/v1/openvpn/interfaces/{id}`** &mdash; Requires Admin. Updates interface configuration. Most fields trigger a config regeneration on the agent; some (port, network) require a restart to take effect.

**`DELETE /api/v1/openvpn/interfaces/{id}`** &mdash; Requires Admin. Stops the service, removes the systemd unit, deletes config files, and removes the database row. Existing client certificates are not auto-revoked.

**`POST /api/v1/openvpn/interfaces/import`** &mdash; Requires Admin. Imports an existing OpenVPN server configuration (e.g. from a previous deployment). Body accepts a `.conf` file plus optional CA / cert / key bundle.

**`POST /api/v1/openvpn/interfaces/{id}/start`** &mdash; Requires Admin
**`POST /api/v1/openvpn/interfaces/{id}/stop`** &mdash; Requires Admin
**`POST /api/v1/openvpn/interfaces/{id}/restart`** &mdash; Requires Admin
**`POST /api/v1/openvpn/interfaces/{id}/reload`** &mdash; Requires Admin

The four service-control endpoints map directly to systemctl
operations on the agent. `reload` is preferred where the change
allows it (e.g. CRL update) because it preserves connected
clients; `restart` drops all connections.

**`PUT /api/v1/openvpn/interfaces/{id}/autostart`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `enabled` | bool | When true, runs `systemctl enable openvpn-server@<iface>` so the interface starts on boot. |

**`POST /api/v1/openvpn/interfaces/{id}/regenerate-configs`** &mdash; Requires Admin. Regenerates `.conf` files for the server and every client on the interface. Useful after editing a client template or after a CA rotation.

```bash
curl -s -X POST "YOUR_API_URL/api/v1/openvpn/interfaces/42/start" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

## Interface Stats & Status

**`GET /api/v1/openvpn/interfaces/{id}/status`** &mdash; Requires Authentication. Returns the current systemd state of the OpenVPN server unit (`active`, `inactive`, `failed`), the management-interface socket reachability, and the most recent service log line.

**`GET /api/v1/openvpn/interfaces/{id}/stats`** &mdash; Requires Authentication. Returns aggregate traffic counters and connected-client count over the time range specified by `?range=` (default last 24h).

**`GET /api/v1/openvpn/interfaces/{id}/top-clients`** &mdash; Requires Authentication. Top N clients by total bytes transferred in the time range, sorted descending. Default `limit=10`.

**`GET /api/v1/openvpn/interfaces/{id}/connection-history`** &mdash; Requires Authentication. Time-bucketed connect / disconnect events for the interface; respects the [adaptive tier selection](monitoring.md#adaptive-tier-selection-for-analytics-queries) so longer ranges return aggregated data.

```bash
curl -s -X GET "YOUR_API_URL/api/v1/openvpn/interfaces/42/top-clients?limit=20&range=7d" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

## Single Client Operations

**`GET /api/v1/openvpn/clients/{id}`** &mdash; Requires Authentication. Returns one client with its certificate metadata, current connection state, and last-seen timestamp.

**`PUT /api/v1/openvpn/clients/{id}`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `display_name` | string | New friendly name |
| `expires_at` | RFC3339 | Adjust the certificate expiry; clears with null |
| `tags` | array | Free-form tags for filtering / grouping |
| `static_ip` | string | Pin the client to a fixed VPN-side IP (writes a CCD entry) |

**`DELETE /api/v1/openvpn/clients/{id}`** &mdash; Requires Admin. Deletes the client without revoking the certificate. Use `POST .../revoke` when you need a CRL update.

**`POST /api/v1/openvpn/clients/{id}/disconnect`** &mdash; Requires Admin. Sends a `kill` command to the OpenVPN management interface to drop the active session. The certificate remains valid for reconnection.

**`POST /api/v1/openvpn/clients/{id}/regenerate-cert`** &mdash; Requires Admin. Issues a new certificate for the client using the existing CA, keeps the same Common Name and rolling client ID. The old certificate is revoked and added to the CRL.

**`GET /api/v1/openvpn/clients/{id}/stats`** &mdash; Requires Authentication. Per-client bytes-in / bytes-out timeseries plus session count over the requested range.

**`GET /api/v1/openvpn/clients/{id}/qrcode`** &mdash; Requires Authentication. Returns a PNG QR code that encodes the client's `.ovpn` config, ready for mobile clients to scan.

**`GET /api/v1/openvpn/clients/{id}/config/preview`** &mdash; Requires Authentication. Returns the rendered `.ovpn` content as text without forcing a download. Useful for diffing between client templates.

**`GET /api/v1/openvpn/clients/{id}/config/metadata`** &mdash; Requires Authentication. Returns the metadata used to build the config (CA fingerprint, template ID, render timestamp, expiry) without exposing the cert/key bytes.

**`GET /api/v1/openvpn/users/{user_id}/configs`** &mdash; Requires Admin. Lists all OpenVPN client configs assigned to a given user, across every interface — handy when a single user has multiple devices on different OpenVPN servers.

```bash
curl -s -X POST "YOUR_API_URL/api/v1/openvpn/clients/17/disconnect" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

## PKI / Certificate Authorities

OpenVPN deployments require an X.509 PKI. Each interface is
backed by a CA that signs all client certificates. The PKI
endpoints let you create CAs, rotate them, manage CRLs, and
generate the auxiliary keys (DH params, tls-auth) that older
OpenVPN deployments expect.

**`GET /api/v1/openvpn/cas`** &mdash; Requires Authentication. Lists every CA with subject, key type/size, expiry, signed certificate count, and which interfaces use it. Alias: `GET /api/v1/openvpn/pki`.

**`POST /api/v1/openvpn/cas`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `name` | string | Display name for the CA |
| `common_name` | string | X.509 CN for the root certificate (e.g. `Privycs OpenVPN Root`) |
| `key_type` | string | `rsa` or `ecdsa` |
| `key_size` | int | RSA bit length (2048, 3072, 4096) or ECDSA curve identifier (256, 384, 521) |
| `validity_days` | int | Number of days the CA cert is valid; defaults to 3650 (10 years) |

**`GET /api/v1/openvpn/cas/{id}`** &mdash; Requires Authentication. Detail view of a single CA including its certificate PEM and the list of currently issued / revoked certificates.

**`PATCH /api/v1/openvpn/cas/{id}/rename`** &mdash; Requires Admin. Renames the CA. The X.509 subject is unchanged; only the display name is updated.

**`DELETE /api/v1/openvpn/cas/{id}`** &mdash; Requires Admin. Permanently removes the CA. Fails with 409 if any interface still references it; remove or re-CA those interfaces first.

**`GET /api/v1/openvpn/cas/{id}/crl`** &mdash; Requires Authentication. Returns the current CRL in PEM format. Suitable for distribution to remote OpenVPN servers that load CRLs from disk.

**`POST /api/v1/openvpn/cas/{id}/update-crl`** &mdash; Requires Admin. Regenerates the CRL from current revocation state and pushes it to every agent that runs an interface using this CA.

**`POST /api/v1/openvpn/cas/{id}/generate-dh`** &mdash; Requires Admin. Generates Diffie-Hellman parameters for the CA. OpenVPN 2.5+ uses ECDH and doesn't need this; only generate it if you target old clients that require classical DH.

**`POST /api/v1/openvpn/cas/{id}/generate-tls-auth`** &mdash; Requires Admin. Generates the `tls-auth` shared secret used by OpenVPN's `--tls-auth` mode. Use only when migrating off legacy deployments; new deployments should use `tls-crypt` (auto-managed).

```bash
curl -s -X POST "YOUR_API_URL/api/v1/openvpn/cas" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Production CA",
    "common_name": "Privycs OpenVPN Production",
    "key_type": "ecdsa",
    "key_size": 384,
    "validity_days": 3650
  }'
```

---

## Client Templates

Client templates pre-fill `.ovpn` rendering so administrators can
provision new clients with a consistent network policy (push
routes, DNS, redirect-gateway behaviour, etc.) without re-entering
the same fields per client.

**`GET /api/v1/openvpn/client-templates`** &mdash; Requires Authentication. Lists all templates across the deployment.

**`POST /api/v1/openvpn/client-templates`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `template_name` | string | Display name |
| `interface_id` | int | Interface this template targets (CCD entries are interface-scoped) |
| `tunnel_type` | string | `full` or `split` |
| `push_routes` | array | List of CIDRs to push as `push "route ..."` directives |
| `push_dns` | array | DNS servers to push to the client |
| `redirect_gateway` | bool | If true, the client routes all traffic through the VPN |

**`GET /api/v1/openvpn/client-templates/{id}`** &mdash; Requires Authentication. Detail view including computed CCD content.

**`PUT /api/v1/openvpn/client-templates/{id}`** &mdash; Requires Admin. Updates an existing template. Clients already provisioned from this template are not retroactively changed; trigger `regenerate-configs` on the parent interface to roll the new policy.

**`DELETE /api/v1/openvpn/client-templates/{id}`** &mdash; Requires Admin. Fails with 409 if any client still references the template.

**`PUT /api/v1/openvpn/client-templates/{id}/ccd`** &mdash; Requires Admin. Updates only the client-config-dir overrides (per-client `ifconfig-push`, `iroute`, etc.) without touching the rest of the template.

**`GET /api/v1/openvpn/interfaces/{id}/templates`** &mdash; Requires Authentication. Lists templates scoped to a single interface — used by the Add Client wizard to populate the template dropdown.

---

## Hooks

OpenVPN can call external scripts on connect, disconnect and
auth events. Privycs exposes a typed hook system so administrators
can configure per-interface auth / connect / disconnect behaviour
without editing the agent's `.conf` files by hand.

**`GET /api/v1/openvpn/interfaces/{interface_id}/hooks`** &mdash; Requires Authentication. Returns the current hook configuration for the interface (auth, client-connect, client-disconnect, learn-address). Hooks not configured are returned as null.

**`PUT /api/v1/openvpn/interfaces/{interface_id}/hooks/{hook_type}`** &mdash; Requires Admin

`hook_type` is one of `auth`, `client-connect`, `client-disconnect`, `learn-address`. Body:

| Field | Type | Description |
|---|---|---|
| `enabled` | bool | Whether the hook is active on the interface |
| `endpoint` | string | URL the hook calls (defaults to the gateway's own auth/connect endpoint) |
| `timeout_seconds` | int | How long OpenVPN should wait for the response |
| `fail_open` | bool | When the hook fails, allow vs deny the connection. Defaults to deny. |

**`POST /api/v1/openvpn/hooks/auth`** &mdash; **No auth — called by the OpenVPN process itself**. Receives the credential payload from `auth-user-pass-verify`; the gateway validates against its user database and returns `0` (allow) or `1` (deny). Not intended for direct client use.

---

## Analytics

**`GET /api/v1/openvpn/metrics`** &mdash; Requires Authentication. Returns aggregate OpenVPN metrics across all interfaces: connected clients, throughput, session counts, error rates. Honours `?range=` and the [adaptive tier selection](monitoring.md#adaptive-tier-selection-for-analytics-queries).

**`GET /api/v1/openvpn/clients/geo-graph`** &mdash; Requires Authentication. Returns a graph of OpenVPN clients with their last-known geolocation, suitable for the Active Shields-style world map view in the unified VPN section.

---

## Routing Repair

Two diagnostic endpoints to recover from rare consistency drifts
between the gateway's routing-policy table and the agent's
runtime `ip rule` / `ip route` state. Both are idempotent.

**`POST /api/v1/openvpn/routing/trigger-missing`** &mdash; Requires Admin. Compares every active OpenVPN client against its expected routing entries and asks the agent to install any rules that are missing. Safe to run at any time; will be a no-op if state is already consistent.

**`POST /api/v1/openvpn/routing/repair-empty`** &mdash; Requires Admin. Like `trigger-missing` but specifically for clients whose policy table reports zero entries — a state that should not exist but has occasionally been observed after agent restarts under certain race conditions. Fixes the immediate symptom; the structural fix lives in the [overlay-client routing cleanup worker](overlay-privacy.md#overlay-client-routing-cleanup-worker).

---

# OpenVPN Overlay (Privacy Routing)

The **OpenVPN Overlay** API is a separate surface from the
standard OpenVPN server endpoints above. It manages OpenVPN
*clients* used as overlay providers — i.e. third-party VPN
provider connections that the agent maintains in a network
namespace and uses as an exit point for shielded clients on
overlay-clients interfaces. See the [Privacy Overlay
guide](overlay-privacy.md) for the full concept.

Endpoints are mounted under `/api/v1/openvpn-overlay/`.

## Providers

A *provider* is a third-party OpenVPN service (Mullvad, ProtonVPN,
NordVPN, etc.) imported via its `.ovpn` config bundle. Each
provider can have multiple *exits* (server endpoints in different
countries).

**`GET /api/v1/openvpn-overlay/providers`** &mdash; Requires Authentication. Lists all imported providers.

**`POST /api/v1/openvpn-overlay/providers`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `name` | string | Display name (e.g. "Mullvad") |
| `description` | string | Optional notes |
| `auth_username` | string | If the provider uses auth-user-pass |
| `auth_password` | string | Encrypted server-side before storage |

**`GET /api/v1/openvpn-overlay/providers/{id}`** &mdash; Requires Authentication.

**`PUT /api/v1/openvpn-overlay/providers/{id}`** &mdash; Requires Admin. Updates provider metadata and credentials.

**`DELETE /api/v1/openvpn-overlay/providers/{id}`** &mdash; Requires Admin. Removes the provider and all its exits. Active overlay-clients interfaces using exits from this provider are unbound and fall back to the next-priority provider.

**`POST /api/v1/openvpn-overlay/providers/{id}/toggle`** &mdash; Requires Admin. Enables / disables the entire provider in one operation. Disabled providers are excluded from auto-selection.

## Exits

Each exit is a single server endpoint imported from a `.ovpn` file
inside the provider's bundle.

**`GET /api/v1/openvpn-overlay/exits`** &mdash; Requires Authentication. Lists every exit across all providers.

**`POST /api/v1/openvpn-overlay/exits`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `provider_id` | int | Owning provider |
| `exit_name` | string | Display name |
| `country_code` | string | Two-letter country code |
| `city` | string | Optional city / region |
| `endpoint` | string | host:port |
| `config_blob` | string | The `.ovpn` content as a single string |
| `dns_only` | bool | Flag the exit as DNS-Only so it stays out of the overlay-routing rotation |

**`GET /api/v1/openvpn-overlay/exits/{id}`** &mdash; Requires Authentication.
**`PUT /api/v1/openvpn-overlay/exits/{id}`** &mdash; Requires Admin.
**`DELETE /api/v1/openvpn-overlay/exits/{id}`** &mdash; Requires Admin.
**`POST /api/v1/openvpn-overlay/exits/{id}/activate`** &mdash; Requires Admin. Brings up the namespace tunnel for this exit.
**`POST /api/v1/openvpn-overlay/exits/{id}/deactivate`** &mdash; Requires Admin. Tears it down.
**`GET /api/v1/openvpn-overlay/exits/{id}/status`** &mdash; Requires Authentication. Real-time runtime state (connected, last handshake, latency, current upstream IP).
**`PATCH /api/v1/openvpn-overlay/exits/{id}/rename`** &mdash; Requires Admin.

**`GET /api/v1/openvpn-overlay/exits/history`** &mdash; Requires Authentication. Activation / deactivation timeline.

**`POST /api/v1/openvpn-overlay/exits/multi-delete`** &mdash; Requires Admin. Bulk-delete by id list.

| Field | Type | Description |
|---|---|---|
| `exit_ids` | array | List of exit ids to delete in one transaction |

**`GET /api/v1/openvpn-overlay/providers/{provider_id}/exits`** &mdash; Requires Authentication. Same as `GET /exits` but scoped to a single provider — used by the provider detail page.

## Exit Templates

Templates speed up exit creation when a single provider exposes
many endpoints with similar policy. The template covers the
non-host fields (auth, ciphers, redirect-gateway, etc.); per-exit
fields stay free.

**`GET /api/v1/openvpn-overlay/exit-templates`** &mdash; Requires Authentication.
**`POST /api/v1/openvpn-overlay/exit-templates`** &mdash; Requires Admin.
**`GET /api/v1/openvpn-overlay/exit-templates/{id}`** &mdash; Requires Authentication.
**`PUT /api/v1/openvpn-overlay/exit-templates/{id}`** &mdash; Requires Admin.
**`DELETE /api/v1/openvpn-overlay/exit-templates/{id}`** &mdash; Requires Admin.

**`GET /api/v1/openvpn-overlay/providers/{provider_id}/templates`** &mdash; Requires Authentication. Templates scoped to a single provider.

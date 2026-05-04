# IPSec / IKEv2 API

Manage IPSec/IKEv2 interfaces, EAP users, connections, and mobile profiles. All endpoints require authentication. Endpoints marked **(Admin)** require an administrative role.

---

## List Interfaces

Returns all IPSec interfaces across all agents.

**`GET /api/v1/ipsec/interfaces`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/ipsec/interfaces" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$ch = curl_init('YOUR_API_URL/api/v1/ipsec/interfaces');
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

my $res = $ua->get('YOUR_API_URL/api/v1/ipsec/interfaces');
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const response = await fetch('YOUR_API_URL/api/v1/ipsec/interfaces', {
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

Creates a new IPSec/IKEv2 interface on the specified agent.

**`POST /api/v1/ipsec/interfaces`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `agent_id` | string | Target agent ID |
| `interface_name` | string | Interface name |
| `interface_type` | string | Type: `roadwarrior`, `site-to-site`, `hub-spoke` |
| `auth_method` | string | Auth method: `pubkey`, `psk`, `eap`, `eap-tls`, `eap-mschapv2` |
| `ike_proposals` | string[] | IKE proposals (e.g. `["aes256-sha256-modp2048"]`) |
| `esp_proposals` | string[] | ESP proposals (e.g. `["aes256gcm16"]`) |
| `pq_safe` | bool | Optional. When `true`, the gateway generates a 256-bit RFC 8784 PPK and configures `ppk_required = yes` on every IKE_AUTH for this interface. Defaults to `false`. Compatible only with strongSwan ≥ 5.9.6 on both ends — iOS NEVPN and Windows IKEv2 do not support PPK and will fail to connect to a PQ-Safe interface. See the [IPSec Guide](vpn-ipsec.md#post-quantum-safe-connections-rfc-8784-ppk) for details. |

```bash
curl -s -X POST "YOUR_API_URL/api/v1/ipsec/interfaces" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_id": "YOUR_AGENT_ID",
    "interface_name": "ipsec0",
    "interface_type": "roadwarrior",
    "auth_method": "eap-mschapv2",
    "ike_proposals": ["aes256-sha256-modp2048"],
    "esp_proposals": ["aes256gcm16"]
  }'
```

For a PQ-Safe strongSwan-to-strongSwan interface, set `pq_safe: true`:

```bash
curl -s -X POST "YOUR_API_URL/api/v1/ipsec/interfaces" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_id": "YOUR_AGENT_ID",
    "interface_name": "ipsec-s2s",
    "interface_type": "site-to-site",
    "auth_method": "pubkey",
    "ike_proposals": ["aes256gcm16-sha384-ecp384"],
    "esp_proposals": ["aes256gcm16-sha384"],
    "pq_safe": true
  }'
```

The response includes `pq_safe`, `ppk_id` (public identifier sent in PPK_IDENTITY notify), and **never** the cleartext PPK secret. The encrypted secret is internal to the gateway and is decrypted server-side only at swanctl push time.

```php
<?php
$ch = curl_init('YOUR_API_URL/api/v1/ipsec/interfaces');
$payload = json_encode([
    'agent_id'       => 'YOUR_AGENT_ID',
    'interface_name' => 'ipsec0',
    'interface_type' => 'roadwarrior',
    'auth_method'    => 'eap-mschapv2',
    'ike_proposals'  => ['aes256-sha256-modp2048'],
    'esp_proposals'  => ['aes256gcm16'],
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
    interface_name => 'ipsec0',
    interface_type => 'roadwarrior',
    auth_method    => 'eap-mschapv2',
    ike_proposals  => ['aes256-sha256-modp2048'],
    esp_proposals  => ['aes256gcm16'],
});

my $res = $ua->post('YOUR_API_URL/api/v1/ipsec/interfaces', Content => $payload);
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const response = await fetch('YOUR_API_URL/api/v1/ipsec/interfaces', {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    agent_id: 'YOUR_AGENT_ID',
    interface_name: 'ipsec0',
    interface_type: 'roadwarrior',
    auth_method: 'eap-mschapv2',
    ike_proposals: ['aes256-sha256-modp2048'],
    esp_proposals: ['aes256gcm16'],
  }),
});
const data = await response.json();
console.log(data);
```

---

## Create EAP User

Adds an EAP username/password credential to an IPSec interface for client authentication.

**`POST /api/v1/ipsec/interfaces/{id}/eap-users`** &mdash; Requires Admin

| Field | Type | Description |
|---|---|---|
| `username` | string | EAP username |
| `password` | string | EAP password |

```bash
curl -s -X POST "YOUR_API_URL/api/v1/ipsec/interfaces/{id}/eap-users" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "password": "secure-passphrase"
  }'
```

```php
<?php
$interfaceId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/ipsec/interfaces/{$interfaceId}/eap-users");
$payload = json_encode([
    'username' => 'alice',
    'password' => 'secure-passphrase',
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
    username => 'alice',
    password => 'secure-passphrase',
});

my $res = $ua->post("YOUR_API_URL/api/v1/ipsec/interfaces/$id/eap-users", Content => $payload);
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const interfaceId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/ipsec/interfaces/${interfaceId}/eap-users`, {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    username: 'alice',
    password: 'secure-passphrase',
  }),
});
const data = await response.json();
console.log(data);
```

---

## List Connections

Returns all IPSec connections (peers). Supports filtering by interface and connection status.

**`GET /api/v1/ipsec/connections`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/ipsec/connections" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json"
```

```php
<?php
$ch = curl_init('YOUR_API_URL/api/v1/ipsec/connections');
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

my $res = $ua->get('YOUR_API_URL/api/v1/ipsec/connections');
my $data = decode_json($res->decoded_content);
print $data;
```

```javascript
const response = await fetch('YOUR_API_URL/api/v1/ipsec/connections', {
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

## Download iOS Profile

Downloads an Apple `.mobileconfig` profile for native IKEv2 VPN on iOS and macOS. The profile includes all certificates, identity settings, and DNS configuration.

**`GET /api/v1/ipsec/connections/{id}/profile/ios`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/ipsec/connections/{id}/profile/ios" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -o vpn-profile.mobileconfig
```

```php
<?php
$connectionId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/ipsec/connections/{$connectionId}/profile/ios");
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$profile = curl_exec($ch);
curl_close($ch);
file_put_contents('vpn-profile.mobileconfig', $profile);
echo "Profile saved to vpn-profile.mobileconfig\n";
```

```perl
use LWP::UserAgent;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');

my $id = '{id}';
my $res = $ua->get("YOUR_API_URL/api/v1/ipsec/connections/$id/profile/ios");

open(my $fh, '>', 'vpn-profile.mobileconfig') or die "Cannot open file: $!";
print $fh $res->decoded_content;
close($fh);
print "Profile saved to vpn-profile.mobileconfig\n";
```

```javascript
const connectionId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/ipsec/connections/${connectionId}/profile/ios`, {
  method: 'GET',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
  },
});
const blob = await response.blob();
// Save or offer the .mobileconfig file for download
console.log('Profile downloaded, size:', blob.size);
```

---

## Download PKCS12

Downloads a PKCS#12 (`.p12`) bundle containing the client certificate and private key for manual VPN client configuration.

**`GET /api/v1/ipsec/connections/{id}/profile/pkcs12`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/ipsec/connections/{id}/profile/pkcs12" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -o client-cert.p12
```

```php
<?php
$connectionId = '{id}';
$ch = curl_init("YOUR_API_URL/api/v1/ipsec/connections/{$connectionId}/profile/pkcs12");
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$p12Data = curl_exec($ch);
curl_close($ch);
file_put_contents('client-cert.p12', $p12Data);
echo "PKCS#12 bundle saved to client-cert.p12\n";
```

```perl
use LWP::UserAgent;

my $ua = LWP::UserAgent->new;
$ua->default_header('Authorization' => 'Bearer YOUR_TOKEN');

my $id = '{id}';
my $res = $ua->get("YOUR_API_URL/api/v1/ipsec/connections/$id/profile/pkcs12");

open(my $fh, '>', 'client-cert.p12') or die "Cannot open file: $!";
binmode $fh;
print $fh $res->content;
close($fh);
print "PKCS#12 bundle saved to client-cert.p12\n";
```

```javascript
const connectionId = '{id}';
const response = await fetch(`YOUR_API_URL/api/v1/ipsec/connections/${connectionId}/profile/pkcs12`, {
  method: 'GET',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
  },
});
const blob = await response.blob();
// Save or offer the .p12 file for download
console.log('PKCS#12 bundle downloaded, size:', blob.size);
```

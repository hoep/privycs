# Connectivity and DNS API

Endpoints for managing networks, services, site-to-site links, and web access resources.

---

## List Networks

Retrieve all configured networks.

`GET /api/v1/networks` **Auth**

```bash
curl -X GET "YOUR_API_URL/api/v1/networks" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/networks',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$networks = json_decode($response, true);
foreach ($networks as $net) {
    echo $net['name'] . ' - ' . $net['cidr'] . "\n";
}
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    GET => 'YOUR_API_URL/api/v1/networks'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $networks = decode_json($res->content);
    for my $net (@$networks) {
        print "$net->{name} - $net->{cidr}\n";
    }
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/networks`, {
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
  },
});
const networks = await response.json();
networks.forEach((net) => console.log(net.name, net.cidr));
```

---

## Create Network

Create a new network definition.

`POST /api/v1/networks` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Network name |
| `cidr` | string | Network CIDR block, e.g. `10.50.0.0/24` |
| `type` | string | Network type |
| `description` | string | Network description |

```bash
curl -X POST "YOUR_API_URL/api/v1/networks" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Office LAN",
    "cidr": "10.50.0.0/24",
    "type": "lan",
    "description": "Main office local network"
  }'
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/networks',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'name'        => 'Office LAN',
        'cidr'        => '10.50.0.0/24',
        'type'        => 'lan',
        'description' => 'Main office local network',
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$network = json_decode($response, true);
echo "Created network: " . $network['id'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/networks'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');
$req->header('Content-Type'  => 'application/json');
$req->content(encode_json({
    name        => 'Office LAN',
    cidr        => '10.50.0.0/24',
    type        => 'lan',
    description => 'Main office local network',
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $network = decode_json($res->content);
    print "Created network: $network->{id}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/networks`, {
  method: "POST",
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
    "Content-Type": "application/json",
  },
  body: JSON.stringify({
    name: "Office LAN",
    cidr: "10.50.0.0/24",
    type: "lan",
    description: "Main office local network",
  }),
});
const network = await response.json();
console.log("Created network:", network.id);
```

---

## Create Service

Register a new network service for monitoring and access control.

`POST /api/v1/services` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `network_id` | integer | Parent network ID |
| `service_name` | string | Service display name |
| `protocol` | string | Protocol, e.g. `tcp`, `udp` |
| `port` | integer | Service port number |
| `internal_ip` | string | Internal IP of the service host |
| `health_check_type` | string | Health check method, e.g. `tcp`, `http`, `icmp` |

```bash
curl -X POST "YOUR_API_URL/api/v1/services" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "network_id": 1,
    "service_name": "Web Server",
    "protocol": "tcp",
    "port": 443,
    "internal_ip": "10.50.0.10",
    "health_check_type": "http"
  }'
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/services',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'network_id'        => 1,
        'service_name'      => 'Web Server',
        'protocol'          => 'tcp',
        'port'              => 443,
        'internal_ip'       => '10.50.0.10',
        'health_check_type' => 'http',
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$service = json_decode($response, true);
echo "Created service: " . $service['id'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/services'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');
$req->header('Content-Type'  => 'application/json');
$req->content(encode_json({
    network_id        => 1,
    service_name      => 'Web Server',
    protocol          => 'tcp',
    port              => 443,
    internal_ip       => '10.50.0.10',
    health_check_type => 'http',
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $service = decode_json($res->content);
    print "Created service: $service->{id}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/services`, {
  method: "POST",
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
    "Content-Type": "application/json",
  },
  body: JSON.stringify({
    network_id: 1,
    service_name: "Web Server",
    protocol: "tcp",
    port: 443,
    internal_ip: "10.50.0.10",
    health_check_type: "http",
  }),
});
const service = await response.json();
console.log("Created service:", service.id);
```

---

## Create Quick Site-to-Site Link

Establish a site-to-site VPN link between two agents with a single request.

`POST /api/v1/site-to-site/quick-link` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `site_a` | object | First site configuration |
| `site_a.agent_id` | string | Agent ID for site A |
| `site_a.lan_networks` | array | LAN CIDRs to route at site A |
| `site_b` | object | Second site configuration |
| `site_b.agent_id` | string | Agent ID for site B |
| `site_b.lan_networks` | array | LAN CIDRs to route at site B |

```bash
curl -X POST "YOUR_API_URL/api/v1/site-to-site/quick-link" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "site_a": {
      "agent_id": "agent-001",
      "lan_networks": ["192.168.1.0/24", "10.10.0.0/16"]
    },
    "site_b": {
      "agent_id": "agent-002",
      "lan_networks": ["192.168.2.0/24"]
    }
  }'
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/site-to-site/quick-link',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'site_a' => [
            'agent_id'     => 'agent-001',
            'lan_networks' => ['192.168.1.0/24', '10.10.0.0/16'],
        ],
        'site_b' => [
            'agent_id'     => 'agent-002',
            'lan_networks' => ['192.168.2.0/24'],
        ],
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$link = json_decode($response, true);
echo "Link ID: " . $link['id'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/site-to-site/quick-link'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');
$req->header('Content-Type'  => 'application/json');
$req->content(encode_json({
    site_a => {
        agent_id     => 'agent-001',
        lan_networks => ['192.168.1.0/24', '10.10.0.0/16'],
    },
    site_b => {
        agent_id     => 'agent-002',
        lan_networks => ['192.168.2.0/24'],
    },
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $link = decode_json($res->content);
    print "Link ID: $link->{id}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(
  `YOUR_API_URL/api/v1/site-to-site/quick-link`,
  {
    method: "POST",
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      site_a: {
        agent_id: "agent-001",
        lan_networks: ["192.168.1.0/24", "10.10.0.0/16"],
      },
      site_b: {
        agent_id: "agent-002",
        lan_networks: ["192.168.2.0/24"],
      },
    }),
  }
);
const link = await response.json();
console.log("Link ID:", link.id);
```

---

## Web Access Resources

List all web access (reverse proxy) resources available to the authenticated user.

`GET /api/v1/web-access/resources` **Auth**

```bash
curl -X GET "YOUR_API_URL/api/v1/web-access/resources" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/web-access/resources',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$resources = json_decode($response, true);
foreach ($resources as $r) {
    echo $r['name'] . ' -> ' . $r['target_host'] . ':' . $r['target_port'] . "\n";
}
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    GET => 'YOUR_API_URL/api/v1/web-access/resources'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $resources = decode_json($res->content);
    for my $r (@$resources) {
        print "$r->{name} -> $r->{target_host}:$r->{target_port}\n";
    }
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/web-access/resources`, {
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
  },
});
const resources = await response.json();
resources.forEach((r) =>
  console.log(`${r.name} -> ${r.target_host}:${r.target_port}`)
);
```

---

## Create Web Access Resource

Create a new web access reverse proxy resource with subdomain routing.

`POST /api/v1/web-access/resources` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Resource display name |
| `subdomain` | string | Subdomain prefix for routing |
| `domain_id` | integer | Parent domain ID |
| `target_host` | string | Backend host IP or hostname |
| `target_port` | integer | Backend port |
| `target_protocol` | string | Backend protocol: `http` or `https` |

```bash
curl -X POST "YOUR_API_URL/api/v1/web-access/resources" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Internal Wiki",
    "subdomain": "wiki",
    "domain_id": 1,
    "target_host": "10.50.0.20",
    "target_port": 8080,
    "target_protocol": "http"
  }'
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/web-access/resources',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'name'            => 'Internal Wiki',
        'subdomain'       => 'wiki',
        'domain_id'       => 1,
        'target_host'     => '10.50.0.20',
        'target_port'     => 8080,
        'target_protocol' => 'http',
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$resource = json_decode($response, true);
echo "Created resource: " . $resource['name'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/web-access/resources'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');
$req->header('Content-Type'  => 'application/json');
$req->content(encode_json({
    name            => 'Internal Wiki',
    subdomain       => 'wiki',
    domain_id       => 1,
    target_host     => '10.50.0.20',
    target_port     => 8080,
    target_protocol => 'http',
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $resource = decode_json($res->content);
    print "Created resource: $resource->{name}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/web-access/resources`, {
  method: "POST",
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
    "Content-Type": "application/json",
  },
  body: JSON.stringify({
    name: "Internal Wiki",
    subdomain: "wiki",
    domain_id: 1,
    target_host: "10.50.0.20",
    target_port: 8080,
    target_protocol: "http",
  }),
});
const resource = await response.json();
console.log("Created resource:", resource.name);
```

# DNS-Only Exit Points: Surgical Geo-Unblocking Without Routing All Traffic

You have 60 Mullvad exit points across 30 countries. Most of them serve your overlay clients -- full traffic routing through the exit's country. But some exits exist for one purpose only: geo-unblocking specific streaming services via DNS routing policies.

Routing all of a client's traffic through a Brazilian exit just because they want to watch Brazilian Netflix is wasteful. The exit has limited bandwidth. The latency is high. And if the GEO optimizer decides that Brazil is the "nearest" exit for a South American client, it will route all their traffic there -- not just the streaming traffic.

DNS-only exit points solve this by marking an exit as reserved for DNS routing policies. The exit still works for domain-based geo-unblocking, but the overlay routing engine will never select it for full client traffic.

---

## The Problem: Exit Points Serving Double Duty

Privycs uses exit points for two different purposes:

### 1. Full Traffic Routing

When a client connects to an overlay_clients interface, the routing engine assigns them an exit point. All their traffic flows through that exit's network namespace and emerges with the exit's IP address.

The assignment happens based on the routing policy:
- **GEO**: Select the exit closest to the client's physical location
- **Lowest Latency**: Select the exit with the lowest round-trip time
- **Round Robin**: Rotate through available exits on a timer
- **Manual**: Administrator picks a specific exit

### 2. DNS-Based Domain Routing

DNS routing policies route traffic for specific domains through specific exits. For example:

```
Rule: netflix.com → BR-SAO-WG-V201 (Brazil)
Rule: bbc.co.uk → GB-LON-WG-V002 (UK)
Rule: zdf.de → DE-FRA-WG-V002 (Germany)
```

When a client resolves `netflix.com`, CoreDNS returns the IP address, and the agent routes traffic to that IP through the Brazilian exit. Only Netflix traffic goes through Brazil. Everything else goes through the client's primary exit.

### The Conflict

If BR-SAO-WG-V201 is both a DNS routing target and a general-purpose exit, the GEO optimizer might assign it to a Brazilian client as their primary exit. Now all their traffic goes through Brazil -- consuming bandwidth on an exit that was meant for occasional streaming unblocking.

Worse: if the exit becomes unhealthy, the automatic failover might reroute other clients to it because it is the "next healthy exit in the region."

---

## The Solution: The dns_only Flag

Marking an exit as DNS-only tells the routing engine: "This exit exists for DNS routing policies. Do not select it for anything else."

### What dns_only Prevents

When an exit is marked as DNS-only, it is excluded from:

- **GEO routing**: The optimizer will not select it as the nearest exit for any client
- **Lowest latency routing**: Even if it has the lowest RTT, it will not be chosen
- **Round-robin rotation**: It will not appear in the rotation pool
- **Automatic failover**: When another exit becomes unhealthy, clients will not be rerouted to a dns_only exit
- **Exit pool membership**: It will not appear in the available exits for any pool assignment

### What dns_only Does NOT Affect

DNS routing policies that explicitly reference the exit by ID continue to work exactly as configured:

```
Rule: netflix.com → BR-SAO-WG-V201 (dns_only = true)
```

This rule still works. Traffic to Netflix IPs still routes through the Brazilian exit. The flag only prevents the exit from being automatically selected by the overlay routing algorithms.

---

## Configuring DNS-Only Exits

### In the Dashboard

1. Navigate to **VPN** > **Unified** > **Exit Points**
2. Find the exit point you want to restrict
3. Click the **edit icon** (pencil) in the Actions column
4. Enable the **DNS Only** checkbox
5. Click **Save Changes**

DNS-only exits display a blue **DNS** badge in the exit points list for easy identification.

### What Happens in the Database

The `dns_only` flag is a boolean column on the exit peer record. Every query in the routing engine includes:

```sql
AND COALESCE(p.dns_only, false) = false
```

This filter is applied in 15 different queries across three components:
- **Unified routing engine**: Exit selection for GEO, latency, and pool-based routing
- **Overlay exit health rerouter**: Automatic failover when exits go unhealthy
- **Round-robin rotation worker**: Periodic exit rotation

The filter uses `COALESCE` with a `false` default, so existing exits without the flag continue to work as general-purpose exits.

---

## Use Cases

### Streaming Geo-Unblocking

You want Brazilian Netflix, British BBC iPlayer, and German ZDF. You import one Mullvad exit per country. These exits should only carry streaming traffic via DNS routing -- not full client traffic.

```
BR-SAO-WG-V201  → dns_only: true  → Netflix domain routing
GB-LON-WG-V002  → dns_only: true  → BBC iPlayer domain routing
DE-FRA-WG-V002  → dns_only: false → General purpose (Germany is your primary region)
AT-VIE-MV-V101  → dns_only: false → General purpose (Austria, your default exit)
```

Clients connect and get routed to AT-VIE-MV-V101 or DE-FRA-WG-V002 for their primary traffic. When they access Netflix, only that traffic goes through Brazil. BBC iPlayer goes through London. Everything else stays on their primary exit.

### Limited Bandwidth Exits

Some VPN providers offer exits in exotic locations with limited bandwidth (e.g., 10 Mbps). These are useful for accessing region-locked content but unusable for full traffic routing.

Mark them as DNS-only so they are available for domain routing policies but never selected as a client's primary exit.

### Provider-Restricted Exits

Some provider plans restrict usage to specific purposes. Marking these exits as DNS-only ensures they are only used within the permitted scope.

---

## Interaction With Other Features

### Health Monitoring

DNS-only exits are still health-monitored. The agent runs ICMP ping and TLS handshake checks through the namespace. If a DNS-only exit becomes unhealthy, the health status is reported and displayed in the dashboard.

However, unhealthy DNS-only exits do not trigger automatic rerouting of other clients. The rerouter only considers non-dns_only exits.

### Exit Pools

DNS-only exits are excluded from exit pool membership queries. If you create a pool with "all Austrian exits," dns_only exits in Austria will not appear in the pool.

### Cross-Agent Cloning

When cloning an interface to another agent, the dns_only flag is preserved on the cloned exit assignments. If the DNS routing policies are also cloned, the domain routing setup works identically on the target agent.

---

## Before and After

### Before dns_only

```
60 exits, all general-purpose
    → GEO optimizer selects BR-SAO for Brazilian client (full traffic through Brazil)
    → Round-robin includes all 60 exits (streaming exits get regular traffic)
    → Failover can reroute clients to low-bandwidth exotic exits
    → Streaming exits carry unexpected full-tunnel load
```

### After dns_only

```
55 general-purpose exits + 5 dns_only exits
    → GEO optimizer only considers 55 exits (streaming exits excluded)
    → Round-robin rotates through 55 exits only
    → Failover never touches dns_only exits
    → Streaming exits carry only domain-routed traffic (low, predictable load)
    → Domain routing policies work identically (explicit ID reference)
```

The result is cleaner separation of concerns: general-purpose exits handle client traffic, DNS-only exits handle domain-specific geo-unblocking. Each exit does one job well instead of being pulled in two directions.

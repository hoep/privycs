# Clone or Move Any VPN Interface Between Servers in One Click

You have a WireGuard server with 100 peers, an overlay network with 124 exit providers, and a handful of Connect clients. Now you need all of that on a different server. In a different country. By tomorrow.

With every other platform, that means hours of manual work: recreating the interface, re-adding every peer, re-configuring every namespace, re-deploying every overlay provider. One mistake and half your clients lose connectivity.

Privycs does it in one click.

---

## What Interface Migration Actually Means

Interface migration is not just copying a config file. A VPN interface is a living system with dozens of interconnected components:

- The interface itself: keys, addresses, ports, routing rules
- Every peer or client connected to it, with their keys and configurations
- Overlay exit providers running in isolated network namespaces
- Shield connections linking clients to privacy providers
- Connect-client enrollment tokens and JWT credentials
- PKI infrastructure: CA certificates, server certificates, client certificates
- Firewall rules, routing tables, DNS configurations

Moving all of this from Server A to Server B while keeping everything consistent is the kind of operation that gives network engineers nightmares.

---

## Clone vs. Move

Privycs supports two migration modes:

### Clone

Creates an identical copy of the interface on the target server. The source remains active and unchanged. Use this for:

- **Redundancy**: Keep a warm standby ready for failover
- **Geo-expansion**: Same service in a new region
- **Testing**: Validate changes on a clone before touching production
- **Load distribution**: Split your user base across two servers

With Clone, both servers can run simultaneously. If you use DNS-based endpoints, clients can be directed to either server without changing their configuration.

### Move

Transfers the interface to the target server and removes it from the source. Use this for:

- **Server migration**: Old hardware being decommissioned
- **Geo-relocation**: Moving your exit point to a different jurisdiction
- **Infrastructure consolidation**: Merging multiple servers

Move is atomic: the target is fully deployed and verified before the source is cleaned up. If deployment fails, automatic rollback ensures the source remains untouched.

---

## How It Works

### Step 1: Select Target

Pick any connected agent from the dropdown. Privycs shows you each server's status, hostname, location, and version. Offline servers are automatically excluded.

### Step 2: Configure Options

Choose Clone or Move. Optionally override the listen port if the default is already in use on the target. Toggle whether to include overlay providers, connect-client credentials, and enrollment tokens.

For most migrations, the defaults are correct: copy everything, keep the same keys, auto-detect a free port.

### Step 3: Preview

Before anything happens, Privycs runs a dry preview. You see exactly what will be migrated:

- Number of peers, overlay providers, connect clients, enrollment tokens
- Port conflicts (with auto-suggested alternatives)
- Protocol-specific warnings

The preview catches problems before they become outages. A port conflict on the target server? Detected. Name collision? Flagged. Missing PKI dependency? Warned.

### Step 4: Execute

Click "Clone Interface" or "Move Interface." The migration runs in the background with real-time progress updates:

1. Database records are copied in a transaction
2. The interface configuration is deployed to the target agent
3. The interface starts and peers begin connecting
4. For overlay setups: each namespace is created, routing configured, provider started, and activated
5. On completion: the interface is live on the target server

For a WireGuard server with 50 peers, this takes about 10 seconds. For an overlay_clients interface with 124 providers, about 3-5 minutes (each provider needs its own namespace, routing table, and WireGuard instance).

If anything fails, automatic rollback removes all created records and restores the previous state. No manual cleanup needed.

---

## Protocol Support

### WireGuard

Full support for all interface roles: server, client, routing, overlay_providers, overlay_clients.

What gets migrated:
- Interface configuration (keys, addresses, port, MTU, DNS)
- All peers with their keys, allowed IPs, endpoints, keepalive settings
- Overlay providers with namespace isolation, routing tables, and health monitoring
- Shield connections linking clients to exit providers
- Connect-client credentials and enrollment tokens
- Autostart and systemd integration settings

Overlay provider migration deserves special mention: each provider runs in its own network namespace with a dedicated WireGuard instance, VETH pair, and routing table. Migrating 124 providers means creating 124 namespaces on the target server, each with its own network stack. Privycs handles this automatically, deploying each provider sequentially and activating them once ready.

### OpenVPN

Full PKI migration included:
- CA certificate and private key
- Server certificate and key
- All client certificates and keys
- DH parameters, tls-auth/tls-crypt keys
- Client Configuration Directory (CCD) entries
- Management interface settings

All existing clients can connect to the cloned server immediately -- same CA means same trust chain. No certificate re-issuance needed.

### IPSec/IKEv2

Connection-level cloning:
- Interface configuration (IKE/ESP proposals, DPD, rekey settings)
- All connections with their authentication settings
- EAP credentials, PSK keys, certificate references
- Virtual IP pool configuration
- Traffic selectors and routing

By default, the server certificate is copied as-is. Both servers share the same IPSec identity, which works perfectly for DNS-based failover. If you need separate identities, toggle "Regenerate Keys" and a new server certificate is issued automatically using the existing CA.

---

## Real-World Scenarios

### Scenario 1: EU to US Migration

Your clients are in the US but your VPN exits through Frankfurt. Latency is 120ms. You spin up a server in Virginia, clone the overlay_clients interface with all 80 exit providers, update your DNS record, and latency drops to 15ms. Total downtime: zero.

### Scenario 2: Hardware Refresh

Your server has been running for three years. New hardware is ready. Move all three interfaces (WireGuard server, OpenVPN server, IPSec roadwarrior) to the new server. Each move takes seconds. Clients reconnect automatically.

### Scenario 3: Compliance Requirement

A client needs their traffic to exit through a specific country. Clone the overlay network to a server in that jurisdiction. Same providers, same configuration, different geography.

### Scenario 4: Disaster Recovery

Clone your entire VPN setup to a standby server weekly. If the primary goes down, update DNS and the standby is live with the same configuration, same peers, same overlay providers.

---

## The Bottom Line

Moving VPN infrastructure between servers should not be a multi-day project. It should not require recreating every peer manually. And it definitely should not involve downtime.

Clone or move any interface -- with all its peers, clients, overlays, and PKI -- in one click. Preview before you execute. Automatic rollback if anything fails. No manual cleanup, no missed configurations, no connectivity gaps.

Because your VPN infrastructure should be as portable as the traffic it carries.

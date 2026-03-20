# Competitive Analysis

[Back to Index](README.md) | [Overview](overview.md) | [Architecture](architecture.md)

---

## Feature Comparison Matrix

Privycs is compared against four major alternatives in the self-hosted VPN management space:

| Feature | Privycs 2.0 | Pangolin | Defguard | Netmaker | Tailscale |
|---------|:-----------:|:--------:|:--------:|:--------:|:---------:|
| **VPN Protocols** | | | | | |
| WireGuard | Yes | Yes | Yes | Yes | Yes (modified) |
| OpenVPN | Yes | No | No | No | No |
| IPSec/IKEv2 | Yes | No | No | No | No |
| Protocol Switching | Yes | N/A | N/A | N/A | N/A |
| **Deployment** | | | | | |
| Self-Hosted | Yes | Yes | Yes | Yes | Partial (control plane SaaS) |
| No Cloud Dependency | Yes | Yes | Yes | Yes | No |
| Single Binary Agent | Yes | Yes | Yes | Yes | Yes |
| Web UI | Yes | Yes | Yes | Yes | Yes (admin console) |
| **Network Architecture** | | | | | |
| Hub-and-Spoke | Yes | Yes | Yes | Yes | Mesh |
| Mesh Networking | No (by design) | No | No | Yes | Yes |
| Multi-Hop / Overlay | Yes | No | No | No | No |
| VPN Exit Points | Yes | No | No | Yes (egress) | Yes (exit nodes) |
| Network Namespace Isolation | Yes | No | No | No | No |
| Site-to-Site | Yes | No | Yes | Yes | Yes (subnet routing) |
| **Browser-Based Access** | | | | | |
| Reverse Proxy (Web Access) | Yes | Yes | No | No | No |
| Wildcard TLS | Yes | Yes | No | No | No |
| Cross-Subdomain Auth | Yes | Yes | No | No | No |
| Per-Resource Health Checks | Yes | Partial | No | No | No |
| **Security** | | | | | |
| CrowdSec Integration | Yes | No | No | No | No |
| Suricata IDS/IPS | Yes | No | No | No | No |
| Device Posture Checks | Yes | No | No | No | Yes (Enterprise) |
| Traffic Flow Logging | Yes | No | No | No | Yes (Enterprise) |
| Kill Switch | Yes | No | No | No | No |
| Firewall Management | Yes | No | Yes | Yes (ACLs) | Yes (ACLs) |
| Threat Intelligence | Yes | No | No | No | No |
| **Authentication** | | | | | |
| Email/Password | Yes | Yes | Yes | Yes | No |
| OAuth (Google/GitHub/MS) | Yes | Yes | Yes | No | Yes |
| WebAuthn/Passkeys | Yes | No | No | No | Yes |
| TOTP MFA | Yes | Yes | Yes | No | Yes |
| LDAP/SAML/OIDC | Planned | No | Yes | OAuth only | Yes (Enterprise) |
| **Monitoring** | | | | | |
| Real-Time Dashboard | Yes | Basic | Basic | Yes | Yes |
| Per-Peer Metrics | Yes | No | Basic | Yes | Yes |
| Security Analytics | Yes | No | No | No | No |
| Fragmentation Monitoring | Yes | No | No | No | No |
| Prometheus /metrics | Yes | No | Yes | Yes | No |
| Data Retention Pipeline | Yes (4-tier) | No | No | No | N/A |
| Geographic Visualization | Yes | No | No | Yes | No |
| **DNS** | | | | | |
| Built-In DNS (CoreDNS) | Yes | No | No | Yes (CoreDNS) | Yes (MagicDNS) |
| Split DNS | Yes | No | No | Yes | Yes |
| DNS-over-TLS | Yes | No | No | No | No |
| Service Discovery | Yes | No | No | Yes | Yes |
| **Connectivity** | | | | | |
| Domain-Based Routing | Yes | No | No | No | No |
| Route Templates | Yes | No | No | No | No |
| Network Groups | Yes | No | No | Yes | No |
| NAT Traversal (TCP Tunnel) | Yes | No | No | No | Yes (DERP) |
| **Administration** | | | | | |
| Agent Enrollment Tokens | Yes | Yes | Yes | Yes | Auth-based |
| Binary Self-Update | Yes | No | No | Yes | Yes |
| Config Backup/Restore | Yes | No | No | No | No |
| Configuration Drift Detection | Yes | No | No | No | No |
| Custom Data Retention | Yes | No | No | No | N/A |
| **Pricing** | | | | | |
| Open Source / Free | Yes | Yes | Yes | Freemium | Freemium |
| Enterprise Features | Included | Included | Included | Paid | Paid |

---

## Detailed Comparisons

### vs Pangolin

**Pangolin** is the closest competitor in the self-hosted reverse proxy + VPN space (by Fossorial).

**Where Privycs wins:**
- **Multi-protocol**: WireGuard + OpenVPN + IPSec vs WireGuard-only
- **Security stack**: CrowdSec + Suricata integration vs none
- **Device posture**: Compliance enforcement vs none
- **Multi-hop overlay**: VPN provider routing through namespaces vs none
- **Monitoring depth**: 4-tier timeseries, per-peer metrics, fragmentation monitoring vs basic status
- **Traffic flow logging**: Conntrack-based connection tracking vs none
- **DNS management**: CoreDNS + dnsmasq + DoT vs none
- **Domain-based routing**: Route by destination domain vs none
- **Site-to-site wizard**: One-click inter-site VPN vs none

**Where Pangolin wins:**
- **Simpler setup**: Fewer components, faster initial deployment
- **Docker-native**: Designed for containerized environments
- **Gerbil tunnel**: Custom NAT traversal solution
- **Smaller footprint**: Less resource consumption for simple use cases

**Summary**: Pangolin is a good choice for simple reverse proxy + VPN setups. Privycs targets organizations that need multi-protocol VPN management, security monitoring, compliance enforcement, and advanced routing.

---

### vs Defguard

**Defguard** is a WireGuard-focused VPN manager with enterprise features and LDAP/OIDC support.

**Where Privycs wins:**
- **Multi-protocol**: WireGuard + OpenVPN + IPSec vs WireGuard-only
- **Overlay/multi-hop**: Provider exit routing vs none
- **Security**: CrowdSec + Suricata vs none
- **Browser-based access**: Reverse proxy vs none
- **Traffic flows**: Network flow analysis vs none
- **Device posture**: Compliance policies vs none
- **Advanced routing**: Domain-based routing, route templates vs none
- **Data retention**: 4-tier aggregation pipeline vs basic

**Where Defguard wins:**
- **LDAP/OIDC integration**: Native enterprise identity provider support
- **Desktop client**: Cross-platform GUI client application
- **YubiKey support**: Hardware key integration
- **Network segmentation**: Per-location network isolation
- **Enrollment completion**: Email-based user onboarding flow

**Summary**: Defguard excels at enterprise identity integration and user-facing client applications. Privycs offers deeper infrastructure management, security monitoring, and multi-protocol support.

---

### vs Netmaker

**Netmaker** is a WireGuard-based virtual networking platform focused on mesh networking.

**Where Privycs wins:**
- **Multi-protocol**: WireGuard + OpenVPN + IPSec vs WireGuard-only
- **Privacy overlay**: Multi-hop VPN provider routing vs none
- **Security**: CrowdSec + Suricata + device posture vs none
- **Browser-based access**: Reverse proxy vs none
- **Traffic flow logging**: Connection tracking vs none
- **Advanced routing**: Domain-based, template-based routing vs static routes
- **Monitoring depth**: 4-tier retention, fragmentation monitoring, security analytics

**Where Netmaker wins:**
- **Mesh networking**: True peer-to-peer mesh topology vs hub-and-spoke
- **Auto-mesh**: Automatic peer discovery and connection
- **Kubernetes operator**: K8s-native deployment and management
- **Egress gateways**: Built-in egress gateway feature
- **Relay servers**: Built-in relay for NAT traversal
- **Scalability**: Designed for large mesh networks (100+ nodes)

**Summary**: Netmaker is the choice for mesh networking use cases where peers need to communicate directly. Privycs is better for managed VPN infrastructure with security, compliance, and multi-protocol needs. Privycs intentionally avoids mesh architecture because it conflicts with the privacy-first overlay model (mesh exposes peer identities to each other).

---

### vs Tailscale

**Tailscale** is a commercial mesh VPN built on WireGuard with a SaaS control plane.

**Where Privycs wins:**
- **Fully self-hosted**: No cloud dependency vs SaaS control plane
- **Multi-protocol**: WireGuard + OpenVPN + IPSec vs WireGuard-only
- **Privacy overlay**: Multi-hop VPN provider routing vs none
- **Security stack**: CrowdSec + Suricata vs none
- **Browser-based access**: Self-hosted reverse proxy vs Tailscale Funnel (cloud)
- **Traffic flow logging**: Included free vs Enterprise-only
- **Device posture**: Included free vs Enterprise-only
- **Custom data retention**: 4-tier configurable pipeline vs opaque SaaS storage
- **No vendor lock-in**: Standard protocols, no proprietary modifications

**Where Tailscale wins:**
- **User experience**: Polished desktop/mobile clients, minimal configuration
- **Mesh networking**: True peer-to-peer with DERP relay fallback
- **MagicDNS**: Seamless service discovery
- **SSO integration**: Deep OIDC/SAML integration
- **Taildrop**: Peer-to-peer file sharing
- **ACL language**: HuJSON-based policy language (Tailnet Lock)
- **Scale**: Proven at very large scale (10,000+ nodes)
- **Mobile clients**: Native iOS/Android apps

**Summary**: Tailscale is the premium choice for organizations that want zero-config mesh VPN with excellent UX. Privycs targets organizations that need full sovereignty, multi-protocol support, built-in security monitoring, and advanced routing -- without SaaS dependencies or per-seat pricing.

---

## Competitive Gap Status

As of v0.7.6.137, Privycs has closed 9 of 10 identified competitive gaps:

| Priority | Gap | Status |
|----------|-----|--------|
| 1 | Exit Failover (HA for overlay exits) | Closed |
| 2 | TTL-Based Access (time-limited peer access) | Closed |
| 3 | Prometheus /metrics Endpoint | Closed |
| 4 | ACLs (Access Control Lists) | Closed |
| 5 | Web Access (Browser-Based Reverse Proxy) | Closed |
| 6 | MTU Optimization + Fragmentation Monitoring | Closed |
| 7 | Device Posture Checks | Closed |
| 8 | Traffic Flow Logging | Closed |
| 9 | Desktop GUI Client | Open |
| 10 | Kubernetes Operator | Open |

The remaining gaps (Desktop GUI Client, K8s Operator) are lower priority and do not block enterprise adoption.

---

## Unique Differentiators

Features that **no competitor offers**:

1. **Multi-Protocol in One Platform**: Unified management of WireGuard + OpenVPN + IPSec
2. **Privacy Overlay with Namespace Isolation**: Multi-hop VPN routing through isolated Linux network namespaces
3. **Integrated IDS/IPS**: CrowdSec + Suricata deployed and managed from the dashboard
4. **4-Tier Data Retention**: Configurable aggregation pipeline with 98%+ storage efficiency
5. **Domain-Based Routing**: Route traffic to different VPN exits based on destination domain
6. **Fragmentation Monitoring**: Real-time IP fragmentation detection and MTU optimization
7. **iOS DNS-over-TLS Override**: Automatic DoT configuration to prevent iOS DNS leaks
8. **Configuration Drift Detection**: Alert when agent config diverges from expected state

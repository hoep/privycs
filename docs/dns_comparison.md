# DNS SERVER COMPARISON FOR PRIVYCS

## Currently Installed: CoreDNS

### PROS:
- ✅ Modern, cloud-native DNS server
- ✅ Plugin architecture (flexible & extensible)
- ✅ Already running and working
- ✅ Low memory footprint (~45MB)
- ✅ Written in Go (same as Privycs backend)
- ✅ Native Prometheus metrics export (port 9153)
- ✅ Easy configuration (Corefile syntax)
- ✅ Good for Kubernetes/containerized environments

### CONS:
- ❌ Less mature than BIND/Unbound for recursive DNS
- ❌ Smaller community compared to traditional DNS servers

### USE CASE:
- Internal DNS for VPN clients
- Service discovery
- Split DNS (internal domains)
- Kubernetes DNS

---

## Alternative 1: Unbound (currently disabled)

### PROS:
- ✅ Mature, stable recursive DNS resolver
- ✅ Built-in DNSSEC validation
- ✅ Excellent security track record
- ✅ Low resource usage
- ✅ Fine-grained cache control
- ✅ Good for authoritative zone serving

### CONS:
- ❌ More complex configuration
- ❌ No native plugin system
- ❌ Conflicts with CoreDNS (both want port 53)

### USE CASE:
- System-wide DNS resolver
- DNSSEC validation
- Authoritative DNS server

---

## Alternative 2: systemd-resolved (not installed/active)

### PROS:
- ✅ Built into systemd (no extra package)
- ✅ Integrated with systemd-networkd
- ✅ Local DNS caching
- ✅ Zero configuration for basic use

### CONS:
- ❌ Limited features compared to full DNS servers
- ❌ Not suitable for authoritative DNS
- ❌ Less control over DNS forwarding

### USE CASE:
- Desktop/laptop DNS caching
- Simple forwarding to upstream DNS

---

## Alternative 3: dnsmasq (not installed)

### PROS:
- ✅ Lightweight DNS + DHCP server
- ✅ Very simple configuration
- ✅ Good for small networks
- ✅ Built-in DHCP server

### CONS:
- ❌ Limited scalability
- ❌ No DNSSEC validation
- ❌ Not suitable for large deployments

### USE CASE:
- Home networks
- Small office DNS/DHCP
- Development environments

---

## RECOMMENDATION FOR PRIVYCS 2.0

### Option A: Keep CoreDNS (RECOMMENDED)
**Why:**
- Already working
- Perfect for VPN DNS (split DNS for VPN clients)
- Native Prometheus metrics
- Modern, cloud-native approach
- Matches Privycs architecture (Go-based)

**Configuration:**
```
# Split DNS for VPN networks
10.100.110.0/24 {
    forward . /etc/resolv.conf
}

# Public DNS for everything else
. {
    forward . 1.1.1.1 8.8.8.8
    cache 3600
    prometheus :9153
}
```

### Option B: Hybrid CoreDNS + Unbound
**Why:**
- CoreDNS for VPN clients (internal zones)
- Unbound for system DNS (DNSSEC validation)

**Setup:**
- CoreDNS: Port 53 (for VPN clients)
- Unbound: Port 5353 (for system DNS)
- Configure WireGuard to use CoreDNS for VPN clients

### Option C: Unbound only
**Why:**
- Traditional approach
- Strong DNSSEC support
- Proven stability

**Drawback:**
- Need to disable CoreDNS
- Less flexible for VPN DNS

---

## CURRENT PROBLEM SOLVED

Previously:
- CoreDNS running on port 53 ✓
- Unbound tried to start on port 53 ✗ (conflict)
- WireGuard DNS config failed ✗

Now:
- CoreDNS running on port 53 ✓
- Unbound disabled ✓
- WireGuard DNS working ✓


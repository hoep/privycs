# Blocking DNS Amplification Attacks on Your VPN Server

You deploy a VPN server. You configure dnsmasq for your VPN clients. A week later, your upstream DNS provider emails you: "Your server is generating 50,000 DNS queries per minute. Please investigate."

You are not generating those queries. Attackers are. Your dnsmasq instance is listening on all interfaces, including the public IP. It has become an open DNS resolver, and someone is using it to amplify DDoS attacks against third parties.

This is not a hypothetical scenario. It happened to us, and the solution required understanding exactly why the obvious fixes do not work when you run VPN tunnels.

---

## How DNS Amplification Works

DNS amplification is a DDoS technique that exploits open DNS resolvers. The attacker sends a small DNS query (typically for a large TXT or ANY record) with a spoofed source IP -- the victim's IP. The DNS resolver sends the large response to the victim, not the attacker.

The amplification factor is significant. A 60-byte query can produce a 3,000-byte response. One attacker with 1 Mbps of bandwidth can generate 50 Mbps of attack traffic through a single open resolver.

Your VPN server becomes a weapon without your knowledge or consent. The only sign is a spike in DNS queries and, eventually, an abuse complaint from your upstream provider.

---

## Why dnsmasq Listens on All Interfaces

The first instinct is to bind dnsmasq to specific interfaces. The `bind-interfaces` directive tells dnsmasq to listen only on explicitly configured interfaces. The `except-interface` directive excludes specific interfaces.

But VPN servers have a complication: IPSec.

IPSec with strongSwan uses xfrm (transform) for packet encryption and decryption. When an IPSec client sends a DNS query, the encrypted packet arrives on the public interface (eth0), gets decrypted by the kernel's xfrm subsystem, and the resulting plaintext packet has the client's VPN IP as the source address -- but it arrives on the same eth0 interface where the original encrypted packet landed.

If you use `except-interface=eth0` to block the public interface, dnsmasq drops the decrypted IPSec DNS queries too. They arrive on eth0 even though they are legitimate VPN client traffic. Your IPSec clients lose DNS resolution entirely.

The `bind-dynamic` directive with `except-interface=nonexistent0` (a dummy interface) tells dnsmasq to bind to all interfaces dynamically. This is necessary for IPSec compatibility, but it means port 53 is exposed on the public IP.

---

## The iptables Solution

Since dnsmasq cannot distinguish between legitimate VPN traffic and amplification abuse at the application level, the filtering must happen at the network level.

The principle is simple: allow DNS queries from localhost and VPN subnets, drop everything else.

```
iptables -A INPUT -s 127.0.0.0/8 -p udp --dport 53 -j ACCEPT
iptables -A INPUT -s 127.0.0.0/8 -p tcp --dport 53 -j ACCEPT
iptables -A INPUT -s 10.0.0.0/8 -p udp --dport 53 -j ACCEPT
iptables -A INPUT -s 10.0.0.0/8 -p tcp --dport 53 -j ACCEPT
iptables -A INPUT -p udp --dport 53 -j DROP
iptables -A INPUT -p tcp --dport 53 -j DROP
```

This allows:
- Localhost (127.0.0.0/8): dnsmasq's own forwarding and local tools
- Private networks (10.0.0.0/8): all VPN client subnets (WireGuard, OpenVPN, IPSec)
- Everything else on port 53: dropped silently

The xfrm-decapsulated IPSec packets have the client's VPN IP (e.g., 10.100.126.5) as the source, which falls within 10.0.0.0/8. They pass the filter. Spoofed packets from the internet have public IPs as the source. They are dropped.

---

## Defense in Depth

The iptables rules are the primary protection layer, but they are part of a broader defense strategy.

**Apply rules on every agent startup.** The rules must survive reboots and service restarts. Privycs applies them idempotently during every DNS configuration sync, ensuring they are always present.

**Block resolver discovery.** Even with iptables in place, prevent iOS devices from discovering encrypted DNS alternatives that bypass VPN DNS. The `local=/_dns.resolver.arpa/` directive in dnsmasq blocks the SVCB service discovery mechanism.

**Monitor DNS query volume.** A sudden spike in DNS queries -- even from allowed subnets -- may indicate a compromised VPN client being used as a relay. Monitoring query rates per source IP helps detect this.

**Rate limit per source.** While the iptables rules block external abuse, you can add per-IP rate limiting for defense against compromised VPN clients:

```
iptables -A INPUT -s 10.0.0.0/8 -p udp --dport 53 -m hashlimit \
  --hashlimit-above 50/sec --hashlimit-burst 100 \
  --hashlimit-mode srcip --hashlimit-name dns_limit \
  -j DROP
```

This allows 50 DNS queries per second per VPN client IP with a burst of 100. Normal VPN usage rarely exceeds 10 queries per second. A client generating 50+ queries per second is either misconfigured or compromised.

---

## Automated Protection

In Privycs, DNS firewall protection is applied automatically. Every time a DNS configuration sync runs on an agent, the `ensureDNSFirewallProtection()` function checks and applies the iptables rules. No manual configuration, no risk of forgetting after a reboot, no drift between agents.

The function is idempotent: it checks whether each rule already exists before adding it, and adds only missing rules. Running it multiple times has no side effects.

The same sync process also ensures the `_dns.resolver.arpa` block is in place via `ensureDNSResolverDiscoveryBlocked()`, which writes the dnsmasq configuration file and reloads the service if needed.

---

## How to Check if You Are Vulnerable

From an external machine (not on the VPN), test whether your server responds to DNS queries:

```bash
dig @your-server-public-ip google.com
```

If you get an answer, your DNS resolver is open. Apply the iptables rules immediately.

If you get a timeout or connection refused, your server is not acting as an open resolver. The protection is in place.

Check from inside the VPN too:

```bash
dig @vpn-server-ip google.com
```

This should work. VPN clients must be able to resolve DNS through the server. If this fails after applying iptables rules, your VPN subnet is not in the allowed list.

---

## The Lesson

DNS amplification is an infrastructure-level problem that hides behind a simple misconfiguration. A VPN server that works perfectly for its intended purpose can simultaneously be a weapon in a DDoS campaign against someone else.

The fix is straightforward: iptables rules that allow VPN traffic and drop everything else on port 53. The challenge is knowing that the fix is needed, understanding why `bind-interfaces` does not work with IPSec, and ensuring the rules persist across every restart and configuration change.

Automated, idempotent protection applied on every sync is the only reliable defense. Manual iptables rules get lost. Configuration drift happens. The only question is whether you discover the problem from your own monitoring or from an abuse complaint.

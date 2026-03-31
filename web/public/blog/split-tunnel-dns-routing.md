# Smart DNS Routing: Stream From Home While Browsing Through a VPN Exit

You want privacy. You also want to stream.

These two things are usually incompatible. VPN providers get blacklisted by streaming services. If your traffic exits through a Mullvad server in Sweden, a streaming service shows you the wrong catalog -- or blocks you entirely. Netflix, Disney+, Amazon Prime -- they all check your IP.

The traditional fix is split tunneling: route streaming traffic outside the VPN. But that means that traffic is completely unprotected. No encryption, no privacy, your ISP sees everything.

Privycs has a better answer.

---

## The Problem With Traditional Split Tunneling

Classic split tunneling works at the IP level. You define which destination IPs go through the VPN and which do not. The traffic that bypasses the VPN goes directly through your ISP connection.

The issues:

- **No encryption** for bypassed traffic. Your ISP sees every DNS query, every connection.
- **IP lists are fragile.** Netflix uses hundreds of IP ranges that change constantly. Maintaining a whitelist is a full-time job.
- **DNS leaks.** Even if you route the traffic correctly, DNS queries might still go through the VPN resolver and return the wrong regional results.
- **All or nothing.** A domain is either VPN or direct. You cannot have fine-grained control per service.

What you actually want is: all traffic encrypted and routed through your VPN, except specific services that should appear to come from your home IP. And you want this to work automatically, based on domain names, not IP addresses.

---

## How Privycs Solves This: Domain-Based Overlay Routing

Privycs uses a combination of three systems to achieve this:

### 1. DNS-Based Route Decision

When a VPN client makes a DNS query for a streaming domain, Privycs resolves it and makes a routing decision based on domain, not IP:

- **Default route**: Traffic goes through the overlay exit provider (Mullvad, IVPN, whatever privacy VPN you configured)
- **Bypass route**: Traffic for specific domains goes through the client's home gateway -- still encrypted through the WireGuard tunnel to your Privycs server, but exits through the server's real IP, not through a VPN provider

The key insight: the traffic is always encrypted between the client and your Privycs server. The difference is only where it exits to the internet.

### 2. Network Namespace Isolation

Each overlay exit provider runs in its own Linux network namespace. This means:

- Mullvad Sweden runs in `ns-mullvad-se` with its own WireGuard interface, routing table, and DNS
- IVPN Netherlands runs in `ns-ivpn-nl` with completely separate networking
- Your server's real IP runs in the default namespace

When traffic is routed to a specific provider, it enters that namespace and exits through that provider's VPN tunnel. When traffic is routed to bypass, it exits through the default namespace -- your server's real connection.

There is no IP leak between namespaces. Each one is a completely isolated network stack.

### 3. Source-Based Policy Routing

Each VPN client gets routing rules based on their assigned IP. When client `10.100.10.5` sends traffic for a streaming service, the policy routing system:

1. Resolves the domain via the VPN DNS (dnsmasq on the server)
2. Checks if the domain matches any bypass rules
3. If yes: routes through the default namespace (server's real IP)
4. If no: routes through the assigned overlay provider namespace

This happens at the kernel level using `ip rule` and routing tables. No userspace proxy, no performance penalty.

### 4. Learned IP Intelligence: Solving the CDN Problem

DNS-based routing has one fundamental weakness: CDNs.

When you resolve `netflix.com`, you get a set of IP addresses. But Netflix, Amazon, Disney, and Microsoft do not serve content from a handful of static servers. They use massive CDN networks -- Akamai, CloudFront, Fastly -- where the IP you get depends on your location, the time of day, and load balancing algorithms. A DNS query at 3 PM returns different IPs than the same query at 3 AM. A query from Frankfurt returns different IPs than one from Vienna.

If you only route the IPs from the initial DNS resolution, you miss connections to CDN edge servers that the streaming app discovers later through embedded redirects, secondary DNS lookups, or HTTP 302 redirects. The video starts loading, then stalls because the CDN switched to an IP that is not in your routing table.

Privycs solves this with **learned IP intelligence**. The system operates in three layers:

**Layer 1: Static CIDRs.** Known IP ranges published by the service (Netflix publishes AS2906 ranges, Microsoft publishes O365 IP lists). These are configured per domain routing group and applied immediately.

**Layer 2: DNS Resolution.** When a domain in a routing group is queried, the resolved IPs are added as routing rules in real time. This catches the current CDN assignment.

**Layer 3: Continuous IP Learning.** This is where it gets interesting. The agent monitors actual traffic flowing through the routed namespaces using ipset bridges. Every new IP that appears in connections to routed domains gets captured, added to the routing rules, and -- critically -- **reported back to the gateway database**.

When the agent restarts, or when the gateway pushes a fresh domain routing sync, all previously learned IPs are included in the sync payload. The agent does not start from zero. It starts with the full accumulated knowledge of every CDN IP that was ever used by that service.

**The numbers are significant.** Amazon Prime Video resolves to a handful of IPs via DNS. But the actual streaming session touches 200+ distinct CDN IPs over time. Microsoft 365 is even worse -- close to 300 unique IPs across Azure CDN, Akamai, and their own edge network. Without learned IPs, every agent restart means minutes of degraded routing while the system rediscovers these addresses.

**The learning is persistent and cumulative.** New IPs are merged with existing ones using a database-level set union -- the learned IP list only grows, never shrinks during normal operation. An IP that was seen once six months ago is still in the database when your agent restarts today. This is particularly valuable for services like Microsoft 365 where regional CDN assignments rotate but eventually cycle back to previously seen addresses.

The result: domain routing that works reliably for CDN-heavy services without maintaining manual IP lists, without waiting for DNS re-resolution after restarts, and without the brief routing gaps that plague purely DNS-based approaches.

---

## The Streaming Use Case

Here is the concrete setup:

### Your Infrastructure

- Privycs server at `vpn.yourdomain.com` with a residential or business IP
- Overlay providers: 5 Mullvad exits (US, UK, DE, SE, NL) for general privacy
- VPN clients: your phone, laptop, tablet, smart TV

### Your Routing Policy

- **Everything**: Routes through Mullvad (privacy by default)
- **Streaming services**: Routes through your server's real IP (home address)
  - `netflix.com`, `*.netflix.com`
  - `disneyplus.com`, `*.disneyplus.com`
  - `primevideo.com`, `*.primevideo.com`
  - `hbomax.com`, `*.hbomax.com`

### What Happens

Your phone is connected to your Privycs server via WireGuard. You browse the web -- all traffic goes through Mullvad Sweden. Your real IP is hidden. ISP sees only encrypted WireGuard traffic.

You open a streaming app. DNS resolves the service domain. The routing system detects this is a bypass domain. Traffic exits through your server's real IP -- a residential address in your home country. The streaming service sees a normal residential connection. No VPN block, no wrong catalog, full streaming quality.

You close the app and open your browser. Back to Mullvad. Automatic, seamless, per-domain.

### The Technical Detail

This is not a DNS-level block or redirect. The actual TCP connection to the streaming service originates from your Privycs server's real IP. From the service's perspective, you are connecting from a residential address. There is no way to detect that the traffic arrived at your server via an encrypted VPN tunnel.

Meanwhile, every other connection from your device exits through Mullvad. Your ISP sees nothing. Tracking networks see nothing. Only the streaming service sees your home IP -- and only for that specific traffic.

---

## Beyond Streaming: Other Use Cases

### Banking and Financial Services

Banks flag VPN connections. Some lock accounts entirely when they detect a commercial VPN IP. Route banking domains through your home IP while keeping everything else private.

### Government Services

Tax portals, healthcare systems, government identity verification -- many require a domestic IP. Bypass these specific domains while maintaining VPN privacy for everything else.

### Corporate Access

Your employer's VPN requires your home IP for compliance. Route `*.corp.example.com` through your home connection, everything else through your privacy VPN.

### Regional Content

Sports streaming services enforce geographic restrictions aggressively. Route these through your home IP (or through a specific country's exit) while browsing privately.

---

## How to Configure It

### Step 1: Set Up Overlay Providers

Under Sites > your agent > Interfaces, create an `overlay_clients` interface. Add your VPN providers (WireGuard configs from Mullvad, IVPN, etc.). Each provider gets its own isolated namespace automatically.

### Step 2: Configure Domain Routing

Under Connectivity > Domain Routing, define your bypass rules:

```
Domain: netflix.com
Action: Bypass overlay (use server real IP)
Match: *.netflix.com (wildcard)
```

Add as many domains as you need. Each rule is a simple domain pattern.

### Step 3: Connect Clients

Your VPN clients connect normally via WireGuard. DNS queries go through your server's dnsmasq, which handles the domain-based routing decisions. No client-side configuration needed.

---

## Why This Is Different

Other platforms offer split tunneling, but it works at the app level (exclude Netflix app from VPN) or the IP level (route specific IP ranges outside VPN). Both have serious limitations:

- **App-level split tunnel** only works on mobile. Desktop apps, browsers, and smart TVs do not support it.
- **IP-level split tunnel** requires maintaining IP lists that change constantly. Miss one CDN range and the stream breaks.
- **Both approaches** send bypassed traffic unencrypted through your ISP.

Privycs works at the DNS level with learned IP intelligence, which means:

- Works with every device (phones, laptops, smart TVs, routers)
- Domain-based with automatic CDN IP learning (no manual IP lists to maintain)
- All traffic is encrypted between client and server (no ISP visibility)
- Per-domain granularity (not per-app, not per-IP-range)
- Automatic namespace isolation (no IP leaks between routes)
- Persistent IP knowledge survives agent restarts (instant routing, no warm-up period)

---

## The Bottom Line

Privacy and streaming are not mutually exclusive. You do not have to choose between hiding your traffic and watching your shows. You do not have to maintain IP whitelists or accept DNS leaks.

Route streaming through your home address. Route everything else through a privacy exit. All traffic encrypted, all the time. No client-side configuration, no IP list maintenance, no compromises.

Because the best VPN is the one you never have to turn off.

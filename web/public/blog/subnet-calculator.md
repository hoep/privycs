# The Subnet Calculator That Actually Understands Split Tunneling

You need to route everything through the VPN except Microsoft 365. Or everything except your local network. Or everything except AWS, Netflix, and your office printer subnet.

Every network engineer has done this math by hand at least once. Take `0.0.0.0/0`, subtract `10.0.0.0/8`, and end up with a list of CIDR ranges that cover the remaining address space. It is tedious, error-prone, and completely automatable.

Privycs ships with a built-in subnet calculator at `/tools/subnet-calculator` that does exactly this -- for both IPv4 and IPv6, with live cloud provider IP feeds and ready-to-use output for WireGuard, OpenVPN, and platform-specific bypass scripts.

---

## The Core Concept: CIDR Exclusion Arithmetic

The calculator takes two inputs:

**Allowed IPs** -- your base networks. Default is `0.0.0.0/0, ::/0` (full tunnel, dual-stack). This is what you would normally put in your WireGuard `AllowedIPs` or OpenVPN push route.

**Excluded IPs** -- networks to carve out. These are the subnets whose traffic should bypass the VPN and go directly through the user's local internet connection.

The algorithm walks each excluded CIDR from its prefix length back up to the parent allowed network, flipping the sibling bit at each level. The result is a minimal set of CIDR ranges that cover everything in the allowed set minus everything in the excluded set.

For example, excluding `10.0.0.0/8` from `0.0.0.0/0` produces:

```
128.0.0.0/1, 64.0.0.0/2, 32.0.0.0/3, 16.0.0.0/4,
12.0.0.0/6, 11.0.0.0/8, 8.0.0.0/7, 0.0.0.0/5
```

Eight ranges that together cover every IPv4 address except `10.x.x.x`. The calculator does this in milliseconds, for any number of exclusions, across both IPv4 and IPv6 simultaneously.

---

## Preset Exclusion Lists

Nobody wants to look up IANA reserved ranges every time. The calculator ships with organized presets that append to your exclusion list with one click:

### IPv4 Presets

- **Private Networks (RFC 1918)**: `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` -- the classic split tunnel exclusion for keeping local network access while tunneled
- **All Local Networks**: adds loopback (`127.0.0.0/8`) and link-local (`169.254.0.0/16`) on top of RFC 1918
- **All Special-Use (IANA)**: a comprehensive 16-entry list covering every IANA-reserved IPv4 block -- documentation ranges, benchmarking, CGNAT, multicast, the full set

### IPv6 Presets

- **ULA**: `fc00::/7` -- the IPv6 equivalent of RFC 1918 private addresses
- **All Local Networks**: ULA plus link-local (`fe80::/10`), loopback (`::1/128`), and multicast (`ff00::/8`)
- **All Special-Use (IANA)**: 13 entries covering every reserved IPv6 block

### Dual-Stack Presets

Combined IPv4 + IPv6 versions of all the above, plus targeted presets for loopback-only, link-local-only, and multicast-only exclusions.

---

## Live Cloud Provider IP Feeds

This is where the calculator becomes genuinely useful for enterprise split tunneling. Instead of maintaining static IP lists that go stale, the calculator fetches current IP ranges directly from cloud providers through the Privycs API.

### Microsoft 365

Six granular options:

- **Authentication Only (Azure AD/Entra ID)** -- the minimum exclusion for M365 Conditional Access compliance. Microsoft requires that authentication traffic comes from the user's real IP, not the VPN exit. These 6 CIDRs make that work.
- **Core Services** -- Exchange, SharePoint, and Teams endpoints. 15 CIDRs.
- **Full M365** -- all Optimize and Allow category endpoints. 28 CIDRs. This is what Microsoft recommends for VPN split tunneling in their official documentation.
- **Teams Media** -- voice and video traffic only (UDP 3478-3481). 5 CIDRs. Exclude this when Teams call quality suffers through the VPN.
- **Exchange Online** -- 12 CIDRs for email traffic.
- **SharePoint Online** -- 6 CIDRs for document and site traffic.

### AWS

Fetches from Amazon's published `ip-ranges.json`. Filter by service:

- All AWS, EC2, S3, CloudFront, Lambda, Route 53, DynamoDB, Global Accelerator

Useful when your internal applications run on AWS and you want VPN users to reach them directly instead of hairpinning through the tunnel.

### Google

- **All Google Services** -- Google Workspace, YouTube, Cloud Platform, everything
- **GCP Only** -- just Google Cloud Platform compute ranges

### Other Providers

Each fetched with one click, no sub-filters needed:

- **Cloudflare** -- CDN and DNS ranges. Exclude when Cloudflare-fronted sites are slow through the tunnel.
- **GitHub** -- Git operations, Actions runners, Pages, Copilot. Exclude when `git push` is sluggish.
- **Zoom** -- video conferencing endpoints. Exclude for better call quality.
- **Netflix** -- Open Connect CDN ranges. Exclude for streaming without VPN overhead.
- **Fastly CDN** -- serves Disney+, HBO Max, Hulu, and others.
- **Akamai CDN** -- serves Disney+, HBO, and other major streaming platforms.
- **Apple** -- Apple TV+, iCloud, App Store endpoints.

Every fetch shows a count of returned CIDRs and a timestamp. The IPs are appended to your exclusion list, not replaced -- so you can stack multiple providers.

---

## Output Formats

After clicking "Calculate Subnets", the calculator produces three output formats simultaneously.

### WireGuard AllowedIPs

A comma-separated CIDR list, ready to paste into a WireGuard `.conf` file:

```
AllowedIPs = 1.0.0.0/8, 2.0.0.0/7, 4.0.0.0/6, ...
```

Shows a summary line with total subnet count, IPv4 count, and IPv6 count. One-click copy to clipboard.

### OpenVPN Push Routes

One `route` directive per line in OpenVPN server config format:

```
route 1.0.0.0 255.0.0.0
route 2.0.0.0 254.0.0.0
route 4.0.0.0 252.0.0.0
```

IPv4 only (OpenVPN uses `route-ipv6` with different syntax for IPv6). One-click copy.

### Network Details Table

A paginated table showing every resulting CIDR with its IP version badge and prefix length. Shows the first 20 entries with a note if there are more.

---

## VPN Bypass Scripts

When the calculator has exclusions defined, it generates ready-to-use scripts for three platforms. These implement the bypass at the OS routing table level rather than narrowing WireGuard's AllowedIPs. This approach is important for one specific reason:

**Microsoft 365 Conditional Access.** M365 checks that authentication requests come from the user's real public IP. If you narrow AllowedIPs to exclude M365 ranges, the WireGuard interface does not even see that traffic -- it goes out the default route. But if you keep AllowedIPs as `0.0.0.0/0` and add more-specific routes for the excluded ranges pointing at the real default gateway, the traffic still bypasses the tunnel (more-specific route wins) while the WireGuard interface remains a full tunnel. Some M365 Conditional Access policies work better with this approach.

### Linux (wg-quick PostUp/PostDown)

Generates a complete WireGuard `.conf` skeleton with `PostUp` and `PostDown` commands:

```ini
[Interface]
PrivateKey = YOUR_PRIVATE_KEY
Address = YOUR_VPN_IP
DNS = YOUR_DNS_SERVER

PostUp = ip route add 10.0.0.0/8 via $(ip route show default | grep -oP 'via \K[^ ]+') metric 10
PostUp = ip route add 172.16.0.0/12 via $(ip route show default | grep -oP 'via \K[^ ]+') metric 10

PostDown = ip route del 10.0.0.0/8 via $(ip route show default | grep -oP 'via \K[^ ]+') || true
PostDown = ip route del 172.16.0.0/12 via $(ip route show default | grep -oP 'via \K[^ ]+') || true

[Peer]
PublicKey = SERVER_PUBLIC_KEY
Endpoint = SERVER_ENDPOINT
AllowedIPs = 0.0.0.0/0, ::/0
```

The `PostUp` commands auto-detect the current default gateway and add routes with metric 10 (higher priority than the WireGuard default route). IPv6 exclusions use `ip -6 route add` with automatic gateway detection. The `PostDown` commands clean up on disconnect.

### Windows (Batch Scripts)

Two `.bat` files:

**add-routes.bat** (run as Administrator before connecting):
- Auto-detects the IPv4 default gateway via `route print 0.0.0.0`
- Auto-detects the IPv6 interface index via `netsh interface ipv6 show route`
- Adds routes: `route add 10.0.0.0 mask 255.0.0.0 %GATEWAY% metric 5`
- Adds IPv6 routes: `netsh interface ipv6 add route ...`

**remove-routes.bat** (run after disconnecting):
- Removes all added routes via `route delete` and `netsh interface ipv6 delete route`

### macOS (Shell Script)

A single `#!/bin/bash` script accepting `add` or `remove` as argument:

```bash
./bypass.sh add     # Add bypass routes before connecting
./bypass.sh remove  # Remove bypass routes after disconnecting
```

Auto-detects gateways via `route -n get default` (IPv4) and `route -n get -inet6 default` (IPv6). Uses `route add -net` / `route delete -net` for IPv4 and `route add -inet6` / `route delete -inet6` for IPv6.

All scripts include a statistics bar showing the total number of excluded networks and the IPv4/IPv6 breakdown.

---

## Dual-Stack by Default

There is no IPv4/IPv6 mode toggle. Both address families are handled simultaneously throughout the entire tool. Mix IPv4 and IPv6 CIDRs freely in both input fields. The calculation engine processes them independently -- IPv4 using 32-bit unsigned integer arithmetic, IPv6 using JavaScript BigInt for full 128-bit precision. Every output format handles both versions.

---

## Real-World Workflows

### Workflow 1: Microsoft 365 Split Tunnel

1. Leave Allowed IPs as `0.0.0.0/0, ::/0`
2. Click "M365 Core Services" preset under excluded IPs
3. Click "Fetch" on Microsoft 365 > Core Services for the latest IP ranges
4. Calculate
5. Copy WireGuard AllowedIPs result into your peer config

Time: 15 seconds. Accuracy: guaranteed current because the IPs were fetched live.

### Workflow 2: Privacy VPN With Local Network Access

1. Allowed IPs: `0.0.0.0/0, ::/0`
2. Click "Private Networks (RFC1918)" preset
3. Calculate
4. Copy result -- all internet traffic goes through VPN, all `10.x`, `172.16-31.x`, and `192.168.x` traffic stays local

### Workflow 3: Streaming Bypass

1. Allowed IPs: `0.0.0.0/0`
2. Fetch Netflix, Fastly, Akamai IPs (covers Netflix, Disney+, HBO, Hulu)
3. Calculate
4. Copy result -- streaming goes direct for best quality, everything else goes through VPN

### Workflow 4: Developer Environment

1. Allowed IPs: `0.0.0.0/0, ::/0`
2. Click "Private Networks" preset
3. Fetch AWS (for staging servers), GitHub (for git operations)
4. Calculate
5. Copy the Linux PostUp/PostDown script for the development machine

---

## Why Build This Into the VPN Platform?

Standalone subnet calculators exist. But they do not have:

- **Live cloud provider IP feeds** that stay current without manual updates
- **WireGuard and OpenVPN output formats** that are ready to paste
- **Platform-specific bypass scripts** that handle gateway detection
- **Microsoft 365 Conditional Access awareness** with the routing-table approach
- **Integration with the rest of the platform** -- the same tool that calculates the ranges can be used to configure the interfaces that use them

The subnet calculator is not a separate utility. It is part of the same workflow where you create interfaces, assign peers, and deploy configurations.

Your split tunnel configuration should be as easy to create as it is to think about: "everything except Microsoft 365 and local networks." Type that intent, click calculate, copy the result.

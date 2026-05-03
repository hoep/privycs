# Some Traffic Deserves to Skip the Tunnel: Per-Pool Split Tunnel in the Privycs Clients

Most days you want everything through the VPN. Browsers, email, app updates, the noisy Wi-Fi survey app you forgot was installed — all of it tunneled, all of it from the same exit IP. That is the default for a reason. It is the simplest mental model and the one with the fewest leak surfaces.

But the default is wrong about a few things, and most of us have learned to work around them.

You connect to a commercial VPN exit. You walk into your home network. Now your printer is unreachable because `192.168.1.50` doesn't go through the tunnel (correctly), but every DNS lookup for `printer.local` does, and the lookup fails because the VPN's resolver has never heard of your printer. You drop the VPN to print one document. You forget to bring it back up. Your traffic is now in the clear.

Or: you connect to a Mullvad exit in the Netherlands. Your bank's online banking page wakes up, sees a Dutch residential IP, decides this is suspicious, and locks the account until you call. You disconnect, log in, do your transfer, and forget the VPN.

Or: you are on a long-haul flight, the in-flight Wi-Fi captive portal is on `198.18.0.0/15` somewhere, and the VPN refuses to do its initial handshake because it cannot reach the captive portal page until you accept terms which you cannot accept until the VPN is up. You wait fifteen minutes for both ends to lose patience.

Each of these is a CIDR-shaped hole in the otherwise-correct full-tunnel default. Each of them has the same shape:

> *Tunnel everything **except** these specific IP ranges.*

That is split tunnel — specifically, **split tunnel by exclusion**. The Privycs Desktop and Android clients now ship a per-pool implementation that lets you carry a custom bypass list with each Connection Pool. This post is about why we picked this shape, how the algorithm works, and the small handful of edge cases that the design has to land carefully.

---

## Why per-pool, not global

There is an older feature on the Desktop side called **Routing Mode → Split**. It is a global setting. You enter a list of CIDRs, and only those go through the VPN; everything else routes direct. That is the **inverse** of split-tunnel-by-exclusion: it is split-tunnel-by-inclusion.

Both shapes have legitimate uses. Inclusion is right when you have a corporate VPN and you only want to route work subnets through it; exclusion is right when you have a privacy VPN and you mostly want everything through it but with some carve-outs. They do not compose well — running both at once gets you four-way confusion about which traffic ends up where.

We made the new feature per-pool because the user's pools tend to have different *intents*. A "European leisure browsing" pool might want a generous home-LAN exclusion so casting to the TV keeps working. A "torrent-only" pool wants none of the above; it wants every byte through the tunnel. A "work-from-anywhere" pool wants the corporate `10.20.0.0/16` direct because that lives on a parallel SSL VPN.

If split tunnel were one global rule, you would be re-editing it every time you switched intent. Per-pool means each pool encodes its own ruleset and the right ruleset auto-applies the moment you activate that pool.

This decision also matched a piece of architecture that was already settled: the Pool model lives client-side in `pools.json` and gets serialised to backups via the existing JSON path. Adding `splitTunnel: { bypassCidrs, excludePrivateNetworks }` cost us nothing — backup round-trip, JSON migration, UI persistence all came for free.

The Android client deliberately does **not** ship a global routing-mode equivalent. We considered it; we decided that one less concept to explain was better than parity for parity's sake. If you want the same bypass list across multiple Android pools, copy-paste it. If you want a global rule, the Desktop client is the place.

---

## What we did not build: domain-based routing

The first design draft was different. It used the gateway's existing domain-routing template system, where a template like `austria_egov` maps a list of domain patterns to a routing action. We considered exposing those templates to the client, having the client fetch the resolved IP set per template, and using THOSE IPs as the bypass list.

It looked elegant on paper. The user types nothing, picks a "Bypass Austrian Government Sites" toggle, and the client just does the right thing.

It died on contact with reality.

The fundamental issue: WireGuard, OpenVPN, and IPSec all route by **IP CIDR**, not by domain. A "bypass `*.gv.at`" preset has to be resolved to a list of IPs at some point — and that point can only be on a host that *is* the DNS resolver. The Privycs gateway can be that resolver, because every client query passes through it. A privacy-focused user using a third-party commercial VPN provider has no equivalent: the gateway is not in the DNS path, and trying to inject one would mean shipping a local DNS server inside the client to intercept queries before they reach the provider's resolver.

We ran the math on a local-DNS-server design. The complexity for what we got back was not worth it. There were too many edge cases — DNS-over-HTTPS apps that ignore the system resolver entirely, captive portals that need a particular DNS to authenticate, Android's own resolver caching behaviour, IPv6 fallback paths, the inability to invalidate caches when the bypass list changes — and the user-visible benefit was "type a Country instead of typing CIDRs". Not enough.

So we went with the simpler shape: pure user-typed CIDRs plus a "private networks" convenience toggle. No DNS, no domain resolution, no resolver gymnastics. The user knows their local LAN range; they type it. They know the public CIDR of their bank's website if they care; they look it up once and type it. Edge cases vanish because the only input is exactly what gets injected.

---

## The algorithm: subtract from the universe

The core operation is set subtraction on IP ranges. WireGuard's `AllowedIPs` line is a comma-separated list of CIDR ranges that defines which traffic enters the tunnel. The default for a full-tunnel config is `AllowedIPs = 0.0.0.0/0, ::/0` — IPv4 universe plus IPv6 universe, every possible address.

When the user enters a bypass list, the patcher computes the **complement**: `(0.0.0.0/0 ∪ ::/0) \ bypass`, then converts that complement back to a list of CIDRs that the WireGuard parser accepts.

This is the same algorithm `wg-quick` uses for its `exclude` syntax. There is nothing novel about it. The subtle parts are the IPv6 path and the "what if AllowedIPs is already not full-tunnel" case.

A worked example. Bypass `10.0.0.0/8`. The IPv4 universe is `0.0.0.0` to `255.255.255.255`. Subtracting `10.0.0.0` to `10.255.255.255` leaves two intervals:

- `0.0.0.0` to `9.255.255.255`
- `11.0.0.0` to `255.255.255.255`

Each interval has to be expressed as one or more aligned CIDRs. The first interval is

```
0.0.0.0/5
8.0.0.0/7
```

(0.0.0.0/5 covers 0.0.0.0 – 7.255.255.255; 8.0.0.0/7 covers 8.0.0.0 – 9.255.255.255.)

The second interval is

```
11.0.0.0/8
12.0.0.0/6
16.0.0.0/4
32.0.0.0/3
64.0.0.0/2
128.0.0.0/1
```

For an "exclude RFC1918 + IPv6 ULA" toggle, the same machinery runs against `[10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16, fc00::/7, fe80::/10]` and produces around 30 output CIDRs. WireGuard happily accepts the comma-separated list; the kernel routing table installs them all at tunnel up.

The implementation lives in two files: `data/CidrMath.kt` on Android (with `BigInteger` for the IPv6 path), and `desktop/cidr_math.go` on Desktop (with `*big.Int`). The two files are line-for-line equivalent algorithms, intentionally. If we ever extend the math (custom universes, intersection operations) the changes stay in lock-step.

---

## Per-protocol mechanics

Three protocols, three different mechanisms, all addressing the same goal of "make these CIDRs skip the tunnel".

### WireGuard: AllowedIPs complement

This is the one above. We rewrite the `AllowedIPs = ...` line as the complement-of-bypass. The original config might say

```ini
[Peer]
PublicKey = ...
AllowedIPs = 0.0.0.0/0, ::/0
Endpoint = nl-ams.example.com:51820
```

After the patch with bypass `[10.0.0.0/8]`, the effective config is

```ini
[Peer]
PublicKey = ...
AllowedIPs = 0.0.0.0/5, 8.0.0.0/7, 11.0.0.0/8, 12.0.0.0/6, 16.0.0.0/4, 32.0.0.0/3, 64.0.0.0/2, 128.0.0.0/1, ::/0
Endpoint = nl-ams.example.com:51820
```

The WireGuard parser treats this as authoritative — kernel installs only those routes via the tunnel; `10.0.0.0/8` is not in the list so it falls through to the default route via your local network.

If the original `AllowedIPs` is **not** full-tunnel (no `0.0.0.0/0` and no `::/0`), the patcher disables the bypass with a log warning. The config is already a custom split tunnel — overlaying our bypass on top of an already-narrowed list would produce unpredictable routing because the kernel would still pick the original most-specific matches. Better to do nothing and tell the user. (You usually only see this on enterprise WireGuard setups; commercial-provider configs are full-tunnel.)

### OpenVPN: route net_gateway directives

OpenVPN's config language has a different shape. The server normally pushes route directives via the management protocol; the client adds them to the routing table as the tunnel comes up. To bypass a CIDR we use the OpenVPN-specific `net_gateway` keyword, which means "use the local default gateway, NOT the VPN":

```
# bypass 10.0.0.0/8 via local gateway
route 10.0.0.0 255.0.0.0 net_gateway
# also drop any matching server-pushed route that would compete
pull-filter ignore "route 10.0.0.0"
```

These two lines together give us symmetric behaviour with the WireGuard path: the bypass CIDR routes via the local network, and the server cannot un-do it by pushing its own conflicting route.

For IPv6 the directive is `route-ipv6 fc00::/7 net_gateway_ipv6` and the pull-filter pattern adjusts accordingly.

We prepend these lines to the config rather than appending because OpenVPN's parser applies them in order, and `pull-filter` rules need to be in place before the server's pushed routes arrive.

### IPSec: not supported, here's why

IPSec is the protocol we wanted to support but couldn't in the strict sense. The reason is buried in the IKEv2 RFC: traffic selectors — the IP-range subset of the SA — are negotiated between client and server during `IKE_AUTH`. The client proposes ranges, the server narrows them down, and the resulting SA only encrypts traffic whose source/destination falls in the negotiated set.

The client *can* propose a narrower set — "I want to tunnel everything except `10.0.0.0/8`" expressed as a list of complement ranges. But there is no guarantee the server accepts the narrowing. Most commercial VPN providers configure their gateways with `local_ts = 0.0.0.0/0` and don't let the client narrow the SA at all; whatever you send, the negotiation lands at full-tunnel.

We tested this against a few commercial providers' IPSec offerings. Two narrowed correctly; the rest forced full-tunnel regardless. Inconsistent behaviour is worse than no behaviour — a feature that works on Mullvad and silently fails on ProtonVPN is a support nightmare. So the patcher logs a clear warning ("IPSec doesn't support client-side traffic-selector narrowing") and leaves IPSec pool members untouched. If your pool mixes WireGuard and IPSec members, the WG ones get the bypass and the IPSec ones get the original full-tunnel config.

---

## Examples that justify the feature

A few ways we actually use this in production.

**Keep your home LAN reachable.** Toggle "Exclude private networks". Now `192.168.1.50` (your printer), `10.0.0.10` (your NAS), and `fe80::cafe` (your IPv6 link-local Apple TV) are reachable while the VPN is up. The toggle bundles RFC1918, IPv4 link-local, IPv6 ULA, and IPv6 link-local — six CIDRs that you almost certainly want bypassed but would never type out by hand.

**Bypass a single geo-blocked site.** Your Austrian online banking page locks accounts logging in from a Mullvad Dutch exit. Add `83.215.0.0/16` (the bank's CIDR) to the bypass list for the Netherlands pool. Online banking now uses your home IP; everything else goes through Amsterdam.

**Bypass IPv6 to a specific service.** You have a video conferencing app that uses IPv6 directly to a known prefix. The VPN's IPv6 routing adds 30ms of jitter that ruins the audio. Bypass `2620:1ec::/36`. The conferencing traffic stays on IPv4 + your local IPv6; everything else (IPv4 web traffic) still tunnels.

**Combo: home LAN plus a public DNS.** Toggle "Exclude private networks" plus add `1.1.1.1`. Now LAN works, and Cloudflare DNS at 1.1.1.1 resolves direct so the VPN's DNS-leak-protection doesn't intercept it. Useful for testing whether the bypass actually works (`curl https://1.1.1.1/cdn-cgi/trace` shows your home IP, not the VPN exit).

**Captive portal.** A coffee shop's portal lives on `198.18.0.0/15`. Add it once to your "coffee shop" pool. The next time you connect there, the VPN handshake completes immediately because the captive portal page is reachable.

The bypass list is per-pool, so the same CIDR can be present in some pools and absent in others. The "torrent-only" pool stays at zero bypasses; the "browsing" pool has the LAN + bank exception; the "work" pool has the corporate-direct subnet. Activating the right pool activates the right ruleset, automatically.

---

## Edge cases the design had to land

A few corners that took disproportionate thought.

### Pre-warm interaction

The Desktop client's pool feature pre-writes the next-rotation `.conf` 60 seconds ahead of the actual rotation tick to make rotation feel instantaneous. With split tunnel active, that pre-write would not include the bypass patch — adopting it at rotation time would leak full-tunnel routes for the bypass CIDRs.

The fix: when split tunnel is active, the client bypasses (sorry) the pre-warm shortcut and writes the patched config at rotation time. Cost: about one second of additional rotation latency. For the few-minutes-rotation cadence typical of a commercial-provider pool, that is the right trade.

### Rotation preserves the bypass

When a Round-Robin pool rotates from member-A to member-B, the bypass is re-applied to member-B's config. The setting lives on the Pool, not the Member. We considered making it per-member at one point — for the case where some members are "trusted" and others aren't — and decided that was a level of granularity nobody actually asked for.

### Backup round-trip

The `splitTunnel` field is part of `Pool` which is part of `PoolFile` which is part of the v3 backup format. Existing v2 backups (Android) deserialise with a default-disabled split-tunnel — backwards-compatible, no migration needed. If you backup a pool with split tunnel on Android v0.9.11.55 and restore it on Desktop, the Desktop reads the same JSON shape directly into the Go struct. The two platforms agree byte-for-byte on the on-disk format.

### The "AllowedIPs is already narrow" detection

Some enterprise WireGuard configs are intentionally narrow — `AllowedIPs = 10.0.0.0/8, 172.16.0.0/12` for a corporate VPN. If a user accidentally enables the bypass feature on such a config, layering RFC1918 bypass over an already-RFC1918-narrowed AllowedIPs would produce a degenerate result (probably empty AllowedIPs).

The patcher checks for this: if neither `0.0.0.0/0` nor `::/0` is in the original AllowedIPs, the bypass is skipped with a log warning. Most users will never see this warning; the few who do will be users running enterprise WG configs through the pool feature, who likely have the right opinions on what to do about it.

---

## How to test it on yourself

Set up a pool with one of your existing WireGuard configs. Activate it, connect, run `curl https://1.1.1.1/cdn-cgi/trace` — `ip=` shows the VPN exit IP. Open the pool's edit sheet, add `1.1.1.1` to the bypass list, save. The pool stays connected; if it is Round-Robin it'll re-apply the patch on the next rotation; otherwise re-trigger the connect. Now `curl https://1.1.1.1/cdn-cgi/trace` shows your home IP, while `curl https://example.com/cdn-cgi/trace` still shows the VPN exit. The split is working when the two outputs differ.

Repeat with `curl -6` against an IPv6-only test endpoint to verify the IPv6 path. Toggle "Exclude private networks" and try pinging your local printer — that traffic is direct now.

If something doesn't bypass when it should, check the logs for the "split tunnel skipped" line — the patcher tells you why. Most often it is "no full-tunnel coverage" (your config doesn't include `0.0.0.0/0`) or "IPSec member" (we don't patch IPSec).

---

## What it adds up to

Per-pool split tunnel is a small feature in lines of code — about 1200, including the IPv4+IPv6 CIDR math, the per-protocol patchers, the UI in two clients, and the validation logic. It is a proportional feature in user value: it makes the rough edges of a full-tunnel VPN go away for the four or five cases that actually come up in normal life.

The choice to keep it per-pool instead of global, and to keep it CIDR-based instead of domain-based, was driven by the same principle: each piece of complexity has to earn its place. A global setting would have made the "different pools, different intents" workflow worse. Domain-based routing would have meant shipping a DNS resolver. The simplest version that solves the actual problem turns out to be: a string list, two clients, one set-subtraction algorithm.

The clients are in the v0.9.11.55 release. The setting is under each pool's edit sheet on Desktop and Android.

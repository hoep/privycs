# Android VPN Client

[Back to Index](README.md) | [Desktop Client](desktop-client.md) | [Connect Client](connect-guide.md)

The Privycs VPN Android Client is a native Android app (Kotlin + Jetpack Compose) that connects your mobile device to your Privycs VPN infrastructure. It supports **WireGuard**, **OpenVPN**, and **IPSec/IKEv2** protocols (with optional **post-quantum** RFC 8784 PPK on IPSec) in a single app, with a home-screen widget, Quick Settings Tile, Connect-on-Demand rules, per-network rules with BSSID-trust, a tunnel-health monitor with auto-recovery and multi-protocol failover, a real Kill Switch, Per-App VPN selection, QR code import, and encrypted local backup.

---

## What is the Android Client?

The Android Client replaces the need to install three separate VPN apps (WireGuard, OpenVPN Connect, strongSwan) with a single native app that:

- Manages multiple VPN connections from one place
- Switches between WireGuard / OpenVPN / IPSec without reinstalling apps
- Auto-connects based on WiFi SSID, mobile data, or per-network rules with BSSID-trust
- Monitors tunnel health and auto-recovers / fails over to a different protocol when the tunnel goes silent
- Blocks traffic with a sinkhole Kill Switch if the tunnel drops unexpectedly
- Lets you route only selected apps through the VPN (or exclude specific apps)
- Imports configs via QR code, config file, or paste-from-clipboard
- Runs as a home-screen widget with live traffic statistics
- Backs up all connections and settings encrypted on-device, including per-network rules

Minimum: Android 8.0 (API 26). Tested on Android 10+ devices. Compatible with Android 14.

---

## Installation

### APK Download

1. Visit the **Downloads** page on your Privycs gateway
2. Download **privycs-vpn-release.apk** (ARMv8, ARMv7, x86_64 combined APK)
3. On your Android device, enable **Install unknown apps** for your browser in *Settings → Apps → Special access*
4. Open the APK with your file manager and tap **Install**
5. Grant the VPN permission when prompted on the first connect

The APK is signed with the Privycs release keystore. The SHA-256 fingerprint is published on the downloads page so you can verify the signature with `apksigner verify --print-certs`.

### Direct from GitHub Releases

Each tagged release (`v0.9.X.Y`) also publishes the signed APK as a GitHub Actions artifact under *Actions → Android Release → [tag]*. Download the artifact ZIP, extract, and install the APK.

### Google Play Store

Not yet available. Play Store listing is planned but requires resolving OpenVPN's GPL-2 compatibility with Play Console terms. Watch the releases page for announcements.

---

## Getting Started

### Step 1: Create Your First Connection

On first launch, the **Connect** screen shows a large empty circle and "No connection yet". Tap the **+** button in the top-right corner of the **Configs** screen to add a connection.

Three import methods are available:

| Method | Use When |
|--------|----------|
| **Import file** (`.conf` / `.ovpn` / `.sswan`) | You downloaded a config from your gateway |
| **Scan QR code** | Your gateway generated a QR code for WireGuard |
| **Paste config text** | You have the config content in your clipboard |

The app auto-detects the protocol from the file extension or content. Enter a connection name (e.g. "Home VPN", "Office VPN") and save.

### Step 2: Grant VPN Permission

On the first connect tap, Android shows a system dialog: *"Privycs VPN wants to set up a VPN connection that allows it to monitor network traffic..."* — tap **OK**. This is a one-time per-install grant.

### Step 3: Connect

1. From the **Connect** screen, tap the large circle button
2. The button turns teal and shows "Connected" with an uptime clock (HH:MM:SS)
3. Download / upload cards show cumulative transfer and live speed with sparkline history
4. VPN IP and server endpoint appear at the bottom

### Step 4: Switch Protocols

If your connection has multiple protocol configs, three protocol pills appear below the uptime: **WireGuard**, **IPSec**, **OpenVPN**. Tap a pill to switch — the app disconnects and reconnects using the selected protocol. The active pill is tinted.

---

## Features

### Multi-Protocol VPN

Each connection can have multiple protocol configurations side-by-side. Upload a `.conf` file for WireGuard and a `.sswan` for IPSec under the same connection name — the app remembers both and lets you switch between them without reconfiguring.

| Protocol | Library | Kernel / Userspace |
|----------|---------|--------------------|
| WireGuard | wireguard-android (GoBackend) | Userspace (no root) |
| OpenVPN | ics-openvpn (vendored, v0.7.64) | Userspace + VpnService |
| IPSec / IKEv2 | strongSwan libcharon (JNI) | Userspace charon daemon |

All three protocols run without root access, sharing a single `VpnService` slot. Only one protocol is active at a time per connection.

#### Post-Quantum IPSec (RFC 8784 PPK)

When the gateway has post-quantum mode enabled (`interface.pq_safe = true`) on an IPSec config, the resulting `.sswan` profile carries an additional **Post-quantum Pre-shared Key (PPK)** alongside the regular IKEv2 credentials. The Android client unpacks it transparently and passes it to strongSwan via `VpnProfile.setPPKId()` / `setPPKPsk()`, hardening the IKE_AUTH exchange against future cryptanalytic attacks on D-H / ECDH key agreement.

| What you see | When |
|---|---|
| Nothing different in the UI | Always — PPK is a wire-protocol detail, not a user choice |
| `pq_safe=true` in the imported `.sswan` JSON | The gateway emitted post-quantum material |
| The same connection rotates PPK cleanly | When the gateway issues a new PPK (via re-import or pool rotation), the existing strongSwan profile is updated in-place rather than recreated |

PPK applies only to IPSec/IKEv2; WireGuard's own pre-shared-key field already serves a similar purpose, and OpenVPN does not currently support PPK.

#### Multi-Protocol Failover

When a connection has multiple protocol configs (e.g. one WireGuard `.conf` and one IPSec `.sswan` under the same connection name), Tunnel-Health-driven recovery rotates to the next protocol if the current one repeatedly fails. See **Tunnel Health & Auto-Recovery** below for full rotation semantics.

This means a single connection acts as its own redundancy: if your network blocks UDP (some carriers do), WireGuard's handshake will time out and the recovery loop falls back to IPSec or OpenVPN — without you re-tapping anything.

### Connect-on-Demand

Connect-on-Demand (COD) automatically brings the VPN up or down based on network conditions. Configure under **Settings → Connect on Demand**.

**Trigger types:**
- **WiFi only** — connect when on WiFi, disconnect on mobile
- **Mobile only** — connect on mobile data, disconnect on WiFi
- **WiFi & Mobile** (default) — connect whenever any network is available

**SSID filtering** (available when WiFi is part of the trigger):
- **All SSIDs** — connect on any WiFi
- **Only these** — connect only when on listed SSIDs (allow-list)
- **Except these** — connect on all WiFi except listed SSIDs (deny-list)

The app evaluates rules on every network change (WiFi switch, mobile handoff, airplane mode) and automatically connects or disconnects to match. Network detection uses a **VPN-aware callback** (`NET_CAPABILITY_NOT_VPN`) so that handoffs *under an active tunnel* (e.g. WiFi → mobile while the tunnel is up) are still seen and acted on — historically the underlying network was masked by the VPN's own callback and rules went stale until the next manual reconnect.

> **Note:** SSID filtering requires the *Precise Location* permission on Android 10+ (Google's privacy policy ties WiFi SSID visibility to location). The app prompts for this permission only if you select "Only these" or "Except these" modes.

#### Foreground Keepalive (opt-in)

When the screen is off, Android's Doze mode aggressively suspends app processes. If Connect-on-Demand needs to react *during* deep sleep — not just at the next wake-up — toggle **Settings → Connect on Demand → Keep monitor alive** on. This pins a **persistent low-priority foreground notification** that holds the VPN service alive across Doze, so the network callback continues firing and your COD rules apply within seconds of a network change.

Trade-off: a small permanent battery cost (typically <1% per day on most devices) in exchange for instant on-demand reaction in standby. Off by default; turn on only when you need it.

On aggressive OEM Android skins (Samsung One UI, Xiaomi MIUI, Huawei EMUI, Oppo, Vivo) the system's task-killer may still terminate the foreground service when you swipe the app away from Recent Apps. Privycs declares `android:stopWithTask="false"` and additionally schedules a Doze-aware self-restart alarm (`AlarmManager.setExactAndAllowWhileIdle`, ~5 s after task removal) so the monitor comes back even when the OEM kills it. For maximum reliability, also whitelist Privycs in **Settings → Battery → Battery optimization → Privycs VPN → Don't optimize** (and on Xiaomi/MIUI: enable Auto-start in the Security app).

### Kill Switch

A real Kill Switch that blocks ALL network traffic if the VPN tunnel drops unexpectedly. Configure under **Settings → Kill Switch**.

**State machine:**
- **IDLE** — disabled, or no successful connect yet this session
- **ARMED** — user has successfully connected; a sinkhole is ready to engage
- **SINKHOLE** — the tunnel dropped unexpectedly; a block-all `VpnService` fd now blackholes all non-app traffic

**How it works:** On a detected tunnel drop (via Android's `NetworkCallback` with `NET_CAPABILITY_NOT_VPN` filter), the app establishes a second `VpnService.Builder` tun fd that captures `0.0.0.0/0` + `::/0` but never reads packets — effectively a traffic blackhole. Our own package is added to the disallow-list so the Retry Connect notification works. The Connect screen circle turns red with a shield-bad icon; the widget does the same.

**Release conditions:**
- User taps **Retry Connect** → fresh tunnel replaces the sinkhole
- User disables the Kill Switch toggle → sinkhole closes immediately
- User manually disconnects → state returns to IDLE

### Tunnel Health & Auto-Recovery

A passive monitor watches a connected tunnel for silent-failure conditions — a tunnel that's marked "up" by the OS but no longer carries packets. Configure under **Settings → Tunnel Health**.

**Health states (visible as a pill on the Connect screen and Settings):**
- 🟢 **Healthy** — packets flowing in both directions
- 🟡 **Degraded** — handshake stale, RTT spiking, or one-way traffic only
- 🔴 **Dead** — no successful keepalive ack for the configured timeout

**Detection mechanics:**

| Mode | What's checked | When |
|---|---|---|
| **Off** | Nothing — pre-v0.9.12.0 behaviour | Tunnel-health pill hidden |
| **Auto** (default) | WireGuard handshake age, IPSec SA-INSTALLED, OpenVPN bytes-counter delta | Every 30 s while connected |
| **Active** (Auto + reachability) | Auto checks plus a tiny ICMP/UDP probe to a configurable target host | Every 30 s |

In **Active** mode, set **Tunnel Health Target** to a small reliable host that's reachable through the tunnel but unlikely to false-alarm — `1.1.1.1`, `9.9.9.9`, or your gateway's own LAN side all work well. The probe is a single packet every 30 s.

**Auto-recovery actions** (when the state stays `Dead` for 60 s, configurable):
- **Reconnect same protocol** — tear down and re-establish the same tunnel
- **Multi-protocol failover** (when the connection has more than one protocol config) — try the next protocol on the same connection (e.g. WireGuard dies → switch to IPSec → switch to OpenVPN). The active protocol is rotated each recovery attempt; if all configured protocols fail, the cycle pauses for 5 minutes before retrying.

The monitor is process-singleton: it runs only while a tunnel is connected (started in `VpnServiceManager.connect`, stopped on disconnect or process kill). It does NOT contribute to battery use when no tunnel is up.

> **Why this exists.** Stock Android shows a tunnel as "connected" as long as the `VpnService` fd exists, regardless of whether packets actually traverse it. A captive-portal page-grabber, a midstream MTU-blackhole, or a server crash can leave the tunnel "up" while every packet drops. v0.9.12.0 added Phase-1 detection; v0.9.14.45 wired auto-recovery for single connections; v0.9.14.66 added multi-protocol failover.

### Per-Network Rules (BSSID-trust)

Configure under **Settings → Network Rules**. Goes beyond Connect-on-Demand's coarse SSID allow/deny lists by letting you encode *per-network actions*: VPN-on, VPN-off, choose-this-connection, choose-this-pool, all keyed by network identity.

**Rule key types:**
- **SSID match** — by WiFi network name (case-sensitive)
- **BSSID match** — by access-point MAC address (defends against rogue/evil-twin SSID spoofing — same name, different AP)
- **Mobile match** — by mobile-data carrier or "any mobile network"

**Rule actions:**
- **Disconnect VPN here** — stop the tunnel on this network (e.g. trusted home WiFi)
- **Connect VPN here** — start the tunnel on this network (e.g. coffee-shop WiFi)
- **Use connection X** — switch to a specific saved connection on this network
- **Use pool Y** — switch to a specific pool on this network

Rules evaluate top-down on every network change; the first match wins. Connect-on-Demand still acts as the default fallback when no per-network rule applies. To capture the BSSID of the network you're currently on, tap the **(+) From current network** button — the app reads SSID + BSSID and pre-fills a new rule.

**Backup-aware.** Per-network rules ship in encrypted backup schema **v4** (introduced v0.9.14.0), so your rule set survives a device migration. Older v3 backups still restore cleanly with an empty rules set.

> **Privacy note.** BSSID-match shows up to the user's awareness only — Privycs does not transmit any SSID or BSSID off-device. The BSSID list lives in the same app-private storage as your connection configs.

**Resilience:** Three independent defense layers protect against edge cases:
- On service recreate (START_STICKY restart), sinkhole is re-established synchronously before anything else runs
- A 3-second poll-loop watchdog catches any "state=SINKHOLE but fd=null" condition
- On a new non-VPN network appearing (e.g. airplane-mode-off → WiFi returns), the sinkhole fd is refreshed to reassert its routes against the newly-shuffled kernel route table

### IPv6 Leak Killswitch

**Always-on, no setting.** Leaving IPv6 leakable through a v4-only tunnel is a critical security bug, not a user preference. On v0.9.14.96 and later, every connect injects an IPv6 sink into the tunnel config so that if the tunnel itself is IPv4-only, your dual-stack device's IPv6 traffic gets blackholed at the tun fd instead of leaking out the native IPv6 default route to its physical interface.

| Protocol | Mechanism |
|---|---|
| **WireGuard** | `::/0` appended to `[Peer].AllowedIPs`. The library installs an IPv6 default route to our tun. The peer has no v6 endpoint → packets dropped at write. |
| **OpenVPN** | `route-ipv6 ::/0` + `redirect-gateway ipv6 def1 bypass-dhcp` appended. ics-openvpn parses both directives and routes all v6 to the tun. |
| **IPSec** | `::/0` injected into the `.sswan` `remote_ts` traffic-selector list — best-effort. strongSwan negotiates traffic selectors with the gateway during IKE_AUTH, and a v4-only server may narrow the selector back to IPv4 only. **In that case** the post-connect detector catches it and shows a banner: *"IPv6 traffic may bypass the VPN — server didn't accept IPv6 traffic-selector. Switch to WireGuard for full v6 protection."* |

The injection is **idempotent** — configs that already cover `::/0` (e.g. dual-stack tunnels with explicit `AllowedIPs = 0.0.0.0/0, ::/0`) pass through unchanged. The auto-skip avoids over-rewriting when there's nothing to fix.

> **Why this matters.** A typical home network has IPv6 from the ISP. If your VPN provider has a v4-only profile (common for older configurations or budget tiers), without this killswitch your AAAA-resolved DNS lookups (Google, Cloudflare, Facebook, etc.) would resolve to v6 addresses and your traffic would exit via your home ISP's v6 — completely outside the VPN. Server-side enforcement is impossible because the leak happens client-side before any packet reaches the gateway.

### Per-App VPN

Route only specific apps through the VPN (Include-only), or exclude specific apps from the VPN (Exclude-selected). Configure under **Settings → Per-App VPN**.

| Mode | Behaviour |
|------|-----------|
| **Exclude Selected** | Selected apps bypass the VPN and use the direct network. All other apps go through the VPN. |
| **Include Only** | Only selected apps use the VPN. All other apps bypass. |

The app automatically includes its own package (`com.privycs.vpn`) in the Include-list so the VPN client's handshake traffic reaches the server even when only one other app is selected.

The picker shows **all installed apps that use the network**, including system apps like **Android Auto** (`com.google.android.projection.gearhead`), Google Maps, Play Store, and other Google-shipped apps that hold `INTERNET` permission. Earlier builds filtered system apps out and Android Auto was missing from the list — fixed in v0.9.14.75. To find a specific app fast, type its name (or its package) into the picker's search field.

Per-App VPN works across all three protocols: WireGuard, OpenVPN, and IPSec. For WireGuard, the selections are injected into the config as `IncludedApplications` / `ExcludedApplications` lines in the `[Interface]` section. For OpenVPN, it sets `mAllowedAppsVpn` on the profile. For IPSec, `VpnProfile.setSelectedApps()` on strongSwan's profile.

> Android 7+ requirement: Per-App VPN uses Android's `VpnService.Builder.addAllowedApplication` / `addDisallowedApplication`, which requires Android 7.0 (API 24) or higher. All Android 8+ devices are supported.

### DNS Override

Override the DNS resolvers used while the VPN is connected. Set under **Settings → DNS Override** as a comma- or space-separated list of IPs (e.g. `1.1.1.1, 9.9.9.9`), or pick one of the built-in **brand-coloured presets** (Cloudflare, Quad9, NextDNS, AdGuard, Google) from the dropdown next to the field. Presets fill the IP field with their public IPv4 + IPv6 endpoints in one tap. Empty value means the VPN config's own DNS line wins.

**Where DNS Override applies.** The setting exists at three levels of granularity, and each level overrides the level above it:

| Level | Where to set | Applies to |
|---|---|---|
| **Global** | Settings → DNS Override | Every connection and pool that doesn't have its own override |
| **Per-Pool** | Pool edit sheet → DNS Override | Every member of that pool, persists across rotation |
| **Per-Single-Connection** | Connection edit sheet → DNS Override | Just that one single connection |

The **Test** button next to the DNS Override field probes the entered resolver(s) over the active tunnel and reports `OK` / `timeout` / `unreachable` per server — useful for catching typos or filtered carriers before you connect to something that depends on it.

A small **Private DNS hint** banner appears if Android's *Private DNS* setting (Settings → Network → Private DNS) is set to a host other than "Off" or "Automatic" — Private DNS bypasses the VPN's DNS server in some Android versions, so your override may not take effect until you turn it off.

When configured, the override replaces both:

- the `DNS = ...` line a WireGuard config carries
- the DNS server an OpenVPN gateway pushes via `dhcp-option DNS`
- the DNS server in an IPSec strongSwan profile (`.sswan` `dns-servers` field)

**Why use it:** route lookups via your preferred resolver (e.g. NextDNS, AdGuard DNS, Quad9, your own Pi-hole), regardless of what the VPN provider configured. Useful for blocking ads/trackers at the resolver, enforcing DNSSEC, or preventing DNS leaks to the provider's logger.

**Per-protocol mechanics on Android:**

| Protocol | Implementation |
|----------|----------------|
| **WireGuard** | Config text patch before the GoBackend parser sees it: existing `DNS = ...` line in `[Interface]` is replaced; if absent, a new line is inserted. The patched config drives `VpnService.Builder.addDnsServer()` via the upstream config-parser code path. |
| **OpenVPN** | Config text patch: `pull-filter ignore "dhcp-option DNS"` plus one `dhcp-option DNS <ip>` directive per override server are prepended. ics-openvpn's parser recognises both directives and sets `mDns1` / `mDns2` on the profile from the override instead of the server's pushed value. |
| **IPSec/IKEv2** | strongSwan path: `IpSecTunnel.connect()` accepts an optional `dnsOverrideServers` parameter, populated from Settings, and forwards it to `VpnProfile.setDnsServers()`. The CharonVpnService propagates it through to the kernel via `VpnService.Builder.addDnsServer()` instead of the `.sswan` profile's value. |

The override applies uniformly across single connections AND pool members. Switching pool members during rotation does NOT reset the DNS override — the same override applies to whichever member is currently active.

**Verifying the override is in effect:** run a DNS lookup app (e.g. `Termux` with `nslookup something.com`, or any DNS test app from the Play Store) while connected. The reported DNS-server should match your override IP. If it shows the VPN provider's IP instead, the override field is empty (check Settings → DNS Override).

**No-op edge case:** if your VPN config has no `DNS = ...` line (WireGuard) and the server pushes no DNS (OpenVPN), the override is what you get — no fallback to system DNS. Set the override explicitly OR add a `DNS = ...` line to the imported config to cover both paths.

**Cross-platform parity:** the same Settings field exists on the Desktop Client. Linux desktop also supports IPSec DNS override (via privileged helper rewriting `/etc/resolv.conf`); macOS and Windows desktop IPSec do NOT — the OS NetworkExtension / `rasdial` paths there don't expose per-tunnel DNS APIs. Android has the cleanest implementation because `VpnService.Builder.addDnsServer()` is the canonical API for all three protocols.

### Connection Pools

A Connection Pool is a collection of VPN configs (members) the app rotates between by policy. Instead of "I'm connected to *server-fr-3*", you say "I'm connected to *Europe Pool*" and the app picks — and re-picks on a schedule — the actual server.

**Why use a Pool**

- **Privacy.** Rotate exit IPs so a single observable session stays correlatable for only a fraction of your VPN time.
- **Geo-availability.** Hold dozens to hundreds of countries in one configuration; the app selects per-policy without you re-importing.
- **Reliability.** If a member fails to come up, the app auto-tries the next one in the pool — no user intervention needed.

#### Pool Policies

| Policy | Behaviour | Use When |
|--------|-----------|----------|
| **Geo-Nearest** | Picks a member in your country first; falls back to the same continent; finally falls back to any. | You want lowest latency and minimal geo-routing surprises. |
| **Round-Robin** | Cycles through members deterministically with a per-region cursor that prevents the same exit IP being picked twice within N rotations. | You want privacy via rotation; rotation interval configurable (default 30 min). |
| **Random** | Uniform random pick on every connect / rotation. | You want variety and don't care about deterministic rotation order. |

User-country detection for Geo-Nearest works without any backend: the app probes its public IP via three plain-HTTPS endpoints (Cloudflare trace, ipify, ifconfig.me), then looks up the country in a bundled MMDB database (db-ip.com's CC BY 4.0 dataset, ~8 MB, refreshed monthly per release). No DNS over external resolvers, no telemetry.

#### Importing a Pool

From the **Configs** screen, tap the **+** button and choose **Add Pool**. The wizard walks you through three steps:

1. **Pick files.** Either a ZIP archive containing many `.conf` / `.ovpn` / `.sswan` configs (most common — your VPN provider distributes one), or pick individual files. ZIP entries are extracted in-memory; large archives are decoded incrementally so a 600-member archive does not need 600 × file-size of free RAM.
2. **Pool settings.** Name the pool, choose policy, and (for Round-Robin) set rotation interval. Defaults: Geo-Nearest, 30 min for Round-Robin.
3. **Import progress.** The wizard shows live progress through Extracting → Parsing → Resolving Locations → Done. Country resolution runs in parallel (8 concurrent DNS lookups) using each member's hostname or filename as a hint.

A soft warning appears for pools with more than 200 members ("imports may be slow on older devices"). There is no hard cap; pools with 600+ members import in ~30-60 seconds on a recent mid-range Android phone.

#### Connecting to a Pool

Two entry points:

- **Connect screen dropdown.** When at least one connection or pool exists, tap the connection name below the Connect button to open a picker that lists single Connections (top section) and Pools (bottom section, divided by a horizontal line). Tap a pool entry to set it active and start connecting.
- **Pool Detail screen.** Tap a pool in the Configs screen to open its detail view, then tap **Use this pool**.

Either path tears down any current tunnel, picks a member according to the pool's policy, and brings up that member's tunnel. The pool indicator card appears above the Connect button showing pool name, active member with country flag, and (for Round-Robin) a countdown to the next rotation.

#### Round-Robin Rotation

Round-Robin pools schedule rotations via `AlarmManager.setExactAndAllowWhileIdle`, the right Doze-aware primitive on Android. Two alarms fire per cycle:

1. **Pre-warm** — 60 s before rotation, the app picks the next member and runs a DNS-only probe. If the probe fails, another candidate is tried (up to 3 attempts). The successful pick is cached for the actual rotation tick.
2. **Rotate** — the actual disconnect-and-reconnect happens here. Re-uses the pre-warmed pick for instant rotation; falls back to a fresh policy pick if pre-warm produced no usable candidate.

**Battery-saver behaviour.** When Android's battery saver is on, rotation interval is automatically doubled (e.g. 5 min → 10 min). The Connect screen shows a small badge so you can tell the rotation is throttled. When battery saver toggles off, the next rotation re-arms at the full interval.

**Doze deep-sleep.** `setExactAndAllowWhileIdle` fires even in Doze, but with system-imposed minimum spacing (~9 min between fires per app). Round-Robin intervals shorter than 9 min may drift in deep sleep; the app's countdown UI reflects the actual scheduled time so you can tell when this is happening.

#### Pool Detail Screen

Tap a pool to see:

- **Pool summary** — name, policy, member count, region restrictions if any.
- **Coverage breakdown** — number of servers and unique countries per region.
- **Active member** + **pending member** (next pick if pre-warmed) badges.
- **Member list** with monospace IDs, country/region per member, an inline warning icon for currently-unreachable members.
- **Reset (N)** button — visible if the pool has unreachable members; one tap clears all flags so the next rotation tries every member afresh.
- **Use this pool** — set as active and connect.
- **Delete pool** — confirmation dialog; cancels rotation alarms if the deleted pool was active.
- **Settings (gear icon, top-right)** — opens an edit sheet to rename the pool, change policy, or change rotation interval. Edits are reflected immediately in the registry; if the pool was actively rotating, the next rotation uses the new interval.

#### Reliability Behaviour You Should Know About

- **Failed members are temporarily skipped.** When a member fails to come up (handshake timeout, DNS failure), the app marks it unreachable for 30 minutes and tries the next candidate. The flag clears automatically after the TTL — no manual intervention needed.
- **Recently-flapping members are deprioritised.** A member that failed in the last 5 minutes is temporarily moved to the back of the picker, even after its unreachable flag was cleared. This avoids repeatedly banging on a borderline server.
- **All-unreachable detection is offline-aware.** If every member is marked unreachable AND the device has no underlying internet (airplane mode, captive portal, dead WiFi), the app keeps the marks instead of resetting them — preventing the pool from churning through 30-min reset cycles during a global outage.
- **Kill Switch + Pool.** When the Kill Switch sinkhole is engaged, pool rotation is paused. Re-enabling the Kill Switch lets the next rotation tick (or a manual reconnect) resume — members are not falsely marked unreachable while KS is blocking them.
- **Manual disconnect cancels rotation.** Tapping disconnect on a pool tears down the tunnel AND cancels the rotation schedule. Tapping the pool again (in the dropdown or Pool Detail) re-arms it.
- **Crash recovery.** Active member, pending member, slot, and per-region cursors are persisted synchronously on every change so a process kill mid-rotation never leaves the UI showing one member while the disk says another.

#### Pool vs Single Connection — When to Use Which

| Use a Pool when… | Use a single Connection when… |
|------------------|-------------------------------|
| Your provider gives you many configs (e.g. a country bundle) | You only have one config |
| You want privacy via IP rotation | You want a stable, predictable IP |
| You want auto-failover if a server is down | You always want the same exit (e.g. Per-App VPN with a specific app whitelisted) |
| You want geo-routing without manual server picking | You're connecting to a personal home VPN gateway |

Both modes coexist: you can have several single connections AND multiple pools registered at the same time. The Connect-screen dropdown lets you switch between them.

### Per-Pool Split Tunnel (Bypass)

Each pool can carry a **bypass-CIDR list** that excludes specific IP ranges from the tunnel for the duration of any pool member's connection. Open the pool from the **Configs** tab → tap the pencil icon on the pool card → find the **Split tunnel (bypass)** section in the bottom sheet.

Two inputs:

- **Exclude private networks** checkbox — adds the standard private-network CIDRs in one tap: RFC1918 (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`), IPv4 link-local (`169.254.0.0/16`), IPv6 ULA (`fc00::/7`), and IPv6 link-local (`fe80::/10`).
- **Custom bypass CIDRs** textarea — one CIDR per line, IPv4 and IPv6 mixed freely. Plain IPs accepted as `/32` (v4) or `/128` (v6). The supporting text below counts valid lines and lists invalid ones with a sample.

**Per-protocol mechanics on Android:**

| Protocol | Implementation |
|----------|----------------|
| **WireGuard** | `AllowedIPs` is rewritten as the COMPLEMENT of the bypass set against the original AllowedIPs. The patched config drives `VpnService.Builder.addRoute()` via the upstream config-parser code path. If the original AllowedIPs is NOT full-tunnel (no `0.0.0.0/0` and no `::/0`), the bypass is disabled with a log warning so already-narrowed routes aren't unpredictably re-layered. |
| **OpenVPN** | `route X.X.X.X mask Y.Y.Y.Y net_gateway` and `route-ipv6 X::/n net_gateway_ipv6` directives prepended to the config. Plus `pull-filter ignore "route X"` lines drop matching server-pushed routes. ics-openvpn's parser recognises both directives. |
| **IPSec/IKEv2** | Not supported. IPSec traffic selectors require server-side cooperation that no commercial VPN provider exposes per-tunnel. The injector logs a warning and leaves IPSec pool members untouched. |

**Examples:**

| Use case | Bypass CIDRs to enter | Effect |
|---|---|---|
| Keep your home LAN reachable while connected | check "Exclude private networks" | All RFC1918 + IPv6 ULA traffic routes via your local network instead of the VPN. Cast to your TV, reach your `192.168.x.x` router admin page, share files with `10.0.x.x` NAS. |
| Bypass one specific service | `203.0.113.42` *(plain IP, becomes /32)* | DNS lookups to that IP still go through the VPN; the actual packets to it skip the tunnel. Useful when an app's backend geo-blocks your exit IP. |
| Keep work VPN subnets direct | `10.10.0.0/16`<br>`172.20.0.0/12` | Both ranges bypass the tunnel; the rest of `10/8` and `172/8` still tunnels (so private addresses you AREN'T using on those subnets remain protected). |
| Bypass IPv6-only services | `2001:db8::/32`<br>`2620:fe::/48` | IPv6 traffic to those ranges is direct; all IPv4 still tunneled. |
| Combo for a streaming app + LAN | check "Exclude private networks"<br>add `198.51.100.0/24` (the streamer's CIDR) | Streamer traffic and LAN traffic bypass; everything else uses the VPN. |

**Pool-aware preserve-on-rotation:** Round-Robin rotates to a new member every interval. The bypass set is re-applied to the new member's config automatically — no re-editing needed. The setting lives on the Pool, not the Member.

**Settings field vs per-pool field:** Android Settings does **not** have a global split-tunnel field — only per-pool. If you want the same bypass list across multiple pools, copy-paste the CIDRs into each pool's edit sheet. (The desktop client has a separate global Routing Mode for that purpose; Android intentionally keeps split tunnel per-pool to match the per-pool DNS Override design.)

**Verifying the bypass works:** with `1.1.1.1/32` in the bypass list and the pool active, run `curl https://1.1.1.1/cdn-cgi/trace` in Termux: the `ip=` line should match your phone's mobile or home IP, **not** the VPN exit. A regular site like `curl https://example.com/cdn-cgi/trace` should still show the VPN exit IP. The split is working when the two outputs differ.

### Home-Screen Widget

A 4×3 home-screen widget mirrors the Connect screen layout with live status. Since v0.9.14.76 the layout is a **two-column header**: a compact 96 dp toggle button on the left, and a vertical status stack (status text + uptime + connection name) on the right — leaving more room for the live-data section below without making the widget itself larger.

Contents:

- **Toggle button** (top-left, 96 dp circle) — tap to connect/disconnect
- **Status text + uptime + connection name** (top-right column)
- **Three protocol pills** — tap to switch protocols without opening the app; the active pill stays in sync with whatever protocol is actually running, including failover-driven changes
- **Two traffic cards** — Download and Upload totals + per-second speed + sparkline history (1 s refresh, ~half the older 2 s tick)
- **VPN-IP row** — your assigned tunnel inner IP (now populated for OpenVPN and IPSec too, not only WireGuard)
- **Endpoint row** — server hostname:port

The widget re-renders on every tunnel status tick (~1 s) via a broadcast-intent bridge from the foreground service. When the Kill Switch sinkhole is engaged, the circle turns red and displays a shield-bad icon with "Kill Switch Active" status.

**Pool-aware label.** When a pool is the active selection, the widget shows the pool name in the connection-name slot (`Pool: Europe Pool` while disconnected, `de-3.example.com · Europe Pool` when connected). Tapping the widget circle while a pool is active fires the pool's pick-and-connect path rather than the single-connection path — the same code that the Connect screen uses, so widget-triggered connects always honour the active pool.

### Quick Settings Tile

Add the **Privycs VPN** tile to Android's Quick Settings panel (swipe down from the top, tap Edit, drag the tile into your active tiles).

Tap the tile for a one-tap toggle without unlocking. The tile reflects the current tunnel state with a coloured icon: teal = connected, grey = disconnected, red = kill-switch active.

### Manual Pause with Auto-Reconnect

Tap **Pause** on the Connect screen to temporarily disconnect with an automatic reconnect timer. Choose from: 5 min, 15 min, 30 min, 1 h, 2 h, 8 h. The timer counts down visibly; tap **Resume Now** any time to cancel the pause.

Pausing works around Android's System Always-On VPN mode: normally the OS would re-establish the tunnel immediately, but the pause timer holds a flag that suppresses the reconnect for the countdown duration.

### QR Code Import

The app uses Google Play Services' Code Scanner — a Google-signed scanner UI runs in a separate process, so Privycs never requests the Camera permission. Your users won't see a "camera access" prompt.

Generate a QR code on your gateway (**Downloads → WireGuard Config → Show QR**) and scan it from the Android app's **Add Connection → Scan QR Code** flow. The config is imported and ready to connect in under 10 seconds.

### Encrypted Local Backup

Export all connections and settings into a single encrypted file for backup or migration between devices. Configure under **Settings → Backup & Restore**.

- **Encryption:** AES-256-GCM with PBKDF2 key derivation (100,000 iterations, SHA-256)
- **Password:** User-chosen, never stored anywhere — if you lose it the backup is unreadable
- **Content:** All VPN connections (configs included), pools (with per-pool DNS-override and split-tunnel settings), app settings (except derived state), and **per-network rules** (added in schema v4, v0.9.14.0)
- **Format:** A plain `.privycs-backup` file you can share via any method (cloud storage, AirDrop, USB)
- **Schema versioning:** v3 (legacy) and v4 (current) are both restorable. A v3 backup imports cleanly with an empty network-rules set; a v4 backup on an older client falls back gracefully and skips the rules block.

Restore on the target device via **Import Backup** and enter the same password. Existing connections with matching names are overwritten.

> Privycs does not sync backups to any cloud — the file is yours alone. For comparison, Android Auto Backup (Google-managed cloud backup) would also work, but it is not end-to-end encrypted and Google can access restored data.

### Autostart on Boot

Enable **System Always-On VPN** under **Settings → System Always-On VPN** to open Android's VPN settings sheet. In the system settings:

1. Tap the gear icon next to **Privycs VPN**
2. Toggle **Always-on VPN** on
3. Optionally enable **Block connections without VPN** for OS-level kill-switch enforcement

Once enabled, Android wakes Privycs with a null-intent on boot completion. Our service recognizes this path and auto-reconnects the most-recently-used connection. If Connect-on-Demand is configured with rules, those rules are evaluated after boot completes.

### Themes

Three theme options under **Settings → Appearance**:
- **System Default** — follows Android's dark-mode setting
- **Light** — always light theme
- **Dark** — always dark theme

All Material 3 colour tokens (primary, surface, error, outline) adapt per theme. The widget ships both light and dark color sets via `values-night/colors.xml`.

---

## Configuration File Formats

### WireGuard (.conf)

Standard WireGuard configuration with `[Interface]` and `[Peer]` sections.

```ini
[Interface]
PrivateKey = YOUR_PRIVATE_KEY
Address = 10.100.113.2/24, fd43:43:45::2/64
DNS = 10.100.10.150

[Peer]
PublicKey = SERVER_PUBLIC_KEY
Endpoint = vpn1.example.com:51823
AllowedIPs = 0.0.0.0/0, ::/0
PersistentKeepalive = 25
```

When Per-App VPN is configured, the app injects an additional line in the `[Interface]` block before parsing:

```ini
IncludedApplications = com.elba.banking, com.privycs.vpn
```
or
```ini
ExcludedApplications = com.yourbrowser, com.torrentclient
```

### OpenVPN (.ovpn)

Standard OpenVPN configuration as produced by your Privycs gateway. The inlined certificates (`<ca>`, `<cert>`, `<key>`) are stored in Android's credential store. Per-App VPN is applied via the strongSwan-compatible `mAllowedAppsVpn` on the profile.

### IPSec (.sswan)

strongSwan Android profile (JSON) with inline PKCS#12 certificate bundle. The app imports it into strongSwan's local profile store and creates a VpnProfile with:
- `selectedApps` populated from Per-App VPN selections
- `selectedAppsHandling` = `SELECTED_APPS_ONLY` (include) or `SELECTED_APPS_EXCLUDE` (exclude) or `SELECTED_APPS_DISABLE`

Alternatively, Apple `.mobileconfig` profiles are NOT supported on Android (iOS-only format). Use `.sswan` instead.

---

## Permissions Explained

The app requests only the minimum permissions required:

| Permission | Why | When Prompted |
|------------|-----|---------------|
| `BIND_VPN_SERVICE` | Required to create the tun interface | First connect |
| `POST_NOTIFICATIONS` | Foreground service notification required by Android 13+ | First launch on Android 13+ |
| `FOREGROUND_SERVICE` + `FOREGROUND_SERVICE_SPECIAL_USE` | Long-running tunnel service classification (Android 14+ requires the `specialUse` subtype for VPN clients) | Implicitly granted |
| `ACCESS_FINE_LOCATION` | Read current WiFi SSID/BSSID for Connect-on-Demand SSID filter and per-network rules | Only when enabling SSID mode "Only these" / "Except these" or adding a Network Rule |
| `ACCESS_WIFI_STATE` + `ACCESS_NETWORK_STATE` | Detect transport changes (WiFi ↔ mobile) for Connect-on-Demand and tunnel-health monitoring | Implicitly granted |
| `SCHEDULE_EXACT_ALARM` (user-revocable on Android 12+) and `USE_EXACT_ALARM` (Android 14+, no prompt) | Doze-aware exact alarms for pool round-robin rotation, COD self-restart on task-swipe, and tunnel-health timeouts | Implicitly granted on 13/14+; on 12 the user can revoke `SCHEDULE_EXACT_ALARM` in system settings |
| `RECEIVE_BOOT_COMPLETED` | Restart VPN on boot when Always-On is configured | Implicitly granted |

Notably NOT requested:
- **Camera** — QR code scanning uses Google Play Services' own scanner which runs in a separate GMS process
- **Contacts / Phone / Storage** — not needed; configs are imported via Storage Access Framework, no broad file-system access

---

## Troubleshooting

### Tunnel won't connect (WireGuard)

Check the **Logs** screen (Settings → View Logs). Common causes:
- Wrong server endpoint or firewall blocking UDP 51820
- Clock skew on the device > 10 minutes (WireGuard uses timestamp in handshake)
- Mobile carrier blocking UDP traffic (some carriers require TCP — use OpenVPN as alternative)

### Tunnel won't connect (IPSec)

Check logs for charon errors. Common causes:
- Certificate chain not trusted — re-import the `.sswan` file from your gateway
- IKEv2 blocked by corporate firewall — fallback to OpenVPN over TCP 443
- Time-of-day issues with certificates — verify device clock

### Per-App Include mode: tunnel doesn't come up

If your only included app is a single app and the tunnel never establishes, this is almost always the "VPN client not in the allow-list" bug — fixed in v0.9.10.0. The app now automatically adds `com.privycs.vpn` to every Include-list. If you're on an older version, add the Privycs VPN app itself to your include selection manually, or update to v0.9.10.0+.

### Kill Switch UI shows "Active" but traffic is flowing

Fixed in v0.9.10.0. The sinkhole fd now re-establishes when a fresh non-VPN network appears (e.g. airplane-mode-off → WiFi reconnect) to reassert its routes against the kernel's new default-route precedence.

### Widget shows stale traffic stats

Tap the widget circle once — it forces a status refresh. If it stays stale, the home launcher may have throttled the widget; remove and re-add it from the widget picker.

### OpenVPN binary missing on some devices

ics-openvpn ships the native OpenVPN binary as `libovpnexec.so` inside the APK. If the device's architecture isn't in the ABI list (ARMv7, ARMv8, x86_64), the OpenVPN tunnel won't start. The app auto-falls back to WireGuard or IPSec if configured on the same connection.

### Connection drops after screen-off

Some device vendors (Samsung One UI, Xiaomi MIUI, Huawei EMUI, Oppo, Vivo, OxygenOS pre-11) aggressively kill VPN services when the screen is off. Layered defenses to enable, in order of impact:

1. **Settings → Connect on Demand → Keep monitor alive** — pins a low-priority foreground notification and keeps the network callback firing during Doze (v0.9.14.75+).
2. **Settings → Battery → Battery optimization → Privycs VPN → Don't optimize** — exempts Privycs from Doze-driven CPU throttling.
3. **Xiaomi only:** open the Security app → Permissions → Auto-start → enable Privycs VPN. MIUI's auto-start gate is *separate* from battery optimization.
4. **System Always-On VPN** (Settings → Network → VPN → Privycs → gear icon → Always-on VPN).

Even without these, v0.9.14.77's `onTaskRemoved` self-restart alarm pulls the service back ~5 s after a swipe-from-recents kill — but the alarm depends on the same Doze-bypass primitive that battery-optimization-whitelisting helps along.

### On-Demand doesn't react to WiFi ↔ mobile handover

Fixed in v0.9.14.71 / v0.9.14.74. Older builds registered the network callback against the *system default network*, which becomes the VPN's own utun once the tunnel is up — masking the underlying transport change. The callback now requests `NET_CAPABILITY_NOT_VPN`, so the underlying WiFi-to-mobile (or mobile-to-WiFi) switch is seen and your COD rules are re-evaluated within seconds.

### Per-App VPN picker doesn't show Android Auto / Maps / Play Store

Fixed in v0.9.14.75. Earlier builds filtered out apps with the `FLAG_SYSTEM` bit, which excludes vendor-shipped apps like Android Auto. The picker now lists every installed app that holds `INTERNET` permission, system or not.

---

## Data Storage

The app stores all data in Android's sandboxed app-private directory. No data leaves the device except through the VPN tunnel itself.

| Location | Contents |
|----------|----------|
| `/data/data/com.privycs.vpn/databases/` | strongSwan profile SQLite DB (IPSec only) |
| `/data/data/com.privycs.vpn/files/datastore/settings.preferences_pb` | App settings (kill-switch, COD, theme) |
| `/data/data/com.privycs.vpn/shared_prefs/split_tunnel.xml` | Per-App VPN selection |
| `/data/data/com.privycs.vpn/files/connections.json` | All saved connections and protocol configs |
| Android KeyStore | WireGuard private keys, OpenVPN certificate passphrase |

All files use app-private permissions (read/write owner only, protected by Android's sandbox model). Uninstalling the app removes everything except the Android system's VPN-profile reference (cleared via *Settings → Network → VPN → Privycs VPN → Forget*).

---

## Privacy

- **No telemetry.** The app does not send crash reports, usage analytics, or telemetry to Privycs or any third party.
- **No cloud dependency.** All connection configs stay on your device unless you explicitly export a backup.
- **Open source.** The complete source code is at [github.com/hoep/privycs-vpn](https://github.com/hoep/privycs-vpn) (Apache 2.0 license for our code; GPL-2 / AGPL-3 for bundled OpenVPN and strongSwan).
- **No Google Play Services required.** The QR scanner uses GMS if available (handled cleanly when absent). WebGL, FCM, Analytics, Crashlytics — none used.

---

## Version Compatibility

| Privycs VPN Android Version | Min Android | Target Android | Architectures |
|-----------------------------|-------------|----------------|---------------|
| v0.9.10.0 – v0.9.14.96 | 8.0 (API 26) | 15 (API 35) | ARMv8, ARMv7, x86_64 |

Older Android versions (below 8.0) are not supported due to Jetpack Compose requirements and Android's VPN permission model evolution.

---

## What's New

The Android Client shares its version-space with the Desktop Client. Tags `v0.9.10.X` cover both — the Android side has been feature-stable since v0.9.10.0 while the Desktop client caught up on parity through v0.9.10.13–32.

Recent Android-client releases:

- **v0.9.14.96** — **IPv6 leak killswitch** (always-on, no setting). On a v4-only tunnel, the OS native IPv6 default route would normally route AAAA-resolved traffic OUT of the VPN — a critical security bug. v0.9.14.96 fixes it for all three protocols: WireGuard appends `::/0` to AllowedIPs, OpenVPN gets `route-ipv6 ::/0 + redirect-gateway ipv6`, IPSec gets `::/0` injected into the `.sswan` `remote_ts` (best-effort — server may narrow during IKE_AUTH). Idempotent — configs already covering v6 pass through unchanged. **Plus**: Android-IPSec-specific post-connect leak-detection runs 5 s after connect and surfaces a UI banner if the server narrowed our v6 selector and traffic would still leak. **Plus**: on-demand desync defense — when ConnectCoordinator's state machine desyncs from VpnServiceManager (e.g. spurious markDisconnected during status glitch), `requestDisconnect` now detects the desync and forces a real disconnect instead of short-circuiting to AlreadyIdle. **Plus**: NetworkMonitor in-process backstop tick 30 s → 10 s, TunnelHealthMonitor ICMP ping 60 s → 20 s — Doze-deferred callback fallback now reacts within ≤10 s, dead-tunnel detection within ~60 s instead of ~3 min.
- **v0.9.14.91** — On-demand desync defense (initial pass) + scroll-area trim on Settings/Add-Connection screens (~40 dp wasted bottom space reclaimed) + macOS autostart de-dup (eliminates ghost Login-Items entries with cached stale exec paths).
- **v0.9.14.87** — Backup-import "Unexpected JSON Token" recovery: `openOutputStream(uri, "wt")` on every export forces SAF-truncate (some providers overwrote without truncating, leaving trailing bytes from prior exports). Plus a brace-counting recovery path on import that trims trailing junk from already-corrupted backup files. Pre-fix corrupt files now load cleanly on .87+.
- **v0.9.14.86** — targetSdk 34 → 35 + native debug symbols bundled (NDK debugSymbolLevel=FULL). Required by Play Console for new submissions since 2025-08-31.
- **v0.9.14.84** — Signed AAB build added to CI alongside APK. Both share the same `privycs-upload.keystore` so Play registers the upload-key cert correctly at first AAB upload.
- **v0.9.14.82** — `markwon:ext-strikethrough` dependency added so R8 release-build doesn't fail on the `StrikeHandler` missing-class reference. v0.9.14.78 had introduced the in-app Help screen with Markwon but the APK release-build failed silently — v0.9.14.82 is the first Android release that actually has the Help screen working.
- **v0.9.14.78** — In-app Help screen via 5th bottom-bar icon. Live-fetches the markdown doc from `www.privycs.com/docs/android-client.md`, renders with Markwon (TextView in AndroidView). Plus tunnel-health pill connected-gate (was sometimes visible after disconnect when the singleton monitor's state-flow had a stale value).
- **v0.9.14.77** — Survive task-swipe-from-recents on aggressive OEMs (Samsung One UI, Xiaomi MIUI, Huawei EMUI, Oppo, Vivo). Manifest now declares `android:stopWithTask="false"` and the VPN service overrides `onTaskRemoved` to schedule a Doze-aware self-restart alarm (`AlarmManager.setExactAndAllowWhileIdle`, +5 s) when the user has Keep-Monitor-Alive on or a tunnel is currently up. Combined with v0.9.14.75's foreground keepalive, this is the closest an unprivileged VPN app can get to "always reactive" without forcing battery-optimization whitelisting.
- **v0.9.14.76** — Widget v6: two-column header layout (compact 96 dp button left, status / uptime / connection-name stack right), bigger live-data section. Triple-layer "{" defense for IPSec endpoint display: parser fix, persisted heal on disk, and a render-time sanitizer in the UI so older corrupt entries can never re-surface.
- **v0.9.14.75** — Per-App VPN picker now includes network-using **system apps** (Android Auto, Google Maps, Play Store, etc.) — earlier `FLAG_SYSTEM` filter dropped them. Opt-in **Foreground Keepalive** (Settings → Connect on Demand → Keep monitor alive) keeps the COD callback firing through Doze in exchange for a small permanent battery line — off by default, persists across encrypted backups.
- **v0.9.14.74** — On-demand WiFi ↔ mobile handover under an active tunnel: replaced `registerSystemDefaultNetworkCallback` (a hidden `@SystemApi` only callable from system apps despite being in compileSdk-stub) with `registerNetworkCallback(NetworkRequest)` filtered on `NET_CAPABILITY_NOT_VPN`, walking `cm.allNetworks` to ignore VPN transports.
- **v0.9.14.71** — On-demand WiFi-to-mobile handover under VPN: five fixes (VPN-aware default-network callback, BSSID/SSID pull on `onCapabilitiesChanged`, COD-rule re-eval on every transport change, race-free fast-path for re-entering a known-trusted network, Recents-survival for the monitor coroutine).
- **v0.9.14.70** — IPSec ConfigParser: line-based extraction was eating the leading `{` of the `.sswan` JSON and crashing later display logic. Switched to proper `kotlinx.serialization` JSON parsing. Widget gained a bigger toggle button + tighter traffic cards.
- **v0.9.14.69** — Traffic readout halved its poll interval (1 s) and dropped the 0-B/s glitch where the first sample after a reconnect briefly showed zero.
- **v0.9.14.68** — VPN inner-IP now displayed for OpenVPN and IPSec on the Configs page (was WireGuard-only). Widget protocol-pill stays in sync with whatever protocol is actually running, including failover rotations.
- **v0.9.14.66** — Multi-protocol failover: when a connection has more than one protocol config, the tunnel-health monitor rotates protocols on persistent failure (e.g. WireGuard → IPSec → OpenVPN). Plus parallel-tunnel zombie cleanup so a stuck old protocol can't block the new one.
- **v0.9.14.60** — IPSec traffic-counter @Volatile fix: a memory-visibility race was leaking the per-UID lifetime byte counter as the session counter, which is why some users saw "Traffic: 1.2 GB" the moment they connected to a fresh tunnel.
- **v0.9.14.55** — Connection name preserved when adding additional protocol configs to an existing connection (previously it silently took the new file's stem name).
- **v0.9.14.46** — Post-quantum IPSec wired up: RFC 8784 PPK plumbing (`VpnProfile.setPPKId` / `setPPKPsk`) consumed transparently when the gateway emits `pq_safe=true` in the `.sswan`. Plus a build-time strongSwan vendor-patch pipeline so PPK support survives strongSwan upstream rebases.
- **v0.9.14.45** — Tunnel-health pill + auto-recovery for **single connections** (was pool-only before). Surface visible on Connect screen + Settings; recovery loop reconnects the same tunnel on `Dead` state.
- **v0.9.14.4 – v0.9.14.14** — DNS preset picker (Cloudflare, Quad9, NextDNS, AdGuard, Google) with brand-coloured badges in the dropdown. Available globally (Settings), per-pool, and per-single-connection. Test button probes the selected resolver over the tunnel.
- **v0.9.14.0** — Backup schema **v4**: per-network rules now ride along in encrypted backups. v3 backups still restore cleanly with an empty rules set.
- **v0.9.13.0 – v0.9.13.1** — **Per-Network Rules** engine (Settings → Network Rules) with SSID-, BSSID-, and Mobile-key matching and four action types (disconnect / connect / use-connection / use-pool). Includes "From current network" prefill button and BSSID-trust to defend against rogue/evil-twin SSID spoofing. Tunnel-health pill made visible on Settings + Connect screens.
- **v0.9.12.0** — **Tunnel Health Monitor** (Phase 1): WorkManager-backed auto-tunnel backstop and passive health detection (Off / Auto / Active modes) keyed off WireGuard handshake age, IPSec SA-INSTALLED, and OpenVPN counter delta. Ticks every 30 s while connected.
- **v0.9.11.70** — Per-single-connection DNS Override (was global + per-pool only).
- **v0.9.11.68** — DNS-Override Tier 1+2: validation, presets, Test button, per-pool override, Private-DNS hint banner.
- **v0.9.11.55** — Per-pool client-side split tunnel (WireGuard + OpenVPN, IPv4 + IPv6).
- **v0.9.11.51 – v0.9.11.52** — Pool detail screen: scrollable, bigger member rows with flag + city + country.
- **v0.9.11.46** — Pool implementation hardening: 18 audit findings closed across the pool data, service, and UI layers. Critical writes (active member, pending member, region cursors) are now persisted synchronously to survive crash mid-rotation. Rotation alarms carry a sequence counter so manual + scheduled rotations can no longer race. Kill-Switch + pool no longer falsely marks members unreachable. Recently-flapping members are soft-deprioritised. Battery-saver state changes re-arm the schedule live. SelfIpDetector invalidates its country cache on network change so Geo-Nearest follows your real location across WiFi-mobile handoffs. Many smaller fixes (bigger country-region map, stricter IP literal check, lower DNS concurrency on import, safer cursor wrap on member deletion).
- **v0.9.11.45** — Pool connect actually works end-to-end. Four bugs blocking the connect path: `PoolTunnelOps.bringUp()` raced `handleConnect`'s tunnel setup; `VpnServiceManager.connect()` ignored pool selection (Connect button connected the wrong target); the Connect-screen dropdown skipped re-tap on the same pool (no retry path); `handleDisconnect()` didn't cancel pool alarms (rotation undid disconnect 30 min later).
- **v0.9.11.40 – v0.9.11.44** — Initial Pool feature port from Desktop with full UI wiring: Add Pool wizard with ZIP import, Pool Detail screen with edit sheet, Connect-screen pool indicator card with rotation countdown, dropdown selector listing pools alongside connections, pool-aware widget. Bundled MMDB country database (db-ip CC BY 4.0) for offline Geo-Nearest. Round-Robin scheduler via `AlarmManager.setExactAndAllowWhileIdle`.
- **v0.9.10.32** — Version bump aligning with Desktop (no Android-side functional changes; Desktop gained a Connect-on-Demand pre-connect warning dialog, see [Desktop Client](desktop-client.md))
- **v0.9.10.13–31** — Desktop catch-up on Android-parity (hardcore Kill Switch ported, Connect-on-Demand overhaul, manual Pause). Android-side: bug fixes only — no new feature surfaces
- **v0.9.10.0** — Widget redesign mirroring the Connect screen with Kill-Switch state; Per-App VPN now works for WireGuard; Include-mode safely self-includes the VPN client so the tunnel always comes up; Kill Switch sinkhole re-establishes after airplane-mode recovery; Settings persistence survives composition-scope cancellation; Routing Mode and redundant Always-On toggles removed (Connect-on-Demand is the single source of auto-connect truth)
- **v0.9.9.0** — Real Kill Switch via sinkhole `VpnService` — blocks traffic at the kernel route level if the tunnel drops
- **v0.9.8.0** — Split Tunnel renamed to Per-App VPN and extended to IPSec
- **v0.9.7.0** — Manual pause-with-auto-reconnect feature
- **v0.9.3.12** — Widget and Quick-Settings-Tile overhaul for Android 12+
- **v0.9.3.0** — QR code scanner on Android

Complete changelog and release notes on the [GitHub Releases page](https://github.com/hoep/privycs-vpn/releases).

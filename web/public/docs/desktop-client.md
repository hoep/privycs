# Desktop VPN Client

[Back to Index](README.md) | [Android Client](android-client.md) | [Connect Client](connect-guide.md)

The Privycs VPN Desktop Client is a cross-platform application for Windows, macOS, and Linux that connects to your Privycs VPN infrastructure. It supports WireGuard, OpenVPN, and IPSec/IKEv2 protocols with a single unified interface.

---

## What is the Desktop Client?

The Desktop Client replaces standalone VPN tools (WireGuard app, OpenVPN Connect, strongSwan) with a single application that:

- Imports `.conf` (WireGuard), `.ovpn` (OpenVPN), and `.sswan` (IPSec) configuration files
- Switches between protocols without reconnecting, and switches between saved connections with one click (auto-reconnect)
- Manages multiple VPN connections (home, office, travel)
- Shows real-time transfer statistics with live download / upload sparkline history
- Scans QR codes to import WireGuard configs from your gateway
- Runs in the system tray for always-on connectivity
- Auto-connects on app start or based on network rules (Connect-on-Demand with SSID filtering)
- Warns before connect when Connect-on-Demand rules would tear the tunnel back down
- Blocks all traffic with a Hardcore Kill Switch when the tunnel drops — cross-platform sinkhole driver (Linux iptables / macOS pf / Windows WFP) ported from the Android client
- Manual Pause with auto-reconnect (1 min / 3 min / 5 min / 15 min / 1 h / 4 h) for short interruptions without losing your VPN selection
- Exports all connections + settings as an encrypted local backup (AES-256-GCM + PBKDF2)
- Runs privileged operations through a background helper service — the UI never requires sudo or admin prompts after first install
- Supports dark, light, and system-default themes with per-protocol brand-colour pills

---

## Installation

### Windows

1. Download **privycs-vpn-windows-amd64-setup.exe** from your Privycs gateway downloads page
2. Run the installer (requires Administrator privileges for the VPN driver)
3. Follow the setup wizard -- it installs the application and required WebView2 runtime
4. Launch **Privycs VPN** from the Start Menu

The standalone **privycs-vpn-windows-amd64.exe** is also available if you prefer a portable version without installation.

### macOS

**Apple Silicon (M1/M2/M3):**

1. Download **privycs-vpn-darwin-arm64.dmg**
2. Open the DMG and drag **Privycs VPN** to your Applications folder
3. On first launch, right-click the app and select **Open** to bypass Gatekeeper (the app is not yet notarized)

**Intel Mac:**

1. Download **privycs-vpn-darwin-amd64.dmg** (or the `.zip` archive)
2. Same process as above

### Linux

**Debian/Ubuntu (.deb package):**

```bash
sudo dpkg -i privycs-vpn-linux-amd64.deb
sudo apt-get install -f   # install dependencies if needed
```

The package installs to `/usr/local/bin/privycs-vpn` with a desktop entry and application icon.

**Binary (any distribution):**

```bash
chmod +x privycs-vpn-linux-amd64
sudo mv privycs-vpn-linux-amd64 /usr/local/bin/privycs-vpn
```

### Dependencies

| Platform | Required Software |
|----------|-------------------|
| Windows | WebView2 Runtime (installed automatically by setup) |
| macOS | macOS 10.13 (High Sierra) or later |
| Linux | GTK 3, WebKit2GTK 4.1, libayatana-appindicator3 |

**Linux prerequisite install (Debian/Ubuntu/Zorin/Mint):**

```bash
sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0 libayatana-appindicator3-1
```

On older distributions (Ubuntu 20.04 or earlier), use `libwebkit2gtk-4.0-37` instead of `libwebkit2gtk-4.1-0`.

---

## Getting Started

### Step 1: Import a Configuration

1. Open the Desktop Client and navigate to the **Add** tab
2. Click the drop zone or drag a configuration file onto it
3. The client auto-detects the protocol from the file extension:
   - `.conf` -- WireGuard
   - `.ovpn` -- OpenVPN
   - `.sswan` -- IPSec/IKEv2
4. Enter a connection name (e.g. "Office VPN") and click **Import Config**

You can also add a configuration file to an existing connection to enable protocol switching. Select the connection from the dropdown before importing.

### Step 2: Connect

1. Go to the **Connect** tab
2. Press the large shield button to connect
3. The button turns teal and shows **Connected** with an uptime counter
4. Transfer statistics (download/upload) appear below the button

### Step 3: Switch Protocols

If a connection has multiple protocol configs (e.g. WireGuard + OpenVPN), protocol badges appear below the connection name. Tap a badge to switch -- the client disconnects and reconnects with the selected protocol automatically.

---

## Features

### Multiple Connections

The **Configs** tab shows all saved connections. Each connection can have one or more protocol configurations. Click a connection to select it, then use the **Connect** tab to connect.

- **Rename** -- double-click the connection name or use the pencil icon
- **Add protocol** -- click the + icon to import another config for the same connection
- **Delete** -- click the trash icon to remove a connection

### System Tray

On Windows and Linux, the application runs in the system tray when minimized. Right-click the tray icon for:

- **Show** -- bring the window to front
- **Connect / Disconnect** -- toggle the VPN connection
- **Quit** -- disconnect the tunnel and close the application

On macOS, the tray icon is not available (system limitation). Use the Dock icon instead.

### Gateway Sync (API Key)

Instead of manually importing configuration files, you can connect the Desktop Client directly to your Privycs gateway and download configs automatically.

**Setup:**

1. In the Privycs web UI, go to **Settings > API Keys** and create an API key with `read` scope for the user
2. In the Desktop Client, go to **Settings > Privycs Gateway**
3. Enter the Gateway URL (e.g. `https://app.privycs.com`) and the API Key (`pvcs_...`)
4. Click **Verify & Sync** -- the app validates the key and shows your username and config count

**Downloading Configs:**

1. Go to the **Configs** tab and click the **Gateway** button
2. A panel shows all your available VPN configurations from the gateway
3. Each config shows: protocol icon, peer name, interface, and VPN IP
4. Click **Import** next to a config to download it with full secrets (private key, PSK, certificates)
5. The config is imported as a local connection, ready to connect

The API key only grants access to configurations assigned to your user account. Private keys are decrypted server-side and transmitted over TLS. No admin privileges required.

### Settings

| Setting | Description | Default |
|---------|-------------|---------|
| Gateway URL | Privycs gateway address for API-key based config sync | Empty |
| API Key | API key (`pvcs_...`) for gateway authentication | Empty |
| Kill Switch | Block all traffic when VPN disconnects. Cross-platform sinkhole: iptables (Linux), pf (macOS), WFP via privileged helper (Windows). State machine IDLE → ARMED → SINKHOLE | Off |
| Auto-connect on start | Connect automatically to the last active VPN when the app launches | Off |
| Connect-on-Demand | Network-aware auto-connect based on WiFi SSID or mobile-data rules | Off |
| Start at login | Launch the app automatically when you log into your OS | Off |
| Minimize to tray | Minimize to system tray instead of closing | On |
| DNS Override | Override DNS server pushed by the VPN config | Empty (use server DNS) |
| Routing Mode | Full tunnel, or CIDR-based split tunnel (specific subnets through VPN, rest direct) | Full |
| Theme | Dark, Light, or System Default | System |

### DNS Override

Override the DNS resolvers used while the VPN is connected. Set under **Settings → DNS Override** as a comma- or space-separated list of IPs (e.g. `1.1.1.1, 9.9.9.9`). Empty value means the VPN config's own DNS line wins.

When configured, the override replaces both:

- the `DNS = ...` line a WireGuard config carries
- the DNS server an OpenVPN gateway pushes via `dhcp-option DNS`
- the DNS server in an IPSec profile (Linux only — see compatibility table below)

**Why use it:** route lookups via your preferred resolver (e.g. NextDNS, AdGuard DNS, Quad9, your own Pi-hole), regardless of what the VPN provider configured. Useful for blocking ads/trackers at the resolver, enforcing DNSSEC, or preventing DNS leaks to the provider's logger.

**Per-protocol mechanics:**

| Protocol | Implementation |
|----------|----------------|
| **WireGuard** | Config text patch before parse: existing `DNS = ...` line in `[Interface]` is replaced; if absent, a new line is inserted. Works on all OSes via the same path. |
| **OpenVPN** | Config text patch: `pull-filter ignore "dhcp-option DNS"` plus one `dhcp-option DNS <ip>` directive per override server are prepended. The pull-filter drops the server-pushed value so our explicit lines win. |
| **IPSec/IKEv2** | Linux only: privileged helper backs up `/etc/resolv.conf` to `/etc/resolv.conf.privycs-bak` on connect, writes a fresh resolv.conf with the override, restores from backup on disconnect. The backup file persists across helper crashes so a missed disconnect still recovers on the next disconnect or manual restore. |

**Platform compatibility:**

| OS | WireGuard | OpenVPN | IPSec |
|----|:--:|:--:|:--:|
| **Linux** | ✓ | ✓ | ✓ |
| **macOS** | ✓ | ✓ | not supported |
| **Windows** | ✓ | ✓ | not supported |

**Why IPSec is not supported on macOS / Windows:**

- **macOS** runs IPSec via `.mobileconfig` profiles which embed DNS servers at install time. The OS NetworkExtension manages DNS through `configd` / `mDNSResponder`; per-tunnel override would require re-installing the profile with a fresh DNS list and a new user-trust prompt on every Settings change.
- **Windows** runs IPSec via the built-in `rasdial` CLI which has no per-tunnel DNS API. Override would need WMI `Set-DnsClientServerAddress` against the correct adapter, which is OS-version-specific and not currently implemented.

If you set a DNS override on macOS / Windows and connect via IPSec, the override is silently ignored for that tunnel; switching to WireGuard or OpenVPN on the same connection picks up the override correctly.

**Verifying the override is in effect:** run `nslookup something.com` while connected. The reported `Server:` line should match your override IP. If it shows the VPN provider's IP instead, either the override is empty (check Settings) or your protocol is in the "not supported" intersection above.

### Hardcore Kill Switch

The Kill Switch blocks all network traffic when the VPN tunnel drops unexpectedly. Unlike a simple "disconnect on drop" mechanism, it engages at the OS firewall level so no packets leak during the moment the tunnel goes down. The implementation is the same state-machine that ships in the Android client, ported to all three desktop OSes.

**State machine:**
- **IDLE** — disabled, or no successful connect yet this session
- **ARMED** — user has successfully connected; the sinkhole is ready to engage on the next drop
- **SINKHOLE** — the tunnel dropped or the user disconnected with KS enabled; OS firewall is now blocking all non-helper traffic

| Platform | Mechanism |
|----------|-----------|
| Linux | `iptables` `PRIVYCS_SINKHOLE` chain on INPUT/OUTPUT/FORWARD with snapshot+rollback |
| macOS | `pf` anchor `com.privycs/sinkhole` loaded via `pfctl -a` |
| Windows | WFP (Windows Filtering Platform) filters installed via the privileged helper service |

When the sinkhole is engaged, the Connect button on the main screen turns red with a shield-bad icon and the label **Kill Switch Active**. Tapping it does NOT fire a connect intent — the only release is toggling Kill Switch off in **Settings**, the same hardcore-lock semantics as the Android client. A toast surfaces this so the affordance is not just non-responsive.

On user-initiated disconnect with Kill Switch armed, the sinkhole engages with a 3-second delay to let the kernel's NDIS stack settle (Windows Wintun / TAP race avoidance). On macOS and Linux the engagement is immediate — only Windows needs the settle window.

Our helper process is exempted from the block so the helper IPC stays reachable. Toggling the Kill Switch off releases the firewall rules immediately and restores full connectivity. On Status() polls, if the tunnel is up but the KS state diverged (e.g. helper restart), the manager defensively re-arms.

### IPv6 Leak Killswitch

**Always-on, no setting.** Leaving IPv6 leakable through a v4-only tunnel is a critical security bug, not a user preference. On v0.9.14.96 and later, every successful connect on a v4-only tunnel triggers privileged-helper firewall rules that block all IPv6 outbound traffic (loopback `::1` exempted) for the duration of the session. Cleared on disconnect — success path AND error path.

| OS | Mechanism |
|---|---|
| **Linux** | ip6tables custom chain `PRIVYCS_V6_KS` hooked into OUTPUT, allow `lo` → drop everything else |
| **macOS** | pfctl anchor `privycs-v6-killswitch` with `pass quick out on lo0 inet6 all` + `block quick out inet6 all` |
| **Windows** | Two named Windows Firewall rules — Allow `::1/128` outbound, Block `::/0` outbound |

The decision to enable consults two automatic correctness checks (no UI toggle exists):

1. **Tunnel is IPv4-only?** Walks the tun interface's address list. If a non-link-local IPv6 address is present, the tunnel is dual-stack — no leak risk, skip block.
2. **OS has IPv6 connectivity?** Walks all non-tun, non-loopback up-state interfaces for non-link-local IPv6. If none, there's no leak vector — skip block.

Both must pass for the block to engage. If either fails, no firewall rules touched.

**Mitigation against orphan rules**: every app startup unconditionally calls the helper's `ipv6_unblock` — if the previous session crashed mid-tunnel with rules in place (failsafe direction is "fail closed"), those rules get cleared at next boot. Idempotent: no-op when nothing is there.

**Mitigation against silent failure**: helper-RPC failures (helper unreachable, action returned error) emit a `vpn:ipv6_leak_warning` Wails event + system error notification, so the user sees an explicit warning if the killswitch couldn't be installed. Without this surface, a user could see "Connected" while their IPv6 traffic still leaked.

> **Why this matters.** A typical home network with ISP-provided IPv6 + a budget VPN provider's v4-only profile would normally route AAAA-resolved DNS lookups (Google, Cloudflare, Facebook, etc.) out via the home ISP's v6 — completely outside the VPN. Server-side enforcement is impossible because the leak happens client-side before any packet reaches the gateway. The firewall block is the only reliable client-side fix.

### Connect-on-Demand

The Connect-on-Demand engine watches network changes and auto-connects or disconnects the VPN based on rules you configure. Supports:

- **Trigger type**: WiFi only / Mobile (cellular) only / Any network
- **SSID allow-list**: connect only when on listed SSIDs (press **Enter** in the SSID field to commit entries — the enter-key commit lets you add multiple SSIDs without leaving the input field, mirroring the Android chip-input UX)
- **SSID deny-list**: connect on all WiFi except listed SSIDs

On platform-native network events (netlink on Linux, SCNetworkReachability on macOS, `NotifyIpInterfaceChange` on Windows + `WlanRegisterNotification` for SSID-roam) the rules are re-evaluated. Settings writes persist through the privileged helper, so SSIDs are remembered across reboots.

On Windows, Connect-on-Demand subprocess invocations run with `CREATE_NO_WINDOW` so no console windows flash when the VPN silently reconnects on a WiFi change.

**SSID detection on locked-down Windows:** Some enterprise installs deny the user-facing WLAN APIs via Group Policy (Location services blocked or restricted). The client uses a four-path lookup chain: privileged-helper IPC → user-mode `WlanQueryInterface` → registry → reading the WLAN profile XML files at `%PROGRAMDATA%\Microsoft\Wlansvc\Profiles\Interfaces\{adapter-guid}\` directly. The XML-file path bypasses the Location GPO entirely because it reads disk-stored profile metadata that is not gated by the same permission check, so SSID-based COD rules work even on heavily-managed corporate machines. Results are cached for 500 ms with cache-invalidation on WLAN events to keep the syscall load low.

**COD pre-connect warning:** If you click **Connect** while Connect-on-Demand is enabled but no rule matches the current network, a confirmation dialog appears explaining that the engine will tear the tunnel down again within seconds. **Cancel** aborts the connect intent; **Connect anyway** proceeds with the connect knowing COD will react. The dialog hints that you can either disable Connect-on-Demand in Settings or add a matching rule for the current network. The warning never fires when COD is disabled, when a rule already matches, or when the backend status poll fails (fail-open).

### Manual Pause with Auto-Reconnect

Tap the blue **Pause** pill on the Connect screen to temporarily disconnect the VPN with an automatic reconnect timer. Choose from: **1 min, 3 min, 5 min, 15 min, 1 h, 4 h**. The Connect screen surfaces a countdown banner with a **Resume Now** button — tap it any time to cancel the pause and reconnect immediately.

The pause holds a flag inside the network-monitor loop, so Connect-on-Demand evaluates rules but skips its disconnect/connect actions while the timer runs. This stops COD from instantly overriding your pause when the trigger is "Any network" (a regression that was visible up to v0.9.10.30 and is fixed since v0.9.10.31). When the pause expires:

- If you connected manually before pausing, the client automatically reconnects after the timer expires.
- If COD was driving the connection, COD takes back control and decides based on the live network state.
- The public **Disconnect** button always cancels an active pause first, so manual disconnect is final and never wakes up later.

### Connection Switching with Auto-Reconnect

When you have more than one saved VPN connection, the connection-name area on the Connect screen turns into a picker (chevron icon). Tapping a different connection in the picker switches the active selection: if the tunnel was already up (or Connect-on-Demand says it should be), the client tears it down and reconnects on the newly-selected connection. If you are currently disconnected, the picker only updates the selection without bringing the tunnel up — you still drive the connect via the main button.

When Kill Switch is armed and a switch would otherwise reconnect, the upcoming reconnect is refused by the hardcore-lock guard and a toast surfaces the situation so you know to release Kill Switch first.

### Connection Pools

A **Connection Pool** is a virtual connection that wraps many VPN endpoints and picks one of them at connect time using a policy you choose. Instead of importing 600 individual configs from a commercial VPN provider and clicking through them one at a time, you import the whole archive once as a Pool and let the client pick the right server for each connect.

Each Pool keeps the full member list locally; nothing is sent back to a server, no third party sees which member you connected to. Pools coexist with regular saved connections — you can have a single corporate WireGuard connection AND a 600-member Pool side by side.

**Three policies determine how a member is picked:**

| Policy | What it does |
|--------|--------------|
| **Geo-Nearest** | Picks the member whose country matches yours, falls back to same continent, then random. The client detects your country once via DoH (DNS-over-HTTPS) and caches it. Good for streaming or low-latency browsing where a closer exit is worth more than rotation. |
| **Random** | Picks a uniformly random member every connect. Useful when you want each session to come from a different location without a periodic timer. |
| **Round-Robin** | Picks a different region than last connect, on a configurable timer. The default rotation interval is 30 minutes; presets cover 5 / 10 / 15 / 30 / 60 / 120 minutes plus a Custom field for arbitrary values. Use this for ongoing privacy where no single exit-IP should accumulate more than a slice of your traffic. |

**Importing a Pool:**

1. Go to the **Add** tab and pick **Add Pool**
2. Drop a single config, multiple configs, or a `.zip` archive containing many configs onto the drop zone
3. Choose a policy. For Round-Robin, set the rotation interval (preset or custom)
4. Click **Create Pool**

The import pipeline extracts archive entries in memory, detects each protocol from the file extension or content, resolves each member's endpoint hostname against the bundled GeoLite2 country database, and stores the assembled Pool to `pools.json`. A progress toast surfaces resolution status during the import — useful for archives with hundreds of members where DNS lookups dominate the time budget.

**The Pool indicator on the Connect screen:**

When a Pool is active, a card above the Connect button shows the Pool name, policy, the currently-active member ("Currently: <member-name> (CC)"), and — for Round-Robin only — a live countdown to the next rotation with a progress ring. The country flag for the active member is rendered as an SVG before the IP.

**Pre-warm rotation (Round-Robin):**

Sixty seconds before each scheduled rotation, the client picks the next member, runs a reachability probe against it (DNS resolve + TCP-Dial against common service ports), and writes the new `.conf` to disk under a different filename slot. The Pool indicator switches to amber and shows "Next: <upcoming-member>" so you know what is coming. When the rotation tick fires, the disconnect-then-reconnect runs against an already-prepared config — the file write that used to live in the critical path is gone, and the rotation completes faster than a manual click.

The slot alternation pattern (A and B) means each rotation writes to a different filename and installs a different OS service entry, which avoids a class of races where overwriting the active config would corrupt the running tunnel.

**Region restriction:**

Round-Robin auto-pins to the user's home region by default — without this, alphabetical rotation would send a user in Vienna to Africa, Asia, then North America before coming back to Europe, with the consequent latency penalty on each tick. You can override the restriction in the Pool Edit modal to allow rotation across all regions or pick a custom subset (e.g. "Europe + North America only").

**Reliable rotation against dead servers:**

Pool rotation no longer dies silently when the picked server is offline. Three layers of resilience run in sequence per rotation:

1. **Pre-warm probe** — DNS plus TCP-Dial against the upcoming member 60 seconds ahead. Failures mark the member unreachable and re-pick another, up to three picks before giving up on this rotation cycle. Most genuinely dead endpoints get filtered before they ever reach the rotation tick.
2. **Connect-retry loop** — at the rotation tick, up to three members are tried in sequence. Each `Up()` failure marks the member unreachable and the next-best candidate is picked.
3. **Handshake health-check** — for WireGuard members, after the OS-level tunnel comes up, the client polls `latest-handshake` every 500 ms for up to five seconds. A non-zero handshake means the remote peer responded; zero after timeout means the local tunnel installed but the server is dead, so the tunnel is torn down and the next member is tried.

The unreachable flag carries a 30-minute TTL — after that, the member is silently re-eligible. Members that were marked unreachable during a network blip (laptop sleep, WiFi switch) get reset all-at-once if the entire pool would otherwise be empty. The pool stays usable when you wake from sleep or switch to a hotel WiFi.

**Unreachable badge in the Pool detail view:**

Open any Pool and the member list shows an amber **Unreachable** badge next to flagged members, with the row tinted amber for at-a-glance scanning. A header counter shows the total ("12 unreachable"), and a **Reset all** link clears every flag in one persisted write — useful when you reconnect to a known-good network and want immediate full availability rather than waiting for the TTL.

Each badge tooltip carries the failure reason (no handshake, probe DNS error, etc.) and the timestamp, so you can tell whether a member is genuinely problematic or just temporarily caught.

**Pool Detail editing:**

The cog icon in the Pool detail view opens an Edit modal with name, policy, country override (Geo-Nearest), rotation interval (custom values supported), and region restriction list. Changes propagate to the rotator immediately — if you switch a 30-min Pool to 5-min while it is active, the next rotation fires within the new interval without restarting the tunnel.

**Stable per-Pool tunnel name:**

Each Pool uses a deterministic interface name derived from its ID — `privycs-pool-<id8>-A` and `privycs-pool-<id8>-B` for the two slots. Multiple Pools running simultaneously do not collide. Old per-member tunnel names are no longer created, so the OS service registry stays clean across hundreds of rotations.

**Auto-restore at app start:**

The active Pool ID and active member persist across app restarts — when you reopen the client, the same Pool is selected and the Connect button is ready to fire. The Pool card renders on the very first frame instead of waiting for the four backend IPC calls, so cold-start no longer flashes a generic "no connection selected" state when you genuinely have one selected.

If your imported Pool was created with a pre-v0.9.11.9 client, the country fields on each member may be empty. The client backfills them in the background using the bundled GeoLite2 database; a toast shows "Loading exit-point countries 142 / 600" while it works. No re-import needed.

### Per-Pool Split Tunnel (Bypass)

Each Connection Pool can carry a **bypass-CIDR list** that excludes specific IP ranges from the tunnel for the duration of any pool member's connection. Open the pool's **Edit settings** modal (gear icon on the pool card) and find the **Split tunnel (bypass)** section.

Two inputs:

- **Exclude private networks** toggle — adds the standard private-network CIDRs in one click: RFC1918 (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`), IPv4 link-local (`169.254.0.0/16`), IPv6 ULA (`fc00::/7`), and IPv6 link-local (`fe80::/10`).
- **Custom bypass CIDRs** textarea — one CIDR per line, IPv4 and IPv6 mixed freely. Plain IPs are accepted as `/32` (v4) or `/128` (v6) for convenience. The hint below the textarea counts valid lines and lists invalid ones with a sample.

**Per-protocol mechanics:**

| Protocol | Implementation |
|----------|----------------|
| **WireGuard** | `AllowedIPs` is rewritten as the COMPLEMENT of the bypass set against the original AllowedIPs. So `0.0.0.0/0` minus `10.0.0.0/8` expands to ~13 IPv4 ranges covering everything outside `10/8`. Same algorithm `wg-quick` uses for its `exclude` syntax. If the original AllowedIPs is NOT full-tunnel (no `0.0.0.0/0` and no `::/0`), the bypass is silently disabled with a log warning — layering bypass over an already-narrowed AllowedIPs would unpredictably re-route the provider's specific routes. |
| **OpenVPN** | `route X.X.X.X mask Y.Y.Y.Y net_gateway` (IPv4) and `route-ipv6 X::/n net_gateway_ipv6` (IPv6) directives are prepended to the config so the bypass CIDRs land on the local default gateway. Plus `pull-filter ignore "route X"` lines drop any matching server-pushed routes which would otherwise compete with our bypass. |
| **IPSec/IKEv2** | Not supported. IPSec traffic selectors are negotiated with the server during IKE_AUTH; client-side narrowing isn't reliable across providers. The patcher logs a warning and leaves IPSec pool members untouched. |

**Examples:**

| Use case | Bypass CIDRs to enter | Effect |
|---|---|---|
| Keep your home LAN reachable while connected | toggle "Exclude private networks" on | All RFC1918 + IPv6 ULA traffic routes via your local network instead of the VPN. Lets you reach `192.168.x.x` printers, `10.0.x.x` NAS, `fe80::...` neighbours. |
| Bypass one specific service (e.g. local mail server) | `192.0.2.50` *(plain IP, becomes /32)* | DNS lookups to that IP go through the VPN; packets to it skip the tunnel. Useful when a service geo-blocks your VPN exit. |
| Keep two corporate /16 networks direct | `10.10.0.0/16`<br>`10.20.0.0/16` | Only those two ranges bypass the tunnel; everything else (including the rest of `10/8`) still tunnels. Useful with multiple LAN segments. |
| Bypass IPv6 only | `2001:db8::/32` | IPv6 traffic to that range is direct, all other IPv6 + all IPv4 still tunneled. |
| Combo: home LAN + a public DNS | toggle "Exclude private networks" on<br>and add `1.1.1.1` | Cloudflare DNS at `1.1.1.1` resolves direct (so the VPN's DNS-leak protection doesn't intercept it) and your LAN is reachable. |

**Pool-aware preserve-on-rotation:** When the pool rotates to a new member (Round-Robin), the bypass set is re-applied to the new member's config automatically. You don't have to re-edit anything; rotation honours the per-pool setting.

**Pre-warm interaction:** A pool with split tunnel active bypasses the desktop's pre-warm shortcut (where the next-rotation `.conf` is written 60 s ahead). The pre-write does not include the bypass patch, so we re-do the write at rotation time. Cost: ~1 s extra rotation latency vs the alternative of leaking full-tunnel routes for the bypass CIDRs.

**Verifying the bypass works:** With the bypass active and `1.1.1.1/32` in the list, `curl https://1.1.1.1/cdn-cgi/trace` should show `ip=<your-home-IP>`, while `curl https://example.com/cdn-cgi/trace` (non-bypass) shows `ip=<vpn-exit-IP>`.

### Per-app split tunnel — Desktop status

Per-app split tunnel (route only specific applications through the VPN, or exclude specific applications from it) is **not currently available on desktop**, only on Android. The desktop OSes lack a uniform per-process VPN-routing API:

| OS | Mechanism that would be needed |
|---|---|
| Linux | cgroup v2 `net_cls` + iptables CONNMARK rules; or per-process network namespaces (root required) |
| Windows | Windows Filtering Platform (WFP) process-level filters via a signed kernel-mode driver (WHQL signing required) |
| macOS | `NEAppPushManager` per-app VPN provider with `app-proxy-provider` entitlement (Apple approval required) |

Each is a substantial native implementation; together they would total ~9–13 weeks of development plus signing-hardware and account costs. Tracked as a future Pro-tier candidate; not on the v0.9.x roadmap.

In the meantime, two CIDR-based split-tunnel mechanisms cover most "exclude my LAN / exclude my work subnets" use cases on Desktop:

- **Per-pool Bypass-CIDR list** (above) — the recommended path. Per-pool CIDR exclusions, applied to every member, persisting across rotation.
- **Per-connection Bypass-CIDR list** — same UI on the connection edit sheet for single connections.

### Encrypted Local Backup

Under **Settings → Backup & Restore**, export all saved connections and app settings as a single `.privycs-backup` file encrypted with AES-256-GCM. PBKDF2 key derivation (100,000 iterations, SHA-256) protects against brute-force password attacks; the password is never stored anywhere on your device.

Restore on any device by importing the backup file and entering the same password. Existing connections with matching names are overwritten; new connections are added.

### QR Code Import

WireGuard configs can be imported by scanning QR codes generated on your gateway's Downloads page. Click **Scan QR Code** in the Add Connection dialog — your device camera activates via the OS camera permission and the scan completes in under 5 seconds. No camera access is needed outside this workflow.

### Live Traffic Sparklines

The Connect screen shows live download and upload speed as **sparkline charts** below the transfer-byte counters. On Windows, the stats come from the native Win32 `GetIfEntry2` API (falls back to WMI for older OpenVPN-DCO adapters); on Linux and macOS, from `/proc/net/dev` and `netstat -I`. Sampling runs at ~1 Hz so spikes and idle periods are visible in real time.

### Privileged Helper

Administrative actions (writing firewall rules, loading VPN configurations, setting up tun devices) run through a small privileged helper process that the main application installs once on first-launch with admin elevation:

| Platform | Helper Location | IPC |
|----------|-----------------|-----|
| Linux | systemd unit at `/etc/systemd/system/privycs-vpn-helper.service` | Unix socket `/var/run/privycs-vpn.sock` (0666 permissions so any login user can connect without sudo) |
| macOS | launchd plist at `/Library/LaunchDaemons/com.privycs.vpn.helper.plist` | Same Unix socket model |
| Windows | Windows Service installed via `privycs-vpn-helper.exe install` | Named pipe `\\.\pipe\privycs-vpn` |

Once installed, subsequent launches of the main UI connect to the helper silently — **no sudo prompt, no UAC flash on every connect**. The helper writes to its own log file so administrative errors can be diagnosed separately from UI-level logs.

### Logs

The **View Logs** button in Settings opens the last 100 log entries from the application log. Use this for troubleshooting connection issues.

| Platform | UI Log | Helper Log |
|----------|--------|------------|
| Linux | `~/.local/share/privycs-vpn/privycs-vpn.log` | `/var/log/privycs-vpn-helper.log` |
| macOS | `~/Library/Application Support/privycs-vpn/privycs-vpn.log` | `/Library/Logs/privycs-vpn-helper.log` |
| Windows | `%LOCALAPPDATA%\privycs-vpn\privycs-vpn.log` | `%PROGRAMDATA%\privycs-vpn\helper.log` |

---

## Configuration File Formats

### WireGuard (.conf)

Standard WireGuard configuration with `[Interface]` and `[Peer]` sections. The client extracts the server endpoint and local address for display.

```ini
[Interface]
PrivateKey = YOUR_PRIVATE_KEY
Address = 10.100.110.2/24
DNS = 10.100.10.150

[Peer]
PublicKey = SERVER_PUBLIC_KEY
Endpoint = vpn.company.com:51820
AllowedIPs = 0.0.0.0/0
```

### OpenVPN (.ovpn)

Standard OpenVPN configuration. The client locates the `openvpn` binary automatically on Windows (checks `C:\Program Files\OpenVPN\bin\`) and via `PATH` on Linux/macOS.

### IPSec (.sswan)

strongSwan Android profile format (JSON). The client extracts the PKCS#12 certificate bundle and creates a native IKEv2 connection:

- **Windows** -- creates a VPN connection via `Add-VpnConnection` with machine certificate authentication
- **Linux** -- writes `swanctl.conf` and loads certificates into `/etc/swanctl/`
- **macOS** -- use `.mobileconfig` profiles instead (native IKEv2 support)

---

## Troubleshooting

### Connection fails immediately

- **WireGuard**: Ensure `wg-quick` is installed (`sudo apt install wireguard-tools`)
- **OpenVPN**: Ensure OpenVPN is installed and in PATH (`openvpn --version`)
- **IPSec**: Ensure strongSwan is installed (`swanctl --version`) or use native OS IKEv2

### Windows: "Access Denied" on connect

The VPN tunnel requires Administrator privileges. The client uses UAC elevation (`Start-Process -Verb RunAs`) automatically. If elevation is blocked by Group Policy, run the client as Administrator.

### macOS: App won't open

Right-click the app and select **Open** instead of double-clicking. This bypasses Gatekeeper for unsigned applications.

### Linux: No system tray icon

Install `libayatana-appindicator3-1` and ensure your desktop environment supports AppIndicator (GNOME requires the AppIndicator extension).

### Slow connection or frequent disconnects

Check the **Logs** in Settings. Common causes:

- MTU mismatch -- the server may need `tun-mtu` adjustment
- DNS resolution timeout -- try setting a DNS Override in Settings
- NAT timeout -- ensure the server has keepalive configured

---

## Data Storage

The client stores all data locally in the platform-specific app data directory:

| Platform | Path |
|----------|------|
| Windows | `%LOCALAPPDATA%\privycs-vpn\` |
| macOS | `~/Library/Application Support/privycs-vpn/` |
| Linux | `~/.local/share/privycs-vpn/` |

Files stored:

| File | Description |
|------|-------------|
| `connections.json` | All saved connections and protocol configs |
| `settings.json` | Application settings (theme, kill switch, etc.) |
| `privycs-vpn.log` | Application log file |
| `*.conf` / `*.ovpn` | Imported VPN configuration files |

All files are stored with restricted permissions (owner read/write only).

---

## What's New

The Desktop Client shares its version-space with the Android Client. Tags are unified (`v0.9.10.X` covers both clients).

- **v0.9.14.96** — **IPv6 leak killswitch** (always-on, no setting). All three desktop OSes get a privileged-helper firewall block: Linux ip6tables in a custom `PRIVYCS_V6_KS` chain, macOS pf anchor `privycs-v6-killswitch`, Windows Firewall named rules. Loopback (`::1`) always exempted. Triggered automatically when the tunnel is IPv4-only AND the OS has live IPv6 connectivity; cleared on disconnect (success + error path). **Plus** a startup-cleanup pass on every app boot that clears any orphan rules left by a previously-crashed session — failsafe in the secure direction (worst case: brief IPv6 outage on first boot, never an unprotected leak). **Plus** UI surfacing: helper-RPC failure now emits a `vpn:ipv6_leak_warning` Wails event + system Notify(NotifyError) so the user sees a banner instead of being silently unprotected.
- **v0.9.14.95** — SAFETY: UI silent-fail detection. Two-tick debounce in App.Status() — if `a.connected==true` but the protocol's authoritative status check disagrees for two consecutive 2-second polls (~4 s), force `a.connected=false`. Prevents the UI from lying when the IPSec SA expired silently or charon crashed mid-session.
- **v0.9.14.94** — macOS IPSec disconnect-hang fix: `swanctl --terminate` now bounded by a 3-second `CommandContext` timeout. If charon is in a zombie state and won't ack the terminate, the timeout kills swanctl and falls through to `ipsec stop` (SIGTERM the daemon directly).
- **v0.9.14.93** — macOS IPSec disconnect: kill charon entirely (`ipsec stop`) instead of only `swanctl --terminate`. Charon's userspace IKE_SA / DPD timers can otherwise reinstall kernel SAs via rekey between our flushes.
- **v0.9.14.90** — macOS charon-restart: also flush kernel SADB (`setkey -F`) and SPD (`setkey -FP`) between stop and start. Without this, orphan kernel SAs from the dead charon survived and routed traffic — fresh charon's `swanctl --list-sas` showed 0 bytes while user's traffic still flowed via the orphan SA.
- **v0.9.14.78** — Tunnel-health pill defensive gate: pill now hidden whenever `connected == false`, even if the singleton monitor's state-flow still holds a stale value. Closes a UI glitch where the pill could remain visible after disconnect if the connected→disconnected transition's stop-event was missed. **In-app Help screen** added: 5th bottom-bar icon opens a native-rendered view of this very document, fetched live from `www.privycs.com/docs/desktop-client.md`.
- **v0.9.14.77** *(Android only — desktop unchanged)* — task-swipe-from-recents survival on aggressive Android OEMs.
- **v0.9.14.76** *(Android only — desktop unchanged)* — widget v6 + bullet-proof "{" defenses.
- **v0.9.14.75** *(Android only — desktop unchanged)* — Per-App-VPN system apps + foreground keepalive.
- **v0.9.14.73** — Connect-on-Demand bullet-proofing: the "Only these SSIDs" / "Except these SSIDs" rules now refuse to act on an empty/unknown SSID (was silently treating empty as "no match" and letting connects through that should have been blocked). Default-route classifier got VPN-aware so a tunnel-driven utun/tun/wg/ipsec interface is no longer mis-counted as "ethernet" when reading network type.
- **v0.9.14.66** — **Multi-protocol failover.** When a connection has more than one protocol config (e.g. one WireGuard `.conf` + one IPSec `.sswan` under the same connection name), the tunnel-health monitor's recovery loop rotates protocols on persistent failure: WireGuard → IPSec → OpenVPN → repeat with 5-min cooldown if all three fail. Plus parallel-tunnel zombie cleanup so a stuck old protocol can no longer block the new one.
- **v0.9.14.64–65** — macOS sleep/wake recovery for IPSec: NSWorkspace power-event hook (cgo Objective-C bridge with `-x objective-c -fobjc-arc` CFLAGS) reconnects within ~1 s of wake instead of waiting for the periodic tunnel-health probe; caffeinate-based display-sleep prevention while a tunnel is up.
- **v0.9.14.62–63** — macOS + Linux IPSec traffic stats now populated from `swanctl --list-sas` byte counters; macOS swanctl conf hardened for sleep/wake survival (autosuspend → off, periodic DPD).
- **v0.9.14.58–61** — macOS IPSec backend pivot: dropped the Apple-Stack/AppleScript path entirely (TCC-blocked on Sequoia for unsigned apps) and made **Homebrew swanctl** the sole macOS backend. Auto-starts charon via `ipsec start` from the privileged helper when needed; PPK + DNS-override + split-tunnel CIDRs all wired through swanctl conf.
- **v0.9.14.49** — macOS Pro IPSec on Apple-Stack path: split-tunnel CIDR routing, RFC 8784 PPK via Homebrew swanctl, DNS-override, lifecycle cleanup. *(Apple-Stack path retired in v0.9.14.58.)*
- **v0.9.14.45** — **Tunnel-health pill + auto-recovery for single connections** (was pool-only). Pill visible at the bottom of the Connect card. Recovery is a disconnect-then-reconnect for single connections; for pools it rotates to the next member. Defensive panic-recovery on macOS network callback to avoid main-loop crashes.
- **v0.9.14.46–47** — Post-quantum IPSec: macOS desktop IPSec generates a `.mobileconfig` from `.sswan` and hands it to Apple's IKEv2 stack (path A retired in v0.9.14.58); Linux/Windows desktop continue with strongSwan/swanctl (path B). RFC 8784 PPK plumbing on Linux + Windows via swanctl.
- **v0.9.14.20–44** — macOS desktop hardening (24 micro-fixes during the v0.9.14.x macOS-OpenVPN/WireGuard/IPSec ride): in-process wireguard-go to replace wg-quick (avoids the LaunchDaemon detection that closed the wireguard-go socket), launchd-PATH-aware binary lookup for Homebrew installs, OpenVPN log+pid pre-creation with mode 0644 so the user app can read them, traffic-stats parsed from `netstat -ibn`, ⌘Q wired through AppMenu, helper-install via temp file + osascript, find Homebrew-installed wg/wg-quick + extend launchd PATH, codesigning + notarization scaffold (dormant until Apple Dev secrets are populated).
- **v0.9.14.4–14** — DNS preset picker (Cloudflare, Quad9, NextDNS, AdGuard, Google) with brand-coloured badges in the dropdown. Available globally (Settings), per-pool, and per-single-connection. Test button probes the resolver over the active tunnel.
- **v0.9.14.0** — Backup schema **v4** carries per-network auto-tunnel rules in encrypted backups; v3 backups still restore cleanly with empty rules.
- **v0.9.13.0–1** — **Per-network rules engine** (Settings → Network Rules) with SSID-, BSSID-, and Mobile-key matching and four action types (disconnect / connect / use-connection / use-pool). BSSID-trust defends against rogue/evil-twin SSID spoofing. **Tunnel-health UI** made visible on Settings + Connect screens.
- **v0.9.13.4** — EMERGENCY desktop kill-switches: rules-engine ping-pong-loop guard, pool keepalive bounded, tunnel-health-recovery gating against COD-off.
- **v0.9.12.0** — **Tunnel Health Monitor (Phase 1)**: periodic ICMP-ping liveness check on desktop (every 60 s), three-strike-out → Recovering, recovery loop drives a disconnect-then-reconnect for single connections / next-member-pick for pools. Three modes: Off / Auto / Active.
- **v0.9.11.68–70** — DNS-Override Tier 1+2: validation, presets, Test button, per-pool override, per-single-connection override, Private-DNS hint banner.
- **v0.9.11.55** — Per-pool client-side split tunnel (WireGuard + OpenVPN, IPv4 + IPv6) with "Exclude private networks" preset.
- **v0.9.11.46** — Pool implementation hardening (18 audit findings closed): synchronous persistence of active/pending member, rotation-alarm sequence counter against manual+scheduled races, Kill-Switch-engaged no longer falsely marks members unreachable, recently-flapping members soft-deprioritised, battery-saver state changes re-arm schedule live, country cache invalidation on network change.
- **v0.9.11.34** — Pool Detail surfaces unreachable members with an amber **Unreachable** badge, a per-row tint, and a header counter ("12 unreachable"). **Reset all** link clears every flag in one persisted write so you do not have to wait for the 30-minute TTL when you know the network came back. Tooltip on each badge carries the failure reason and timestamp.
- **v0.9.11.33** — Pool resilience against dead servers: three-attempt retry loop on `Up()` failure, post-connect WireGuard handshake health-check (poll `latest-handshake` every 500 ms for 5 s), pre-warm reachability probe (DNS + TCP-Dial). Members get a 30-min unreachable TTL; if the whole pool is filtered out, all flags reset to keep the rotator usable through laptop sleep / WiFi switch
- **v0.9.11.32** — Cold-start UX: the Pool indicator card renders on the very first Vue frame via a synchronous `BootstrapState` snapshot + `pool:bootstrap` event, no longer blocked behind the slowest of four IPC calls. Loading toasts surface SelfIP detection ("Detecting your location...") and MMDB country backfill ("Loading exit-point countries X / Y"). Go runtime bumped to 1.25 (1.23 left security support when 1.25 shipped)
- **v0.9.11.31** — Pool rotation tick adopts the pre-written `.conf` instead of writing it again — file write removed from the critical path
- **v0.9.11.30** — Pool pre-warm now writes the next slot's `.conf` to disk 60 s before rotation (in addition to picking the next member), so the rotation tick only does service install + handshake
- **v0.9.11.29** — Pool pre-warm: 60 s ahead of each scheduled rotation the client picks the next member, persists `PendingMemberID`, and the UI shows "Next: <name>" alongside the countdown
- **v0.9.11.27** — Pool slot alternation A/B (each rotation uses the opposite slot — eliminates same-name service-registry races); custom rotation interval in addition to the presets
- **v0.9.11.24** — Stable per-Pool tunnel name (`privycs-pool-<id8>-<slot>`) replaces per-member naming so the OS service registry stays clean across hundreds of rotations
- **v0.9.11.23** — Round-Robin actually rotates the OS tunnel now (previous version only updated metadata; the connect short-circuit on "tunnel already running" is now bypassed by a forced disconnect-then-reconnect cycle)
- **v0.9.11.22** — Pool restored at startup, Welcome screen no longer flashes on cold start, fewer disk writes during rotation
- **v0.9.11.13** — Round-Robin auto-pins to the user's home region (Europe / North America / Asia / etc.) — prevents the rotation from pinballing across continents on each tick
- **v0.9.11.x** — Initial Connection Pool feature: virtual connection wrapping multiple endpoints, three policies (Geo-Nearest, Random, Round-Robin), `.zip` archive import with progress toast, country flag rendering via SVG, "Currently: <member>" indicator on the Connect screen, dedicated Pool Detail view
- **v0.9.10.32** — Pre-connect warning when Connect-on-Demand is enabled but no rule matches the current network — Cancel aborts the connect intent, **Connect anyway** proceeds with the user accepting that COD will tear the tunnel down again
- **v0.9.10.31** — Kill Switch engages on user-initiated disconnect with a 3-second NDIS-settle delay (Windows BSOD avoidance); Pause auto-reconnects after expiry when the user connected manually; OpenVPN and IPSec traffic stats now match across all installed driver variants (variadic adapter-name lookup); public Disconnect cancels an active Pause
- **v0.9.10.30** — Pause UI strengthened (blue pill with PauseIcon + Resume-Now banner) and Pause is now respected by the network-monitor loop so Connect-on-Demand cannot instantly override it; 1 min and 3 min options added
- **v0.9.10.29** — Closed Android-parity gaps: connection-switch with auto-reconnect, hardcore Kill Switch UI lock, per-protocol brand-coloured pills (WireGuard red, OpenVPN orange, IPSec blue), defensive KS re-arm on Status() poll, picker is KS-aware and warns on impossible reconnects
- **v0.9.10.27–28** — SSID detection on locked-down enterprise Windows: four-path lookup ending at WLAN profile XML files, which bypass the Location GPO entirely
- **v0.9.10.13–22** — Cross-platform Sinkhole driver ported from Android (Linux iptables / macOS pf / Windows WFP via privileged helper), Connect-on-Demand overhauled with cross-platform SSID-roam events, locale-independent network-type detection, "Any network" trigger
- **v0.9.10.0** — Initial unified version with WireGuard + OpenVPN + IPSec, encrypted local backup, QR import, system tray, light/dark themes

Complete changelog and release notes on the [GitHub Releases page](https://github.com/hoep/privycs-vpn/releases).

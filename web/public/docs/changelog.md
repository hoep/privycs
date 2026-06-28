# Changelog

All notable changes to Privycs are documented here. Versions follow semantic versioning: `major.minor.patch.build`.

---

## v0.9.4.61 (2026-06-28) -- Current Release

### Maintenance

Internal code-quality and build-tooling improvements only -- no functional or
user-facing changes since 0.9.4.60. The Go codebase is now fully clean under the
project's linter suite, and a release-publishing script bug was fixed.

---

## v0.9.4.60 (2026-06-28)

### Fixes

- **Dashboard live updates** -- fixed a session-validation bug that could reject a
  valid token on the realtime WebSocket connection, so live dashboard and metrics
  updates now authenticate reliably.
- **IPSec audit log** -- IPSec interface control actions (create / start / stop /
  restart) are now recorded in the audit log; previously these events were silently
  dropped.
- **User deletion** -- deleting a user now also removes that user's personal
  settings, leaving no orphaned data behind.

### Security

- Updated the STUN/TURN/DTLS networking stack (pion) to patch a DTLS
  authentication-key vulnerability (GO-2026-4479).

---

## v0.9.4.59 (2026-06-27)

### Faster site-to-site routed connections

Fixed a path-MTU issue that throttled TCP throughput for traffic routed through
site-to-site tunnels whose remote endpoint is reached over IPv6. The gateway now
tells each agent the role of every WireGuard interface, so the agent applies the
MSS fix precisely to the routers that need it and leaves the others running at full
speed. Previously the fix relied on interface naming, which could both miss some
routers (no fix where it was needed) and over-restrict others (slower than
necessary).

### More robust routing after restarts

Each agent now tracks the role of every interface authoritatively and has it
restored by the gateway on reconnect, instead of inferring it from interface
names. This removes a class of name-dependent edge cases in routing and firewall
handling and makes behaviour consistent across server restarts.

---

## v0.9.3.103 (2026-06-13)

### VPN setup dialogs and geo maps rebuilt on the console design

Every VPN create/configure dialog now uses the console design with a live
configuration preview:

- **WireGuard, OpenVPN and IPSec setup wizards** -- a guided multi-step flow with a
  step rail and a live config preview (`server.conf` / `swanctl.conf`) that updates
  as you type. The OpenVPN wizard adds a Stealth Mode switch that disguises the
  tunnel as ordinary HTTPS over TCP 443.
- **WireGuard, OpenVPN and IPSec expert dialogs** -- full single-view configuration
  split across tabbed pages so nothing scrolls off-screen, each with its own live
  preview.
- **Create Template flow** -- the protocol/type picker and all six template form
  dialogs (WireGuard, OpenVPN, IPSec; simple and extended) rebuilt to match.
- **Geographic distribution maps** (Exit Points and the Connections overview)
  redesigned as a dark map panel with glowing markers, animated routes and a status
  legend.

Also: a hover glow on every VPN stat card, the Exit Points stat strip on a single
row, and a fix for the clipped Migration Jobs progress bar.

---

## v0.9.3.83 (2026-06-13)

### Every VPN list page rebuilt on the console design

The remaining VPN list pages were migrated to the console design system, matching
the unified interfaces page: Exit Points, Certificates, IPSec Interfaces, IPSec
Clients, OpenVPN Interfaces, OpenVPN Clients, and WireGuard Peers -- table and card
views with console tables, KPI strips, icon-chip card headers, Headless-UI filters,
and the violet AmneziaWG mark throughout. The per-page Templates tabs and the
embedded Exit Points tabs were migrated too.

---

## v0.9.3.80 (2026-06-13)

### Unified Connections rebuilt on the console design (all tabs)

The VPN Connections page and every tab -- Connections, Connect, Templates,
Site-to-Site, Gap Analyzer, Migration Jobs -- were migrated to the console design
system: console tables and cards, icon-chip card headers, tab icons, Headless-UI
filters, and the violet AmneziaWG mark throughout. Table and card views match the
unified interfaces page.

### Guided WireGuard/AmneziaWG interface wizard redesigned

The "Create WireGuard Interface" setup wizard was rebuilt as a four-step guided
flow (Use Case, Configuration, Network, Review) with a step rail, use-case cards, a
live recommendation summary, and a review table -- existing logic and validation
preserved.

### Fixed

- The interface wizard now correctly detects AmneziaWG capability when an agent is
  selected (the DPI Bypass toggle no longer stays disabled on capable agents).
- The advanced (expert) interface dialog and its live config preview now follow
  light/dark mode (they were stuck dark in light mode).
- IPv6 NAT now defaults to on in the advanced interface dialog.
- Add Digital Twin dialog: consistent input/dropdown font sizes.

---

## v0.9.3.72 (2026-06-13)

### Add Interface: redesigned advanced WireGuard/AmneziaWG dialog

The expert (advanced) Add-Interface dialog for WireGuard/AmneziaWG was rebuilt on the
console design system as a two-column layout: the form (Identity, Behavior, Network
Addresses, Advanced Options) alongside a live config-preview sidebar that renders the
generated interface `.conf` as you type, with a copy button and a summary of role,
mode, NAT and autostart. All existing functionality is preserved -- role/mode selection
with per-role NAT behaviour, overlay-provider routing, NAT toggles, hook scripts,
firewall mark, routing table, and AmneziaWG/DPI-bypass with kernel-module availability
checks.

---

## v0.9.3.70 (2026-06-13)

### Fixed: interface autostart toggle now persists

Toggling autostart on a WireGuard/AmneziaWG or OpenVPN interface from the unified
interfaces view enabled or disabled the service on the agent correctly, but the new
value was never written to the database -- so the toggle reverted to its old state
on the next load (only the IPSec path persisted). Both paths now save the autostart
state to the database.

---

## v0.9.3.69 (2026-06-13)

### Fixed

- VPN Interfaces card view: removed a stray blue ring drawn around each protocol
  logo (a generic `ring` class was colliding with the framework's ring utility).

---

## v0.9.3.68 (2026-06-13)

### VPN Interfaces, dialogs, and a unified card-header style

The VPN Interfaces page was rebuilt on the console design system in both table and
card view -- sortable headers and digital-twin clusters preserved, Headless-UI
filters, and the correct violet AmneziaWG mark throughout. The Add Interface and
Add Digital Twin dialogs were restyled to match. Across the Dashboard, Sites and
VPN overview, all card headers now share one style (a teal icon chip + mono label).
Inter and Fira Code are now self-hosted, so the typography renders identically
regardless of the font CDN.

### Smaller fixes

- The Dashboard "System Health" card shows a healthy/degraded status chip (matching
  Site Health) instead of a static label.
- Site Health ranking: removed a duplicate header; the hint text moved into the
  panel header.
- Per-agent connected-clients charts start at a sensible baseline (not zero) and
  downsample to ~5-minute spacing, so differences between bars are visible.

---

## v0.9.3.59 (2026-06-12)

### Major UI overhaul: one console design system across the app

The Dashboard, Sites (and its tabs) and the VPN overview were rebuilt on a single
console design system -- consistent panels and KPI strips, spline charts, segmented
time filters that are now remembered across visits, and a reworked sidebar, top bar
and toasts. The VPN overview gains a Protocol Mix donut (WireGuard, AmneziaWG,
OpenVPN, IPSec; connected vs. disconnected) plus "Most Active Clients" and "Most
Active Interfaces" panels showing today's up/down traffic per peer and interface
across every protocol.

### Gateway

- Site-health ranking in the consolidated view is now time-range aware, reading the
  matching aggregated rollup table per range instead of recomputing on each request.
- New endpoint behind the VPN "Most Active" panels: today's top talkers across
  WireGuard, OpenVPN and IPSec, with exit points excluded.

---

## v0.9.3.28 (2026-06-11)

### Changed: site-to-site keepalive/MTU are plain number inputs (create + edit)

Keepalive and MTU now use the `NumberInput` (up/down) component in both the create
wizard and the edit modal -- no slider, no dropdown. The create wizard exposes them
too, defaulting to 25s / 1420; the edit modal pre-fills the link's saved values
(falling back to 25 / 1420 if absent).

---

## v0.9.3.27 (2026-06-11)

### Changed: site-to-site keepalive/MTU use range sliders (not dropdowns)

Replaced the keepalive/MTU preset dropdowns from v0.9.3.26 in the edit-link modal
with range sliders plus a `NumberInput` for exact entry -- matching the peer-template
pattern. Keepalive 0-120s on the slider (any value via the input); MTU 1280-1500 on
the slider (any value via the input). The wider dialogs (`max-w-4xl`) stay.

---

## v0.9.3.26 (2026-06-11)

### Changed: wider site-to-site dialogs; keepalive/MTU as Headless-UI listboxes

The create-link wizard and the edit-link modal are widened (`max-w-4xl`) so the
per-site network selectors have room. In the edit modal the Persistent Keepalive
and MTU number inputs are replaced with `AppListbox` (Headless-UI) dropdowns with
sensible presets (keepalive 0/15/25/60s; MTU 1420/1380/1280/1500).

---

## v0.9.3.25 (2026-06-11)

### Added: actionable "Install kernel module" button on the VPN-software cards

The WireGuard and AmneziaWG cards now show an "Install kernel module" button (above
the manual commands) when the module is missing but installable -- not loaded and
the host is not a container. It triggers the agent's existing install (AmneziaWG: a
DKMS build) via `/vpn-software/install`, regardless of whether userspace tools are
already reported as "installed". Previously the install action was only offered when
nothing was installed at all, so a tools-present-but-module-missing host had no
in-UI way to install just the kernel module.

---

## v0.9.3.24 (2026-06-11)

### Added: per-protocol manual kernel-module install commands on the VPN-software page

The WireGuard and AmneziaWG cards on `/sites/{agent}/config/vpn-software` now show a
collapsible "manual install commands" block (with a copy button) when the kernel
module is missing but installable -- i.e. not loaded AND the host is not a container.
The block lists the exact shell commands (AmneziaWG: the Amnezia PPA + DKMS build,
selecting `proxmox-headers` for `-pve` kernels else `linux-headers`; WireGuard:
`modprobe` / package install). It stays hidden inside LXC containers, where the
module is provided by the host.

---

## v0.9.3.23 (2026-06-11)

### Fixed: site-to-site / routing traffic was dropped by the access-control firewall

The routing-role PostUp appended its FORWARD ACCEPT rules (`iptables -A FORWARD`),
placing them AFTER the PRIVYCS-ACCESS ACL chain (per-client default-deny). That
chain dropped site-to-site forwarded traffic before it reached the accept rules --
so a remote site could establish the tunnel (handshake + traffic flowed) but could
not actually reach hosts on the other site's LAN. The rules are now INSERTED at the
top of FORWARD (`iptables -I FORWARD 1`), before the ACL, so routed/site-to-site
traffic is forwarded. Re-create existing site-to-site links to pick up the
corrected rules.

---

## v0.9.3.22 (2026-06-11)

### Changed: site-to-site is now a proper server/client model with a user-defined tunnel network

Site-to-site links now match the standard WireGuard site-to-site model. You define
one shared virtual tunnel network and each side's gateway IP within it (e.g. Site A
= 10.100.50.254/24, Site B = 10.100.50.253/24, both in 10.100.50.0/24), and pick
which side is the server (listens) vs the client (dials it with a keepalive). Each
interface's Address is its gateway IP in the shared network; each peer's AllowedIPs
is the remote gateway /32 plus that side's LANs. The wizard and edit modal gain a
"Tunnel Address (CIDR)" field per site and a server/client selector. Verified
end-to-end: create and edit both reach a handshake with traffic flowing.

---

## v0.9.3.21 (2026-06-11)

### Changed: site-to-site network picker shows a single list per site

The NetworkSelector's redundant "Networks Behind Peer" half is now hidden in the
site-to-site wizard and edit modal (new `hidePeerSection` prop, default off so the
peer dialogs are unchanged). Each side shows one "Networks behind this site" list;
the routing already derives each peer's AllowedIPs from the opposite site's list,
so no routing change was required.

---

## v0.9.3.20 (2026-06-11)

### Changed: site-to-site network picker now uses the shared NetworkSelector

The site-to-site create wizard and edit modal now use the same NetworkSelector
component as the peer dialogs, sourced from the curated network catalog
(`/api/v1/networks`), instead of the route-discovery-based picker that surfaced
individual client routes.

---

## v0.9.3.19 (2026-06-11)

### Fixed: site-to-site tunnels now actually connect (peer written into the config)

The wizard deployed each interface's `[Interface]` config and then added the
remote peer only via `wg set`, so the peer was never written into the interface's
config file. The agent reconciles the live interface against that config file, so
the peer was dropped on the next sync and the tunnel never completed a handshake.
The `[Peer]` block is now written into the deployed config (as for shielded
clients), so the tunnel connects and survives reloads/reboots. Editing a link
re-deploys both sides the same way, so changed networks take effect immediately.

---

## v0.9.3.18 (2026-06-11)

### Added: site-to-site network picker (select discovered networks); fixed a delete race

- The site-to-site create wizard and edit modal now let you SELECT each site's
  networks from the agent's actually-discovered routes (route discovery) instead
  of typing CIDRs by hand. Default routes and the transit pool are filtered out,
  and a custom-CIDR fallback remains for networks the agent has not discovered.
- Fixed a status-update race: deleting a link while an asynchronous (re)deploy was
  still in flight could resurrect the deleted link row. Status updates now skip
  links already marked deleted.

---

## v0.9.3.17 (2026-06-11)

### Added: site-to-site links are now functional, editable, with a live sidebar badge

The site-to-site quick-link wizard previously generated broken WireGuard configs
(it used each site's LAN subnet as the interface address, so traffic never
entered the tunnel) and offered no way to edit a link. Now:

- Each link gets a dedicated /30 transit subnet (from a reserved pool); the two
  interfaces use proper tunnel IPs (/32) and the peers route the transit IP plus
  each site's subnet/LANs, so the tunnel actually carries LAN-to-LAN traffic. The
  routing PostUp (IP forwarding) was already correct.
- Links can be edited (`PUT /api/v1/site-to-site/links/{id}`): changing the routed
  subnets/LANs re-applies only the peers and preserves the existing interface keys
  and ports, so there is no key churn and no orphaned peers.
- Subnet overlap is validated with a real CIDR check; link status is finalized
  from an actual WireGuard handshake observation instead of a blind timer.
- The sidebar shows a live count badge for active site-to-site links, updated over
  the WebSocket broadcast whenever links are created, edited, or deleted.

(Migration `046_site_to_site_transit_subnet.sql` adds the `transit_subnet` column.)

---

## v0.9.3.16 (2026-06-11)

### Fixed: WireGuard client config differed between download paths (excluded networks)

A shielded WireGuard client's [Peer] AllowedIPs were computed inconsistently
across the config endpoints: the admin download applied the client's excluded
networks (narrowing AllowedIPs so excluded/local networks stay off the tunnel),
while the unified connections API and the connect-enrollment endpoints shipped a
hardcoded full tunnel (`0.0.0.0/0, ::/0`) and silently dropped the exclusions.
The same peer therefore got a different config depending on which endpoint
generated it. All paths now share one helper that subtracts the excluded
networks from the base AllowedIPs, so every download is identical.

### Fixed: QR code generation failed silently for large configs

A config with many excluded networks expands AllowedIPs past a QR code's byte
capacity. The download dialog now retries at the highest-capacity error-
correction level and, if the config still doesn't fit, shows a clear message
pointing to the file download instead of leaving a blank QR canvas.

---

## v0.9.3.15 (2026-06-11)

### Fixed: shielded clients created from a template had no connectivity

A shielded VPN client created from a peer template (with no manually assigned
exit) relies on connect-time auto-routing to pick an exit. That path stored the
already-resolved provider interface as the routing rule's server interface
instead of the client's own (shield) interface. On the next connect the reader
dereferenced it a second time and got NULL, so geo/region/latency exit selection
found no exit and no overlay route was built -- the client connected but had no
internet. The rule now stores the client interface, matching the
manual-assignment path that all other peers already used.

### Fixed: a new agent could end up with no Suricata ruleset

Some distributions ship Suricata without `suricata-update` (the ruleset
downloader). The agent previously skipped rule updates silently when it was
missing, leaving the sensor with zero rules ("ruleset cannot be downloaded").
The agent now installs `suricata-update` on demand (distro package first, then
pip with a PEP 668 fallback) before fetching rules.

---

## v0.9.3.14 (2026-06-11)

### Fixed: shielded WireGuard clients routed through an OpenVPN exit had no connectivity

A shielded WireGuard client whose nearest geo-selected exit is an OpenVPN exit
(cross-protocol routing) failed to come up. The OpenVPN-exit lookup queries
referenced database columns that had been renamed in an earlier schema
consolidation (`namespace` -> `network_namespace`, `is_enabled` -> `is_active`),
so the lookup errored and the overlay routing was never established. The queries
now use the current column names; the same drift also affected exit-health and
interface-count queries, which are fixed too.

### Changed: per-client network fields now match the interface role

The network configuration offered for a peer/client now depends on its parent
interface role:
- Shielded clients (overlay-client interfaces) configure **Bypass** and
  **Excluded** networks.
- Routing / server / client interfaces configure **networks behind server** and
  **networks behind peer**.
Previously these were mixed -- shielded-client templates and dialogs were missing
the Excluded-networks selector and wrongly offered "networks behind peer". Also,
excluded networks were silently dropped when a peer was created (only bypass was
persisted); they are now saved, and carried over correctly when a peer is created
from a template.

---

## v0.9.3.13 (2026-06-11)

### Changed: code-quality tooling -- unhandled-error cleanup and a focused lint gate

Internal hardening (production-readiness Tier 1.3). Every unhandled-error
(`errcheck`) finding in non-test code is now either handled or explicitly ignored
with intent, so the linter passes clean on that check. The golangci-lint
configuration was tuned from a noisy 2451-finding state down to a focused
production set: opinionated style/experimental checks that flag nitpicks rather
than bugs were dropped, leaving the correctness-oriented linters. Import grouping
was normalised across the Go sources. No runtime behaviour changed.

---

## v0.9.3.12 (2026-06-10)

### Fixed: shielded-client bypass networks self-heal after a routing-interface reconnect

Per-client bypass networks reachable through a routing interface (a site-to-site
WireGuard link) could silently stop working. The shared bypass routing table is
built from a snapshot of the host's routes; a routing interface that reconnected
AFTER the table was built added its LAN routes only to the main table, and nothing
re-synced them into the bypass table unless an unrelated bypass-config change
happened to rebuild it. The per-client bypass rules then pointed at the bypass
table with no matching route, so the internal LANs became unreachable. The agent
now reconciles the bypass routing table in its periodic self-heal loop (alongside
the namespace return-route refresh), so the table re-converges within a few minutes
of any interface restart -- regardless of which interface restarted -- instead of
depending on a config change to fire.

---

## v0.9.3.11 (2026-06-10)

### Added: Full reverse-proxy configuration for Web Access resources

Web Access resources gained a complete per-resource reverse-proxy configuration
(comparable to Nginx Proxy Manager), exposed through a new tabbed editor.

- **Path handling** (`path_mode`): `redirect` (default — redirect once to the
  target path, then proxy transparently; the compatible choice for apps that mix
  a sub-path UI with root-level API/assets), `rewrite` (mount a sub-path at the
  subdomain root for apps that live entirely under one path), or `none`.
- **Response rewriting**: Set-Cookie domain/path and Location redirects are
  rewritten to the proxy host, so sessions stick and redirects stay on the
  subdomain; optional HTML/CSS/JS body URL rewriting.
- **TLS to target**: per-resource skip-verify, custom CA and SNI for internal
  https backends with private or self-signed certificates.
- **WebSocket, response streaming, timeouts**, custom request/response headers,
  host mode, corrected forwarded headers (real client IP plus
  X-Forwarded-Prefix/Port/Proto), per-resource rate limiting, common-exploit
  blocking, basic-auth injection (stored encrypted), HSTS, static-asset caching,
  and path-based custom locations.
- Health checks now honour the per-resource TLS options, so an https backend with
  a self-signed certificate no longer reports unhealthy while the proxy works.

### Fixed: sub-path apps and redirect loops behind Web Access

Apps served under a sub-path (or behind their own redirects) previously broke
because only the root request was adjusted. The new path modes mount or redirect
correctly, and a `redirect` path mode with an empty or `/` target path is now a
no-op instead of an infinite redirect loop.

---

## v0.9.3.7 (2026-06-10)

### Added: Gap-Analyzer compares all VPN protocols

The twin Gap-Analyzer (Connections > Gap Analyzer) only listed WireGuard /
AmneziaWG interfaces in the parent and clone selectors — OpenVPN and IPSec
interfaces were missing, so those twins could not be compared. It now supports
all three protocols. Each protocol pairs its source and clone clients by its own
rename-stable identity (WireGuard by public key, OpenVPN by certificate serial,
IPSec by IKE remote identity) and compares the protocol-appropriate fields
(virtual IPs, routed/peer/server networks, and bypass/excluded networks). The
one-click manual sync stays WireGuard-only; for OpenVPN and IPSec the analyzer
shows the differences and notes that twin auto-sync keeps the clone aligned.

### Fixed: IPSec twin client sync now propagates all client settings

When an IPSec interface is twinned, per-client edits on the source did not fully
reach the clone: the server-networks field and the per-client bypass/excluded
networks were never synced. Both are now mirrored to the clone, matching the
WireGuard behaviour. The bypass/excluded set is diff-checked, so the periodic
twin backstop only writes when the sets actually differ.

### Added: IPSec Android public-cert profiles carry the full public chain

For publicly-trusted (Let's Encrypt) IPSec interfaces, the Android profile
(`.sswan`) now embeds the full public certificate chain (intermediates plus the
self-signed root) in a dedicated field. A strongSwan-based client can import the
intermediates into its own trusted-certificate store, which is the path to
validating the public server certificate when the client cannot obtain the
intermediates from the server handshake or a certificate-authority fetch.

---

## v0.9.3.6 (2026-06-09)

### Fixed: IKEv2 public-cert server now transmits the complete trust chain

The publicly-trusted IKEv2 server certificate was sent as the leaf only, without
its intermediate chain. Apple's native client and the Android client could not
build a path from the leaf to a trusted root, so the handshake failed immediately
after the server authenticated (the client dropped the SA). The server now sends
the full chain.

- The certificate provisioner appends the self-signed Let's Encrypt root
  (ISRG Root X1, read from the host trust store) to the agent's swanctl CA store.
  strongSwan only emits the intermediate chain once it can build a path to a
  loaded self-signed anchor; with the root present it transmits leaf plus
  intermediates and clients validate the full path. The deployed server
  certificate stays leaf-only (no chain self-inclusion that would shadow the
  intermediate's CA role).
- Linux and Windows client profiles embed the Let's Encrypt root as the server
  trust anchor.
- Android (`.sswan`) profiles embed the server trust anchor and now use a
  deterministic profile UUID. The Android client keys its installed client
  certificate by the profile UUID, so a stable UUID lets a re-downloaded profile
  reuse the existing KeyChain install instead of forcing a re-import each time.
- iOS and macOS continue to validate via the system trust store (no embedded CA).
- The client P12 bundle additionally carries the full public chain, for
  strongSwan-based clients that import every P12 CA certificate into their trust
  store.
- Transmitting the intermediate chain in IKE_AUTH requires strongSwan 6.x on the
  agent host. Agents still on strongSwan 5.9.x send only the leaf certificate, so
  clients that cannot obtain the intermediates themselves need a host upgrade.

### Changed: consistent settings page header

The Settings and User Settings pages used a bordered header bar that differed
from every other page. Both now use the standard borderless page header, so the
header style is consistent across the application.

---

## v0.9.3.4 (2026-06-09)

### Added: publicly-trusted IKEv2 server certificates (iOS/macOS Personal VPN)

IPSec/IKEv2 interfaces now present a publicly-trusted (Let's Encrypt, RSA) server
certificate, so Apple's native IKEv2 client -- which validates the server cert
against the system trust store and cannot pin a private root -- connects without
a "certificate untrusted" failure. Client-certificate authentication is
unchanged (still the self-signed Privycs client CA); only the server identity
becomes public.

- Each interface gets a dedicated hostname (`<interface>.<agent-fqdn>`) used as
  the server cert SAN, the IKE identity (remote.id) and the client's server
  address -- all exact-match. Multiple interfaces per agent get distinct
  subdomains with no identity collision.
- A gateway provisioner issues and renews the RSA certs automatically via the
  configured ACME DNS-01 challenge and redeploys them to the agents (daily,
  idempotent). Twin clones inherit the scheme automatically.
- swanctl uses split auth: the public chain for the server, the self-signed
  Privycs CA for client validation, and `send_cert = always` (Apple does not
  send a certreq).
- Client profiles are public-cert-aware: iOS/macOS rely on the system trust
  store (no embedded CA), while strongSwan profiles (`.sswan` / Linux / Windows)
  embed the public chain.

### Fixed: bypass vs excluded networks in IPSec client profiles

The Windows profile generator merged bypass networks into the client-side
exclude list, routing bypass traffic out the client's local network instead of
the server. Now -- matching WireGuard across all four client stacks -- only
EXCLUDED networks go into the client profile (client-side egress), while BYPASS
networks are handled exclusively by agent-side routing (server-side egress).

---

## v0.9.3.3 (2026-06-09)

### Fixed: IPSec digital-twin clone presented the source domain as its IKE identity

When an IPSec interface was cloned as a digital twin onto a second endpoint, the
clone re-used the source endpoint's domain in its IKE identity (`local_id`)
instead of its own. The generated client profiles (`.sswan` / `.mobileconfig`)
therefore carried a `remote.id` whose domain did not match the clone endpoint's
server certificate, and iOS/macOS IKEv2 rejected the tunnel at authentication
(the remote address was already re-pointed correctly; only the identity was not).

- The twin identity derivation now re-homes the `local_id` onto the clone's own
  `public_fqdn` (`<iface>.<clone-domain>`), so `remote.id` and `remote.addr`
  share a domain and the freshly issued server certificate's SAN covers both.
- IP-address endpoints and twins without a known `public_fqdn` fall back to the
  previous interface-name-prefix behaviour.
- A twin re-sync never overwrites the corrected identity (the autosync engine
  deliberately does not propagate `local_id`).

Note: existing clients of a re-pointed twin interface must re-download their
profile once -- the corrected server identity is baked into the config.

---

## v0.9.3.2 (2026-06-08)

### Fixed
- Login MFA second-factor dialog now blends with the form pane instead of
  rendering as a standalone dark card.

---

## v0.9.3.1 (2026-06-08)

### Added: IPv6 dual-stack VPN tunneling

VPN clients can now tunnel IPv6 alongside IPv4. The change is additive -- v4-only
interfaces and older clients keep receiving byte-identical v4 configs; IPv6 only
appears once an interface is configured with a v6 prefix/pool.

- **WireGuard / AmneziaWG** (the missing piece): the peer allocator now also
  allocates a v6 host address from the interface's IPv6 prefix and the client
  config carries a dual-stack `peer_address` plus `::/0` in `allowed_ips`. The
  server interface brings up its v6 address (wg-quick), enables v6 forwarding and
  NAT66. The endpoint-route IP falls back to IPv6 for v6-only/AAAA endpoints.
- **IPSec (strongSwan)**: the gateway feeds a v6 virtual-IP pool (from the
  configured pool or auto-derived) and the tunnel offers v6 traffic selectors
  (`::/0`) and assigns a v6 virtual IP; v6 bypass CIDRs are honored.
- **OpenVPN**: dual-stack server + per-client v6 address, `route-ipv6 ::/0` and
  `redirect-gateway ipv6` for full-tunnel.

To enable, configure an interface with a v6 prefix/pool and publish an AAAA
record on the endpoint hostname. No schema migration required.

### Changed: admin Console reskin polish

The admin login page now carries the brand panel's teal gradient across the form
side instead of a flat dark-blue block, and protocol brand logos render in their
fixed official colors in both light and dark.

---

## v0.9.2.1 (2026-06-08)

### Changed: admin console reskin

The gateway admin frontend was restyled to the dark "Console" design that
matches the marketing site -- navy-tinted surfaces, teal accent, hairline
borders, Inter/Fira Code. A new "Privycs" UI-theme preset drives the look
through the existing `--ui-*` variables (the gray "Techy" preset stays
selectable), the sidebar gained mono section groups and a glowing teal active
rail, and the header now carries a live status strip (agent counts + gateway
latency + alerts). A ported component recipe library (page headers, stat cards,
tabs, tables, pills, forms, danger zones) was applied across the views, and VPN
protocol marks now use the official brand colors. Reskin only -- routing,
stores, component APIs and data flow are unchanged.

### Fixed: Live Activity feed

The dashboard Live Activity card defaulted to a 1-hour window that looked empty
on idle systems (now 24h), and a burst of Suricata events could saturate the
activity query and crowd out real interface/peer activity -- those events
(which belong to the Security card) are now excluded from the general feed.

---

## v0.9.1.11 (2026-06-07)

### Changed: centralized VPN protocol brand colors into theme tokens

The management UI carried the four VPN protocol brand colors (WireGuard,
OpenVPN, IPSec, AmneziaWG) hardcoded and duplicated across ~210 places --
arbitrary Tailwind classes, inline SVG fills and inline styles -- each with its
own light/dark pair. They are now defined once as `--color-proto-*` CSS
variables (theme-aware light/dark), exposed as a `proto-*` Tailwind color family,
with a small helper for chart/canvas consumers. Brand identity is unchanged; the
colors now adapt to the active theme and changing one is a single edit. No
functional changes.

---

## v0.9.1.10 (2026-06-07)

### Added: redesigned marketing site (landing, app, blog, docs)

The public website was rebuilt around a dark "command-console" visual
identity with an animated network-mesh hero, a live telemetry/agent
console (server page) and an animated device mockup (app page), plus a
light/dark toggle. The blog and documentation sections were restyled to
match and gained real navigation (category-filtered blog index, the full
documentation map with prev/next). Diagrams in the docs and blog now
render natively in the Privycs CI via a tiny dependency-free renderer
instead of the heavy Mermaid library, which bloated the bundle and
errored on named diagram placeholders. Scrollbars across the site were
made unobtrusive.

### Added: "Privycs" / "Techy" theme rename; app fully themed dark/light

The new teal command-console look is now the default **Privycs** theme --
both the UI surface theme and the accent/chart palette. The previous
default was renamed to **Techy**. The management app is fully tokenized
and renders correctly in dark and light.

### Added: TV / set-top device enrollment (RFC 8628 device-code flow)

Devices without a usable browser (TVs, set-top boxes) can enroll by
showing a short user code on screen and confirming it at a `/link` page
in the app, using a scoped enrollment token.

### Added: agent decommission and delete

Agents can be decommissioned (retained for records, no longer managed by
the gateway) and deleted -- deletion is refused while the agent still
owns interfaces -- both from the server detail view.

### Fixed: noisy agent reconnect-race write errors

Benign "use of closed network connection" errors during the brief window
when an agent reconnects are now suppressed/downgraded, and the
underlying write race was closed.

### Fixed: Windows IPSec setup ran in the wrong user context

The Windows IPSec provisioning script now runs in the target user's
context, so the VPN connection lands in the user's profile instead of
the system account.

---

## v0.9.1.5 (2026-06-06)

### Changed: gateway service-layer refactoring (no functional changes)

Internal maintainability release. The gateway codebase was reorganized:
pure validation, defaulting, normalization, and configuration-assembly
logic was extracted from the HTTP handlers into a dedicated,
independently unit-tested service layer. The extraction is
behavior-preserving and byte-identical at every step -- no API
endpoints, request/response shapes, or features changed. The work also
adds characterization tests and a verification harness (apply-path smoke
gates) that guard the VPN configuration paths against regressions.

No action required for operators or clients. Existing interfaces, peers,
and connections behave exactly as before.

---

## v0.9.1.4 (2026-06-02)

### Fixed: OpenVPN-shielded clients lacked periodic IPv6 return-route self-heal

Follow-up to v0.9.1.3. After the AmneziaWG IPv6 fix, an audit of the
other shielded protocols found OpenVPN was the only one without a
periodic self-heal for its exit-namespace IPv6 return routes. OpenVPN v6
return routes were installed at boot (`ReconcileOVNIPv6ReturnRoutes`,
startup-only) and per-connect (cross-protocol Step 4a), but the
5-minute `RefreshAllNamespaceReturnRoutes` reconciler did not cover
them: `getVPNIPv6Subnets` enumerated only WireGuard/AmneziaWG interfaces
plus the IPSec VIP pool, never the OpenVPN `tun` `/64`s. So an OpenVPN v6
return route lost mid-run (e.g. a namespace rebuilt by health recovery
without the gateway re-emitting the cross-protocol command) stayed
missing until the next agent restart, while WireGuard/AmneziaWG/IPSec
self-healed every 5 minutes.

Fix: `getVPNIPv6Subnets` now also enumerates OpenVPN `tun` `/64` prefixes
(via the existing `discoverOpenVPNTunIPv6Prefixes`), so the existing
5-minute reconciler re-installs them idempotently (`ip route replace`,
never `del`). This brings all four shielded protocols
(WireGuard/AmneziaWG/OpenVPN/IPSec) to parity across the three layers:
boot startup, per-connect provisioning, and periodic self-heal.

---

## v0.9.1.3 (2026-06-02)

### Fixed: AmneziaWG-shielded clients had no IPv6 over the privacy-overlay exit

AmneziaWG (AWG) shield clients received IPv4 connectivity through the
privacy-overlay exit but IPv6 was silently dropped, while WireGuard
shield clients worked on both stacks. Root cause: the IPv6 return route
inside each exit namespace (the client /64 routed back through the
overlay veth) was only ever installed by the periodic namespace-route
reconciler, whose interface enumeration matched WireGuard (`: wg`) but
not AmneziaWG (`: awg`) interfaces — so the AWG client subnet was never
added to the desired set and its /64 return route was never installed
or self-healed. IPv4 worked for AWG because the per-client provisioning
path adds the IPv4 return route protocol-agnostically; the IPv6
counterpart step was missing entirely from that path. Reverse-NATed v6
replies therefore fell through the namespace default route out the exit
uplink instead of back through the veth to the client (conntrack
`ASSURED`, client stuck in `SYN_SENT`).

Two-layer fix in the agent:

- **Per-client provisioning** (`setupOverlayClientRoutingCommand`) now
  installs the IPv6 namespace return route plus an IPv6 catch-all
  MASQUERADE at connect time, mirroring the cross-protocol and IPSec
  setup paths. Fully protocol-agnostic via the existing variant-aware
  helpers — covers WireGuard and AmneziaWG identically.
- **Periodic reconciler** now enumerates AmneziaWG interfaces too:
  `getVPNIPv6Subnets` matches `: awg`, `getVPNIPv4Subnets` matches the
  `awg` prefix, and `getWireGuardClientInterfaces` includes
  `awgShield`/`awgMobile` (rewritten to parse the interface name and
  use `HasPrefix`, since `awgShield1` contains the substring
  `wgShield`). This re-installs/self-heals the routes within ~5 min and
  after any namespace rebuild — without ever deleting routes (it uses
  `ip route replace`, never `del`).

Verification inside the exit namespace: `ip -6 route get <client-v6>`
now resolves via the overlay veth instead of the exit uplink. Other
shielded protocols (OpenVPN, IPSec, WireGuard) were unaffected. No
client-side change required.

---

## v0.9.1.1 (2026-05-30)

### Tier-1 §1.3 closed: gosec G104 = 0 + hard CI gate on HIGH/MEDIUM

Minor-version bump (0.9.0 → 0.9.1) marks the closure of the unhandled-
error work item from the production-readiness plan. What looked like
786 outstanding `G104` findings (from a stale 2026-05-10 cache) turned
out to be effectively gone — the May 22 dead-code removal (~32,850
LOC) plus 216 subsequent commits had reduced the live count to 1.
That one was a stray `rows.Close()` in `cmd/gateway/twin_autosync.go`
from v0.9.0.52's twin-propagation helpers; fixed in place by wrapping
in an `if err := ...` block with a `logger.Warning` on failure.

**Eight regressions also fixed.** Tier-0 §0.2 declared
gosec HIGH+MEDIUM = 0 on 2026-05-22 via real fixes + `#nosec`
annotations. Eight new findings had crept in since that triage:

- 2× **G115** in `pkg/logger/logger.go` — `int32(level)` cast where
  `level` is a small `LogLevel` enum (0..5). Annotated with
  rationale; cannot overflow int32.
- 1× **G101** in `cmd/gateway/agent_signing.go` — gosec flagged
  `agentSecretsFile = "/etc/privycs/secrets.env"` as a hardcoded
  credential. Annotated: it's a file path constant, not a secret.
- 1× **G201** in `cmd/gateway/audit_log_api.go` — `fmt.Sprintf` for
  the count query missed the `#nosec` line the sibling Sprintf
  immediately below already had. Annotated.
- 3× **G202** in `cmd/gateway/interface_migration_service.go` — SQL
  concat with `targetTable` / `providerTable` which derive from a
  fixed switch on protocol enum (one of
  `wireguard_interfaces`/`openvpn_interfaces`/`ipsec_interfaces`).
  Annotated.
- 1× **G202** in `cmd/gateway/agent_ip_rules_repository.go` —
  `ternaryString` returns one of two fixed strings; the inner SQL
  `||` operators are PostgreSQL concat, not Go. Annotated.

**New required CI gate.** `.github/workflows/ci.yml` gains a
`security-gate` job that runs `gosec -severity=medium
-confidence=medium ./...` and fails the build on any unannotated
HIGH/MEDIUM finding. The original `security` job stays
`continue-on-error: true` for LOW + govulncheck informational
reporting. Structurally prevents the next Tier-0 §0.2 regression —
new HIGH/MEDIUM either get fixed or get an explicit `// #nosec G<X>
-- <rationale>` annotation (the `#` is mandatory; without it gosec
silently ignores the suppression — see memory
`project_production_readiness_plan`).

Net result: gosec total findings drops from 9 to **0**, and any
future drift requires a deliberate annotation visible in code review.

---

## v0.9.0.59 (2026-05-30)

### Live security signal restored: blocked-threat events + INT32 dependent-FK fix

Two unrelated regressions caused by the 2026-05-28 `crowdsec_decisions.id`
INTEGER->BIGINT migration converge in this release. Both surfaced
together as "Security Events card shows nothing fresh anymore" and
"new auto-bans aren't being recorded".

**Root cause 1 — duplicate-suppression starved the Live Activity card.**
Pre-migration, the `crowdsec_decisions.id` sequence had overflowed
INT32, so every Suricata-triggered ban INSERT silently failed.
`CheckExistingBan` returned `false` for every IP because the ban list
never grew, so every alert re-created its ban and emitted a fresh
`suricata_auto_ban` activity event. Post-migration, the writes
succeeded, the ban list grew to 76k+, and every new alert hit
`already BANNED - duplicate suppressed` and returned silently — no
activity row, no UI feedback. Operators saw a frozen "last security
event 8 min ago" while attacks were still being blocked in real time.

Fix: emit a new `suricata_threat_blocked` activity event on the
duplicate-suppression path so the operator gets the same signal the
old code accidentally produced. Per-IP rate-limited to 1 event per
5 minutes via a package-level `sync.Map` (a per-instance field would
have been reset on every alert because `NewSuricataAutoBanService`
is constructed per-alert in `suricata_websocket_events.go`).
LoadOrStore makes the check-and-set atomic against concurrent
goroutines processing the same IP — a plain Load+Store race let
two emits slip through ~3 ms apart during initial smoke testing.

**Root cause 2 — INT32 overflow on dependent FK columns.**
The 2026-05-28 migration widened `crowdsec_decisions.id` to BIGINT
but missed two dependent columns that store references to it:

- `suricata_auto_bans.crowdsec_decision_id` — still INTEGER
- `suricata_alerts.crowdsec_decision_id` — still INTEGER (live max
  was 2,147,476,586, just 7,061 below 2^31)

Symptom: brand-new Suricata-triggered bans silently dropped from
the `suricata_auto_bans` audit trail with
`pq: value "2347995088" is out of range for type integer`. The
parent `crowdsec_decisions` row succeeded (ban worked), but the
audit/correlation linkage was lost. Migration
`004_widen_decision_id_fks.up.sql` widens both columns; gateway
restart needed to clear lib/pq's cached prepared statement plans.

**Security Events card overhaul.** The card now merges
`suricata_threat_blocked` activity events with active CrowdSec
decisions into a single unified threat stream (no UI distinction
between "ban" and "block"). Real-time WebSocket subscriptions on
`system_activity_update` and `security_ban_created` prepend new
entries instantly instead of waiting for the 30s polling refresh.
200-entry global cap keeps memory bounded.

**Live Activity card cleanup.** `suricata_threat_blocked` events
are filtered out of Live Activity in both the DB-load path AND
the `handleSystemActivityUpdate` WebSocket path — without the
WS-side filter, real-time emits would leak past the DB filter.

**Layout.** Security Events card content now uses
`space-y-3 max-h-96` matching Live Activity, so both cards render
at the same visual height even when stacked on mobile/tablet where
the grid stretch doesn't apply.

**Activity API.** `/api/v1/activity` exposes a new top-level
`signature` field (extracted from `metadata->>'signature'` in the
UNION query) so security entries render with a meaningful headline
like "ET DROP Spamhaus DROP Listed Traffic Inbound group 17"
instead of a generic fallback.

---

## v0.9.0.52 (2026-05-29)

### Full twin PKI rotation parity: IPSec + CRL propagation closes

The remaining four pieces of "PKI rotation propagates through the
cert-clone path" land in one release. Together with v0.9.0.51, twin
autosync now covers the complete PKI lifecycle across both protocols.

Four new propagation helpers in `cmd/gateway/twin_autosync.go`,
each invoked async (best-effort goroutine) from its source handler:

- **`propagateOpenVPNRevokeToTwins`** — wired into
  `HandleRevokeOpenVPNClientCert`. Sends `openvpn_revoke_cert` to
  every clone agent matched to the source interface, so the clone
  OpenVPN server actually stops accepting the revoked cert. The
  DB-side revoked flag was already syncing via
  `syncOpenVPNClientFields` (v0.9.0.50); this closes the agent-side
  enforcement gap.
- **`propagateOpenVPNCRLToTwins`** — wired into
  `HandleUpdateOpenVPNCRL`. Walks source CA → source interfaces
  → twin pairs → clone interfaces → clone CAs, then sends
  `openvpn_update_crl` to each distinct clone agent with its clone
  CA's name. CRL file on every clone agent gets regenerated.
- **`propagateIPSecCertRevocationToTwins`** — wired into
  `HandleRevokeIPSecCertificate`. Finds clone CAs via the twin
  chain (source CA → source ifaces → twins → clone ifaces →
  clone.ca_id), sets `revoked = true` on the matched clone-side
  `ipsec_certificates` row by CN. IPSec has no agent-side CRL
  push command — strongSwan resolves revocation from DB at
  swanctl reload, so flipping the DB flag is sufficient.
- **`propagateIPSecCertRegenToTwins`** — wired into
  `HandleRegenerateIPSecCertificate`, paired with the revocation
  propagation above (the regenerate handler revokes the old cert
  then issues a new one — both propagation calls fire so the
  clone is NEVER left without a valid cert mid-rotation). The
  helper finds clone CAs via the twin chain, INSERTs a new clone-
  side cert row with the new cert PEM verbatim + the private key
  re-encrypted for the clone agent (`reEncryptIPSecKey`), repoints
  the matched clone `ipsec_connections.remote_cert_id` to the new
  clone cert, and deploys to the clone agent's filesystem via the
  existing `deployIPSecCertToAgent` path.

Crypto correctness for IPSec regen: the source cert is signed by
source CA private key. Clone CA cert and key are byte-identical to
source's (cloned at initial twin time via
`cloneIPSecPKIForInterface`), so the same cert PEM validates on the
clone without re-issuance. Only the at-rest key envelope gets re-
sealed for the clone agent.

All four helpers share the conservative pattern from
`propagateOpenVPNClientCertToTwins` (v0.9.0.51):

- Async goroutines so a failed propagation never fails the source
  action.
- `recover()` panic-guard inside each helper.
- Idempotent and no-op when no twin pair exists.
- Source-side success path unchanged.

The blog post at `/blog/digital-twin-autosync` accurately describes
this state. The Per-Protocol Honesty section's claim that PKI
rotation propagates through a separate cert-clone path is now true
end-to-end for both OpenVPN and IPSec. CA rotation remains
explicitly out of scope — that requires a deliberate twin re-link.

---

## v0.9.0.51 (2026-05-29)

### OpenVPN cert-regenerate propagates to twin clones

A small but operationally important PKI hole closed.

The blog post on Digital Twin autosync states that PKI rotation
"propagates through the cert-clone / re-encrypt path". For
OpenVPN client certificates, the path the blog described did
not actually exist in the ongoing-rotation case — only the
initial-twin-time PKI clone (`migrateOpenVPN` + the verbatim
`certificate_pem` / `private_key_encrypted` copy, plus
`reEncryptOpenVPNKeysForTargetAgent`) ran. When an admin called
`HandleRegenerateOpenVPNClientCert` on the source after the
twin already existed, the new cert blob was written only to the
source row. The clone kept the original cert.

This did not break client connectivity (the CA is shared from
initial twin time, so server-side validation on the clone
continues to accept any cert the source CA signs), but the
clone's download endpoint served the stale cert, and the
revoked-cert + CRL story was incomplete.

This release adds `propagateOpenVPNClientCertToTwins` in
`cmd/gateway/twin_autosync.go`. After a successful source-side
regenerate, the handler fires the propagator in a goroutine
(best-effort async — a failed propagation never fails the
source-side regen). The propagator:

- Looks up every twin pair whose source interface is the
  regenerated client's interface.
- For each twin, finds the matched clone-side row by
  `client_name` (the same per-interface unique key the field
  engine and clone path use).
- Updates the clone row in place with the new
  `certificate_pem`, `private_key_encrypted`,
  `certificate_serial`, `certificate_fingerprint`,
  `certificate_issued_at`, `certificate_expires_at`. Verbatim
  verbose copy — the encryption envelope is gateway-wide
  master-key, so no re-sealing is required; the tolerant
  `decryptKeyMaterial` path handles the blob on the clone side
  regardless of envelope variant.
- Skips silently when the clone has no matched row yet — the
  next autosync reconcile will add the row via the clone path,
  which already copies the cert columns verbatim from source.

What this release does NOT yet do, and what is on the roadmap:

- **IPSec cert regenerate propagation.**
  `HandleRegenerateIPSecCertificate` has no twin propagation
  yet. Tracked as a follow-up sprint.
- **CRL file push to clone agent after revocation.** The
  `certificate_revoked` flag already propagates via the
  v0.9.0.50 field-sync helper; the CRL file on the clone
  agent's filesystem does not. Tracked as a follow-up.
- **CA rotation.** Out of scope — CA rotation requires an
  explicit re-link of the twin.

---

## v0.9.0.50 (2026-05-29)

### OpenVPN matched-client field-level autosync — full parity reached

Until now the twin autosync engine treated OpenVPN matched clients as
presence-only: ADD on the source created the client on the clone, and
DELETE removed it, but editing an existing client's `push_routes`,
`iroute`, `ccd_config`, or any other configuration field did not
propagate. The clone kept the old config and the documentation
honestly admitted the gap. WireGuard had rich verbose sync; IPSec
had 16-field connection sync + interface re-deploy; OpenVPN had
nothing for matched-client updates.

This release closes the last gap.

`syncOpenVPNClientFields` in `cmd/gateway/twin_autosync.go` is a new
helper that mirrors the proven `syncIPSecConnectionFields` pattern.
It copies 14 source-of-truth columns from the source client onto its
matched clone counterpart, guarded by `IS DISTINCT FROM` so a
no-op reconcile costs zero database writes:

- **Routing config:** `push_routes`, `iroute`, `ccd_config`,
  `push_reset`, `ifconfig_push_netmask`
- **Client option:** `persistent_tunnel`
- **Identity:** `user_id`, `client_country_code`, `client_type`,
  `static_ip`
- **Lifecycle:** `expires_at`, `certificate_revoked`,
  `certificate_revoked_at`, `certificate_revoked_reason`

The `reconcileTwinAddUpdate` OpenVPN branch tracks the IDs of clone-
clients whose fields actually changed and, after the loop, calls
`triggerExcludedNetworkCCDUpdate` on each one. That is the same
incremental CCD-update path the normal "edit a client" UI flow takes,
so the agent's `/etc/openvpn/server/<iface>/ccd/<client>` file gets
the new push_routes / iroute / ccd_config without an OpenVPN daemon
restart. Per-client and best-effort: a failed CCD update on one
client does not abort the rest of the reconcile.

Deliberately NOT in the field-sync list:

- `assigned_ip`, `assigned_ip_ipv6`, `assigned_ipv6` — these were
  re-homed at initial twin time (host octet preserved, network re-
  homed into the clone's subnet). Re-syncing them across subnets on
  ongoing edits requires the same host-octet arithmetic and was
  deferred to keep the engine boring.
- `certificate_pem`, `private_key_encrypted` — PKI material lives on
  the cert-clone / re-encrypt path, not the autosync field engine.
  A re-issued cert propagates through that path; this engine only
  syncs the configuration that wraps the cert.
- Runtime / observation fields (`bytes_received`, `bytes_sent`,
  `connected_since`, `is_connected`, `remote_address`, etc.) — these
  are per-side, not source-of-truth.

#### Per-protocol parity matrix (after v0.9.0.50)

All three protocols converge on add, update, and delete. The
agent-side mechanism each uses to land the change differs because
the protocols themselves differ:

| Protocol | Field-sync helper | Agent push |
| --- | --- | --- |
| WireGuard / AmneziaWG | `executePeerSync` (rich verbose re-home) | per-peer synchroniser |
| IPSec | `syncIPSecConnectionFields` (16 cols) + `syncIPSecInterfaceFields` (13 cols) | full clone interface re-deploy |
| OpenVPN | `syncOpenVPNClientFields` (14 cols) | per-client CCD update |

The blog post `/blog/digital-twin-autosync` has been updated to
reflect this state. The "Per-Protocol Honesty" section no longer
draws the OpenVPN line; it draws the PKI-rotation and
VPN-pool-IP-re-home lines, which are the next real frontiers.

---

## v0.9.0.49 (2026-05-29)

### Twin-Cluster UI — visible parent/twin grouping in interface lists

Digital twins no longer appear as separate top-level rows in
interface lists. Each twin is now visually grouped under its
master via a connector line + elbow in a gutter column. Pure
line-only design (no marker icons) so the connection itself
carries the semantic relationship — Gestalt-of-connectedness.
Click a master row's chevron to collapse/expand the cluster;
collapsed state persists in `localStorage` per cluster.

Affects four list views (table + card variants in each):
WireGuard interfaces, OpenVPN interfaces, IPSec interfaces, and
the unified VPN interfaces view.

When an agent filter is active, twins fall back to standalone
rows in the filtered agent's list (so operators see what is
actually deployed on that agent), with the twin's link to its
master surfaced via the existing `∞` pill chip menu.

#### Column order harmonised across all four list views

The three protocol-specific tables (WireGuard, OpenVPN, IPSec)
used to have divergent column orders, divergent header wording,
and divergent padding. They now follow the same shape as the
unified table:

```
gutter → Name → Agent → Role → Port → Connections →
Status → Autostart → [protocol-specific] → Actions
```

Protocol-specific extra columns (WG Mode + Address, OpenVPN
Mode + Address, IPSec IKE-Ver + Address) are preserved but
moved to position 9, after Autostart and before the Actions
menu, so the shared columns line up across tabs.

Header labels normalised: "Interface" → "Name", "Peers" /
"Clients" → "Connections", "Listen Port" → "Port", IPSec
"Type" → "Role". Same wording in every view.

#### Agent shown as full ID

The Agent column previously displayed a stripped short name
(`dev`, `edge2`) with a tooltip carrying the full ID. The
short form was ambiguous when multiple deployments shared a
suffix and required hover to disambiguate. The Agent column
now shows the full `agent-privycs-<host>` ID directly; the
title tooltip was removed as it duplicated the displayed text.

#### Twin chip menu — readability bump

Click on the `∞` twin chip in a row opens a dropdown summarising
the source / clone relationship and offering autosync / unlink
actions. The dropdown content was running at `text-xs`/`text-sm`
which felt cramped relative to its information density. The
header now uses `text-sm` and menu items use `text-base` (the
inline chip itself stays compact). Width bumped from 256px to
288px to accommodate the larger type without wrapping.

#### Implementation notes

Two new shared frontend pieces drive the cluster rendering:

- `frontend/src/components/vpn/unified/TwinClusterConnector.vue`
  — small SVG component, three variants (`trunk`, `elbow-mid`,
  `elbow-last`). Theme-aware via `currentColor`. Used in every
  view's gutter column.
- `frontend/src/composables/useClusterGrouping.js` — groups a
  flat interface list into `{ master, twins[], key }` clusters
  based on the existing `twinFor()` relationship helper. When
  an agent filter is active, returns a flat list with the
  twin-of hint instead of grouping. Collapse state persisted to
  `localStorage` under `privycs.twinCluster.collapsed.<masterKey>`.

The existing `TwinChipMenu` pill chip is preserved unchanged in
purpose. The cluster's visual grouping and the pill chip's
detail menu complement each other: cluster says "these belong
together", pill says "here is the sync status and the actions".

---

## v0.9.0.46 (2026-05-28)

### IPSec full-tunnel + bypass routing semantics fixes

A configuration / DB-update cluster that quietly broke split-tunnel
for IPSec shielded clients. Three independent bugs, one release.

#### push_routes no longer narrows local_ts (full-tunnel restored)

`HandleStartIPSecInterface` / `HandleRestartIPSecInterface` /
`buildIPSecStartPayload` previously had a fallback that, when no
explicit `local_ts` was set, copied `push_routes` into the agent's
`local_ts` payload. push_routes is meant for client-side route
injection (analog OpenVPN `push "route ..."`), not server-side TS
narrowing -- using it as a narrowing source silently forced
split-tunnel at the IKE layer, so Internet IPv4 destinations did
not go through the VPN (only the internal subnets listed in
push_routes did). IPv6 was unaffected because `::/0` was appended
unconditionally.

Default `local_ts` is now `0.0.0.0/0, ::/0` (full-tunnel) and
ignores push_routes entirely. Per-connection bypass-conns
(generated when `ipsec_bypass_networks` rows exist for an
identity) continue to handle the SA-level exclusion semantics
unchanged. Internal-subnet "bypass / excluded" routing remains
agent-side ip-rule + iptables-MARK, as before.

Shield interfaces that had push_routes filled with internal
subnets as a leftover from earlier installs will see their
local_ts widen back to full-tunnel on the next start/restart.
The previous behaviour is no longer reachable -- the workaround
of clearing push_routes manually is no longer required.

#### Symmetric v4 + v6 clear on IPSec disconnect

`websocket_ipsec_client_connected_handler.go` cleared
`virtual_ip` on disconnect-grace-expiry and stale-VIP-claim but
left `virtual_ip_ipv6` populated. The cleanup-worker's
`pruneOrphanBypassRules` reads both columns when building the
valid-VIP set -- a stale v6 kept its bypass ip-rule alive after
the client was long gone, while v4 bypass rules were pruned as
orphan. Operationally: after a disconnect, the IPv4 internal-
bypass for the next reconnect was missing until the SA had been
fully torn down and re-established, IPv6 looked fine but pointed
at nothing real.

Both grace-period cleanup and stale-claim cleanup now clear v4
and v6 atomically. The stale-claim WHERE also matches on either
family so a recycled v6 from a different pool can evict the old
claim too.

#### `is_running=true` written on successful interface start

`HandleStartIPSecInterface` updated `status='active'` but not
`is_running=true` on success -- the dashboard kept showing "not
running" while swanctl actually had the connection loaded. Now
both columns are written, mirroring the `deployIPSecToAgent`
pattern from the migration-service (Sprint A, v0.9.0.45).

#### Architecture memory: `project_bypass_excluded_architecture.md`

Documents the uniform Privycs bypass model across WG / OpenVPN /
IPSec: server offers full-tunnel, the split happens server-side
via per-client ip-rule entries (table 50), `bypass` and
`excluded` are semantically identical at the agent layer
(`excluded == bypass` comment in `websocket_agent_openvpn_client.go`).
push_routes is reserved for client-side route injection. The
verification recipe (`ip rule list | grep "lookup 50$"` plus
per-VIP source checks) is recorded for future debug sessions.

---

## v0.9.0.45 (2026-05-28)

### OpenVPN + IPSec digital-twin parity with WireGuard

Cross-agent digital twin had a long-standing asymmetry: the
WireGuard path carried a complete set of copy- and rollback-
helpers, while OpenVPN and IPSec relied on a shorter inline
sequence that missed several rows on the happy path and leaked
orphan rows on every error. This release closes the gaps so
twinning an overlay_clients shield -- IPSec, OpenVPN or WireGuard
-- now mirrors the same surface to the clone agent.

#### Rollback symmetry

Failed migrations for OpenVPN or IPSec used to leave the target
interface row, its agent-side service and its
`interface_pool_assignments` entries behind. New `rollbackOpenVPN`
and `rollbackIPSec` helpers mirror the existing `rollbackWireguard`:
on any error branch they stop the interface on the agent
(`openvpn_stop` / `ipsec_stop_interface`), delete its config
(`openvpn_delete_interface` / `ipsec_delete_interface`), clean
pool-assignments where the schema allows, and drop the
`*_interfaces` row -- `ON DELETE CASCADE` handles
clients/connections/bypass-networks/EAP-users/templates. The
previously unguarded "failed to copy clients" and "failed to
copy connections" branches now also roll back instead of leaking
an orphan interface row. `interface_migration_jobs.rollback_data`
persists the in-flight tracking struct so the public
`Rollback()` endpoint can reuse it.

#### IPSec EAP-user copy

`ipsec_eap_users` rows now travel with the IPSec twin. Without
this, an EAP-MSCHAPv2 / EAP-MD5 IPSec setup lost every configured
username on the clone and silently failed to authenticate any
roaming-warrior. The companion re-encrypt pass
(`reEncryptIPSecConnectionSecretsForAgent`) now walks both
`ipsec_connections` (psk, eap_password) and `ipsec_eap_users`
(password) for cross-agent twins, so source-agent-sealed blobs
are re-keyed for the target.

#### Pool-assignment copy generalized

`copyInterfacePoolAssignments` is now
`copyInterfacePoolAssignmentsForType(vpnType)` -- filters by
`interface_vpn_type` so a WG twin can not pull in an OpenVPN row
that happened to share a numeric interface_id. WireGuard and
OpenVPN twin paths both call it; the IPSec path deliberately
skips it (table CHECK constraint forbids `'ipsec'` rows today).

#### IPSec bypass-network copy refactored

The 13-line inline `INSERT INTO ipsec_bypass_networks` in
`migrateIPSec` is now `copyIPSecConnectionBypassNetworks`, in line
with the WG/OpenVPN bypass-copy helpers. Behaviour unchanged --
both `'bypass'` and `'excluded'` `network_type` values are still
copied identically.

#### What's at parity now, and what still isn't

These are at full parity across the three protocols after this
release (column-level: copied via bulk `INSERT ... SELECT`, no
new helper needed):

- behind-peer networks: WG `allowed_ips` / OpenVPN `iroute` /
  IPSec `local_ts` + `peer_networks`
- behind-server networks: WG `peer_networks` + `server_networks`
  / OpenVPN `push_routes` + `push_dns` / IPSec `push_routes` +
  `remote_ts`
- bypass + excluded network rows (both `network_type` variants)
- routing-rule remap (per-peer / per-client / per-connection)
- PKI clone + key re-encrypt
- overlay-provider re-pointing on the clone agent

What's explicitly NOT in this release:

- Provider-interface twinning (`interface_role=overlay_providers`)
  is out of scope by design. Providers are infrastructure roots,
  set up manually per agent; pool memberships and peer lists are
  asymmetric across agents.
- Privycs Connect enrollment (`connect_client_credentials`,
  `connect_enrollment_tokens`) is WG-only by schema: the FKs
  reference `wireguard_peers` / `wireguard_interfaces` exclusively.
  Extending Connect to non-WG protocols is a separate feature, not
  a twin-parity gap.

#### Cleanup parity, not cleanup completeness

The new rollback helpers match the cleanup level of the operator-
driven "Delete Interface" UI action -- same WS commands, same
filesystem reach. Known preexisting gaps that survive equally in
both paths and are documented for follow-up:

- IPSec shielded clients (`overlay_clients` role) keep a netns +
  ip-rules after `ipsec_delete_interface`; that cleanup lives in
  the separate `ipsec_overlay_delete` command.
- OpenVPN `PostUp`-installed iptables NAT/FORWARD rules are not
  reversed on stop. Cosmetic only; the tunnel itself is down.
- PKI files written between `clone*PKIForInterface` and a failed
  `deploy*ToAgent` are not removed by `*_delete_interface`.

Fixing these in the agent-side `*_delete_interface` handlers
benefits both the manual delete flow and the twin rollback
automatically.

---

## v0.9.0.42 (2026-05-25)

### IPSec bypass rules survive the cleanup worker (race-against-prune fix)

Hotfix for a long-running silent regression: priority-500 bypass
rules installed for IPSec clients (e.g. shielded LAN access via the
agent's eth1 backhaul instead of the overlay namespace) disappeared
within ~5 minutes of every client connect. End-user symptom:
"can reach a bypass-network right after connecting, then it stops
working." Hard to reproduce by hand — the 5-minute window is
exactly the cleanup worker's interval.

Root cause: `pruneOrphanBypassRules` in `cmd/gateway/overlay_
cleanup_worker.go` built the "valid client VIPs" set from
`wireguard_peers` and `openvpn_clients` only. IPSec was simply
omitted. The agent received a `valid_ips` list that didn't include
any `10.101.126.x` (or any IPSec VIP) source, so the next prune
treated every IPSec bypass rule as an orphan and dropped it.

Fix: union the `ipsec_connections.virtual_ip` + `virtual_ip_ipv6`
columns into the valid set before sending the prune command.
Existence-based, not liveness-filtered — same semantics as the
existing WG/OpenVPN queries, so an offline-but-valid IPSec client
keeps its rules in place between sessions.

AmneziaWG was already covered (lives in `wireguard_peers` with
`obfuscation_enabled=true`); no separate query needed.

#### Operator diagnostic now includes bypass state

`GET /api/v1/admin/agents/{id}/overlay-inventory` was extended to
dump priority-500 bypass-rules and table 50 (the bypass-routing-
table snapshot of main-table local routes) alongside the existing
priority-1000 overlay rules. Makes the "did the bypass install
silently get pruned" race observable without SSH.

---

## v0.9.0.41 (2026-05-25)

### Twin-clone hardening: cross-agent DNS, overlay-provider override, Windows split-tunnel correctness

This release closes the long-tail set of bugs that surfaced once IPSec
digital twins started carrying real traffic on a non-gateway agent
host. The work spans gateway routing, agent kernel-state management,
the Windows IPSec setup script generator, and the Add-Twin UI.

#### Cross-agent DNS reachability for shielded clients

A shield-clone on an agent host that doesn't own the gateway's DNS
IP could not resolve names. The per-client `pinPushedDNSRoutes`
helper inspected the host's main routing table to find the egress
device for the DNS server IP, but only captured the `dev` token —
the `via <next-hop>` half was silently dropped. On a host where the
DNS IP sits behind an L3-routed backhaul, the resulting `scope link`
pin would ARP for the destination on the local segment, never get
an answer, and drop the query.

Fix: parse both `dev` AND `via` tokens from `ip route get`, install
the full next-hop-aware pin. Companion `POSTROUTING MASQUERADE -d
<dns-ip> -o <dev>` rewrites the VIP-pool source to the backhaul
interface's own IP so the receiver knows how to route the response
back; conntrack handles the reverse-translation.

An earlier prototype tried PREROUTING DNAT to 127.0.0.1:53 with
`route_localnet=1` and a per-client `127.0.0.0/8 dev lo` pin. That
design assumed every agent runs a local dnsmasq, which is false —
only the gateway host does. The DNAT silently swallowed queries
into a non-existent local resolver. Helper now runs in cleanup-only
mode to remove any stale rules deployed during the prototype.

#### IPSec interface response includes `overlay_provider_vpn_type`

The IPSec interface scan path (`getIPSecInterfaceByID` + list query)
never serialized the `overlay_provider_vpn_type` column. The
Exit-Pool config modal needs this field to dispatch the provider
lookup to the correct per-protocol API — without it, an IPSec
shield with a WireGuard overlay provider would fetch the WG
interface as IPSec and 404.

#### Add-Twin modal: unified source list + overlay-provider override

Modal now hits `/api/v1/vpn/interfaces?page_size=100` instead of the
WG-only `/api/v1/interfaces`, so the source dropdown lists every
protocol (WireGuard + AmneziaWG + OpenVPN + IPSec) with the
correct `protocol` tag per row. Fresh fetch on every modal-open
discards the parent view's stale snapshot.

New "Overlay provider on target" dropdown appears only when the
chosen target agent has 2+ candidates. Without explicit selection
the backend auto-heuristic picks the single matching provider; with
selection it bypasses the heuristic. The `target_overlay_provider_id`
field is now plumbed through `InterfaceTwinCreateRequest` →
`MigrationRequest` → `resolveTwinOverlayProvider`.

#### IPSec detail route redirect

`/vpn/ipsec/interfaces/:id` now redirects to
`/vpn/unified/interfaces/ipsec/:id`. The detail component reads
`route.params.protocol` to call `getInterface(protocol, id)` — the
legacy path supplied no protocol, so the call became
`getInterface(undefined, id)` and rendered an empty shell.

#### Windows IPSec setup script: bypass networks excluded client-side

`HandleDownloadIPSecWindowsProfile` previously loaded only
`network_type='excluded'` rows when computing the split-tunnel
route complement. Operators configure bypass networks via the
`bypass` type (because the UI labels it as "route around the VPN"),
so the Windows .cmd ended up with an empty bypass list → full
tunnel → bypass intent not honored.

Windows IKEv2 cannot express the iOS/Android distinction between
client-side-exclude and server-side-only-skip — for Windows both
map to "don't tunnel this destination." The generator now merges
both `excluded` and `bypass` rows into a single client-side exclude
list before computing the IPv4 (`0.0.0.0/0` minus list) and IPv6
(`2000::/3` minus list) complement-route sets. iOS/Android/Linux
generators keep using only `excluded`, preserving their richer
semantics.

#### Operator diagnostic endpoint

`GET /api/v1/admin/agents/{agent_id}/overlay-inventory` (admin JWT)
issues the read-only `list_overlay_client_routing` WS command and
returns the parsed inventory: every priority-1000 ip rule, every
overlay_client / xproto_client routing table body + default, plus
the iptables nat PREROUTING and OUTPUT chains with packet/byte
counters per rule. Enables SSH-less ground-truth verification of
the overlay-routing engine on any connected agent.

The inventory builder itself was fixed alongside: the per-table
dedup key was name-only, which caused v6 iteration to silently
discard tables that the v4 iteration had already claimed. v4+v6
entries now coexist via `name+family` keying.

#### Smaller fixes bundled

- IPSec auto-create on client-connect now reads
  `routing_policy` from the interface (and inherits from the twin
  source when applicable) instead of hardcoding
  `lowest_latency`; `ON CONFLICT` shortcut preserves existing
  remap-cloned rules instead of overwriting them
- `/api/v1/overlay/interface-exits` accepts
  `interface_vpn_type=ipsec` (was 2-protocol whitelist)
- Manage-Pool dispatch in the frontend routes IPSec interface IDs
  to the correct per-protocol API (was always WG)

---

## v0.9.0.39 (2026-05-25)

### IPSec digital twin gets its own server identity (Windows IKEv2 fix)

The verbatim-clone PKI pattern for IPSec digital twins copied not
only the CA but also the server certificate byte-for-byte. Both
source and twin therefore presented the **same IKE identity** at
IKE_AUTH:
- identical Subject CN (e.g. `<name>-server-vN`)
- identical Subject Alternative Name (the source's local_id)
- identical local_id in swanctl config

Linux/macOS/Android strongSwan clients are per-profile isolated and
do not care. Windows IKEv2 is not -- it indexes IKE_SA state by the
server identity it sees in the AUTH payload. When a Windows client
has both source and twin profiles installed, IKE_AUTH succeeds on
the second tunnel but every later server-to-client UDP/4500 packet
(IKE_SA DELETE for the prior duplicate session, then DPD requests)
is routed back to the first profile's cached endpoint by the
Windows IKE state machine. The second tunnel goes dead in ~90s
with `unable to reestablish IKE_SA due to asymmetric setup` on the
server side and no useful error on the Windows side.

**Fix:** `cloneIPSecPKIForInterface` no longer verbatim-clones the
server cert. The CA is still cloned verbatim (the whole point of
the twin pattern -- one client cert validates on either server),
but the server cert is now **freshly issued** under the cloned CA:
- new CN `<clone_interface>-server-v1`
- new SAN matching the twin's derived `local_id`
- signed by the same (cloned) CA key, so the cert chain validates
  against the verbatim-cloned CA cert on the client

The twin's `local_id` is derived by substituting the source
interface-name prefix in the source's local_id with the clone
interface-name (`<source>.<rest>` -> `<clone>.<rest>`), with a
prepend fallback when no prefix match is possible. Per-connection
remote/client certs continue to be cloned verbatim -- they identify
clients to the server (no Windows-side state to collide), and the
verbatim-cert-clone is what makes a single client profile work
against either server interchangeably.

**Migration:** existing twins still carry the duplicate identity.
Delete and recreate the twin via Create Digital Twin to pick up the
fresh server cert + new local_id, then re-download client profiles
for Windows clients. Linux/macOS/Android profiles can keep using
the old downloads -- the client cert is unchanged, only the server
peer-id matching differs and those platforms accept any cert SAN
that chains to the trusted CA.

---

## v0.9.0.38 (2026-05-24)

### IPSec excluded-networks dual-stack — IPv6 complement, bypass-rows on twin clone, no blanket ::/0 on v4-only interfaces

Three fixes to the IPSec "excluded networks" (split-tunnel from
client side) path.

**(1) Server-side TS override now computes the IPv6 complement.**
`buildIPSecConnectionTSOverrides` used to compute a clean
AllowedIPs-style complement for IPv4 — `0.0.0.0/0 minus excludes` —
but for IPv6 it appended a blanket `::/0` and treated any v6 entries
in the exclude list as iOS-only `ExcludedRoutes` decoration. The
server's child SA therefore still advertised "tunnel every v6
packet" to all clients, which on platforms that do not honour
`ExcludedRoutes` meant the user's v6 exclusions were silently
ignored. v6 entries are now separated from the exclude list and a
real complement is computed via `subtractMultipleCIDRs("::/0",
v6Excludes)`, mirroring the v4 path. Pool DNS server IPs are now
also emitted as host routes for both families (`/32` for IPv4,
`/128` for IPv6 — the v6 host route was missing, so v6 DNS could
break when its `/64` was in the exclude list).

**(2) IPSec digital-twin migration now copies bypass/excluded
network rows.** `migrateIPSec` cloned the `ipsec_connections` rows
but left their `ipsec_bypass_networks` children behind. The twin
inherited the connection but lost both:
- the `excluded` rows that drive client-side split-tunnel (so the
  twin's clients tunnel everything regardless of the source's
  configured exclusions), and
- the `bypass` rows that drive server-side routing (so LAN-targeted
  return traffic exits via the wrong gateway after decap).

The migration now copies both types in a single set-based `INSERT
... SELECT` that matches source to clone connections by
`connection_name` — the same pairing key the autosync engine uses.

**(3) Default `local_ts` no longer blanket-appends `::/0` on v4-only
interfaces.** Three sites in `ipsec_interfaces_api.go`
(start/restart/start-clone) construct `local_ts` from
`push_routes` and previously appended `::/0` unconditionally. On an
interface without a v6 virtual-IP pool this advertised v6 tunnel
reachability the server cannot deliver — every client v6 packet
flowed into the SA and black-holed at the server's v6-less egress.
The append is now gated on `existing.VirtualIPPoolIPv6 != ""`, and
the same gate is also applied in the `else`-branch of the new TS
override (no v6 excludes + no v6 pool = no v6 SA advertised, clients
fall back to native v6 because no policy matches). Interfaces with
a configured v6 pool keep the previous behaviour bit-for-bit.

---

## v0.9.0.37 (2026-05-24)

### Digital-twin PKI for OpenVPN, IPSec SAN backfill, bulk-delete feedback

**OpenVPN digital twin — proper cross-agent CA cloning**

Creating an OpenVPN digital twin previously copied
`openvpn_interfaces.ca_id` verbatim from the source row, leaving the
clone interface pointing at a CA whose `agent_id` belonged to the
*source* agent. The initial deploy still succeeded (keys travel
plaintext over the WebSocket), but every later CA-touching operation
on the clone — revoke/CRL update, manual cert issuance, rotation —
hit the wrong agent. IPSec twins already had this fixed via
`cloneIPSecPKIForInterface`; OpenVPN had no equivalent.

New `cloneOpenVPNPKIForInterface` (in `peer_clone_move_openvpn_pki.go`)
mirrors the IPSec pattern:
- idempotent verbatim CA-row clone for the target agent
  (identical `ca_cert` PEM, key re-enveloped via the tolerant
  `reEncryptKeyMaterial` accessor — plaintext-PEM CA keys pass
  through, real envelopes are re-sealed)
- respects the `UNIQUE(agent_id, name)` constraint with a
  `"%s (twin %d)"` fallback name
- repoints `openvpn_interfaces.ca_id` to the new target-agent CA row
- wired into `migrateOpenVPN` at progress 45%, before the deploy step,
  with rollback on failure

After this, an OpenVPN twin has a fully target-agent-owned PKI in
the gateway DB, byte-identical to the source CA cert so any client
certificate issued under the source still validates against the
clone interchangeably.

**IPSec client cert SAN backfill (Windows IKEv2 error 13801)**

Pre-existing IPSec client certificates issued before the
`autoIssueClientCert` SAN-builder landed have empty Subject
Alternative Names. Windows IKEv2 native client rejects such certs
with error 13801 ("the certificate's CN does not match the passed
value"). Regenerating the cert through the existing endpoint was a
no-op because it copied `SubjectAltNames` from the old cert
verbatim — empty in, empty out.

`HandleRegenerateIPSecCertificate` now backfills SANs for any
client-type cert with empty SANs:
- look up `ipsec_connections.remote_cert_id = $1` to find the bound
  connection and its interface
- reconstruct SANs from `connection.remote_id` + `interface.local_id`
  via the new shared helper `buildIPSecClientCertSANs(cn, localID,
  remoteID)` — DNS SAN `<cn>.<localID>` plus Email SAN from
  `remote_id` when it looks like an email address
- the same helper is now used by `autoIssueClientCert` (single
  source of truth, no drift)
- best-effort: a cert not bound to a connection (or whose interface
  has no `local_id`) regenerates with whatever SANs it had — no
  worse than today

A simple `POST /api/v1/ipsec/certificates/{id}/regenerate` now
produces a Windows-compatible client cert without forcing the admin
to delete and recreate the IPSec connection.

**Bulk-delete: visible feedback + correct refresh**

The unified connections view's bulk-delete button had silent
failure: a `ReferenceError` on a non-existent `loadConnections()`
call landed in `catch`, only `console.error`'d the result, and never
showed a toast or refreshed the list. The fix:
- info toast at action start
- success toast with deleted count
- partial-failure path: warning toast with deleted/failed counts,
  per-row errors in the console
- error toast on exception with the server message
- correct refresh via `fetchConnections()`, the function that
  actually exists in this view

---

## v0.9.0.36 (2026-05-24)

### Headless-UI sweep, phase 3d-final: 295 tooltips via AST migration

The Vue-template-aware redo of the tooltip-sweep that the regex
approach broke in v0.9.0.22. **310 `title=""` callsites across 78
files now wrap their elements in `<AppTooltip>`**; the build stays
green.

**Tooling:** new Node.js script at `/tmp/migrate_tooltips_ast.mjs`
(kept for future passes) using:
- `@vue/compiler-sfc#parse()` to extract the `<template>` block with
  precise byte offsets
- `@vue/compiler-dom#parse()` to walk the template AST
- `magic-string` for surgical source-level edits using AST positions
  (no AST→source serialisation, which is lossy for Vue templates)

**Safety rules baked into the AST walk:**
- Only lowercase HTML tags (Vue components are PascalCase — their
  `title` is a prop)
- Only static `title="literal"` — `:title="expression"` left alone
- **SKIP elements with `v-if` / `v-else-if` / `v-else`** — the exact
  bug the regex attempt missed. Wrapping any branch breaks Vue's
  chain-must-be-direct-siblings invariant.
- SKIP empty titles or those containing `"` (would break `text="..."`)

**Result:**
- 310 tooltips wrapped (78 files)
- 49 skipped (v-if chain) — left as native `title=""`, build-safe
- 95 dynamic `:title="..."` — out of scope (would need expression
  handling)
- 3 own components (AppTooltip / HelpTooltip / GeolocationTooltip) —
  excluded

**Import insertion fix:** the v1 import-line regex only matched
single-line imports, which broke 7 files that had multi-line `import
{ ... } from '...'` statements (the inserted `import AppTooltip`
landed mid-statement). Fixed by matching the *last line* of any
import statement (lines ending in `from '...'`).

**This concludes the entire Headless-UI sweep.** Every architectural
wrapper exists and is in use. Every replaceable native control has
been replaced. The only remaining native UI primitives are:
- 23 native checkboxes (table-row multi-select, scope arrays,
  form-validation conventions) — Switch is the wrong UX
- 49 native tooltips in v-if/v-else chains — wrapping breaks Vue
  template invariants
- 95 dynamic `:title=` — out of scope (expression-aware handling)
- 23 color pickers (native browser HSL picker; rebuild deferred)
- 11 file pickers (native OS file dialog; trigger button is already
  styled)

---

## v0.9.0.22 (2026-05-24)

### Headless-UI sweep, phase 3-final: CheckboxGroup + RadioGroup slot

New shared component `AppCheckboxGroup.vue` for the
multi-select-from-list pattern (toggle item inclusion in an array).
Internally renders one AppSwitch per option, so the visual language
stays consistent. Grid (default) or inline layout.

`AppRadioGroup` extended with a per-option `option` slot. Lets
callers render rich content (badges, NAT-behavior hints) inside each
card while keeping the radio-dot + selection styling consistent.

**4 final migrations** to round out wrapper coverage:
- `ApiKeysTab` — scope-array -> AppCheckboxGroup
- `UserSettingsView` — newKeyScopes -> AppCheckboxGroup
- `UsersView` — user-groups inclusion -> AppCheckboxGroup
- `InterfaceRoleModeModal` — role + mode pickers (rich NAT badges)
  -> AppRadioGroup with `option` slot

**Postmortem on the mass tooltip sweep (~423 callsites):**

An auto-migration script (regex + tag-depth tracking) wrapped 348
title attributes across 83 files in one pass. The build then broke:
- **v-if / v-else-if chain breakage** when AppTooltip wraps any
  branch -- Vue requires direct siblings, so chains split apart
- **Component-prop vs HTML-attr confusion** -- title on a Vue
  component is a prop, not a tooltip (filtered later by lowercase
  tags but several edge cases remained)
- **No safe rollback for partial breakage** -- 83 files modified in
  one run made bisecting cascading template-compile failures hours
  of work

All script changes were reverted; the only manual tooltip migration
that survives is the 2 callsites in `InterfacesView` already shipped
in v0.9.0.21. The `AppTooltip` wrapper itself is ready and proven to
work. The remaining ~423 `title=""` callsites are explicitly
**deferred** to a follow-up that uses proper Vue AST tooling
(`@vue/compiler-sfc` template parser) rather than regex. That is
half a day of careful engineering, not the 1-hour script attempt it
got tonight.

**Status: every Headless-UI wrapper component now exists and is in
use across the codebase. The remaining work is the mechanical tooltip
long-tail, which needs an AST-aware pass to apply safely.**

---

## v0.9.0.21 (2026-05-24)

### Headless-UI sweep, phases 3c + 3d-start: pickers + AppTooltip

**Phase 3c — File and color pickers: no source change required.**

Audited all native `<input type="file">` and `<input type="color">`
callsites and concluded both are already in the right shape:

- **File inputs** (11 files): every one is already wrapped in a
  styled `<label class="...btn-style...">` with the input hidden via
  `class="hidden"`. The styled label IS the visible "Choose File"
  button; the browser-native OS file dialog (Finder/Explorer) opens
  on click. That OS dialog is unavoidable -- there is no
  JavaScript-replaceable equivalent and no UX value in trying. Files
  match the operator's intent already; nothing to migrate.

- **Color inputs** (6 files, 23 callsites in UserSettingsView /
  UnifiedSettingsView / NetworkGroupsView / OAuthProviders /
  ChartThemeSelector): native `<input type="color">` opens the OS
  color picker on click and shows the current value as a small
  swatch. Replacing this with a Headless-UI styled component would
  require implementing a full HSL/RGB picker from scratch (or
  pulling in a heavy Vue color-picker dependency). Deferred:
  acceptable browser-default UX; not worth the multi-day rebuild.

**Phase 3d — AppTooltip wrapper + initial migration.**

New shared component at `frontend/src/components/ui/AppTooltip.vue`
(~75 LOC). Uses `@floating-ui/vue` for placement (auto-flip,
viewport-aware shift), Teleport to body to escape overflow clips,
theme-token styled bubble. Default slot wraps any trigger element:

```vue
<AppTooltip text="Helpful context"><button>...</button></AppTooltip>
```

Replaces native `title="..."` attributes which render as un-styled
OS-native tooltips that ignore theme + dark mode.

**Initial migration**: InterfacesView view-toggle buttons (2
callsites) -- proves the pattern end-to-end. The remaining ~423
`title=""` callsites across the codebase are documented as
follow-up work; mechanically straightforward but high-volume (the
top 5 files alone have 110+ each, total sweep is multi-hour).

**Geolocation-specific tooltips (GeolocationTooltip) and the
question-mark HelpTooltip are NOT replaced** -- operator wants them
preserved (distinct UX, separate component contracts).

This concludes the Headless-UI sweep planned content in this
session. Follow-up sessions can run a batched migration of the
remaining `title=""` callsites against the new AppTooltip wrapper.

---

## v0.9.0.20 (2026-05-24)

### Headless-UI sweep, phase 3b: native radio -> AppRadioGroup

Browser-native `<input type="radio">` rows look like generic OS radios
which don't match the styled card-pick UX used on Privycs wizards and
settings. Phase 3b sweeps every radio in the codebase to the Headless
UI RadioGroup pattern.

**New shared component** at `frontend/src/components/ui/AppRadioGroup.vue`
(~140 LOC). Wraps `RadioGroup` + `RadioGroupOption` + `RadioGroupLabel`
+ `RadioGroupDescription`. Two layouts:
- `card` (default) — each option renders as a clickable card with
  primary-accent background when selected. Matches the
  "click-a-tile-to-pick-one" UX of DNS-mode/tunnel-type/role pickers.
- `inline` — horizontal row of small radio dots + labels, for tighter
  form rows (IKE version, IDS/IPS toggle, etc.).
Options can be `{value, label, description?, disabled?}` objects or
raw values. `columns` prop sets card grid breakpoint behaviour.

**26 native radios converted across 12 files**: DnsConfig,
PeerTemplateModal, AddIPSecInterface, DomainRoutingView,
OpenVPNExpertModeModal, IPSecSetupWizardModal,
SuricataDeploymentModal, AddSimplePeerModal, AddExtendedPeerModal,
ClientTemplateModal, AddSimpleClientModal, CrowdSecConfig,
AggregationModal.

**2 radios intentionally kept native** (InterfaceRoleModeModal role +
mode pickers) — those cards carry rich content (NAT-behavior badges,
mode-compatibility hints) that the simple options-array wrapper
doesn't render. Refactoring them properly would require extending the
wrapper with a per-option slot which is disproportional for two
callsites; the native radio inside the styled card stays functional
with theme tokens.

**Phase 3c (v0.9.0.21) will sweep file + color pickers (~25 callsites
across ~15 files). Phase 3d: `title=""` tooltips (~510 callsites,
with `GeolocationTooltip` and geo-specific tooltips preserved per
operator request).**

---

## v0.9.0.19 (2026-05-24)

### Headless-UI sweep, phase 3a: native checkbox -> AppSwitch (complete)

Browser-native `<input type="checkbox">` toggles look like generic OS
checkboxes which clash with the modern Privycs visual language on
settings/config pages. Phase 3a sweeps every toggle-style checkbox in
the codebase to the Headless UI Switch pattern.

**New shared component** at `frontend/src/components/ui/AppSwitch.vue`
(~75 LOC). Wraps `Switch` + `SwitchGroup` + `SwitchLabel` +
`SwitchDescription` with theme-token styling. Two size presets (`sm`
default for compact forms, `md` for settings pages). Supports label
prop, default slot, or no-label (toggle-only). Optional description
slot for hint text under the label.

**92 native checkboxes converted across 30 files** -- every legitimate
boolean toggle is now a Headless UI Switch.

**23 checkboxes intentionally kept native** because Switch is the
wrong UX for them:
- 14 table-row multi-select (select-all + per-row) in OpenVPNClients,
  PeersView, UnifiedConnections, IPSecClients, MigrationJobs
- 4 list-item multi-toggle (RoutingInterfaceManager,
  ExitAssignmentPanel, ApiKeysTab, MTUDiscoveryView)
- 2 array-membership multi-select for user-group inclusion + API key
  scopes (UsersView, UserSettingsView)
- 2 form-validation conventions (RegisterView terms-required,
  LoginView remember-me)

These stay as native `<input type="checkbox">` with theme tokens so
dark mode still works correctly; the checkbox shape is *the right
visual* for those patterns.

**Phase 3b (v0.9.0.20) will sweep the 28 native `<input type="radio">`
across 14 files. Phase 3c: file/color pickers. Phase 3d: `title=""`
tooltips (with `GeolocationTooltip` preserved per operator request).**

---

## v0.9.0.17 (2026-05-24)

### Headless-UI sweep, phase 2: all native `<select>` replaced

Browser-native `<select>` dropdowns inherit the OS look and feel, which
breaks the Privycs visual language: light selects on a dark background,
unstyled chevrons, no theme-token support, no focus-ring consistency
with the rest of the form fields. Phase 2 replaces every single native
`<select>` in the codebase with a Headless UI Listbox.

**New shared component** at `frontend/src/components/ui/AppListbox.vue`
(~140 LOC). Wraps Headless UI's `Listbox` + `ListboxButton` +
`ListboxOptions` + `ListboxOption` markup so each callsite is one
self-closing tag with `v-model`, `:options` and `placeholder`. Supports
both single-select (default) and multi-select (`multiple` prop). Options
accept either `{value, label, disabled?}` objects or raw values
(auto-labelled). Includes loose-equality matching so number `v-model`
binds round-trip correctly even when option `:value="1"` emits as
either int or string.

**53 callsites migrated across 23 files**, all single-select except 2
multi-selects in IPSecTemplateModal (IKE / ESP proposals).

Pattern: `<select v-model="x" class="..."><option for ...>...</option></select>`
becomes `<AppListbox v-model="x" :options="..." placeholder="..." />`.
For dropdowns that triggered a side-effect on change (`@change="handler"`),
the AppListbox callsite uses `@update:model-value="handler"` instead.

Files touched (23): WebAccessView, NetworkGroupsManagement,
AddSimpleIPSecConnectionModal, IPSecTemplateModal, BackupTab, AddExitModal,
AddProviderModal, AddFromTemplateClientModal, AddSimpleClientModal,
HistoryTab, ImportOpenVPNProviderModal, InterfaceLinkingTab, ProviderPoolTab,
AddFromTemplatePeerModal, IPSecClientEditModal, EndpointHistoryView,
MultiHopSetupWizard, FirewallConfig, AutoUpdateSettings,
UnifiedCertificatesView, AddIPSecInterface, IPSecOverlay, AccessControlMatrix.

**Phase 3 (v0.9.0.18) will target native checkbox/radio elements (audit
needed for count), date/color/file pickers, and `title=""` tooltips.**

---

## v0.9.0.15 (2026-05-24)

### Headless-UI sweep, phase 1: all system dialogs replaced

Browser-native `confirm()` and `alert()` calls produce un-styled,
un-themed OS dialogs that ignore dark mode, can't be customised, and
break the Privycs visual language. v0.9.0.15 sweeps all 16 `confirm()`
plus 1 `alert()` callsites across the frontend and replaces them with
the existing `ConfirmationModal` component (Headless UI Dialog,
theme-token styled, danger/info variants). The single `alert()` is a
validation message and becomes a Toast notification instead.

**Files touched (16):** `ServiceDetailModal`, `InterfacesView`,
`UnifiedInterfacesView`, `OpenVPNInterfaces`, `IPSecInterfaces`,
`GapAnalyzer`, `ApiKeysTab`, `DevicePostureTab`, `SiteToSiteTab`,
`SiteToSiteView`, `IPSecTemplatesTab`, `ExitAssignmentPanel`,
`IPSecConnections`, `IPSecOverlay` (provider + exit), `AutoUpdateSettings`,
`BackupTab`.

Pattern: the original trigger function now opens a reactive modal
state; the actual action runs on the modal's `@confirm` callback. Args
are stashed in a target ref so the callback can still reach them.

**Phase 2 (v0.9.0.16) will sweep the 53 native `<select>` elements
into Headless UI `<Listbox>`. Subsequent phases: native checkbox/radio
to Switch/RadioGroup, native date/color/file pickers, browser tooltips.**

---

## v0.9.0.14 (2026-05-24)

### Auto-update worker: periodic interview ticker (fixes "never updates")

The auto-update worker shipped in v0.9.0.7 ran only at gateway start
(plus toggle OFF->ON and explicit manual trigger). Remote agents that
connect later -- which on a real fleet is most of them, since remote
VPN sites take 10-60s to reconnect after a gateway restart -- were never
caught by the start snapshot. Result: operator turned the toggle on,
nothing visibly happened, conclusion was "auto-update never works".

The operator's original design (from the v0.9.0.7 conversation) called
for the gateway to *interview* the connected fleet on a periodic
interval. v0.9.0.14 implements that: a goroutine runs for the gateway's
lifetime and every `interval_seconds` snapshots the connected agent
list, classifies each, and pushes to any that are behind. Same safety
invariants as before (skip-on-pubkey-drift, skip-same-version,
skip-in-flight). Existing triggers (gateway-start, toggle-OFF->ON,
manual) remain additive so operators still see immediate action on
explicit operator events; the ticker just catches the late-connectors.

Interval is configurable in `/settings/system` under "Interview interval"
(default 300 s = 5 min; range 60..3600 s). Changes take effect on the
next tick -- no gateway restart needed.

Empty-fleet ticks are silent (no log line) so a quiet fleet doesn't
spam the gateway log.

---

## v0.9.0.13 (2026-05-24)

### Critical hotfix: ip_rules_sync no longer auto-deletes kernel rules

**Severity: critical for hosts that received the v0.9.0.12 push.**

v0.9.0.12 introduced an ip-rule reconciler that, on receiving an
empty desired-set from the gateway, deleted every kernel rule in the
priority window 1..32765 that wasn't in the desired set. That window
overlaps every other agent subsystem (domain routing at 750, overlay
clients at 500/999/1000, the VPN DNS source-rule at 100). The first
push hit the dev box and removed 5 rules including the source-rule
that made VPN-internal addresses reachable.

v0.9.0.13 removes auto-delete entirely, mirroring the long-standing
design of routing_sync_handler.go ("we never auto-remove routes -- this
prevents accidental deletion of WireGuard routes and other system
routes"). The reconciler now only adds new rules and replaces drifted
ones. To remove a rule, use the explicit delete endpoint plus an agent
restart (a follow-up will add a per-rule remove command). No DB schema
change; no API change; only the agent reconciler is touched.

---

## v0.9.0.12 (2026-05-24)

### Per-agent IP Rules (Policy Routing) -- slice E of 5

The last piece of the /connectivity/templates review. ip rules are
inherently per-host (priority slots, fwmark IDs, and routing tables are
machine-local), so the data model intentionally skips the template /
assignment indirection that the route side uses. Every row in the new
`agent_ip_rules` table IS the rule for one agent.

**Selectors and actions.** A rule selects packets by `from`, `to`, and/or
`fwmark` (at least one required, enforced by DB CHECK so an empty-selector
catch-all-everything rule cannot be created accidentally). Action is one of
`lookup <table_id>`, `blackhole`, `unreachable`, or `prohibit`. The
lookup/table-id pairing is also enforced by a DB CHECK so blackhole+table
combos are impossible.

**Priority window.** Privycs claims the priority range 1..32765. The
kernel-managed slots (0=local, 32766=main, 32767=default) are never
touched. Inside our window the agent reconciles to the desired state,
including deleting drift -- a rule disabled or removed in the UI is
deleted from the kernel on the next sync.

**UI lives in the existing /sites/{id}/config/routing stub.** Reuses the
`RoutingConfig.vue` placeholder that has been sitting empty since the
config layout was built. Adds an "IP Rules" entry to the per-server config
sidebar. Routes (the existing /sites/{id}/routing tab) and Rules
(/sites/{id}/config/routing) stay cleanly separated -- routes = "where
packets go", rules = "which table to consult".

**Sync path.** Same pattern as routes: gateway pushes the enabled-set on
agent connect (`ip_rules_sync` WebSocket message); the agent diffs against
`ip rule list`, applies `ip rule add` / `ip rule del`, and acks. API
mutations (create / update / delete / enable / disable) trigger an
asynchronous resync to the connected agent so changes land within seconds.

**No incremental commands.** Like routes, ip rules ride a single sync
message rather than per-rule add/del commands. Simpler agent state, no
out-of-order delivery hazards.

---

## v0.9.0.11 (2026-05-24)

### /connectivity/templates: multi-network per template + UX cleanup

Operator-requested: "ein Template für alle VPN Routen für edge2".
Now possible -- pick N networks in one template; the template installs
one kernel route per network on every assigned agent.

**Multi-network junction.** New `route_template_networks` junction
table; existing single-network templates are backfilled into it so
agent behaviour stays byte-identical. The `agent_routes_expanded` view
is rewritten as UNION ALL of two paths (junction-fan-out / legacy
fallback). Agent-side `addRoute` is unchanged -- it just sees N rows
instead of one and calls `ip route add` N times.

**Form UX cleanup.** Multi-select Listbox replaces the single Network
select. Custom CIDR field is hidden when networks are picked --
resolves the "is it Network OR CIDR?" confusion. Backward-compatible:
existing templates pre-fill the multi-select from their legacy
`destination_network_id`.

**Table cleanup.** Network column stacks multiple networks vertically.
The redundant "N assignments" badge text is removed -- the column
header already says "Assignments", so the count alone suffices.

---

## v0.9.0.10 (2026-05-24)

### Hotfix-of-hotfix: Edit-save self-regression + clipped modal dropdowns

**1. Edit-save no longer errors.** v0.9.0.8 added an auto-fill watcher
that copied the chosen network's CIDR into `destination_cidr`. This
collided with the backend constraint "exactly ONE of (network_id, cidr)
must be set" -- as soon as a user picked a network, the auto-fill
filled the CIDR, and Save failed validation. Watcher reverted.

**2. Modal Listbox dropdowns no longer clipped.** Modal `DialogPanel`
used `overflow-hidden`, which clipped Headless UI Listbox option
lists extending past the panel edge. Changed to `overflow-visible`
in both RouteTemplatesView and RouteAssignmentsView.

---

## v0.9.0.9 (2026-05-24)

### /connectivity/templates table-width hotfix + interface badge dark-mode fix

v0.9.0.8 caps + nested description weren't enough -- root cause was the
mismatched `whitespace-nowrap` between header and body cells. v0.9.0.9
uses `table-fixed` + explicit `<colgroup>` widths so body width is
ALWAYS the column width, never wider than the header. Body cells gain
`break-words` / `break-all` so long values wrap within the column.

Also: Interface badge used hardcoded `bg-info-100 / text-info-800`
shades (broken dark-mode), replaced with theme tokens.

---

## v0.9.0.8 (2026-05-24)

### /connectivity/templates: layout + UX + persistence transparency

First slice of a 5-part review. Schema-level work (multi-network per
template, `ip rule` policy routing) follows as v0.9.0.9 and v0.9.0.10.

**A. Table cells no longer overflow the header.** Description was wrapped
into the template-name cell with `whitespace-nowrap` -- long descriptions
blew the column wider than its header. Fixed: cell capped with `max-w-xs`,
name keeps nowrap, description wraps with `whitespace-pre-line` + break-words.

**B. Description newlines render correctly.** Plain `{{ description }}`
collapsed newlines to spaces; now `whitespace-pre-line` preserves them.

**B-bonus. Network selector auto-fills the CIDR.** The Network Listbox
already existed; v0.9.0.8 adds a watcher that copies the chosen network's
CIDR into the destination_cidr field IFF that field is empty. No
double-entry.

**C. Persistence-via-reconnect documented inline.** New info-box at the
top of the page explains: routes live in the kernel routing table only;
on agent restart/reboot they are re-pushed at re-authentication; sync is
add-only (delete only happens through the UI assignment-delete flow).

---

## v0.9.0.7 (2026-05-24)

### Auto-Update worker: UX + behaviour fixes from v0.9.0.6 review

Four fixes from operator review of the v0.9.0.6 panel; no schema or API
changes, behaviour adjustments only.

**1. Panel moved into `/settings/system`.** The dedicated `/settings/auto-update`
route and sidebar entry are removed; the panel now lives as a card-block inside
the System Configuration tab.

**2. Dark-mode-safe styling.** All hardcoded color shades replaced with theme
tokens (`bg-surface-secondary`, `border-border`, `text-text`). Now renders
correctly in both light and dark modes.

**3. Trigger semantics: proactive sweep on toggle OFF->ON, not on reconnect.**
v0.9.0.6 triggered an update on every agent reconnect (push-storms on flaky
links, force-updated intentionally-pinned agents). v0.9.0.7 removes the
reconnect trigger and sweeps the connected fleet when the operator flips
Enabled OFF->ON via the API.

**4. Default-OFF preserved.** The persisted config row was cleared so fresh
installs start with the toggle OFF as documented.

---

## v0.9.0.6 (2026-05-24)

### Agent Auto-Update worker (opt-in fleet rollout on every release)

After the v0.9.0.3 incident exposed how fragile the "manual push per release"
workflow was -- and v0.9.0.4 closed the silent-key-drift loophole -- this
release adds the missing piece: an opt-in worker that actually pushes the
local agent binary to the fleet on a configurable rollout policy.

**Default is OFF.** The toggle lives at `/settings/auto-update` (or the new
sidebar entry "Agent Auto-Update"). An operator must consciously enable it.

**When the worker fires:**
- Once at gateway start (catch-up for already-connected agents whose version
  is older than the local agent binary's).
- Once per agent on auth/reconnect (catches late-joiners).
- On demand via `POST /api/v1/admin/auto-update/trigger` ("Trigger Now"
  button in the UI), regardless of the persisted Enabled toggle.

**Safety invariants (not configurable):**
- Skip-on-pubkey-drift -- agents whose pinned signing pubkey differs from
  the gateway's currently-active pubkey are never pushed (would just fail
  signature verify anyway).
- Skip-same-version, skip-in-flight, skip-no-embedded-pubkey.

**Configurable rollout knobs:** enabled, canary agent ID (push first +
wait for installed), canary timeout, stagger seconds between pushes,
stop-on-failure.

**Telemetry:** every rollout writes back timestamp, succeeded/failed/
skipped counts, and the skipped-agent-IDs list. The UI panel renders
"Last rollout: ..." from this.

---

## v0.9.0.4 (2026-05-24)

### Security: agent-update signing hardening (no more silent key drift)

The agent-update signing pipeline lost a key earlier today and silently
regenerated a fresh one, which broke auto-update for every previously
deployed agent (their embedded pubkey no longer matched). This release
closes the failure mode on four layers; none of them change behaviour
when the system is correctly configured.

**1. install.sh now generates the Ed25519 signing seed at install time.**
Previously the gateway silent-regenerated on first boot if the seed was
absent. install.sh creates the keypair via portable openssl (works
without Go on fresh hosts), writes the seed to
`/etc/privycs/secrets.env` as `PRIVYCS_AGENT_SIGNING_KEY`, and mirrors
the matching pubkey to `/etc/privycs/agent_signing_pub.key` (mode 0644)
so the first `make agent` after install embeds the right pubkey.

**2. Gateway fail-fast on missing/unparseable signing seed.**
`cmd/gateway/agent_signing.go::load()` no longer regenerates silently.
Missing seed or malformed hex -> the gateway logs a multi-line recovery
banner and `os.Exit(1)`. The banner explains both recovery paths:
restore `secrets.env.bak.<date>` if the loss was accidental, or run
`make agent-signing-bootstrap` for a deliberate (fleet-breaking)
rotation. Silent regeneration is what orphaned the v0.9.0.3 fleet
update -- never again.

**3. Proactive drift detection: agent reports its pinned pubkey on auth.**
Agents now send `agent_signing_pub_key_hex` in the auth payload. The
gateway compares it to the currently-active pubkey at every auth and
emits a `Warning` per agent on mismatch ('next agent_binary_update WILL
fail signature verify'). Operators see the orphan list at auth time
instead of after a failed update push.

**4. `privycs-start.sh` pre-flight gate.**
`scripts/preflight_signing.sh` validates that the seed in `secrets.env`,
the pubkey file `/etc/privycs/agent_signing_pub.key`, and the pubkey
embedded in the local `bin/agent` all align. `privycs-start.sh` runs it
as the very first step and refuses to start the gateway on drift.

**New operator targets:**
- `make agent-signing-bootstrap` -- deliberate key rotation with backup
  (`secrets.env.bak.YYYYMMDD_HHMMSS`), connected-agent listing, and
  step-by-step rollout checklist printed. Refuses to run with a valid
  seed already present unless `--force` is passed.
- `make agent-signing-preflight` -- runs the start-up alignment check
  on demand for diagnostics.

**Operational note: v0.9.0.3 fleet recovery.** Two remote agents
(`agent-privycs-edge2`, `agent-wireguard-branch`) were stuck on
v0.9.0.2 after the v0.9.0.3 release because their pinned pubkey did not
match the regenerated gateway key. Both were repaired by SSHing in and
replacing `/opt/privycs/bin/privycs-agent` with the freshly built
binary (`curl ... && systemctl restart privycs-agent`). Both now run
v0.9.0.3, and v0.9.0.4 is shipping with the matching pubkey embedded
in their next auto-update cycle.

---

## v0.9.0.3 (2026-05-24)

### Retention: close cleanup gaps + restart three broken daily aggregations

Two related fixes to the timeseries pipeline that both manifest as
disk growth and missing dashboard data. No user-facing behaviour
change.

**Cleanup-Lücken in der `crowdsec_metrics`-Familie und `service_health_history`.**
The cleanup worker's hardcoded list called `cleanup_crowdsec_decisions`
(which only handles the `crowdsec_decisions` table) but had no
equivalent for the `crowdsec_metrics` tier ladder (raw / 1min / 5min
/ hourly / daily). The five tables had grown ~2.5 GB total since
2025-10-09 with no pruning. `service_health_history` (721 MB, oldest
row 2026-03-07) had neither a retention policy nor a cleanup
function.

Migration 001 adds:

- `cleanup_crowdsec_metrics_raw/1min/5min/hourly/daily()` — five new
  PG functions, each reading its retention from
  `data_retention_policies` (90 / 30 / 90 / 365 / 730 days
  respectively).
- `cleanup_service_health_history()` — same pattern, 90 days, filters
  on `checked_at`.
- Three new rows in `data_retention_policies` for the previously
  unconfigured tables (`crowdsec_metrics_hourly`, `_daily`,
  `service_health_history`).
- Six new entries in the hardcoded cleanup-function list in
  `cmd/gateway/cleanup_worker.go`.

First post-deploy run removed 279 576 rows across the three crowdsec
tiers; subsequent 12-hour ticks keep them at policy.

**Daily-Aggregation für WireGuard / System / CrowdSec war kaputt.**
`runHourlyDailyAggregations()` called the hourly→daily aggregators
for peer_traffic, openvpn_traffic, and ipsec_traffic — but had no
calls for WireGuard, System, or CrowdSec metrics. Symptom:
`wireguard_metrics_daily` had 0 rows (never aggregated), and both
`system_metrics_daily` and `crowdsec_metrics_daily` froze at
2025-12-07 (the date a previous deployment removed their calls).
Dashboards that read from the daily tier showed gaps.

Migration 001 also adds three new aggregator functions modelled after
`aggregate_peer_traffic_metrics_hourly_to_daily()`:

- `aggregate_wireguard_hourly_to_daily()` — MAX for cumulative byte
  counters, AVG for rates, MIN for `last_handshake_seconds_ago`, MAX
  for peer counts.
- `aggregate_system_hourly_to_daily()` — AVG for gauges, MAX for
  monotonic counters, MODE for identity strings (OS name, kernel
  version, etc.).
- `aggregate_crowdsec_metrics_hourly_to_daily()` — rounded AVG for
  per-tick counters, MODE for booleans/identity, latest JSONB list
  via `array_agg ORDER BY time DESC`.

All three are wired into `runHourlyDailyAggregations()` and use the
backfill-friendly `COALESCE(MAX(time), sentinel)` window pattern.
First post-deploy run backfilled 55 162 WireGuard daily rows plus
filled the 5.5-month gaps in system+crowdsec daily in 3.26 s total.

**Migration 001 is additive only** — no `DROP TABLE`, no row
deletion in the migration itself. Reversible via the matching
`.down.sql`.

---

## v0.9.0.2 (2026-05-23)

### Security: cookie-first auth + enforced agent-update signatures

Two small follow-ups that complete the v0.9.0.1 hardening foundations.
No user-facing behaviour change.

**Browser auth: cookie-first via the csrf-token signal (plan 0.5).**
The frontend's central API client (`config/api.js`) now uses the
JS-readable `csrf-token` cookie as the signal that the current
session already lives on the HttpOnly auth-token cookie path. When
that signal is present, the Bearer header is no longer attached --
the request authenticates by cookie only. The localStorage Bearer
fallback stays for pre-cookie-migration sessions, so **nobody is
logged out** by the change. After all active sessions have rotated
onto cookies, the localStorage path (and the ~30 view-level direct
fetches that still read from it) can be removed.

**Agent updates: signing enforcement turned on (plan 0.4).**
With the entire connected fleet on v0.9.0.1 (which embeds the
gateway's Ed25519 public key at build time), the `verify-and-log-only`
transition is closed. From v0.9.0.2 onwards, agents that ship with an
embedded pubkey REQUIRE a valid Ed25519 signature on every binary
update -- a missing, malformed or non-verifying signature aborts the
install. The SHA-256 check remains as a second integrity layer.
Legacy builds without an embedded pubkey continue to install via
SHA-256 only (they have no key to enforce against).

Agent update required (agents auto-update). No schema change.

---

## v0.9.0.1 (2026-05-23)

### Production-readiness hardening (security + code quality)

A wide-spectrum hardening pass across the gateway, agent and desktop
client. No behaviour change for end users -- existing sessions, agent
connections, and VPN tunnels keep working unchanged.

**Security**

- **Secrets at rest** -- every encrypted database column (SMTP password,
  OAuth client secret, IPSec EAP passwords, OpenVPN CA / server / client
  private keys, IPSec overlay-provider credentials) is now genuinely
  encrypted on write, with a self-verifying backfill that covered the
  existing rows. Read paths stay tolerant of legacy plaintext / agent-key
  envelopes so no decrypt suddenly fails.

- **Hardcoded database password removed from source.** The gateway's
  fallback config no longer carries a literal password. The credential
  is loaded at runtime from the configured `database.password` or the
  `DATABASE_URL` / `PRIVYCS_DB_PASSWORD` environment variable.

- **Agent updates are now Ed25519-signed (transition mode).** The
  gateway signs each published agent binary with a per-installation
  Ed25519 key (lazy-generated on first use, persisted in
  `/etc/privycs/secrets.env`); new agent builds embed the matching
  public key and verify the signature on every update. The current
  phase is verify-and-log-only -- installs never block, even on
  invalid or missing signatures -- so the signing path rolls out
  safely across the entire fleet. The SHA-256 check remains as a
  second integrity layer.

- **Browser authentication via httpOnly cookies (server-side
  complete).** Login, refresh and logout now set / rotate / clear
  `auth-token` (HttpOnly, Secure, SameSite=Lax) and `refresh-token`
  (HttpOnly, Secure, SameSite=Strict, path-scoped to
  `/api/v1/auth/refresh`) cookies. The refresh endpoint accepts the
  refresh token from the cookie or the body. The legacy
  Bearer / localStorage path keeps working for API clients and for
  browser sessions issued before the migration -- nobody is logged
  out.

- **OpenVPN auth hook fail-closed.** The handler now defaults to
  `authenticated := false`. The line was unreachable in any live
  deployment, but the latent landmine is gone.

- **TLS verification is documented secure-by-default.** Every
  `InsecureSkipVerify: true` in the codebase is bound to an explicit
  operator opt-in (`--insecure` on the desktop client; the
  admin-configured `LDAPConfig.SkipTLSVerify` for LDAP sync), with a
  justification at the call site.

**Code quality**

- **287 gosec HIGH and MEDIUM findings closed.** Bounds-checked VICI
  encoder rejects oversized frames before they reach the strongSwan
  socket; sensitive file/directory permissions tightened (swanctl
  certs and private dir under `/etc/swanctl`, agent update markers,
  backup-mount writes); every subprocess, file-inclusion and SQL
  builder site now carries an audit-ready justification.

- **817 previously-silent ignored errors are now explicit
  `_ = call(...)`** annotations. A pure annotation pass -- behaviour
  identical -- so the audit signal is legible and gosec G104 stops at
  zero.

- **golangci-lint configuration migrated to v2** to match the bumped
  CI action.

**Operations and CI**

- **CI gate hardened against the GitHub Node 20 deprecation (2 June
  2026).** Every workflow action is on a Node-24-capable major. The
  release workflow keeps GoReleaser pinned to v1, so existing release
  artefacts and the `.goreleaser.yml` schema are unchanged.

- **Re-pushing a release tag is now safe** -- the release workflow
  deletes any pre-existing GitHub Release for the tag before
  GoReleaser runs, eliminating the `tag_name already_exists` failure.

- **Migrations apply cleanly on every push** -- a new non-blocking CI
  job spins up a fresh PostgreSQL 16 and applies every
  `migrations/*.sql` in order. Breakage in the migrations directory
  is caught at PR time.

- **Dependency scanning on every push** -- `govulncheck` (Go) and
  `npm audit --audit-level=high` (frontend) run as part of the CI
  gate.

**Architecture and documentation**

- **About 33,000 lines of unwired `internal/*` scaffolding removed**
  (user-service, security-service, monitoring-service, theme-service,
  encryption, database). Each had zero importers and never reached a
  binary. The wired `internal/vpn-service` and
  `internal/overlay-service` packages stay. The running
  `cmd/gateway` (HTTP + WebSocket hub) and `cmd/agent` are
  unaffected.

- **CLAUDE.md reality-corrected.** The August 2025 phase records were
  aspirational in places (the "A+ Security Grade", "15+ security
  tools / SAST/DAST / blue-green deployments" claims). Three
  reality-correction blocks now separate aspirational from
  implemented at the source of truth.

Agent update required (agents auto-update). No schema change.

---

## v0.8.4.82 (2026-05-21)

### Fix: IPSec — disable the legacy strongSwan daemon (split-brain)

#### What

On a host where both strongSwan service units were running -- the
legacy strongswan-starter alongside the swanctl-based strongswan --
IPSec clients could not connect: every attempt was rejected at the
first handshake step with "no proposal chosen". The two daemons split
the work between them -- one held the loaded VPN connections, the other
held the UDP listener sockets -- so an incoming connection reached a
daemon that had no configuration to match it against.

The agent now disables the legacy strongswan-starter service whenever
it loads an IPSec configuration, so a single swanctl daemon is
authoritative for both the connections and the sockets.

#### Notes

The agent updates itself automatically and applies this on its next
IPSec deployment; there is no schema change and no action required.

---

## v0.8.4.81 (2026-05-21)

### Fix: OpenVPN client deletion in the unified view; modal confirm dialogs

#### What

- Deleting an OpenVPN client from the unified Connections view (single
  or bulk) reported success but the client stayed -- it reappeared on
  the next refresh. The unified delete handlers sent the removal
  command to the agent but never deleted the OpenVPN client's database
  row (the IPSec path already did this). Single and bulk unified delete
  now remove the client row and its routing rules.
- Bulk-delete confirmations in the unified Connections view and the
  OpenVPN clients view used the browser's system dialog. They now use
  the in-app modal dialog, consistent with the WireGuard views, and a
  failed bulk delete shows an in-app notification instead of a system
  alert.

#### Notes

Gateway and frontend change; there is no schema change.

---

## v0.8.4.80 (2026-05-21)

### Fix: IPSec twin-clone CA — config download no longer fails

#### What

Downloading a connection profile for a cloned IPSec interface failed
with "400 failed to load CA". The cloned certificate authority was
created without its issued-at / expires-at timestamps, and the CA
loader scanned those into non-nullable fields -- so the load crashed.

- The CA clone now copies the issued-at, expires-at and validity-days
  values, so a freshly cloned CA is a complete record.
- The CA loader tolerates missing timestamps, so already-existing
  cloned CAs load correctly as well -- the profile download works
  right away, without having to re-create the twin.

#### Notes

Gateway-only change; there is no schema change.

---

## v0.8.4.79 (2026-05-21)

### Fix: clone address re-homing; twins grouped in interface tables

#### What

- Cloning an OpenVPN or IPSec interface did not apply the IPv4/IPv6
  subnet override and dropped IPv6 entirely -- the interface's IPv6
  pool and every client/connection IPv6 address were not copied, and
  the re-homing step silently failed on the address-typed columns. The
  migration now copies the IPv6 pool and all client/connection IPv6
  addresses, and re-homes both IPv4 and IPv6 onto the subnet you enter,
  with the host part preserved. Verified end to end with a real clone.
- Interface tables now keep digital twins together: a cloned interface
  always appears in the row directly below its source -- in the unified
  Interfaces view and in the WireGuard, OpenVPN and IPSec views, no
  matter which column the table is sorted by.

#### Notes

Gateway and frontend change; there is no schema change.

---

## v0.8.4.78 (2026-05-21)

### Fix: IPSec digital-twin CA clone + clearer twin name field

#### What

- Creating an IPSec digital twin failed with a database scan error
  while cloning the source certificate authority -- the CA certificate
  is stored in one column, but the clone code read a different,
  always-empty column. It now reads the correct column and writes the
  cloned CA certificate to both, so an IPSec twin's PKI clones cleanly.
- The "Add Digital Twin" dialog's name field was a cramped, easily
  overlooked box wedged next to the subnet fields. It is now a clear
  full-width "New interface name" field with its own label and a short
  hint, so the clone reliably takes the name you enter.

#### Notes

Gateway and frontend change; there is no schema change.

---

## v0.8.4.77 (2026-05-21)

### Fix: OpenVPN/IPSec clone honours name and subnet overrides

#### What

Cloning or migrating an OpenVPN or IPSec interface ignored the name and
the IPv4/IPv6 subnet entered in the dialog -- the clone kept the source
interface's name and address space verbatim. Only WireGuard applied
those overrides.

- The clone now takes the name typed in the dialog.
- The clone is re-homed onto the entered subnet: the interface's own
  subnet and every client / connection address (IPv4 and IPv6) move
  onto the new prefix, with the host part preserved (a client on
  10.8.0.5 becomes 10.101.114.5). OpenVPN client config-dir entries are
  re-homed as well.
- This applies to both the digital-twin clone and the Migrate/Clone
  dialog, which share the same migration code. WireGuard already
  behaved correctly and is unchanged.

#### Notes

Gateway-only change; there is no schema change.

---

## v0.8.4.76 (2026-05-21)

### Fix: consistent key-material handling (OpenVPN twin deploy + others)

#### What

OpenVPN interface migrations and digital-twin clones could fail at the
deploy step with "failed to decrypt with any agent key". The root cause
was a whole class of bug: some key and secret columns hold their value
as plaintext and others as an encrypted envelope, and any code path
that assumed one form failed on the other.

- A single tolerant key-material accessor now backs every place the
  gateway reads a stored key or secret -- plaintext passes through, an
  encrypted envelope is decrypted, and a value is rejected only when it
  is a genuinely broken envelope. Every affected path was routed
  through it in one pass instead of being patched one at a time.
- Beyond the OpenVPN twin deploy this also fixes: an IPSec twin clone
  aborting on a connection's pre-shared key or EAP secret; the IPSec
  certificate download returning the raw envelope instead of a usable
  key; the OpenVPN overlay-provider configuration silently omitting the
  client key; and the Connect enrollment flow not decrypting client
  keys (an outdated guard meant the decryption step never ran).

#### Notes

Gateway-only change; there is no schema change.

---

## v0.8.4.75 (2026-05-21)

### Fix: Migration Jobs deletion and geolocation rate limiting

#### What

Two fixes for the Migration Jobs page.

- Deleting a migration job record returned "404 Not Found" for any
  already-finished job -- the handler only removed jobs still in the
  pending state. It now deletes pending, completed, failed and
  rolled-back job records, and refuses only a job that is actively
  deploying (with a clear conflict response rather than a 404).
- Batch geolocation lookups could fail with "429 Too Many Requests".
  Those lookup endpoints are POST requests only to carry a batch of IP
  addresses and perform no writes, but were being counted against the
  write rate limit; they are now exempt. Genuinely state-changing
  endpoints remain rate-limited.

#### Notes

Gateway-only change; there is no schema change.

---

## v0.8.4.74 (2026-05-21)

### Fix: domain routing for newly added VPN client interfaces

#### What

Traffic from a VPN client interface that was created after the server's
exit namespaces had already been built could fail to reach
domain-routed destinations -- the exit namespaces had no return route
for the new interface's subnet, so reply packets were dropped and the
connection never completed. Ordinary (non-domain-routed) traffic was
not affected.

- The agent now runs a periodic, idempotent self-heal that re-applies
  client-subnet return routes into every exit namespace. An interface
  added while the agent is running converges on its own, rather than
  depending on a particular event firing.

#### Notes

The agent updates itself automatically; there is no schema change.

---

## v0.8.4.73 (2026-05-21)

### Digital Twin: working OpenVPN twin deploy

#### What

OpenVPN interface migrations and digital-twin clones previously failed
at the deploy step with "agent did not respond to
openvpn_create_interface". They now deploy correctly.

- The OpenVPN migration deploy step sent an almost-empty payload (with
  the wrong field name) over a transport that never waited for a
  reply, so it failed every time. It now loads the full interface
  configuration and PKI and uses the correct command transport.
- A new agent capability writes a cloned interface's certificate
  authority, server certificate and key, DH parameters, TLS-Auth key
  and CRL to disk -- OpenVPN agents could previously only generate
  their own PKI, leaving a clone unable to start on a fresh agent.
- The cloned interface trusts the same client certificates as the
  source, and each client's config-dir entry (static IP, routes) is
  pushed.

#### Notes

Both the gateway and the agent are updated; agents update themselves
automatically. There is no schema change. This completes the
digital-twin deploy fixes across all three protocols -- WireGuard,
OpenVPN and IPSec.

### Migration Jobs tab

#### What

The Migration Jobs view added in v0.8.4.71 now lives inside the VPN
Connections page as a tab beside Gap Analyzer, and job records can be
cleared in bulk.

- Reach it via VPN -> Connections -> Migration Jobs; the standalone
  sidebar entry has been removed.
- Multiple job records can be selected and deleted at once, alongside
  the existing per-row delete and roll-back actions.

---

## v0.8.4.71 (2026-05-21)

### Migration Jobs page

#### What

Interface migrations and digital-twin clone jobs now have a dedicated
page, reachable from the VPN section of the sidebar.

- The new "Migration Jobs" view lists every migration and digital-twin
  clone job across all agents -- protocol, mode, source and target
  agent, live status and progress, and the user who started it.
- The list can be filtered by status and refreshes automatically, so
  an in-progress clone advances without a manual reload.
- Each job offers a roll-back action (for a completed or failed
  migration) and a delete-record action, both confirmation-gated.

#### Notes

This is a frontend-only change; the underlying migration-job API
already existed. The digital-twin clone confirmation that says "track
progress in Migration Jobs" now points at a page that exists.

---

## v0.8.4.70 (2026-05-21)

### Digital Twin: working IPSec twin + twin-pill UI fixes

#### What

The IPSec digital twin is now functional end to end, and the twin
connector pill introduced in v0.8.4.69 has follow-up fixes.

- IPSec autosync had never run: the connection-enumeration query
  referenced a column that does not exist and silently returned
  nothing. It now enumerates connections correctly. The same defect
  had also disabled OpenVPN autosync, which is fixed as well.
- A twin clone previously deployed a near-empty configuration to the
  agent, leaving the cloned IPSec interface with an all-default,
  non-working swanctl config. The clone now reuses the full
  interface-deploy path and receives the complete configuration --
  certificates, address pools, proposals, PSK/PPK and EAP users.
- Autosync now propagates IPSec connection additions, removals and
  in-place field edits, as well as interface-level configuration
  changes, to the clone.
- The twin connector pill now renders on a centred second line under
  the interface name in every interface table, and also appears in the
  WireGuard interface view (previously only the unified and OpenVPN /
  IPSec views).
- Fixed a false "Failed to create interface" error that appeared after
  starting a digital-twin clone -- the clone job had in fact started
  correctly.

#### Notes

The IPSec twin fix is gateway-only; no agent update is required and
there is no schema change. Connection PSK / EAP secrets are now
re-encrypted for the target agent on a cross-agent twin, and a
re-encryption failure aborts the clone rather than being ignored.

---

## v0.8.4.69 (2026-05-21)

### Digital Twin: pair-connector visual, per-protocol display, 1:N support

#### What

Twin links are now drawn as a connector between the two interfaces and
appear in every interface view.

- The twin indicator is a pair connector naming both ends -- the source
  interface, an infinity glyph, then the clone -- replacing the plain
  "twin source / twin clone" badge. The interface's own side is
  emphasised, so the identical connector on the source row and on the
  clone row shows at a glance which half you are looking at.
- Twin links now also render in the per-protocol OpenVPN and IPSec
  interface lists (both table and card view), not only in the unified
  interface view.
- A source interface linked to several clones is fully manageable from
  the source side: the connector shows the clone count and its menu
  lists every clone with its own Gap Analyzer, autosync toggle and
  unlink actions. Previously a multi-clone source could only be managed
  from each individual clone.

#### Notes

A new read-only endpoint, GET /api/v1/interfaces/twins, returns every
twin link with both interface names resolved; all three interface lists
overlay it to draw the connector. A source interface can be linked to
any number of clones; each clone still has exactly one source. Gateway
update required; the agent is unaffected and there is no schema change.

---

## v0.8.4.68 (2026-05-19)

### Digital Twin: full OpenVPN/IPSec certificate parity + IPSec key-at-rest encryption

#### What

Digital twins now reproduce OpenVPN and IPSec PKI faithfully, and IPSec
private keys are encrypted at rest.

- OpenVPN autosync mirrors the source client certificate verbatim
  (same certificate; the private key is re-encrypted for the target
  agent) instead of issuing a fresh one — the same client profile now
  validates against both source and clone.
- IPSec twins work with certificate authentication: the CA, the server
  certificate and each connection's remote/client certificate are
  cloned to the target agent, deployed, and the references re-pointed.
  Idempotent, so the periodic backstop can re-run safely.
- The OpenVPN interface clone now also re-encrypts the copied server
  and client keys for the target agent.

#### Notes

IPSec CA and certificate private keys are now AES-256-GCM enveloped at
rest with the per-agent key (the scheme already used for WireGuard
keys), replacing plaintext storage. Keys are decrypted server-side only
at the moment of use (certificate signing, agent deployment, mobile
profile export). A one-time, idempotent startup migration enveloped any
existing keys.

#### Compatibility

Gateway-only change — no agent update is required and the agent
protocol is unchanged. No schema change; existing interfaces and twins
keep working.

---

## v0.8.4.67 (2026-05-18)

### Digital Twin: unlink and runtime autosync toggle

#### What

A linked twin used to be a dead-end: there was no way to release it,
and autosync could not be changed after linking (re-linking returned a
409 conflict). Both are now possible at any time.

- Unlink is release-only: it removes the twin relationship so the clone
  becomes a normal editable interface again. The clone and all its
  peers, clients and connections are kept intact - nothing is deleted.
- Autosync can be switched on or off on an existing twin at any time
  without re-linking.
- These actions are available from a dropdown on the twin chip in the
  interface list (table and cards) and from the Gap Analyzer, which now
  recognises an already-linked pair and shows a live autosync switch
  and an Unlink button in place of the Link button.

#### Compatibility

New admin endpoints for unlink, autosync toggle and twin status; the
unified interface payload now also exposes the per-twin autosync flag.
No schema change; existing twins keep working.

---

## v0.8.4.66 (2026-05-18)

### Digital Twin Autosync: delete propagation

#### What

Source deletions now propagate to the clone, completing the autosync
loop. A clone-only entity (one the source no longer has) is removed
using the same tested per-protocol delete handler a manual delete uses
- peer, OpenVPN client, or IPSec connection - including the agent-side
teardown.

- Only the periodic backstop deletes, never the event path, so each
  confirm pass is a genuine time-separated observation.
- A clone-only entity is removed only after it has stayed clone-only
  for the configured number of consecutive backstop ticks ("Delete
  Confirm Passes"). If it reappears on the source the count resets.
  With defaults removal lands roughly 15-30 minutes after the source
  entity is deleted.
- A delete already in progress is excluded from detection, so it is
  never re-issued; re-invocation is idempotent on every protocol.

#### Notes

The event path is unchanged: it still does add/update plus drift
flagging only. The previously provisioned "Delete Confirm Passes"
setting is now active and the settings page and documentation describe
the live behaviour.

#### Compatibility

No schema or API change. Existing twins keep working; flows are
unchanged when an interface is not part of an autosync twin link.

---

## v0.8.4.65 (2026-05-18)

### Digital Twin Autosync (event engine + backstop + settings)

#### What

The autosync engine shipped dormant in v0.8.4.64 is now live for
add/update propagation, with a periodic safety-net and a settings page.

- Event-driven autosync: a successful add or update on a source
  interface (peer, client, connection, bypass, or interface settings;
  all protocols) schedules a debounced reconcile of its autosync
  clones.
- Backstop reconcile worker: a periodic, stale-only safety-net that
  re-reconciles twins the event path missed. Add/update plus drift
  flagging only, bounded per tick, never overlapping an in-flight twin.
- A new "Digital Twin Autosync" settings page exposes the event master
  switch and debounce window, the backstop enable/interval/per-tick
  cap, and a provisioned delete-confirm-passes value. Changes apply
  within seconds without a restart.

#### Notes

Delete propagation is still deferred: a clone-only entity is detected
and flagged as drift, never auto-removed. An environment kill-switch
can hard-disable either subsystem without database access.

#### Compatibility

Additive only: new `twin_autosync_settings` table (migration 137), new
admin endpoints `GET` and `PUT /api/v1/interfaces/twin/settings`. Flows
are unchanged when an interface is not part of an autosync twin link.

---

## v0.8.4.64 (2026-05-18)

### Interface Digital Twins (phase 1)

#### What

Interfaces can be managed as digital twins of one another across
agents.

- "Add Digital Twin" clones an existing interface (any protocol, incl.
  all peers) onto a different agent, re-homing addresses into the
  target subnet while preserving the host identity. Entry points: the
  unified interface view and the OpenVPN / IPSec interface views.
- Existing interfaces can be married retroactively from the Gap
  Analyzer (link a source to an already-existing interface as its
  twin, optional autosync) without cloning.
- A managed twin clone is read-only: the server rejects edits to the
  clone interface and its peers/clients/connections/bypass on all
  protocols. The source is the single point of change.
- The interface overview shows a twin chip linking straight to the Gap
  Analyzer pre-selected on the pair for diff and manual resolve.

#### Notes

The autosync engine is included but dormant in this release (no
behaviour change until a later phase wires the event hooks);
event-driven convergence and full delete propagation are the next
phase.

#### Compatibility

Additive only: new `interface_twins` table (migration 136), new admin
endpoints `POST /api/v1/interfaces/twin` and `/api/v1/interfaces/twin/link`.
Flows are unchanged when an interface is not part of a twin link.

---

## v0.8.4.59 (2026-05-17)

### Gap Analyzer reworked into a focused digital-twin view

#### Problem

The interface Gap Analyzer dumped every peer field, burying the only
question that matters when validating a clone: are the two interfaces a
digital twin, or are there real gaps?

#### Change

- Per matched peer pair it now compares only the twin-defining fields:
  VIP host identity, routed AllowedIPs, bypass networks, excluded
  networks, networks-behind-peers, networks-behind-server, client
  AllowedIPs. A pure subnet-prefix shift of the VIP is expected and
  shown as "twin OK"; a host-octet/suffix mismatch, or a VIP outside
  its own interface subnet, is a gap. Network definitions must match
  verbatim.
- One sortable table styled exactly like the Users table, a verdict
  banner, and per-item highlighting of the individual missing entries
  using the standard theme accent tokens (correct in light and dark).

### Per-peer digital-twin synchronizer

#### Change

- Matched peer pair: in-place sync of the chosen side via a new admin
  endpoint `POST /api/v1/peers/sync`. Network definitions copied
  verbatim; the VIP re-homed into the target interface subnet with the
  host identity preserved (never verbatim); target interface
  regenerated and redeployed.
- Peer on one side only: a direction-correct create action clones it
  onto the missing interface via the existing clone endpoint, which
  re-homes addresses into the target subnet and falls back to the next
  free address on a host collision.

#### Compatibility

WireGuard/AmneziaWG only in this phase (IPSec/OpenVPN rejected by the
endpoint). Idempotent: an already-twin pair is a no-op. The sync
planner has unit coverage for the verbatim-vs-re-home rules. No schema
change.

---

## v0.8.4.49 (2026-05-17)

### Fix: bypass-rule reconcile was skipped by a query type error

#### Problem

The bypass-rule reconcile added in v0.8.4.48 never executed. Its
OpenVPN-client address lookup applied COALESCE(..., '') directly to
inet-typed columns, which PostgreSQL rejects ("invalid input syntax
for type inet"). The worker's fail-safe correctly skipped the prune on
the query error -- so nothing was cleaned and, importantly, nothing was
damaged -- but the housekeeping silently did not run.

#### Change

- OpenVPN inet address columns are rendered with host() before
  COALESCE; the one character-varying column keeps a plain COALESCE
  (host() rejects non-inet input). Both the WireGuard and OpenVPN
  lookups were validated against the live schema.

#### Compatibility

No behaviour change beyond letting the v0.8.4.48 reconcile actually
run. The two fail-safes (gateway skips on any DB error, agent no-ops
on an empty valid set) are unchanged.

---

## v0.8.4.48 (2026-05-17)

### Stale per-client bypass rules are now reconciled away automatically

#### Problem

After a cross-agent clone (before the v0.8.4.45 remap fix), a target
agent could retain priority-500 bypass policy rules whose source is a
client address that no longer exists there. They are inert -- no client
matches them -- but they clutter the routing policy and never
self-clean: bypass-rule removal was only ever triggered for a client's
current address, never its retired ones.

#### Change

- The gateway cleanup worker reconciles bypass rules by source IP in
  addition to its existing table-name reconcile. It derives the
  authoritative set of valid client addresses for the agent from the
  database (every WireGuard peer and OpenVPN client on the agent's
  interfaces, existence-based -- an offline-but-valid client is never
  treated as an orphan) and asks the agent to drop priority-500 bypass
  rules whose source is not in that set.
- Removal reuses the existing exact-source deletion primitive; it is
  never a broad rule sweep. Two independent fail-safes guard it: the
  gateway skips the prune entirely if any database lookup fails, and
  the agent treats an empty valid set as a no-op.

#### Compatibility

Housekeeping only, no schema change and no functional effect (the rules
removed never matched traffic). Runs on the existing periodic reconcile
cadence, clearing both the existing backlog and any future stragglers
without operator action. Protocol/interface agnostic; IPSec is
unaffected (separate traffic-selector mechanism).

---

## v0.8.4.47 (2026-05-17)

### Bypass return-path SNAT is now universal across egress devices

#### Problem

The bypass return-path SNAT introduced in v0.8.4.46 was restricted to
plain L3 uplinks (eth*/en*). Agents that reach internal networks via a
next-hop gateway were fixed, but agents whose bypass destinations
egress a site-to-site tunnel (or any other non-eth uplink) were still
broken: the client's tunnel address was not source-NATed on that
egress, the far side has no route back for the client subnet, and
replies were dropped. The earlier assumption that a site-to-site tunnel
transparently routes the client subnet back did not hold in practice.

#### Change

- Egress eligibility is now a universal denylist instead of an
  eth*/en* allowlist. The client return-SNAT is installed on whatever
  device the bypass routing table actually resolves for a destination
  -- plain uplinks, site-to-site routers, bridges/bonds and any other
  forwarding device alike, regardless of interface name.
- Excluded only where SNAT is provably wrong: overlay exit veths, the
  client-facing shield/mobile tunnel interfaces, the OpenVPN exit
  tunnel and loopback. The bypass routing table never resolves a
  destination to those, so this is a safety guard, not a limitation.

#### Compatibility

Behavioural fix only, no schema change. Supersedes the narrower
v0.8.4.46 scope. The overlay exit path is untouched. Still
protocol/interface agnostic for WireGuard, AmneziaWG and OpenVPN
bypass; IPSec bypass remains unaffected (separate server-side
traffic-selector mechanism).

---

## v0.8.4.46 (2026-05-17)

### Shielded/overlay client bypass networks: return path now reliable

#### Problem

Bypass (split-tunnel) networks were unreachable for shielded/overlay
clients on some agents. The forward path was correct -- the per-client
policy rule and the bypass routing table resolved every bypass
destination properly -- but when a destination egressed a plain
next-hop gateway uplink (instead of a return-routing site-to-site
tunnel), the client's tunnel address was not source-NATed on that
egress. The upstream network had no route back to the client subnet, so
replies were dropped. Agents whose bypass traffic egressed a
return-routing site-to-site tunnel were unaffected, which is why the
symptom appeared on some agents but not others.

#### Change

- The agent resolves the egress device the bypass routing table
  actually uses for each bypass destination and installs an idempotent
  POSTROUTING MASQUERADE for the client there.
- This is restricted to plain L3 uplinks (eth*/en*). WireGuard /
  AmneziaWG and site-to-site tunnels, OpenVPN tunnels, overlay veths and
  shield interfaces are intentionally excluded: they either carry the
  client subnet back transparently or must not be NATed (the overlay
  exit namespace handles its own NAT).
- The fix lives in the shared bypass-rule path, so it is protocol- and
  interface-agnostic across WireGuard, AmneziaWG and OpenVPN bypass.

#### Compatibility

Behavioural fix only, no schema change. The transparent site-to-site
bypass case and the overlay exit path are unchanged (the new SNAT is a
no-op for non-eth*/en* egress). IPSec bypass is unaffected: it uses
server-side traffic-selector narrowing, a separate mechanism that does
not route bypass traffic through the server at all.

---

## v0.8.4.45 (2026-05-17)

### Cross-agent clone: shielded peers no longer stranded; AmneziaWG restart fixed

#### Problem

Two issues in the same area:

1. Cloning a WireGuard/AmneziaWG interface to another agent with an
   address override left the copied peers addressed in the SOURCE
   interface's subnet. The per-peer subnet remap was keyed by the target
   interface and ran before the peers were copied there, so it updated
   nothing. The server-side interface config hid this (it re-derives peer
   addresses from the interface subnet), but the downloaded client config
   and the target agent's per-client policy routing used the stranded
   address -- shielded clients on the cloned interface could not pass
   traffic.
2. Restarting an interface from the VPN management view always called
   wg-quick. AmneziaWG interfaces are managed by awg-quick with their own
   config path, so the restart failed with a server error for any
   obfuscated interface.

#### Change

- The clone now performs the peer subnet remap after the peers are
  copied onto the target interface, so the address fields are correctly
  rewritten onto the target subnet (host part preserved). No-op when
  source and target subnets match.
- The client-config download re-homes the peer address into the parent
  interface subnet as defense-in-depth, so a stranded database value can
  no longer surface in a downloaded config.
- Interface restart is now variant-aware: the agent picks awg-quick or
  wg-quick from the interface's obfuscation flag, the same contract
  config-apply and autostart already use. Both restart entry points pass
  the flag, and the unified interface lookup now returns it -- previously
  it was omitted, so the flag defaulted to false (the root cause).

#### Compatibility

Behavioural fix only, no schema change. Vanilla WireGuard interface
restart, clone within the same subnet, and aligned client configs are
unchanged (the new paths are no-ops there).

---

## v0.8.4.44 (2026-05-17)

### VPN software install: kernel module now offered only where it makes sense

#### Problem

The VPN-software page let you tick "install kernel module" for WireGuard
and AmneziaWG on every agent -- including container-based agents. A
container (LXC/docker) shares the host kernel and cannot load kernel
modules, so the option was meaningless there: the agent either silently
skipped it (AmneziaWG) or attempted it and failed (WireGuard).

#### Change

- Agents detect their environment on registration
  (`systemd-detect-virt --container`) and report whether they run inside
  a container or on a host/VM.
- On containers, the VPN-software view disables the "install kernel
  module" checkbox for both WireGuard and AmneziaWG, defaults to
  userspace-tools-only, and shows an explanatory note. On hosts and VMs
  the option and its defaults are unchanged.
- The agent-side installer now also skips the kernel module on containers
  for WireGuard, matching the existing AmneziaWG behaviour (defence in
  depth -- the UI no longer offers it, and the agent would not act on it
  even if requested).

#### Compatibility

Additive only. New `agent_configurations.is_container` column
(migration 135), mirroring the existing `awg_capable` capability flow.
No behaviour change on host/VM agents.

---

## v0.8.4.43 (2026-05-16)

### Cross-agent AmneziaWG clone keeps its obfuscation

Cloning an obfuscated AmneziaWG interface onto another agent copied the
obfuscation configuration into the database correctly, but the clone/
migrate deploy path hand-built the interface configuration and never
rendered the AmneziaWG fields. The cloned interface therefore ran as
plain WireGuard with no DPI resistance. The deploy path now reuses the
same obfuscation renderer the client-config path already uses, so a
clone keeps the AmneziaWG behaviour of its source.

### Shielded IPv6 restored across all clients (veth link-local sinkhole)

All shielded clients on an exit could lose IPv6 connectivity while IPv4
kept working.

#### Root cause

The overlay veth setup performs an address flush which also strips the
kernel's auto-assigned IPv6 link-local. The kernel does not regenerate a
link-local on an already-up interface, so the link-local lookups returned
nothing. When that happens the IPv6 default route and the per-client
namespace return route are intentionally omitted (a leak-prevention
sinkhole, so v4 and v6 cannot diverge across exits) -- which blackholed
all shielded IPv6.

#### Fix

- The host-side and namespace-side link-local lookups now deterministically
  ensure a link-local is present (assigning one if the flush removed it)
  before returning it. Idempotent; no change when one already exists.
- Because the lookups run on both a cold namespace rebuild (reboot / full
  rebuild) and the runtime routing re-sync, the pre-existing IPv6 default
  and return-route logic now works reliably in both cases.

---

## v0.8.4.42 (2026-05-16)

### IPSec split-tunnel: IPv6 excluded networks now honored across all client profiles

Networks marked as excluded (the client routes them off-tunnel via its
own path, for example a site-to-site link) were silently sent through
the VPN for IPv6 on every generated IPSec client profile. A shielded
client therefore could not reach IPv6 networks it was supposed to reach
off-tunnel, while IPv4 worked correctly.

#### Root cause

The split-tunnel exclude logic was IPv4-only. The IPv6 path was
hardcoded to a full tunnel on every profile generator: Windows added a
blanket `2000::/3` route, Linux appended a blanket `::/0` to `remote_ts`,
and the iOS/macOS profile set `IncludeAllNetworks` which makes Apple
ignore per-route exclusions entirely. IPv6 excluded networks were never
carved out.

#### Fix

- Windows: the unconditional `2000::/3` route is replaced with the IPv6
  complement (`2000::/3` minus the IPv6 excluded networks), mirroring the
  IPv4 complement. DNS servers that sit inside an excluded range are kept
  on the VPN via host routes (`/32` for IPv4, `/128` for IPv6).
- Linux: `remote_ts` now uses a dual-stack complement (IPv4 subtracted
  from `0.0.0.0/0` and IPv6 subtracted from `::/0`).
- iOS / macOS: `IncludeAllNetworks` is gated off when excluded networks
  exist; the profile emits IPv4 and IPv6 dictionaries with
  `OverridePrimary` and `ExcludedRoutes`, plus DNS host routes as
  `IncludedRoutes` so name resolution stays on the VPN.

#### Compatibility

No behaviour change when no excluded networks are configured --
full-tunnel profiles remain byte-identical. Android was already correct
(the raw dual-stack exclude list is passed to the client). The superseded
IPv4-only helper is retained commented out for reference. Unit tests
were added for all three profile generators.

---

## v0.8.4.41 (2026-05-15)

### Overlay namespace startup race fixed -- exit points no longer stuck after restart

A latent data race in the agent's overlay namespace state could leave
VPN exit-point namespaces permanently stuck after an agent restart,
reporting `no Gateway subnet` and never establishing their tunnels.

#### Root cause

The agent's in-memory namespace store used an unconditional overwrite.
Partial-entry code paths (single-peer activation, local discovery) could
run after the Gateway config sync had already delivered the allocated
veth subnet and clobber it back to empty. This was harmless while a
local subnet fallback existed, but once the fallback was removed (so the
Gateway remains the single source of truth for collision-free subnet
allocation) the clobbered subnet became a hard startup failure with no
self-healing path -- affected peers ended in a permanent error state.

#### Fix

- The namespace store now uses merge semantics: an existing entry is
  updated in place and Gateway-sourced fields (subnet, keys, endpoint,
  identifiers) are never overwritten with empty incoming values. An
  empty incoming value means "the caller did not have this field", not
  "clear it".
- Config sync additionally self-heals: a peer left in an error state
  purely because its subnet was missing is reset for retry as soon as a
  valid subnet arrives.

#### Impact

After restart, all overlay exit-point namespaces come up with their
correct subnet, veth pair, tunnel config and routing. The fix removed
the dependency on restart timing entirely; remaining non-handshaking
exits are unreachable upstream provider endpoints, a separate
operational concern unrelated to this bug.

---

## v0.8.4.40 (2026-05-15)

### Interface Gap Analyzer + OpenVPN client-side proto/Happy-Eyeballs + DNS-pin-route fixes

Mixed release: one new operator tool, two long-standing OpenVPN config
bugs closed.

#### Gap Analyzer — new tab under `/vpn/unified/connections`

Side-by-side peer-diff view for two interfaces (parent vs clone, or
any pair). Picks two interfaces via Headless UI Listbox, fetches
their peer lists, matches peers by name (with public-key fallback),
renders 17 DB-row fields per peer in a comparison table with diff
highlighting. List-valued fields (peer_networks, server_networks)
use Set-comparison and label `only in parent` / `only in clone` in
the diff tooltip.

Sections collapse via Headless UI Disclosure; sections with no
diffs default-collapsed so the operator sees drift first. A
Headless UI Switch toggles `show only differences` (default on)
which hides matching rows for high-signal scanning. Stats cards
at the top mirror the connections-overview pattern: total fields
compared, matching, differing.

Design strictly follows existing connections-overview: theme
tokens (`bg-primary-*`, `bg-surface-*`, `bg-success-*`,
`bg-warning-*`, `border-border`, `text-content-*`) for full
dark/light parity, no hardcoded colors. New component lives at
`frontend/src/components/vpn/unified/GapAnalyzer.vue` (separate
file — UnifiedConnectionsView was already 3400+ lines).

#### OpenVPN client `.ovpn`: `proto udp6` → `proto udp` (Happy Eyeballs)

The generated client `.ovpn` had `proto udp6` because it inherited
the value from the server-side config field. `proto udp6` on the
client side forces AAAA-only DNS resolution with no v4 fallback —
on Windows clients with broken or absent v6 connectivity this
produces `Cannot resolve host address ... [AF_INET6]` and an
infinite restart loop. Officially OpenVPN Connect 3.x also
aborts. Linux and Android (ics-openvpn) are more tolerant and
silently fell back, hiding the bug for everyone except Windows.

Fix: client config generator normalizes the protocol — strips the
trailing `6` so `udp6` becomes `udp` and `tcp6` becomes `tcp` in
the client `.ovpn`. `proto udp` makes the resolver fetch BOTH A
and AAAA records and connects via whichever family the kernel
selects (Happy Eyeballs per RFC 8305). Server side stays
`udp6` — Linux's `IPV6_V6ONLY=0` default keeps the server
socket dual-stack listening, accepting v4 connections via
v4-mapped-v6. Inner-tunnel dual-stack (ifconfig + ifconfig-ipv6
pushes) unchanged.

Existing client `.ovpn` files keep working on tolerant platforms;
Windows clients hitting the resolver bug need to re-download
their profile.

#### DNS-pin route push (`/32` and `/128 vpn_gateway`)

The gateway pushes `route 10.x.y.0 255.255.255.0 net_gateway`
for the LAN subnet that contains the pushed DNS server, so the
LAN keeps direct routing. But the DNS server's own IP was inside
that net_gateway range — DNS queries went out the client's
default route, not the tunnel. Clients with a site-to-site
WireGuard tunnel back to the gateway then hit asymmetric
routing: forward via direct LAN, return via the site-to-site
tunnel. Stateful firewalls on the home router dropped UDP/53
and TCP/53 replies as "unsolicited"; ICMP and high-port TCP
survived because of how conntrack tracks them. iOS / Android
clients without site-to-site never noticed.

Fix: for every pushed `dhcp-option DNS <ip>` the generator now
also pushes a more-specific `/32` (or `/128` for v6) route via
the tunnel. Longest-prefix-match makes the host-pin win over
the surrounding `/24 net_gateway`. Applied unconditionally — it
is a no-op for clients without site-to-site or
redirect-gateway, and the fix for those who have one. IPv6
DNS servers get the matching `dhcp-option DNS6 <ip>` plus
`route-ipv6 <ip>/128 vpn_gateway` (the v6 push directive
already existed in OpenVPN 2.5+; we now actually emit it for
v6 DNS server entries).

Three code paths fixed in lockstep so the pin is consistent
regardless of which generator the client hits:

- `cmd/agent/openvpn_config_generator.go` server-side
  `.conf` template (`PushDNS` loop)
- `cmd/agent/websocket_agent_openvpn_client.go` per-client
  CCD writer (`push_dns` from WebSocket command)
- `cmd/gateway/openvpn_client_config_generator.go` client
  `.ovpn` download (the `proto` normalize path above)

No client redownload required for the pin-route — the server
pushes it via PUSH_REPLY at every connect/reneg. Disconnect +
reconnect picks it up immediately; otherwise it takes effect at
the next renegotiation (~hourly).

---

## v0.8.4.37 (2026-05-14)

### Cross-protocol routing trigger + routing-policy consistency completion

Follow-up release closing the silent-fail in cross-protocol routing
setup that v0.8.4.36's policy-consistency sweep exposed, plus the
remaining frontend `geo` defaults that v0.8.4.36's backend rename
missed.

#### Cross-protocol auto-routing now works (WG-client → OpenVPN/IPSec exit)

When a WireGuard peer's auto-selected exit was OpenVPN (because the
overlay-provider's pool exposes cross-protocol exits), the
gateway's `triggerRoutingUpdate` silently failed: it JOINs
`wireguard_peers ON ep.id = exit.ExitPeerID`, but the exit's ID is
an `openvpn_overlay_exits.id`, not a `wireguard_peers.id`. Query
returned no rows, the setup command was never dispatched, no
priority-1000 ip-rule was created on the host, and the peer ran
without any exit routing — its traffic fell through to the host's
default route. Symmetric path for OpenVPN-client → WG-exit was
already wired (uses `apply_cross_protocol_routing` + the existing
agent-side `applyCrossProtocolRoutingCommand` handler).

Fix: in `autoCreateWireGuardRoutingRule`, branch on `exit.ExitProtocol`.
WG exit → existing `triggerRoutingUpdate`. Non-WG exit → new
`triggerCrossProtocolRoutingForWGPeer` which looks up the OpenVPN
exit's namespace/veth via `UnifiedRoutingEngine.getExitByID`,
builds the routing command via the existing
`BuildRoutingCommand`, and sends `apply_cross_protocol_routing`
to the target agent. WG and OpenVPN client-direction now have
fully symmetric auto-routing paths.

`triggerRoutingUpdate`'s WG-only JOIN also gained a loud ERROR
log when it hits the no-rows case, so future cross-protocol drift
(e.g. a new exit type) stops being invisible.

#### Defensive fallback for unknown routing policies

The three routing engines (`OverlayClientRoutingManager`,
`UnifiedRoutingEngine`, `UnifiedRoutingEngine` cross-protocol)
previously returned `unknown routing policy: <x>` and aborted exit
selection entirely when the policy string didn't match a known
constant. A typo, a partial migration, or any future drift
between frontend/backend/DB took the routing pipeline offline for
the affected peer.

All three switch defaults now: warn-log the unknown value AND
fall back to `lowest_latency` selection. The peer still gets a
working exit; the operator still gets a visible log to chase the
drift.

#### Frontend `geo` → `geo_nearest` rename completion

v0.8.4.36's backend sweep canonicalized `geo_nearest` everywhere
in Go-side code and migrated DB rows. Two frontend code paths
were missed:

- `PeerTemplateModal.vue` had four `routing_policy: 'geo'` references
  (default form, dropdown option value, edit-fallback, reset-form).
  Templates created since v0.8.4.36 still wrote `'geo'` into
  `peer_routing_rules.routing_policy` because the modal POST
  payload carried the legacy literal.
- `PeerRoutingConfig.vue` had a `normalizePolicy()` helper that
  actively mapped `geo_nearest → geo` — i.e. it was downgrading
  the canonical value back to the legacy one before sending to
  the API. Direction now reversed: `geo → geo_nearest` (defensive
  for legacy template payloads).
- The dropdown option in PeerRoutingConfig also changed value
  from `'geo'` to `'geo_nearest'` to match.

Six remaining backend `'geo'` string-literals in non-routing
contexts (workers, clone-readback COALESCE defaults) replaced
with `'geo_nearest'` for full consistency.

#### Migration error-log now includes both decrypt key candidates

The migration "cannot decrypt interface private key" error path
now reports both the target and source agent IDs and which keys
were tried, so future failures can be diagnosed from one log
line. (Already shipped in v0.8.4.36 but called out here for
completeness — it directly helped debug the cross-protocol
silent-fail that triggered this release.)

---

## v0.8.4.36 (2026-05-14)

### Cross-agent AmneziaWG clone end-to-end + routing-policy consistency sweep

Backend-heavy release closing seven distinct issues exposed by an
actual cross-agent AmneziaWG clone workflow. Every one of them
prevented the clone or its downstream views from working.

#### Cross-agent clone deploy decrypt — target-key fallback

The migration flow re-encrypts the target row's private-key blob
with the target agent's encryption key (in `reEncryptKeysForTargetAgent`)
before the deploy step runs. The deploy step then read that same
target row but tried to decrypt it with the SOURCE agent's key —
the wrong key after re-encryption — and failed with
"message authentication failed". The error blocked the entire
clone pipeline.

Fix: deploy now tries target-agent-key first (works after re-encrypt),
falls back to source-agent-key (covers the edge case where re-encrypt
silently fails), then to the master key. Mirrors the existing PSK
decrypt path. Was a regression introduced when `reEncryptKeysForTargetAgent`
landed (commit `0bf6b445`); only manifested when a cross-agent clone
was actually executed end-to-end with a populated private-key column.

#### Clone now persists systemd_enabled=true after successful autostart enable

The clone INSERT hardcoded `systemd_enabled=false` for the target
row, then sent `set_interface_autostart` to the target agent. The
agent ran `systemctl enable awg-quick@<name>` (or wg-quick@ for
vanilla) and returned success — but the ACK was ignored. DB kept
`systemd_enabled=false`, UI showed an "autostart disabled" badge
on an interface that was, in fact, enabled in systemd.

Fix: after successful ACK, UPDATE the target row with
`systemd_enabled=true`. Same pattern as the dedicated toggle
endpoint already used.

#### Routing-policy naming drift — global rename to `geo_nearest`

Frontend `InterfaceRoleModeModal` emitted `geo_nearest` as the
policy ID. Backend `OverlayClientRoutingManager.SelectExitForPeer`
only accepted `geo` — any AWG interface with the policy hit
"unknown routing policy: geo_nearest", no `setup_overlay_client_routing`
command dispatched to the agent, no priority-1000 `ip rule`
created, and the shield-metrics-collector's filter on that rule
silently skipped the peer. Active-Shields view therefore omitted
every obfuscated peer.

Two parallel `geo` constants existed (one in `overlay_client_routing.go`,
one in `unified_routing_engine.go`) plus thirteen hardcoded
`"geo"` string literals scattered across writers, comparisons, and
the `UnifiedPolicyGeoNearest` alias that only existed in two of
the three switch dispatches. `geo_nearest` is now the single
canonical name everywhere: constants renamed, switch cases
collapsed, string literals replaced. DB rows migrated from `geo`
to `geo_nearest` across `wireguard_interfaces`, `wireguard_peers`,
`peer_routing_rules`, `openvpn_interfaces`,
`overlay_shield_connections`, `peer_templates`,
`openvpn_overlay_clients`, `ipsec_interfaces`. CHECK constraints
on four tables dropped, rows migrated, constraints re-added with
`geo_nearest` in the allowed list (order matters — old constraint
rejected the new value mid-transaction).

#### Shield-connection upsert refreshes routing_policy + routing_via

The `ON CONFLICT DO UPDATE` block listed eighteen columns but
omitted `routing_policy` and `routing_via`. If the first INSERT
landed before the per-peer `peer_routing_rules` row existed
(common race during initial peer enrollment), `getRoutingPolicyForPeer`
returned empty and the column was set to NULL. Every subsequent
30-second poll-cycle re-touched the row but left the NULL in
place forever.

Downstream symptom: the active-shields API SQL scanned the
NULL via a non-nullable `string` target and threw
`converting NULL to string is unsupported`, dropping the failing
row AND every row after it in the same query result. View
appeared sparse with peers silently missing.

Fix: ON CONFLICT block now refreshes `routing_policy` and
`routing_via` with `COALESCE(EXCLUDED.x, overlay_shield_connections.x)`
— prefer the freshly-supplied value, fall back to the existing
stored value, never overwrite to NULL by accident. SELECT
likewise wrapped in COALESCE for defense-in-depth on legacy rows.

#### Generator hardening — `%i` substitution + PreDown semantics

`InterfaceConfigGenerator` now uses wg-quick / awg-quick `%i`
variable substitution for interface-name references in every
generated PostUp/PostDown command. Previously the interface
name was hardcoded into the string at generation time, making
the conf file rename-unsafe and forcing clone-time string
replacement.

PreDown gained role-aware logic: interface-bound cleanup
(`ip route del ... dev %i scope link table 100`) now runs in
PreDown, before `wg-quick down` deletes the link. The previous
code put it in PostDown with `|| true` swallowing the inevitable
"Cannot find device" failure when the link was already gone.
iptables `-D` rules stay in PostDown because they match by
rule-text-string and work after link delete.

#### AmneziaWG label in unified connections card view

`getProtocolDisplayName` in `UnifiedConnectionsView` returned the
literal "WireGuard" for obfuscated WG peers. The icon next to it
was already rendering correctly via the table's separate v-if
chain that combined `protocol === 'wireguard'` with
`obfuscation_enabled`, but the prose label was wrong. The
function now accepts the `obfuscation_enabled` flag as a second
argument and returns "AmneziaWG" when true. Both call sites
(row title and card subtitle) updated to pass the flag.

#### Migration code-comment + log-message cleanup

Error message at the migration deploy decrypt point now reports
both target and source agent IDs and which keys were tried,
making future "message authentication failed" failures one-line
diagnosable from the gateway log without re-reading
`agent_key_manager.go` to figure out which `DecryptWithAnyAgentKey`
call fired.

---

## v0.8.4.34 (2026-05-14)

### Peer edit modal — full-tunnel-with-excluded + bypass-delete fixes, plus IPv6 test page score breakdown

Frontend bugfix release closing three regressions in the WireGuard
peer edit modal and one in the unified connection detail view, plus
a UX upgrade to the IPv6 test page so non-10 scores are
self-explanatory.

#### Full-Tunnel-with-Excluded peers no longer mis-classified as Split

`WireGuardPeerEditModal` classified any peer with a non-empty
`server_networks` column as Split Tunnel. That was a structural
mistake: `server_networks = "0.0.0.0/0, ::/0"` is the canonical
Full-Tunnel-with-Excluded marker (route everything, then carve out
the excluded list). The CIDR check now distinguishes:

- `server_networks` lists only `0.0.0.0/0` / `::/0` → Full Tunnel
  intent. Excluded networks are loaded and shown alongside.
- `server_networks` lists specific subnets → Split Tunnel intent.

A second guard upgrades `tunnel_type` to `'full'` whenever the API
actually returns excluded rows for the peer — hard data beats the
heuristic, so a peer with persisted excluded entries cannot be
mis-rendered as split regardless of how the rest of the fields look.

#### Excluded networks load unconditionally

The previous code gated the excluded-networks API call on
`tunnel_type === 'full'`, so the regression above caused the
excluded list to never reach the form. Removed the gate — the
list loads on every modal open and renders if non-empty; the
common no-excluded case stays a no-op.

#### Bypass-network delete from edit modal now actually persists

The edit modal's bypass-delete loop called
`deletePeerBypassNetwork(peerId, networkEntry.id)`. The service
contract is `(peerId, cidr-string)` — the row id was sent as the
`network` body field, the backend matched no row, returned
success, and the bypass network reappeared on the next modal open.
Excluded-delete on the very next loop got it right (`(peerId,
network)`), which is why excluded-delete from the same modal
worked and bypass-delete did not. The dedicated "VPN Exit Routing"
modal had the call right; only the bulk-save path from the edit
modal was broken.

#### UnifiedConnectionDetail loads excluded networks for WireGuard

The detail view's `listPeerExcludedNetworks` call was gated on
`protocol === 'openvpn'`, so WireGuard peers with excluded
networks rendered as if they had none. `peer_bypass_networks` with
`network_type='excluded'` is protocol-agnostic; both protocols
now resolve.

#### IPv6 test page — score breakdown by side

`/ipv6-test` (www.privycs.com) replaced its flat 6-test list with a
two-column breakdown that mirrors the score model: IPv4 column on
the left listing its three scoring rules with their point weights
(6 reachable / 3 ISP / 1 dual-stack-preferred-v4), IPv6 column on
the right with its four (5 / 3 / 1 / 1). Each row shows pass/fail
status with the rule's points badge and the test's detail line —
so a 9/10 score now points directly at the missing rule (typically
the dual-stack preference going to the other side via Happy
Eyeballs). The two scoring computeds derive from the same
breakdown arrays — score and visible rows cannot drift.


---

## v0.8.4.32 (2026-05-13)

### AmneziaWG icon: tintable silhouette matching the client apps

Single-component change. The `AmneziaWGIcon.vue` component used by
11 call sites across the admin UI (interface lists, connection
tables, peer modals, config screens) was rendering the mk16.de
original brand mark as a full multi-colour `<img>`. That rendered
the original logo in its native palette — out of step with the
WG/OpenVPN/IPSec icons which all render as tintable single-colour
silhouettes in their respective brand colours.

Switched to the same CSS `mask-image` pattern that the client apps
(Desktop / Android / iOS) use:

- The SVG asset is the source of truth (byte-identical
  `64023d99…` between server and client repos) and stays untouched.
- The component renders a `<div>` with `backgroundColor: tint` and
  `maskImage: url(amneziawg.svg)`. The browser rasterises the SVG
  once and uses the resulting alpha as a mask — all of the source's
  multi-colour composition, internal masks, and background fills
  are discarded.
- Default tint is AmneziaWgIndigo `#6366F1`, matched to the
  Android theme constant. Optional `tint` prop accepts any CSS
  colour string for icons sitting on coloured button backgrounds
  (same pattern as the WG/OVPN/IPSec icons' override).

Net result: tintable single-colour silhouette of the real brand
mark, sized to the existing `size-class="h-N w-N"` Tailwind class.
The 11 call sites need no changes — the `sizeClass` prop signature
is preserved. Backwards-compatible.

Why the mask approach instead of an inline `<path>`: the source
SVG uses internal masks that don't round-trip cleanly through
Vue's inline-template parsing — `mask-image` leaves the source
alone and lets the browser handle it.


---

## v0.8.4.31 (2026-05-12)

### Interface PUT robustness + AWG autostart variant + DNS reply routing

Bugfix release that closes a cluster of bugs uncovered while
re-deploying an AmneziaWG overlay-client interface. The same root
cause (partial PUTs collapsing untouched fields to Go-zero values)
was producing several distinct symptoms; one fix solves most of them
and the rest get targeted patches.

#### Partial PUT no longer wipes interface state

`PUT /api/v1/interfaces/{id}` rebuilds the interface config from the
request body alone. Fields the operator didn't restate (because the
edit only touched, say, obfuscation parameters) were arriving as
empty strings / zero ints / empty slices and overwriting the live
config on the agent. Symptoms in production:

- `ListenPort = 0` → conf-generator omits the line → AWG kernel
  module falls back to an ephemeral port, peer can't connect.
- `PrivateKey = ""` → conf-generator omits the line → kernel has no
  static key, every handshake init fails crypto, silent drops.
- `InterfaceRole = ""` / `InterfaceMode = ""` →
  `buildWireGuardConfigWithRoleMode` takes the legacy fallback path
  and emits a generic `MASQUERADE -s 0.0.0.0/0 -o eth0` PostUp
  instead of `generateOverlayClientsRolePostUp`, missing the
  `accept_local`/`route_localnet` sysctls, the per-source MASQUERADE,
  and the `ip route add … table 100` line that fixes DNS-reply
  asymmetric routing.
- `Address = []` → empty Address column in DB → peer-add modal
  silently returned no IP suggestion.

`interfaces_handlers_crud.go` now overlays the request with the live
DB row before passing it to the config generator. PrivateKey was
already handled; ListenPort/MTU/Address/DNS/InterfaceRole/Mode now
follow the same pattern. Partial PUTs become non-destructive.

#### Agent table-100 safety net for AWG

The agent now calls `ensureVPNSubnetRoutesInTable100()` after every
successful `awg-quick up`/`wg-quick up`. The PostUp lines from the
config generator are still the canonical mechanism, but if they ever
miss again (bug class, operator edit, conf written from outside the
gateway), the agent walks all VPN interfaces on the next interface-up
and idempotently adds whatever's missing. Without this route, dnsmasq
replies from the gateway's source-routed local IP take eth0/eth1
instead of the WG interface — silent failure that looks exactly like
"DNS server unreachable" inside the tunnel.

#### Autostart command variant selection (5 paths)

`set_interface_autostart` was always selecting `wg-quick@<iface>` as
the systemd unit, even for AmneziaWG interfaces that need
`awg-quick@<iface>`. Three gateway paths now resolve and pass
`obfuscation_enabled` (`interfaces_autostart_api`,
`unified_vpn_interface_handlers`, `interface_migration_service`).
Agent-side `StartAutostartInterfaces` and `IsSystemdEnabled` now
probe both variants instead of hard-coding `wg-quick@`.

#### Peer-create no longer self-loops endpoint

For interfaces where the gateway acts as SERVER (everything except
`overlay_providers`), the SERVER-side `[Peer]` block has no business
carrying an Endpoint — the server waits for the peer to initiate and
the kernel auto-learns the source. `insertPeerToDB` was persisting
whatever the frontend sent in `endpoint`, which under some flows was
the gateway's own public FQDN + listen port. The kernel then
initiated handshakes to its own IPv6, dropped them, and the peer
counter showed sent-but-never-received. Endpoint is now forced empty
on non-VPN-provider peers.

#### Stuck pending_deletion force-delete

Two-phase peer deletion (gateway marks `pending_deletion=true`, agent
removes from running config, gateway hard-deletes on agent ack) used
to strand the row if the agent never delivered the ack (restart,
network glitch). A second `DELETE /api/v1/peers/{id}` from the
operator now short-circuits to a hard delete when it sees
`pending_deletion=true`, with a clear message in the response.

#### Peer-add IP suggestion no longer silent on missing data

`AddSimplePeerModal` and `AddExtendedPeerModal` returned without any
diagnostic when the parent interface had no Address (the exact
post-conditions of the partial-PUT bug above). Replaced silent
returns with explicit `console.warn` for: interface not in props,
interface has no Address, interface Address didn't match the
expected IPv4 CIDR format.


---

## v0.8.4.30 (2026-05-12)

### AmneziaWG profiles + install hardening + IPv6 test page

Three-part release covering AmneziaWG operator-experience polish,
two defects that surfaced during in-session testing, and a new
IPv6 connectivity-test landing page on www.privycs.com.

**AmneziaWG recommendation profiles** — the `/api/v1/wireguard/amneziawg/recommended`
endpoint now accepts `?profile=default` (current behaviour) or
`?profile=aggressive` (Jc=15, Jmin=40, Jmax=500, max padding, plus an
`I1` mimicry blob shaped like a TLS 1.2 ClientHello so the first packet
looks like HTTPS to a censor active-probing the port). Frontend wires
a second button "Aggressive (DPI)" next to "Generate Recommended" with
a warning accent and tooltip explaining the Russia / China / Iran use
case. H1-H4 stay randomised per call in both profiles.

**AmneziaWG install routine self-contained** — the agent's VPN-software
install path for AmneziaWG no longer depends on a bundled
`scripts/install_amneziawg.sh` reaching the agent. PPA keyring setup is
now inline (`keyserver.ubuntu.com` → `gpg --dearmor` →
`/etc/apt/keyrings/amnezia.gpg`), kernel module install is skipped
inside LXC containers (`systemd-detect-virt`), and per-step output is
surfaced to the UI for actual troubleshooting.

**Clone routines carry per-peer obfuscation_overrides** — three INSERT
paths (peer clone, peer move, full-interface migration) were dropping
the per-peer Jc/Jmin/Jmax override JSONB. Fixed.

**Variant-switch warning dialog — expanded coverage** — the existing
on/off-toggle confirmation now also fires when the operator switches
the recommendation profile or hand-edits any tunnel-wide AWG field
(H1-H4, S1-S4, I1-I5, Jc/Jmin/Jmax). Dialog text rewritten to honestly
explain that every existing peer `.conf` becomes stale and must be
re-downloaded + re-distributed; the previous wording ("peers will
reconnect automatically") was misleading.

**TDZ fix in InterfaceRoleModeModal** — operators visiting
`/vpn/unified/interfaces` saw a JS "Cannot access 'r' before
initialization" error. Root cause was a const-before-declaration
race between `formData` and the `useInterfaceValidation` composable's
`usedNames` computed. Fixed with a mutable wrapper that returns `null`
until `formData` is initialised, then re-points at the real getter.

**WireGuardPeerEditModal converted to Headless UI Dialog** — the
peer-edit modal used a hand-rolled `<div role="dialog">` wrapper
instead of `@headlessui/vue` `Dialog`, which broke the project's
"Headless UI for all interactive components" guideline (no focus
trap, no ESC handler). Refactored to match the other peer-add modals.

**SitesLatencyMiniChart time-axis** — the Site Health card chart used
`xAxis.type: 'category'` with array indices, so per-agent series with
gaps in measurement (e.g. failed pings during a network outage) ended
visually short of the right edge of the chart. Switched to
`type: 'time'` with `[timestamp, value]` tuples. Real gaps now render
at their actual wall-clock position.

**New IPv6 connectivity test page** — `/ipv6-test` on the marketing site
mirrors test-ipv6.run's test battery (without globe visualisation or
country statistics). Six tests run directly from the browser against
public endpoints — no data ever touches a Privycs server. Two
side-by-side score cards (IPv4 and IPv6, each 0/10), per-test result
cards with bold status-coloured borders, ISP/ASN detail panels, a
recommendation box, on-page theme toggle and back-to-docs link in
the toolbar.

**Docs corrected** — the Proxmox + installation guides previously
told operators to `curl -O https://www.privycs.com/install_amneziawg.sh`
but the file was never published. Removed the broken quick-install
section. Manual install rewritten to use the modern keyring approach
instead of a fragile pinned `.deb` download.

---

## v0.8.4.26 (2026-05-12)

### AmneziaWG — VPN Software install card + clone-routine completion

Two AmneziaWG follow-ups: install AmneziaWG from the agent's
"VPN Software" page just like WireGuard / OpenVPN / strongSwan,
and preserve per-peer obfuscation overrides during clone / move /
interface-migrate.

**VPN Software install card.** `/sites/{agent-id}/config/vpn-software`
now has an AmneziaWG card next to WireGuard. Backend probes for
`awg`, `awg-quick`, and the `amneziawg` kernel module; install
defers to the maintained `scripts/install_amneziawg.sh` (DKMS +
PPA setup) when present, falls back to a plain
`apt-get install amneziawg-dkms amneziawg-tools` (or COPR
equivalent on dnf/yum) otherwise. Card uses the official AmneziaWG
logo and brand teal accent.

**Clone preserves per-peer obfuscation_overrides.** Three INSERT
paths that copy `wireguard_peers` rows during clone / move /
interface-migrate were dropping the per-peer `obfuscation_overrides`
JSONB (Jc / Jmin / Jmax for the AWG mobile-roaming use case).
Fixed in `peer_clone_move_service.go`, `peer_clone_move_api.go`,
and `interface_migration_service.go`. Interface-level
`obfuscation_enabled` + `obfuscation_config` were already
preserved since AWG v1.

---

## v0.8.4.25 (2026-05-12)

### Performance + Observability pass

Six-part release focused on reducing gateway CPU under steady alert
load and on making Suricata self-tune to each container's actual
CPU budget.

**Gateway alert-count broadcast coalescing.** Each Suricata alert
used to trigger an immediate `broadcastSecurityAlertCount` which
ran per-agent SELECTs over the last hour. Under steady load
(~17 alerts/s × 3 agents) this was the dominant CPU sink. A new
1-Hz worker drains an atomic dirty-flag instead — callers just set
the flag and return. Frontend badge latency capped at 1 s, no
feature loss. Gateway CPU 107% → 23.6%.

**TRACE log level below DEBUG.** New `logger.Trace()` lets hot debug
paths (Suricata GetAlerts trace lines, peer traffic counter stores,
alert-count broadcast emits) stay in source but skip
`fmt.Sprintf` + write at the standard log level. Log volume
518/s → 59/s.

**Log rotation Suricata defaults.** `/var/log/suricata/stats.log`
now in default `LogPaths` — previously it grew unbounded to
multi-GB on long-lived installs. Postrotate command switched from
`systemctl reload suricata` (which only reloads rules) to
`suricatasc -c reopen-log-files` (which actually reopens the rotated
files) with fallback for older Suricata versions. Frontend default
in `LogRotationConfig.vue` mirrors the change.

**Suricata auto-tuning subsystem.** New WebSocket-driven module
(8 new files, mirror of the log-rotation sync pattern) auto-detects
each container's effective core count via
`cpuset.cpus.effective` and rewrites `/etc/suricata/suricata.yaml`
so worker count matches the cpuset. Defaults: `threads=cores`,
`ring-size=8192`, `block-size=131072`, `cluster-type=cluster_flow`.
Backup + `suricata -T` validation + audit log on every apply.
Idempotent — if YAML already matches, no-op without restart.
Capability-gated, opt-out via `PRIVYCS_DISABLE_SURICATA_AUTOTUNE=1`.

On a representative site agent this brought kernel_drops from 62.8%
to 0% (full IDS detection coverage restored) by ending worker
over-subscription on a cpuset-restricted host.

**Cgroup-aware CPU metrics.** Agent previously read `cpu.Percent`
from gopsutil which inside an LXC sees `/proc/stat` of the host —
two LXCs on the same node would report identical "host" CPU.
Replaced with `cpu.stat` `usage_usec` delta normalized to effective
cores. `cpu_cores` field now from `cpuset.cpus.effective`, no more
`/proc/cpuinfo` "physical id" parsing that collapsed to 1 in LXC.
Memory and load-average paths left untouched (changing them would
shift their semantic).

**Site Health mini chart time-axis fix.** Chart used
`xAxis.type: 'category'` with array indices, so per-series with
different point counts (one agent missing samples during a network
outage) ended visually short of the right edge. Switched to
`type: 'time'` with `[timestamp, value]` tuples. Real gaps now show
as line breaks at their actual position on the time axis.

---

## v0.8.4.23 (2026-05-12)

### Hotfix: `/api/v1/vpn/connections` 500

v0.8.4.22 added `obfuscation_enabled` to the connections SELECT but
forgot to wire it through `ListConnections.rows.Scan` — handler
returned HTTP 500, breaking Unified Connections view and sidebar
count. Scan now binds the new destination correctly.

---

## v0.8.4.22 (2026-05-12)

### AmneziaWG logo on connection/peer/shield surfaces

Per-row WireGuard logo now swaps to the AmneziaWG variant on
operator-facing views (UnifiedConnections table + ActiveShields
table/card) when the parent interface runs awg-quick.

  * Backend: `UnifiedVPNConnection` and `ShieldConnection` structs
    gained `obfuscation_enabled` flag. Both `unified_vpn_connections`
    view and the active-shields SQL union now emit the column.
  * Frontend: `UnifiedConnectionsView` per-row logo swaps to
    `AmneziaWGIcon` when obfuscation_enabled; `ActiveShields` both
    table and card view swap; `PeersView` no change (uses
    PeerAvatar instead of per-protocol logo).

---

## v0.8.4.21 (2026-05-12)

### AmneziaWG variant-switch full sweep — monitoring + lifecycle paths

Comprehensive audit + fix sweep for every `wg show`, `wg-quick`, and
`/etc/wireguard/` callsite. Before this release, monitoring paths that
only called `wg show` were blind to AWG interfaces — they live in a
separate netlink family. Result: no traffic stats, no handshake
detection, no connected-flag updates, no disconnect alerts for AWG
peers.

Documented in `awg_variant_audit.md` (committed alongside).

Critical monitoring/metrics paths now query both wg and awg:

  * Agent's host-level interface enumeration + per-interface dump
  * VPN metrics collector (root + namespaces)
  * Gateway-discovery routing-subnet lookup
  * Monitor "is interface active" probe

Peer-lifecycle paths now probe both `/etc/wireguard/` and
`/etc/amnezia/amneziawg/`:

  * Overlay peer delete / rename
  * Health recovery DNS re-resolve
  * Shield metrics role-marker lookup
  * Overlay peer autostart
  * MTU discovery (probe matching quick binary)

Gateway-side cleanup paths cover both conf directories + quick
binaries with best-effort fallback.

#### Verification

`peer_traffic_metrics` table now receives AWG peer rows. Verified
live on the awgShield1 interface: connected status, traffic counters,
and handshake detection all working for the test Android client.

---

## v0.8.4.20 (2026-05-12)

### AmneziaWG peer.add variant fix + /interfaces AWG fields

Smoke-test bug: creating a peer on an AWG interface persisted the row
to the DB but the peer never landed in the running awg-quick conf
(`awg show` missing the public key). Two layers fixed:

  * Agent `peer.add` handler hardcoded `/etc/wireguard/<iface>.conf` +
    `wg-quick strip` + `wg syncconf`. Now variant-aware: AWG
    interfaces use `/etc/amnezia/amneziawg/<iface>.conf` +
    `awg-quick strip` + `awg syncconf`.
  * All four gateway peer.add call sites (interfaces_peers_api,
    connect_enrollment v1+v2, peer_clone_move_*) now look up
    `wireguard_interfaces.obfuscation_enabled` and include it in
    the WebSocket command args.
  * `/api/v1/interfaces` list response now carries
    `obfuscation_enabled` and `obfuscation_config`; peer-create modals
    use these to render the per-peer Jc/Jmin/Jmax override section
    only when the parent runs awg-quick.

---

## v0.8.4.19 (2026-05-11)

### Connect-surface AmneziaWG completion (`/my-configs` list)

Final close-out for the Privycs-Connect endpoint AWG mapping. The
`/api/v1/connect/my-configs` LIST endpoint gained a per-entry
`obfuscation_enabled` flag so user-facing self-service views can show
an AmneziaWG badge per config without needing to fetch the full peer
config blob.

The download path (`/my-configs/{id}`) was already AWG-aware via the
v0.8.4.18 fix because it delegates to the shared
`handleGetPeerClientConfig`. This patch closes the listing flag gap.

All connect-surface endpoints (enroll v1/v2, enroll/qr,
config/{protocol}, my-configs list and download) now return AWG-
correct data when the parent interface runs awg-quick.

---

## v0.8.4.18 (2026-05-11)

### AmneziaWG peer/connection-side completion

Closes the peer-side gap that v0.8.4.15-17 left open. The `.conf` the
user downloads from the admin UI (and the QR code that embeds it) AND
the mobile self-enrollment endpoint now BOTH carry the full
AmneziaWG Jc/Jmin/Jmax/S1-4/H1-4 lines when the parent interface runs
awg-quick.

  * Peer config download merges per-peer Jc/Jmin/Jmax override on top
    of interface defaults; new `obfuscation_config_lines` response
    field is pre-rendered and spliced into the .conf by the frontend.
  * QR generator bumps error-correction L→M + width 220→280px for AWG
    configs so the denser module pattern stays scannable.
  * Per-peer override API gating: POST/PUT/PATCH reject 400 if
    `obfuscation_overrides` is set on a peer whose parent is vanilla
    WG. Frontend already gated via v-if; the backend rejects matches
    the UI behaviour for non-UI clients (curl, mobile, scripts).
  * Connect-enrollment v1 + v2 endpoints carry the AWG block — mobile
    self-enrollment produces an AWG-aware .conf without going through
    the admin-side download flow.
  * `AddExtendedPeerModal` + `AddFromTemplatePeerModal` gained the
    `PeerObfuscationOverrideSection` component (v-if-gated by parent
    `obfuscation_enabled`); `AddSimplePeerModal` already had it.
  * `HandleGetPeer` returns `obfuscation_overrides` so the edit modal
    pre-fills correctly.

---

## v0.8.4.17 (2026-05-11)

### Agent-side local-subnet reservation (audit M-5 close-out)

Closes the last open item from the interface-dialog sanity-check audit:
the gateway can now reject a VPN-interface create whose tunnel subnet
would collide with a physical interface on the AGENT host (not just on
the gateway host).

Before this release, `validateSubnetNotLocal` only checked the gateway
process's own interfaces. When an agent ran on a different machine and
the operator picked an overlapping subnet, the create API returned 200,
the row landed in the DB, and the agent then failed at bring-up with a
confusing "address already in use".

  * **Agent enumerates non-VPN local subnets at registration.**
    New `EnumerateLocalSubnets()` returns the network-form CIDRs of
    physical interfaces. Filters out VPN-managed names (wg*, awg*,
    tun*, tap*, xfrm*, ipsec*, veth*, ns-*) and container bridges
    (docker*, br-*, cni*, etc.) — those should not block legitimate
    VPN-subnet reuse.
  * **Auth payload carries `local_subnets`** to the gateway on every
    reconnect; operator network changes propagate without re-enrollment.
  * **Gateway persists to `agent_configurations.local_subnets JSONB`**
    via a new `ALTER TABLE ... ADD COLUMN local_subnets JSONB DEFAULT
    '[]'`; UPSERT alongside `awg_capable` in the auth handler.
  * **`validateSubnetNotLocalForAgent()`** wraps the gateway-local check
    and adds a per-agent subnet lookup. All ten callsites across
    WG/OpenVPN/IPSec create + update handlers now use the new variant.

---

## v0.8.4.16 (2026-05-11)

### Interface dialog sanity-check sweep + GitHub Actions hardening

Closes the audit findings from the interface create/edit dialog review:
4 Critical backend gaps, 5 High client-side gaps, 6 Medium UX
inconsistencies, 3 Low polish items. Also fixes the release workflow
to survive force-pushes of the same tag.

#### Critical backend gap-fills

  * **WG `HandleCreateInterface` and `HandleUpdateInterface`** now call
    `validatePortAvailable` for the listen port — previously accepted
    a port already bound by an OpenVPN/IPSec interface on the same
    agent, second interface failed at bind() and left an orphan row.
    Update also re-runs `ValidateRoleModeCombination` with peer
    endpoints loaded from DB.
  * **OpenVPN `HandleCreateOpenVPNInterface`** mirrors the update
    handler's full validation block: subnet overlap (v4 + v6),
    local-interface overlap, listen_port and management_port checks.
  * **IPSec `HandleCreateIPSecInterface`** validates IPv6 VIP-pool
    overlap; create payload gained `virtual_ip_pool_ipv6` and overlay-
    link fields for parity with WG/OpenVPN.

#### `overlay_clients` requires a provider link

All three protocol create handlers (and WG update) reject
`interface_role=overlay_clients` with no `overlay_provider_interface_id`
at the API boundary. Previously a silently-created interface had no
upstream routing.

#### Frontend cross-protocol awareness

  * `UnifiedAddInterfaceModal` + `UnifiedInterfacesView` build a merged
    interface list and pass it to every sub-modal so port/CIDR
    collisions are caught against any protocol on the same agent.
  * `OpenVPNEditModal` + `IPSecEditModal` run client-side port + CIDR
    conflict checks; backend 400/409 errors are surfaced inline.
  * `useInterfaceValidation` gained a real `cidrOverlap()` helper for
    IPv4 + IPv6; replaces the previous naive IP-literal equality.
  * `usedNames` filtered by `agent_id` — same interface name on a
    different agent is no longer a false-positive conflict.
  * OpenVPN wizard/expert/alt-route port-collision checks scope by
    `agent_id` before comparing ports.
  * WG wizard MTU validation parity with Expert mode.
  * Protocol-switch in unified modal resets sub-modal state.
  * IPSec wizard defaults `remote_ts='dynamic'` for roadwarrior
    (was the catch-all-trap-rejected `0.0.0.0/0`).

#### GitHub Actions release workflow

  * `Prepare SemVer-compatible temporary tag` step uses `git tag -f`
    so a re-run after a force-push survives.
  * `Cleanup temporary tag` step also deletes the temp tag from remote;
    cleaned up two stale temp tags (`v0.8.4+9`, `v0.8.4+15`) pointing
    at pre-force-push SHAs.

---

## v0.8.4.15 (2026-05-11)

### AmneziaWG end-to-end + WebSocket dispatch overhaul + UI surface cleanup

This release closes the AmneziaWG implementation loop that the v0.8.4.x
shipments only delivered partially, fixes a class of WebSocket
backpressure / liveness bugs that surfaced once AWG create traffic
exercised the slow-handler path, and reworks the unified-interfaces UI
so AWG variants are visually distinct from vanilla WireGuard.

#### AmneziaWG end-to-end (the previously-claimed-done parts)

  * **Generator now renders AWG fields.** `interfaces_config_integration`
    plumbs `ObfuscationEnabled` + `Obfuscation` from the request into
    the `entities.VPNInterface` it hands to the config generator;
    previous code dropped both, so the generated conf was always plain
    WireGuard regardless of `obfuscation_enabled` in DB.
  * **Agent receives the variant flag.** `interfaces_api.HandleCreateInterface`
    and the site-to-site deploy path now include `obfuscation_enabled`
    in the `update_wireguard_config` command args. Without it the agent
    defaulted to wg-quick + `/etc/wireguard/`; the variant-aware apply
    code path was present but never reached.
  * **Validation no longer blocks every server-mode interface.**
    `interface_config_generator.validateInterfaceBasics` previously
    hard-coded `hasEndpoints=true` "to skip the peer-count check",
    which actually triggers the check for server mode (which forbids
    endpoints). Replaced with direct ListenPort / Mode invariants.
  * **Update path persists obfuscation_config without aborting.** The
    `obfuscation_config = $N::jsonb` UPDATE bound a nil `[]byte` which
    pq sends as `""` — Postgres then rejects the whole UPDATE with
    `invalid input syntax for type json`. Both UPDATE branches now wrap
    the value in `interface{}` so a true SQL NULL goes on the wire;
    affected fields include overlay_provider_interface_id and
    overlay_routing_policy, which previously rolled back silently.

#### WebSocket lifecycle

  * **Explicit ping handler on the gateway** with shared write-mutex
    semantics; the previous default-handler relied on gorilla's auto-
    pong write deadline which got starved under concurrent SendMessage
    traffic.
  * **PongHandler on agent updates `lastMessageAt`.** The application-
    level liveness check ran on a separate counter from gorilla's
    read deadline; pongs reset the deadline but the counter aged out,
    triggering a needless reconnect every ~60s.
  * **App-level liveness threshold relaxed 45s → 180s.**
  * **Inbound dispatch decoupled from WS reads.** New `inboundQueue`
    (256-slot buffered channel) + `inboundDispatchWorker` goroutine
    fan-out: the read loop now only does `ReadJSON` and a non-blocking
    channel send; heavy synchronous handlers (system_config,
    routing_sync, overlay_config_update) no longer pin the socket and
    let pong/data frames pile up in the OS recv buffer.
  * **Worker dispatches via goroutine.** Single sequential worker
    blocked on the first slow handler — fanning each message into its
    own goroutine fixes the queue stall.

#### Unified interfaces view

  * **`unified_vpn_interfaces` view + repository now expose
    `obfuscation_enabled`.** The list response had the column missing,
    so every UI conditional driving the AmneziaWG / WireGuard variant
    split saw `undefined` and fell through to WireGuard.
  * **AmneziaWG logo replaces the WireGuard logo** in the table-view
    protocol column and the card-view 64px avatar when
    `obfuscation_enabled` is true.
  * **Card-view badge says "AmneziaWG"** for AWG interfaces via a new
    `getInterfaceProtocolName(iface)` helper.
  * **IPSec card-view icon** restored to the StrongSwan SVG (was
    falling back to a generic KeyIcon).

#### Edit modal pre-fill + submit

  * `HandleGetInterfaceByID` returns the full edit-mode field set
    (listen_port, address, dns, mtu, fw_mark, autostart, pre/post
    hooks, obfuscation_enabled, obfuscation_config, interface_mode).
  * `InterfaceRoleModeModal`'s `watch(props.open)` reset path keeps
    the `obfuscation` field — previously the initial `ref()` default
    included it but the open-time reset object did not, dropping AWG
    pre-fill on every edit interaction.
  * `UnifiedInterfacesView.handleWireGuardEditSubmit` now includes
    `obfuscation_enabled` and `obfuscation_config` in the PUT payload.
  * `ObfuscationSection` toggle thumb uses `bg-white` instead of
    `bg-surface` so the indicator stays visible against the active
    background in dark mode.

#### Frontend error surfacing

  * Multiple action handlers in `UnifiedInterfacesView`
    (`handleInterfaceCreated`, `handleWireGuardEditSubmit`,
    `handleStart`, `handleStop`, `handleRestart`, `toggleAutostart`)
    now display the backend error message in a toast instead of just
    logging it; the previous silent-swallow pattern hid 500-class
    responses behind a no-op modal close.

---

## v0.8.4.9 (2026-05-11)

### Fix: `/api/v1/agents` now exposes `awg_capable` so the capability-gating UI works

Closes a follow-up regression from v0.8.4.8. The capability-gating UI
shipped in v0.8.4.8 reads `agent.awg_capable` from the agents list to
disable the "DPI Bypass Mode (AmneziaWG)" toggle for hosts without the
kernel module. The flag was already being collected by the agent
(v0.8.4.5) and persisted to `agent_configurations.awg_capable` in the
database (v0.8.4.0). But the `GET /api/v1/agents` endpoint, which
feeds the frontend's agent picker, was never updated to include the
column in its SELECT statement or JSON response. Result: every agent
appeared with `awg_capable=undefined` on the frontend, which the
strict comparison `=== true` evaluated to false, which greyed out the
toggle for every host — including hosts where AmneziaWG was correctly
installed and the database knew it.

Fix: `cmd/gateway/agent_manager.go::GetConnectedAgents` now selects
`awg_capable` from `agent_configurations` alongside the DNS columns,
scans it into a `sql.NullBool` (false on row-missing or NULL), and
emits it as `awg_capable` in the JSON response.

Verification via live API after the fix: agents whose host has the
AmneziaWG kernel module loaded return `awg_capable: true`; agents
where the module was not installed return `awg_capable: false`. The
frontend toggle now respects the per-agent flag as designed in
v0.8.4.8.

#### Why this slipped past v0.8.4.8 release verification

The v0.8.4.8 release verified the frontend code (compile clean, theme
tokens clean, build succeeded), the gateway code (compile clean,
INSERT paths updated), and the Makefile targets. It did not exercise
the end-to-end happy path in a browser — opening the wizard, selecting
the AmneziaWG-capable agent, observing toggle state. A 10-second
manual browser smoke test would have caught the broken edge. Lesson
recorded: post-UI-feature releases need a browser-side happy-path
verification, not just isolated unit + compile checks.

File: `cmd/gateway/agent_manager.go`.

---

## v0.8.4.8 (2026-05-11)

### AmneziaWG closeout: capability gating UI, variant-switch warning, insert-path persistence, DKMS CI

Closes the four remaining v0.8.4.x carry-over items from the AmneziaWG
integration. Each is small in isolation, but together they round out
the production-readiness of the obfuscation feature shipped in
v0.8.4.0.

#### 1. Capability-Gating UI

The "DPI Bypass Mode (AmneziaWG)" toggle in both the WireGuard Setup
Wizard and the Expert Mode Modal now respects the selected agent's
`awg_capable` flag. Previously the toggle was always interactive
(optimistic) and the server-side adapter would reject with a 400 if
the agent lacked the kernel module — graceful but a poor UX. Now the
toggle is greyed out with a tooltip pointing to
`scripts/install_amneziawg.sh` when the chosen agent reports
`awg_capable=false`. Implementation: new `agentDetails` prop on the
wizard and expert modal, passed through from
`UnifiedAddInterfaceModal.vue` with the full agent objects, then a
computed `selectedAgentAWGCapable` looks up `awg_capable` for the
currently-selected agent.

#### 2. Variant-switch warning modal

When operating on an existing interface in the Expert Mode Modal,
flipping the obfuscation toggle from on→off or vice versa now opens
a confirmation dialog before submit: "Restart interface to switch
obfuscation mode? The agent will tear down the active service and
start the other variant (wg-quick@ ↔ awg-quick@), which briefly
disconnects all connected peers."  The dialog uses Headless UI
(`Dialog`, `DialogPanel`, `TransitionRoot`) and only triggers on
edit-mode interfaces; create-mode submits go straight through.

#### 3. Insert-path persistence on 5 sibling sites

The v0.8.4.0 control plane added `obfuscation_enabled` and
`obfuscation_config` to the main `wireguard_upsert_operations.go`
INSERT path, but five sibling INSERT paths were missed. Without the
columns in those paths, an interface created via overlay-import,
agent-side sync, migration, shield handler, or the overlay-service
use case would silently default to non-AWG at the DB level even if
upstream had AWG intent (none currently does, but defensive):

  * `cmd/gateway/overlay_interface_import_api.go` — overlay-config import
  * `cmd/gateway/websocket_wireguard_sync.go` — agent → gateway round-trip
  * `cmd/gateway/interface_migration_service.go` — interface migration/clone
  * `cmd/gateway/websocket_shield_handler.go` — auto-provision shield
  * `internal/overlay-service/application/use_cases/import_overlay_interface.go` — overlay-service use case

The websocket_wireguard_sync ON CONFLICT branch deliberately does NOT
touch the AWG columns: the round-trip sync from the agent has no
obfuscation info in its payload (agent doesn't parse AWG-fields from
conf), so preserving the gateway-side state across syncs is the
correct behavior. Migration copies the source interface's AWG config
to the target, matching its clone semantics.

#### 4. DKMS CI resilience (Makefile targets)

Two new Makefile targets verify the install script doesn't bit-rot
between Proxmox-kernel hops:

  * `make test-awg-install` — local fast check: `bash -n` syntax
    validation, `shellcheck -S warning` (if installed), and an
    informational reachability probe of every URL referenced in the
    script. Exits 0 on syntax+shellcheck pass regardless of URL
    transient reachability (URLs are upstream-controlled and can
    change).
  * `make test-awg-install-container` — fuller userspace-only test
    inside an ephemeral Debian 12 container via Docker. Verifies the
    apt-repo logic and the `amneziawg-tools` install path. Cannot
    test the DKMS kernel module build itself — that requires real
    hardware with kernel headers. Use after a Proxmox kernel upgrade
    on the actual host via `make install-amneziawg`.

Files: `cmd/gateway/overlay_interface_import_api.go`,
`cmd/gateway/websocket_wireguard_sync.go`,
`cmd/gateway/interface_migration_service.go`,
`cmd/gateway/websocket_shield_handler.go`,
`internal/overlay-service/application/use_cases/import_overlay_interface.go`,
`frontend/src/components/interfaces/InterfaceSetupWizard.vue`,
`frontend/src/components/interfaces/InterfaceRoleModeModal.vue`,
`frontend/src/components/vpn/unified/UnifiedAddInterfaceModal.vue`,
`Makefile`.

---

## v0.8.4.7 (2026-05-11)

### Documentation: AmneziaWG kernel module install for Proxmox + Linux

Adds installation instructions for the AmneziaWG kernel module to
both the Linux installation guide and the Proxmox deployment guide.
The AmneziaWG kernel module is optional and only needed on hosts
that run AmneziaWG-variant interfaces (`obfuscation_enabled = true`).
Vanilla WireGuard interfaces continue to work without it.

Coverage:

  * **Installation Guide** (`docs/installation`) — new Step 3b
    "AmneziaWG Kernel Module (Optional — DPI-Bypass Obfuscation)"
    after the regular system-dependencies step. Distro matrix
    (Debian/Ubuntu + Proxmox VE 9 / Trixie, Fedora/RHEL/Rocky/Alma),
    quick-install via `install_amneziawg.sh` plus manual flow for
    both repo families, LXC/container note, post-install agent
    capability flow.
  * **Proxmox Guide** (`docs/proxmox-guide`) — new Step 2b
    "AmneziaWG Kernel Module" between "Enable Required Kernel
    Modules on Host" and "Enable Kernel Logging (dmesg) in LXC".
    Covers DKMS install against running Proxmox kernel, LXC
    in-container verification, and post-kernel-upgrade rebuild
    procedure.

The `install_amneziawg.sh` installer script is now publicly served
at `https://www.privycs.com/install_amneziawg.sh` (no auth required,
distinct from the auth-protected `/downloads/` location used by the
main `install.sh`). Both doc sections point to this URL for the
quick-install path.

Files: `web/public/docs/installation.md`,
`web/public/docs/proxmox-guide.md`,
`/var/www/privycs/install_amneziawg.sh` (deployed).

---

## v0.8.4.5 (2026-05-11)

### AmneziaWG peers fully integrated into agent statistics + monitoring

Closes a latent functional gap where AmneziaWG interfaces would have been
silently invisible to the agent's metrics pipeline once any operator
enabled `obfuscation_enabled=true` on an interface. The wg and awg
userspace tools each use a distinct kernel netlink family and are
mutually blind: `wg show <awg-iface>` returns `Operation not supported`
and vice versa. The agent previously called only `wg show` everywhere,
so any AWG interface would have produced empty cache rows, missing
peer counts, zero transfer bytes, and no kernel-handshake events in
the connection-state tracker. v0.8.4.0 shipped the AWG control plane
(create / configure / apply) but did not extend the monitor side; this
release closes that gap before any production AWG-interface is enabled.

#### What changed

  * **`cmd/agent/wg_show_helper.go`** (new) — `wgShowInterface(namespace,
    iface, args...)` tries `wg show` first and falls back to `awg show`
    if wg reports the interface as unsupported. Used by every
    per-interface state query.
  * **`cmd/agent/wireguard_cache_manager.go`** — `updateWireGuardCache`
    now runs `wg show all dump` AND `awg show all dump` and merges
    both into the same `WireGuardData` structure. `parseWireGuardDump`
    distinguishes interface headers (5 cols for WG, 22 cols for AWG
    including Jc/Jmin/Jmax/S1-S4/H1-H4/I1-I5) from peer rows (9 cols)
    by exact column count rather than the previous `len < 6` filter
    that silently misclassified AWG headers as peers.
  * **`cmd/agent/wireguard_kernel_monitor.go`** — all 14 regex
    patterns updated from `wireguard: …` to
    `(?:wireguard|amneziawg): …` so kernel-log events
    (handshake init/response, keypair created/destroyed, keepalives,
    handshake retries / giving-up, interface created/destroyed,
    invalid key, cookie reply, module load/unload) are recognised
    for both kernel modules. The line-level filter is now
    pattern-based rather than `strings.Contains("wireguard:")` so it
    also matches `amneziawg:`.
  * **9 per-interface query sites** migrated to the
    variant-aware helper: `addEndpointRouteInNamespace`,
    `IsWireGuardRunningInNamespace`, `GetNamespaceStatus`,
    `readWireGuardPresharedKeys` (two call sites in mtu_discovery),
    `parseAppliedConfig`, `getClientWireGuardIP`, two sites in
    overlay_endpoint_routes (`ensureEndpointRoute`,
    `addEndpointRouteAfterWGStart`), DNS resolution variant in
    overlay_dns_resolution, and the IPv6 peer-IP lookup in
    websocket_agent_overlay_client_routing.
  * **5 stats/health collector sites** in `cmd/agent/`
    (peer_health_reporter, shield_metrics_collector — 2 sites,
    websocket_vpn_methods) and **infrastructure subpackages**
    (`infrastructure/vpn/agent_vpn_manager_stats`,
    `infrastructure/vpn/metrics_vpn_interface`,
    `infrastructure/vpn/metrics_vpn_latency`,
    `infrastructure/timeseries/metrics_collector`,
    `infrastructure/wireguard/monitor_utils`) updated to call both
    tools and merge output.
  * **`cmd/agent/agent_self_update.go`** — post-update health check
    now recognises AWG interfaces as a valid "wireguard healthy"
    signal.

#### Backwards compatibility

All changes are additive. WG-only environments behave identically:
`awg show` failing with "command not found" produces empty output
which is concatenated as nothing. Per-interface query sites still
try wg first, so the WG hot path is unchanged. AWG-aware behavior
activates only when an AWG interface actually exists.

#### Verification

Empirical tool-compatibility matrix verified live on the production
host: `wg show` returns `Operation not supported` on AWG interfaces
and is missing from `wg show all dump`; `awg show all dump` returns
the same dump format plus extra columns for AWG-specific fields.
Test AWG interface created and parsed correctly by the dump+parse
path. WG-only test suite still passes. The one pre-existing test
failure (`TestWireGuardKernelMonitor_ParseSecurityEvents/under_load`)
is unrelated and predates this iteration.

#### Why this matters operationally

This shipped before any production AWG interface was enabled, so no
real-world stats data was lost. If a v0.8.4.0-v0.8.4.4 deployment
had ever toggled `obfuscation_enabled=true` on an interface, that
interface's peers would have appeared in the UI as
"never connected, 0 bytes" while actually flowing traffic — a quiet
discrepancy that's easier to fix proactively than after the fact.

Files: `cmd/agent/wg_show_helper.go` (new),
`cmd/agent/wireguard_cache_manager.go`,
`cmd/agent/wireguard_kernel_monitor.go`,
`cmd/agent/mtu_discovery.go`,
`cmd/agent/overlay_dns_resolution.go`,
`cmd/agent/overlay_endpoint_routes.go`,
`cmd/agent/overlay_state.go`,
`cmd/agent/peer_health_reporter.go`,
`cmd/agent/shield_metrics_collector.go`,
`cmd/agent/websocket_agent_overlay_client_routing.go`,
`cmd/agent/websocket_agent_overlay_namespace.go`,
`cmd/agent/websocket_agent_overlay_routing.go`,
`cmd/agent/websocket_vpn_methods.go`,
`cmd/agent/agent_self_update.go`,
`cmd/agent/infrastructure/timeseries/metrics_collector.go`,
`cmd/agent/infrastructure/vpn/agent_vpn_manager_stats.go`,
`cmd/agent/infrastructure/vpn/metrics_vpn_interface.go`,
`cmd/agent/infrastructure/vpn/metrics_vpn_latency.go`,
`cmd/agent/infrastructure/wireguard/monitor_utils.go`.

---

## v0.8.4.4 (2026-05-11)

### Revert v0.8.4.3 fq_codel qdisc

Reverts the fq_codel root qdisc change shipped in v0.8.4.3 after
measured production regression on real-world workloads:

  * Desktop client Speedtest.net to nearest exit:
      Download 444 → 431 Mbit/s (-3%)
      Upload   440 → 387 Mbit/s (-12%)
  * Mobile clients consistently 10-20% lower than v0.8.4.2 baseline.

Root cause likely: fq_codel's per-flow fair scheduling treats ACK
return-path and bulk data-path as separate flows and fair-shares
bandwidth between them, which throttles the data flow under typical
asymmetric web workloads. In multi-flow contention with bufferbloat
the trade-off favors fq_codel, but the default `noqueue` on veth pairs
is the better choice for this nested-tunnel topology in normal
operation.

Reverts back to the `noqueue` default on all overlay veth pairs and
shielded-client interfaces, matching v0.8.4.2 behavior exactly. The
qdisc_tuning.go file is removed; createVethPairByID no longer
manipulates qdiscs; handleDomainRoutingSync no longer triggers the
one-shot fq_codel pass. Live qdisc state on existing veths was reset
to `noqueue` before the revert deploy via `tc qdisc del dev <iface>
root`, so the regression was undone without waiting for an agent
restart.

The v0.8.4.3 tag remains on GitHub for history (released and quickly
reverted is a real signal). Production rolls forward to v0.8.4.4 with
v0.8.4.2's confirmed performance baseline.

Files: `cmd/agent/qdisc_tuning.go` (removed),
`cmd/agent/websocket_agent_overlay_namespace.go` (reverted),
`cmd/agent/websocket_agent_domain_routing.go` (reverted).

---

## v0.8.4.2 (2026-05-11)

### Restore shielded-client throughput: O(1) domain-routing via ipset+fwmark

Single-stream throughput through shielded overlay clients had regressed
from historical 600+ Mbit/s peak down to ~25-30 Mbit/s. Root cause: the
domain-routing implementation introduced learned-domain IPs as
individual destination-based ip rules at priority 750, one rule per
resolved CDN/streaming IP. Over time the agent accumulated 5000+ such
rules (Netflix CDNs, Cloudflare, streaming services), and Linux's
`fib_rules_lookup()` walks that list linearly on every forwarded
packet — at scale, each per-packet routing decision cost ~300 µs CPU,
capping single-stream traffic at ~30 Mbit/s per CPU core.

#### What changed

Domain routing now uses a two-piece mechanism instead of per-IP rules:

  * **mangle PREROUTING MARK rule per group** — `iptables -t mangle -A
    PREROUTING -m set --match-set dr-N dst -j MARK
    --set-xmark 0x80000001/0x800000ff`. ipset hash lookup is O(1).
  * **One fwmark-matching ip rule per group** — `ip rule add fwmark
    0x80000001/0x800000ff lookup domain_route_N priority 750`.

The dnsmasq ipset population path is unchanged (still populates `dr-N`
sets on DNS resolution for routed domains). The bridge goroutine that
previously converted ipset members into per-IP ip rules is simplified
to just track membership for the gateway-side learned-IPs report.

Mark scheme uses bit 31 (`0x80000000` marker) plus the low byte for
group ID, with mask `0x800000FF`. Bit 31 is reserved for the
domain-routing marker and never overlaps with per-peer source marks
(which live in bits 0-21), so an existing per-peer mark is preserved
across the OR-combine in mangle PREROUTING.

CIDR rules (~50 well-known CDN ranges like `45.57.0.0/17` for Netflix,
`23.246.0.0/18` for Apple) remain as destination-based ip rules — they
are few in count, never grow, and CIDR prefix matching at the FIB level
is cheap.

XFRM/IPSec compatibility is preserved: mangle PREROUTING fires before
the FIB routing decision for forwarded traffic, and the existing
`set_mark_in = 0x1/0xffffffff` in swanctl.conf forces a fresh FIB
lookup post-decap with the mark preserved. Shielded IPSec peers using
domain routing continue to route streaming traffic through the
configured exit.

#### Migration

`cleanupLegacyPerIPDomainRoutingRules` runs at the end of every domain
routing sync and removes any pre-existing `from all to <ip>/32 lookup
domain_route_*` rules. Safe to run repeatedly (cheap when no legacy
rules remain). The new fwmark infrastructure is installed BEFORE the
cleanup runs, so there is no routing gap during the migration.

#### Measured impact (production server, kernel 7.0.0-3-pve)

| Metric | Before | After |
|---|---|---|
| ip rules at priority 750 | 5644 | 57 (50 CIDR + 7 fwmark) |
| ip rules total | 6024 | 437 |
| Single-stream through Mullvad-Vienna exit | 26 Mbit/s | 375 Mbit/s |
| Single-stream through Mullvad-Stockholm | 29 Mbit/s | 434 Mbit/s |
| Single-stream through ProtonVPN-DE | 30 Mbit/s | 297 Mbit/s |
| 4-parallel aggregate Vienna | 48 Mbit/s | 449 Mbit/s |

Existing tunnels stay up across the agent restart — kernel WireGuard is
independent of the agent userspace control plane. No client reconnect
required; new packets automatically route via the O(1) fast path.

Files: `cmd/agent/websocket_agent_domain_routing.go`.

---

## v0.8.4.0 (2026-05-11)

### AmneziaWG (DPI-bypass obfuscation) — server-side complete

Adds AmneziaWG support to every Privycs WireGuard interface. AmneziaWG
is a WireGuard fork that keeps the WG cryptography (Curve25519,
ChaCha20-Poly1305, bidir key rotation) but adds transport-layer
obfuscation to defeat Deep Packet Inspection in censored networks
where vanilla WG handshake fingerprints are reliably dropped since
mid-2025.

#### How it works

Each WG interface now carries an `obfuscation_enabled` boolean plus an
`obfuscation_config` JSONB blob with three obfuscation dimensions:

  * **Junk packets** (`Jc`, `Jmin`, `Jmax`) — random-sized noise sent
    before the handshake to blur the start-of-session signature.
  * **Padding** (`S1`-`S4`) — random bytes appended to handshake and
    data packets so per-message length distribution stops looking
    like WG.
  * **Dynamic magic headers** (`H1`-`H4`) — replace the fixed 4-byte
    identifiers (`0x01`-`0x04`) WG uses to discriminate Init/Response/
    Cookie/Data messages.
  * Optional **mimicry packets** (`I1`-`I5`) — hex-encoded blobs that
    imitate QUIC/DNS/SIP framing for protocol-classification DPI.

When `obfuscation_enabled=false` (the default for every existing
interface) the agent runs vanilla `wg-quick@<iface>` exactly as before
— the config file emitted is byte-identical to pre-AWG output.

When toggled on, the agent runs `awg-quick@<iface>` against the
amneziawg kernel module, writes the config to
`/etc/amnezia/amneziawg/<iface>.conf`, and reports
`awg_capable=true|false` to the gateway on every WebSocket
re-authentication so the UI can disable the obfuscation toggle for
agents whose host lacks the kernel module.

Per AWG specification only `Jc`/`Jmin`/`Jmax` may differ between server
and individual peers — useful for mobile-roaming scenarios where one
peer rotates through networks with different DPI environments. Peers
can carry an optional `obfuscation_overrides` JSONB; the gateway
rejects any non-`Jc`/`Jmin`/`Jmax` field at decode time so a
hand-crafted curl cannot silently corrupt tunnel-wide config.

#### What ships

Database
  * Migration `134_interface_obfuscation.sql` adds the three new
    columns plus a partial index on `obfuscation_enabled` for cheap
    filter queries.

Host preparation
  * `scripts/install_amneziawg.sh` — distro-aware installer (Ubuntu,
    Debian incl. Proxmox VE, Fedora, RHEL family), LXC-detection
    (containers get userspace tools only; host gets the DKMS module),
    modern keyring style with no `apt-key`. Idempotent, clear exit
    codes.
  * `scripts/create-agent-package.sh` opt-in flag `--with-amneziawg`
    bundles the installer into agent-deploy tarballs.
  * `Makefile` target `install-amneziawg` for manual host setup.

Gateway API
  * `POST /api/v1/interfaces` and `PUT /api/v1/interfaces/{id}` now
    accept `obfuscation_enabled` and `obfuscation_config` and persist
    them via `serializeObfuscationConfig`. Inconsistent payloads
    (toggle on without config, out-of-spec ranges) return 400 with a
    clear validator message.
  * `GET /api/v1/wireguard/amneziawg/recommended` returns a fresh
    parameter set with randomised H1-H4 for the obfuscation form.

Agent
  * Detects AWG capability at every (re)auth via `/proc/modules` and
    PATH lookups, reports it in the auth payload, gateway persists
    to `agent_configurations.awg_capable`.
  * Variant-aware interface apply: stops both `wg-quick@` and
    `awg-quick@` units on every change (defensive against
    half-up state during toggle switches), writes the conf to the
    correct directory, brings the interface up via the right tool.
  * Variant-aware autostart enumeration walks both unit globs.

Frontend
  * Reusable `ObfuscationSection` component drops into both the
    interface setup wizard and the expert-mode modal. Junk/Padding/
    Headers/Mimicry are grouped, headers and mimicry collapsed by
    default under a Disclosure. "Generate Recommended" calls the API
    endpoint and fills the form. Live preview shows the exact
    `[Interface]` lines that will be persisted.
  * Reusable `PeerObfuscationOverrideSection` for the per-peer
    Jc/Jmin/Jmax override, rendered only when the parent interface
    has obfuscation enabled. Field placeholders display the parent
    defaults so an operator can see what they are deviating from.
  * Status banner in the peer config download modal warns when the
    config is obfuscated and links to the AmneziaWG iOS/Android
    apps.
  * "AWG" badge in the interface list for obfuscated interfaces.

All UI elements use Headless UI (`Switch`, `Disclosure`) and Privycs
theme tokens — no hardcoded colors. Dark/Light/Skin switch works
automatically.

#### Compatibility

Backward-compatible. Pre-existing interfaces remain on vanilla
WireGuard. Toggling obfuscation off resets the interface to vanilla
behaviour cleanly. Vanilla-WG clients can still scan obfuscated QR
codes (unknown fields are ignored at parse time) but cannot connect
because the server is obfuscating — the status banner in the download
modal makes this explicit.

---

## v0.8.3.3 (2026-05-10)

### Invalidate overlay-routing cache on agent reconnect

Closes the race that produced "client traffic exits via the gateway IP
instead of the overlay exit" symptoms after every gateway restart cycle.

The `globalOverlayAppliedState` cache (process-memory dedup that
prevents redundant `setup_*_overlay_client_routing` dispatches) used to
survive across agent WebSocket reconnects on the assumption that the
agent's iptables / ip rule / per-client routing-table state is
persistent. It isn't, in two scenarios:

1. The gateway sends `setup_ipsec_overlay_client_routing` to the agent.
   Agent's WS connection dies before the message is read off the
   socket. Agent reconnects, replays `ipsec_client_connected` for the
   still-existing client. Gateway re-runs auto-routing, sees the cache
   says "same exit, same VIP, already applied", emits
   `auto-routing skip (unchanged)`, returns. The agent never gets the
   setup. The client falls back to the gateway's main table and exits
   via the gateway's own public IP — exactly NOT what shielded-clients
   are supposed to do.
2. Same shape but with an agent process restart instead of a WS-only
   reconnect.

Observed 2026-05-09 with a MacBook IPSec client immediately after a
gateway restart cycle. Diagnostic was clean: server side had xfrm
policy, ip rules, masquerade, and reachable exit; the per-client
routing table was just empty because the setup was never dispatched.

### Fix

`overlayAppliedState` now tracks `AgentID` per cached decision (added
to the `appliedRoutingDecision` struct). New method
`InvalidateForAgent(agentID)` walks the map once and drops any entry
whose value's `AgentID` matches. Wall-clock under one millisecond for
realistic deployment sizes.

The hook lives in `agent_manager.go::RegisterAgent`, which is called
on every agent WebSocket connect — whether genuinely new or a re-auth.
Behaviour now: every agent (re)connect → all cache entries for that
agent are invalidated → the next `peer_connected` /
`ipsec_client_connected` / `openvpn_client_connected` for any of that
agent's clients sees a cache miss → fresh setup is dispatched. Idempotent
flush+rebuild on the agent side handles the re-issue cheaply.

The cache-skip behaviour for unchanged decisions is preserved across
the *same* agent connection — which is the case the cache exists to
optimise (mobile carrier NAT churns endpoint ports every 30-90s,
without the cache we'd flush+rebuild the per-client table on every
churn for 2-10s of TCP-disruption each).

### Files

- `cmd/gateway/overlay_routing_state_cache.go` — `AgentID` field +
  `InvalidateForAgent` method + updated comment block describing the
  new contract.
- `cmd/gateway/agent_manager.go::RegisterAgent` — invalidation hook
  on every WS (re)connect.
- `cmd/gateway/websocket_ipsec_client_connected_handler.go` — three
  `matchesAndApply` call sites updated to pass `AgentID`.
- `cmd/gateway/websocket_openvpn_client_connected_handler.go` — call
  site updated.
- `cmd/gateway/websocket_peer_connected_handler.go` — WireGuard
  call site updated.

---

## v0.8.3.2 (2026-05-09)

### Fix v0.8.3.1 DNS-Enforcement UI: radio v-model bound to wrong field

`DnsConfig.vue` declared the v-model binding as `enforcement.mode` while
the TypeScript interface had the field as `dns_enforcement_mode`. Vue
template at runtime doesn't validate against the TS interface, so the
radio bound to `undefined`, no radio appeared selected, and
`enforcement.dns_enforcement_mode` retained its initial value (`off`)
across user clicks. The save call dutifully sent
`dns_enforcement_mode: 'off'` to the API regardless of which radio the
user had clicked, the API persisted it, and reload showed the saved
state — which was always `off`. Operator perceived "settings don't
persist", but they did persist; just always to the wrong value.

Fix: align v-model and the visual `:class` selector with the actual
type-declared field name `dns_enforcement_mode`.

Lesson: Vue + TypeScript interfaces are compile-time-only on
properties accessed via `enforcement.foo` — the runtime would happily
create an extra `foo` property if the interface says `bar`. Lints /
strict-mode would catch this at build-time; currently the frontend has
several pre-existing TS errors that mask such regressions. Future
cleanup task.

#### Files
- `frontend/src/views/servers/config/DnsConfig.vue`

---

## v0.8.3.1 (2026-05-09)

### Per-agent DNS bypass enforcement (DoH/DoT block)

Operators have repeatedly hit the situation where a per-site AdGuard /
blocklist resolver "doesn't seem to filter ads" on certain client
devices. The cause is almost never the resolver itself — it's the
client OS or browser silently bypassing the gateway-pushed DNS via:

  - DoH (DNS-over-HTTPS, TCP/UDP 443) to a public resolver such as
    `1.1.1.1`, `8.8.8.8`, `9.9.9.9`, etc. — Chrome, Firefox, Edge,
    Brave, and most modern browsers ship with this enabled by default
    or as an opt-in that users toggle without realising the
    consequences.
  - DoT (DNS-over-TLS, TCP/UDP 853) to the same set of public
    resolvers — Android's "Private DNS" setting and iOS Private
    Relay both follow this path under the hood.
  - System-level DoH profiles installed via `.mobileconfig` on
    macOS / iOS, or via DHCP option 25 / RA RDNSS hints on
    Android.

The pushed DNS server never sees the queries; AdGuard / blocklists
have nothing to filter. Operator perceives "VPN ad-block doesn't
work".

This release adds a per-agent toggle that translates into iptables
rules in a new `FORWARD` sub-chain `PRIVYCS_DNS_ENFORCE`.

#### Modes

  - **off** — no enforcement; current behaviour.
  - **block_bypass** — DROP forwarded traffic on TCP/UDP 853, plus
    DROP forwarded TCP/UDP 443 to any IP in the ipset
    `PRIVYCS_PUBLIC_DOH_IPS`. The ipset is hardcoded with ~22 well-
    known public DoH resolver IPs across v4 and ~10 across v6
    (Cloudflare, Google, Quad9, OpenDNS, AdGuard public, AliDNS,
    NextDNS anycast, ControlD, CleanBrowsing, Comodo, Verisign).
    Blocking AdGuard's own public IPs (`94.140.14.14` etc.) is
    intentional — clients should use the LOCAL agent's filtered
    resolver, not the public one, otherwise admin can't change
    blocklists.
  - **force_via_redirect** — same drops as `block_bypass`, plus
    eventually a broader DNAT that redirects every UDP/TCP 53 from
    client subnets to the agent's pushed DNS regardless of
    destination. Currently behaves identically to `block_bypass` —
    each VPN client subnet already gets its own per-pool DNAT rule
    from the existing routing layer, and the broader catch-all is
    deferred to a follow-up release to avoid conflicts during the
    rollout.

#### Why FORWARD chain (not OUTPUT)

The chain enforces only on traffic FROM VPN clients (forwarded
through the gateway). The gateway's own outbound — local crowdsec
talking to its hub via DoH, system-level resolvers on the gateway
machine itself — remains free to use any resolver. Only forwarded
packets get inspected.

#### Configuration

`Server > <site> > Configuration > DNS > DNS Bypass Enforcement`.
Three radio buttons, an Apply button, immediate push to the
agent's iptables on save. The agent rebuilds the chain
idempotently each time `system_config` is received, so a change
takes effect within one WebSocket round-trip after Apply.

API:

```
GET  /api/v1/agent/{agent_id}/dns-enforcement
PUT  /api/v1/agent/{agent_id}/dns-enforcement
       body: {
         "dns_enforcement_mode": "off|block_bypass|force_via_redirect",
         "dns_ipv4_primary": "<resolver>",
         "dns_ipv6_primary": "<resolver>"
       }
```

#### Realistic scope

Curated IP set covers ~95% of practical bypass attempts. Apps that
hardcode their own DoH endpoint behind Cloudflare's general 443
infrastructure (e.g., some Telegram or WhatsApp build variants
using non-standard endpoints, or any future resistant-discovery
mechanism) may still slip through. For those, the next layer is
SNI inspection on the gateway — out of scope for this release;
the standard ipset-based block was prioritised because it's a
clean Layer-4 mechanism without TLS-MITM ergonomics.

#### Files

- `migrations/133_agent_dns_enforcement_mode.sql` — adds
  `dns_enforcement_mode` column with CHECK constraint.
- `cmd/agent/dns_enforcement.go` — new file. Builds /
  rebuilds the iptables chain + ipset atomically on each
  system_config receipt.
- `cmd/agent/websocket_agent_handlers.go::handleSystemConfig` —
  reads `dns_enforcement_mode` / `dns_ipv4_primary` /
  `dns_ipv6_primary` from the gateway message and calls
  `applyDNSEnforcement`.
- `cmd/gateway/agent_dns_enforcement_api.go` — new file. GET +
  PUT API endpoints with mode-validation matching the DB CHECK.
- `cmd/gateway/agent_config_routes.go` — route registration.
- `cmd/gateway/websocket_auth_handler.go::sendSystemConfig` —
  sends the new fields in the periodic agent config sync.
- `frontend/src/views/servers/config/DnsConfig.vue` — adds the
  "DNS Bypass Enforcement" section with three radio modes plus
  Apply button.

#### Verification

Active enforcement on the local gateway shows:

```
$ sudo iptables -L PRIVYCS_DNS_ENFORCE -n -v
Chain PRIVYCS_DNS_ENFORCE (1 references)
  pkts bytes  target prot opt source         destination
     0    0   DROP   tcp  --  0.0.0.0/0      0.0.0.0/0   tcp dpt:853
     0    0   DROP   udp  --  0.0.0.0/0      0.0.0.0/0   udp dpt:853
    60 3600  DROP   tcp  --  0.0.0.0/0      0.0.0.0/0   tcp dpt:443 match-set PRIVYCS_PUBLIC_DOH_IPS dst
     0    0   DROP   udp  --  0.0.0.0/0      0.0.0.0/0   udp dpt:443 match-set PRIVYCS_PUBLIC_DOH_IPS dst
```

The `60 pkts / 3600 bytes` on the DoH rule is a forwarded client
that attempted a TCP-443 connection to one of the public
resolvers within seconds of enabling enforcement — exactly the
bypass class this release closes.

---

## v0.8.2.4 (2026-05-09)

### Fix v0.8.2.2 phantom-terminate self-trigger on SA reappear

The phantom-IPSec-SA cleanup added in v0.8.2.2 had a missed branch
that turned the feature into a self-inflicted disconnect cycle. When
an IKE SA briefly disappeared from `swanctl --list-sas` output (one
or two missed polls — common on rekey, MOBIKE roam, or transient
VICI hiccups) and then reappeared while the disconnect was still
pending, the agent took the "reappear-while-pending" path and wrote
the freshly-parsed SA back into the known map. That path set
`LastSeen` but forgot to also re-initialize `LastInboundGrowthAt`.
The freshly-parsed `ipsecSAState` carries a zero-value timestamp
for that field, so the phantom-cleanup loop later in the same
`checkSAChanges()` call computed `time.Since(zeroTime)` ≈ MaxInt64
duration, declared the SA "no inbound bytes for ~292 years",
issued `swanctl --terminate --ike-id <id> --force`, and killed
the very SA we had just confirmed alive.

The client then reconnected (clients are configured for auto-
reconnect), the cycle repeated every 5–10 minutes, and any
client that had a parallel OpenVPN session active appeared
"connected via two protocols simultaneously" while the IPSec side
flap-cycled. The dual-protocol UI symptom was the visible artifact;
the root cause was self-inflicted.

#### Fix

In `cmd/agent/ipsec_sa_monitor.go`, the reappear-while-pending
branch now sets `LastInboundGrowthAt = time.Now()` symmetrically
with the genuine new-SA branch, plus snapshots `BytesIn` to the
freshly-observed value so the next poll's "did inbound grow?"
check has a sensible baseline rather than zero.

The agent log made this very obvious in retrospect — every
`phantom-terminate` event reported `idle = 2562047h47m16s`, which
is the exact representation of `time.Duration(math.MaxInt64)` and
unambiguously means "the timestamp this duration was computed
against is the zero value". Worth adding a sanity check at the
phantom-decision site for future regressions: refuse to terminate
when `LastInboundGrowthAt.IsZero()` and log a Warning instead.

#### Files

- `cmd/agent/ipsec_sa_monitor.go` — initialize
  `LastInboundGrowthAt` (and `BytesIn` baseline) in the
  reappear-while-pending branch.

---

## v0.8.2.3 (2026-05-09)

### Close OpenVPN v6-leak gap on `server` role + remaining stale CCDs

v0.8.2.2 closed the v6 leak path for the per-client CCD writer
(the `overlay_clients` role). Audit revealed two remaining leak
paths the previous fix did not cover:

1. **`server` role at the server-config template level.** The
   OpenVPN config generator template at
   `cmd/agent/openvpn_config_generator.go` hardcoded a v4-only
   `push "redirect-gateway def1 bypass-dhcp"` for
   `InterfaceRole = "server"`. On any `server`-role interface
   that has IPv6 configured (via `server-ipv6` /
   `ifconfig-ipv6`), every dual-stack client got the v4-only
   redirect and leaked v6 via the underlying network. Fix: the
   template now emits
   `push "redirect-gateway {{if .GatewayIPv6}}ipv6 {{end}}def1
   bypass-dhcp"` — the `ipv6` flag appears only when the
   interface actually has v6 configured. Mirrors the per-client
   CCD pattern shipped in v0.8.2.2.

2. **Existing CCDs do not auto-regenerate** when the agent code
   changes the CCD format. The gateway only sends
   `openvpn_update_client_ccd` on explicit lifecycle events
   (create, edit, routing change, peer-clone, unified-VPN
   handler). Plain reconnect does NOT trigger CCD regeneration.
   Result: every pre-existing OpenVPN client kept its pre-fix
   CCD, and the v0.8.2.2 fix only landed for clients created
   AFTER the release.

   On a typical deployment this affects every dual-stack client
   on `overlay_clients`-role interfaces created before the
   v0.8.2.2 cut, plus the server config of every `server`-role
   interface that has IPv6 enabled. The remediation is
   deterministic and in-place: insert the `ipv6` flag into the
   existing `push "redirect-gateway "` directive of every CCD
   whose matching client has `ifconfig-ipv6-push` (proves
   dual-stack capability), and into the server.conf of every
   `server`-role interface that has v6 configured. Then each
   connected client must disconnect+reconnect to pick up the new
   push directive.

#### Operator runbook (apply once to existing systems)

For each OpenVPN interface that has v6 configured but stores a
v4-only `redirect-gateway`:

```bash
# (1) Per-client CCDs (overlay_clients role).
for f in /etc/openvpn/server/<interface>/ccd/*; do
  case "$(basename "$f")" in *.bak*|*~) continue;; esac
  has_v6_push=$(grep -c "^ifconfig-ipv6-push" "$f")
  has_v6_redir=$(grep -cE "^push \"redirect-gateway ipv6\b" "$f")
  if [ "$has_v6_push" -gt 0 ] && [ "$has_v6_redir" -eq 0 ]; then
    cp "$f" "$f.bak-pre-v6-fix-$(date +%Y%m%d)"
    sed -i 's|push "redirect-gateway |push "redirect-gateway ipv6 |' "$f"
  fi
done

# (2) Server.conf (server role).
sed -i 's|^push "redirect-gateway def1 bypass-dhcp"|push "redirect-gateway ipv6 def1 bypass-dhcp"|' \
    /etc/openvpn/server/<interface>.conf
sudo systemctl restart openvpn-server@<interface>.service
```

After the rewrite, each connected client must disconnect+reconnect
once for the new push directive to take effect. Already-connected
sessions retain the old (v4-only) directive.

#### Why the existing-client drift exists at all

A `CCD-resync-on-agent-connect` path is intentionally not
implemented yet — adding it requires a new "regenerate config
for all OpenVPN clients owned by this agent" step at agent
registration, with correctness questions about races with
in-flight client connects and ordering vs the first periodic
sync. It is on the roadmap; this release ships the surgical
template fix and the runbook so operators can recover existing
systems today.

#### Files

- `cmd/agent/openvpn_config_generator.go` — template gains the
  `ipv6` flag conditional on `.GatewayIPv6`.

#### Verification

- A dual-stack OpenVPN client on an `overlay_clients` interface
  that previously appeared at the home WAN's IPv6 prefix now
  exits via the configured overlay exit's IPv6 after CCD rewrite
  + reconnect.
- A `server`-role interface with `server-ipv6` configured loads
  the new directive on the next service reload; the next
  connected dual-stack client exercises the full path.

---

## v0.8.2.2 (2026-05-09)

### Fix dual-protocol "connected" + zombie IPSec SAs + IPv6 leak

Three reported regressions, fixed coherently in one release because
they share root causes.

#### Bug 1: UI shows the same client connected via two protocols

Observed: a single client appeared as "active" via IPSec AND OpenVPN
simultaneously, even though the device can only carry one VpnService
at a time. Two root causes, both fixed:

1. **Activity-state staleness heuristic was protocol-asymmetric.**
   Migration 131 added `last_byte_delta_at` and three triggers that
   refresh the timestamp whenever `bytes_in + bytes_out` grows. For
   IPSec specifically, the gateway emits DPD/keepalive probes on
   idle tunnels, which increment `bytes_out` and falsely refresh
   the timer — keeping a long-dead SA "active" forever from the
   UI's perspective. Migration 132 changes all three triggers
   (WG / OVPN / IPSec) to compare INBOUND counters only
   (`rx_bytes`, `bytes_received`, `bytes_in`). Server-emitted
   traffic doesn't count; only data coming FROM the client
   refreshes the freshness timer.

2. **No active phantom-SA cleanup.** strongSwan's own DPD
   eventually detects dead peers but in observed cases takes 1+
   hour. During that window the gateway shows the phantom SA as
   connected. The agent's IPSec SA monitor
   (`cmd/agent/ipsec_sa_monitor.go`) now scrapes per-child-SA
   `bytes_in` from `swanctl --list-sas`, tracks the IKE SA's
   unique numeric ID, and after `saPhantomThreshold = 5min` of
   zero inbound growth it issues
   `swanctl --terminate --ike-id <id> --force` to surgically drop
   the zombie. Targeting by unique ID instead of connection name
   avoids collateral damage to other healthy clients on the same
   interface.

#### Bug 2: dual-stack OpenVPN client leaks v6 via underlying network

Observed: a client on an `overlay_clients`-role OpenVPN interface
showed the configured exit's IP for v4 (correct) but the underlying
network's IPv6 prefix for v6 (wrong). Root cause was in
`cmd/agent/websocket_agent_openvpn_client.go`: the client-config-dir
push-reset block re-emits `redirect-gateway` from the
gateway-supplied directive, but the directive only ever carried v4
flags (`def1 bypass-dhcp`). On dual-stack clients OpenVPN never got
a v6 redirect-gateway and the OS kept its native v6 default. All v6
traffic exited via the underlying network, never entering the
tunnel and never reaching the exit namespace.

Fix: when the agent has just successfully emitted
`ifconfig-ipv6-push` for the client (i.e., the client is
dual-stack-capable), it now inserts the `ipv6` flag into the
redirect-gateway directive, turning e.g.
`redirect-gateway def1 bypass-dhcp` into
`redirect-gateway ipv6 def1 bypass-dhcp`. OpenVPN then redirects
both families. The DB schema is unchanged — the v4-only directive
is stored once and per-client enrichment happens at CCD-write time.

WG and IPSec do not show the same bug: WG `AllowedIPs = 0.0.0.0/0,
::/0` is per-peer and dual-stack by default; IPSec
`buildSwanctlConfigFromRequest()` explicitly defaults `local_ts`
to `["0.0.0.0/0", "::/0"]` with a comment referencing a prior
Windows-11 v6-leak fix. Only the OpenVPN per-client CCD path was
missing v6.

#### Files

- `migrations/132_inbound_byte_delta_only.sql` — replace the three
  byte-delta triggers to track inbound only.
- `cmd/agent/ipsec_sa_monitor.go` — track `BytesIn` +
  `IKEUniqueID` per SA, refresh `LastInboundGrowthAt` only on
  inbound growth, surgically `--terminate --ike-id` SAs idle past
  5 minutes.
- `cmd/agent/websocket_agent_openvpn_client.go` — inject `ipv6`
  flag into `redirect-gateway` when the client has an
  `assigned_ipv6`.

#### Verification

- After the migration applies, the trigger source on
  `ipsec_connections_byte_delta_trigger` references only
  `bytes_in`. Confirmed with
  `\df+ ipsec_connections_byte_delta_trigger`.
- The phantom-cleanup path will fire ~5 min after the agent
  restart for any IPSec SA with no inbound data. Existing SAs get
  a fresh window on agent startup so transient quietness during
  an agent reload doesn't mass-kill idle-but-alive clients.
- A previously-leaking dual-stack OpenVPN client, on next
  reconnect after CCD regeneration, exits IPv6 via the configured
  overlay exit instead of via the underlying network's prefix.

---

## v0.8.2.1 (2026-05-07)

### Shielded-client routing: unify on Bypass + DNS-pin (BREAKING)

The shielded-client per-client routing tables (`overlay_client_<id>`)
silently auto-injected every directly-connected route from the host's
main table — meaning empty Bypass on a WG or IPSec shielded client
still routed all RFC1918 / <routing WG interfaces>-reachable subnets internally,
not through the VPN exit. OpenVPN already worked the new way; WG
and IPSec drifted into a parallel "auto-copy" path years ago and
the inconsistency wasn't visible until users started questioning
why empty Bypass didn't mean "exit-only".

#### Model after this release

The per-client routing table contains exactly:

```
<veth subnet>      dev v0-<exit>           # exit gateway reachable
<pushed-DNS>/32    dev <main-table dev>    # DNS always reachable
default            via <exit gw> dev v0-…  # everything else → exit
```

`Bypass` entries become the only knob for additional internal
reachability: each one creates a `from <client> to <subnet> lookup
50 priority 500` rule that consults the shared bypass routing
table 50 (populated with main-table local routes). Same wiring
OpenVPN has been using — WG and IPSec now match.

#### Why DNS gets pinned

Without the `/32` pin, a DNS query to the gateway's pushed DNS IP
(e.g., `<gateway DNS IP>`) would follow the per-client default → into
the exit veth → out the third-party VPN exit's egress, where the
gateway's internal IP is unreachable. Result: every name lookup
fails, "internet appears dead" even though the tunnel is healthy.
The /32 pin keeps DNS local-side at the kernel level regardless
of the Bypass list.

#### Breaking change — shielded-client behaviour

Existing WG and IPSec shielded clients with EMPTY Bypass lists
relied on the auto-copy to reach internal LANs. After this release
those clients route all non-DNS internal traffic out the VPN exit
(where it'll fail). Admins must explicitly add Bypass entries for
every internal subnet a shielded client should still reach. Per-
client tables flip to the new shape on the next setup event
(client reconnect / route change / round-robin rotation).

#### Files

- `cmd/agent/websocket_agent_overlay_client_routing.go`:
  `setupClientRoutingTable` takes a `pinnedDNS []string`. The old
  `copyLocalRoutesToTable` is gone; new `pinPushedDNSRoutes`
  installs `/32` (v4) / `/128` (v6) routes via the egress dev
  resolved from main, refusing overlay-veth devs to prevent loops.
- `cmd/agent/websocket_agent_domain_routing.go`: domain-routing
  feature still legitimately auto-copies local routes (different
  semantics). The helper is renamed `copyLocalRoutesToDomainRouting
  Table` and lives next to its only caller for scope clarity.
- `cmd/agent/{ipsec_overlay_client_routing,websocket_agent_round_
  robin}.go`: pass `pinnedDNS` to `setupClientRoutingTable`.
- `cmd/gateway/overlay_client_routing_api.go`,
  `cmd/gateway/ipsec_overlay_client_routing_api.go`,
  `cmd/gateway/websocket_ipsec_client_connected_handler.go`,
  `cmd/gateway/round_robin_rotation_worker.go`: the `setup_…` and
  `rotate_round_robin_exit` commands now carry `pushed_dns` (read
  from `wireguard_interfaces.dns` and `ipsec_interfaces.push_dns`
  respectively). Round-robin rotations re-supply DNS so the table
  flush-and-rebuild doesn't drop the pin.

#### Live verification

After upgrade, `overlay_client_307` (a shielded client with
17 Bypass entries) shows exactly:

```
default via 10.200.5.146 dev v0-32904
<gateway DNS IP> dev lo scope link
10.200.5.144/28 dev v0-32904 scope link
```

Plus 17 priority-500 rules `from <IPSec shielded VIP> to <subnet> lookup
50`. Removing any of those Bypass rows lets that subnet fall
through to the exit veth instead of staying internal.

---

## v0.8.1.199 (2026-05-07)

### IPSec connection edit: missing Scan destination caused 500

`getIPSecConnectionByID` returned `sql: expected 27 destination
arguments in Scan, not 26` on every call. The v0.8.1.195
idle-tracking work added `c.last_byte_delta_at` to the SELECT
column list but did not add a corresponding `&conn.LastByteDeltaAt`
to the Scan. The list-getter (`getIPSecConnections`) had been
updated; the single-row twin had not.

Net effect: every endpoint that loaded a connection by ID failed
with HTTP 500 — the connection-rename PUT, the cert-reissue path
that fires on rename, the GET-after-update return shape, and the
bypass-network add/list/delete handlers all read the connection
through this function before doing their work. One missing
pointer cascaded into a broad slice of broken IPSec admin
endpoints.

#### Fix

Add `&conn.LastByteDeltaAt` between `&conn.ConnectedSince` and
`&conn.BytesIn` in `getIPSecConnectionByID`. Verified with a
live PUT to `/api/v1/ipsec/connections/{id}` returning 200 and
the full connection payload including the new field.

This pattern keeps biting: identical SELECT column lists copied
between row and rows getters, kept in sync by hand. A future
follow-up should hoist the column list to a single constant so
the next migration that adds a column updates both consumers
together.

---

## v0.8.1.198 (2026-05-07)

### CrowdSec batch upsert: per-batch scenario classification cache

After the v0.8.1.196 batch-upsert deployment a NEW Postgres
hot-path surfaced: per-decision taxonomy SELECTs against
`crowdsec_taxonomy_mapping`. The new batch path classified
every decision in the loop — ~27k SELECTs × 12 syncs/min ×
3 agents = ~1 million taxonomy lookups per minute. Net effect:
the OLD N+1 (decision UPDATE) was traded for a NEW N+1
(decision classification SELECT).

#### Fix

Per-batch in-memory cache (`map[string]classified`). Unique
scenarios per batch are tiny — typically 50–200 across 27k
decisions. Each scenario classifies deterministically to one
record, so look up once per batch and apply to all decisions
sharing the scenario. Reduces taxonomy SELECTs per sync from
~27,000 to ~200.

Cache lifetime is the chunk; no cross-batch state carried.
The classifier itself is unchanged — just stops being called
redundantly.

---

## v0.8.1.197 (2026-05-07)

### `agent_config_drift`: existence-check + conditional UPDATE

After v0.8.1.196 the next-largest Postgres hot-path surfaced:
`agent_config_drift` had **186 million UPDATEs against 22 live
rows** (~8.5 million × per row). Same anti-pattern as CrowdSec
was — `detected_at` got rewritten on every drift report even
when `expected_value`/`actual_value` were unchanged.

#### Fix

`upsertDriftItem` switched from "UPDATE-then-fallback-INSERT"
to "existence-check then conditional UPDATE OR INSERT":

1. `SELECT id` to find the row (cheap index lookup)
2. If found → conditional UPDATE with `WHERE … IS DISTINCT
   FROM …` (skips heap-write when content identical)
3. If not found → INSERT

`detected_at` is intentionally excluded from the diff (agent
ships a fresh timestamp every cycle).

#### Measured impact

| Metric                              | Before  | After   | Delta  |
|-------------------------------------|---------|---------|--------|
| drift updates / sec                 | ~540    | ~102    | -81 %  |
| Sum CPU (this fix)                  | 142 %   | 100 %   | -29 %  |
| Sum CPU (cumulative since morning)  | 195 %   | 100 %   | -49 %  |

Combined with v0.8.1.196, the gateway's CPU has been cut
roughly in half. Multiple Postgres backends that were pinned
at 8–18 % each are now mostly idle.

`wireguard_peers` (same pattern, 14.5M UPDATEs on 223 rows)
intentionally deferred — visible impact is dwarfed by the
two fixes above.

---

## v0.8.1.196 (2026-05-07)

### CrowdSec full-sync: batch UPSERT eliminates N+1 round-trips

The gateway's CrowdSec full-sync handler ran a per-row
`SELECT existing + UPDATE` loop for every decision. With
~27,000 decisions × 12 syncs/min × 3 agents = ~32,400 round-
trips per minute, multiple Postgres backends were pinned at
8–18 % CPU each chronically, with autovacuum permanently
behind. `crowdsec_decisions` had logged 2 billion UPDATEs on
a 509k-row table.

Two compounding bugs:

1. **N+1 pattern**: per-decision SELECT + UPDATE in a Go loop.
2. **Unconditional UPDATE**: rows got rewritten on every sync
   even when no field had changed.

#### Fix

Single `INSERT … VALUES (…), (…), … ON CONFLICT … DO UPDATE
… WHERE … IS DISTINCT FROM …` per chunk of 1500 decisions.
The conditional `WHERE` suppresses heap-writes when nothing
actually changed; `duration` is excluded from the diff
because the agent re-derives it every sync. `origin='manual'`
is preserved across syncs via `CASE`. Chunk size 1500 stays
safely below PostgreSQL's parameter limit.

#### Measured impact

| Metric                       | Before    | After    | Delta   |
|------------------------------|-----------|----------|---------|
| Rows updated per 30 s        | 43,938    | 11,879   | -73 %   |
| Update-rate (per sec)        | ~1,100    | ~246     | -78 %   |
| Sum CPU privycs+postgres     | 195 %     | 142 %    | -27 %   |
| DB round-trips per sync      | ~54,000   | ~18      | -99.9 % |

Gateway went from "barely any headroom" to "~50 % of cores
idle" — the system can absorb other operations (Suricata
bursts, peer-traffic metrics, dashboard queries) without the
tail-latency cliff that used to appear under load.

---

## v0.8.1.195 (2026-05-06)

### Activity-state tracking for VPN connections

The `is_connected` boolean couldn't distinguish a healthy
client doing real work from a phantom (backgrounded VPN app
sending only keepalives, or status-sync glitch leaving a
gone client marked as connected). Both looked identical in
the UI: green "Connected".

Now: DB triggers update `last_byte_delta_at` only when actual
byte counters grow. Frontend renders four states:

- **active** (green): bytes flowed in the last 60 seconds
- **idle** (yellow): bytes flowed in the last 10 minutes
- **stale** (orange): connected per status-sync, but no
  byte delta for ≥10 min — likely phantom
- **disconnected** (gray)

Reusable `ActivityStateBadge` with age-aware tooltip
("Active — last data 2m ago", "Stale — likely phantom").
Currently wired into the IPSec connections list; OpenVPN
and WireGuard list integration follows in v0.8.1.196.

#### Migration

`131_idle_connection_tracking.sql` adds nullable column +
three triggers covering all three protocols. Counter resets
on agent reconnect don't move the timestamp. Safe rollback.

---

## v0.8.1.194 (2026-05-06)

### IPSec: separate Bypass and Excluded networks

Shielded IPSec clients had silent LAN-via-VPN regression: a
`bypass network` configured on the connection was wrongly
pushed to the phone as a "do-not-tunnel" exclude, so Android
refused to send LAN-targeted packets through the IPSec
tunnel. iPhone happened to work due to `IncludeAllNetworks=true`
in the mobileconfig overriding the misbehavior. a shielded client-
Shielded (0 bypass entries) reached LAN; a shielded client
(21 bypass entries) didn't.

#### Two distinct concepts in one column

`ipsec_bypass_networks.network_type` distinguishes two kinds:

- **bypass** *(server-side)*: tunnel still carries the
  packet, agent routes it via eth0 (LAN) instead of overlay-
  exit-WG. For local resources or geo-dependent content
  reached via the gateway's LAN.
- **excluded** *(client-side)*: phone routes via its own local
  network, never through the VPN. Equivalent to WireGuard's
  Excluded Networks.

The schema discriminator existed since inception, but four
gateway-side paths ignored it and treated every row as both.
A bypass-typed row reached the client as an exclude — exactly
inverted of intent.

#### Fix

- `getIPSecBypassNetworkStrings` strictly filters
  `network_type='bypass'`; new `getIPSecExcludedNetworkStrings`
  for the symmetric query.
- Mobile-profile handlers (iOS, macOS, Android, Linux,
  Windows) now load EXCLUDED rows for the SplitTunneling
  field. Bypass rows are never pushed to clients.
- Per-connection swanctl override uses excluded networks for
  the IKE local_ts complement.
- IPSec connection modals (Simple, Extended, Edit) gained the
  ExcludedNetworkSelector — was missing for IPSec, present
  for WireGuard and OpenVPN. Edit modal also gained Bypass
  selector (was missing both). Edit-flow does a per-type
  diff/delete/add round-trip against server state.

#### Compatibility

iOS unchanged (IncludeAllNetworks override still active).
Android stops mistakenly excluding bypass rows from the VPN.
No DB migration needed — existing rows keep their type.

---

## v0.8.1.193 (2026-05-06)

### Overlay re-routing storm: detoxify trigger, no-op skip, fix v6 pool

Three intertwined bugs that produced the "connected but no
internet" symptom for shielded clients (mobile IPSec/WG) even
after the v0.8.1.192 v4/v6-parallel fix.

#### 1. WireGuard endpoint port-changes triggered re-routing

The agent compared the full `ip:port` string when detecting
endpoint changes. Mobile carrier NAT rotates source ports
every 30–90 s without changing the endpoint IP. Each port
change fired `peer_connected`, the gateway re-ran auto-routing,
the agent re-issued `setup_overlay_client_routing` (flush +
replace of the per-client routing table), and active TCP
sessions saw 2–10 s drops while the table was half-built.

Fix: compare endpoint IP only. Port changes are routing-
irrelevant NAT noise.

#### 2. Gateway re-issued setup commands when nothing changed

Added `globalOverlayAppliedState` cache that tracks the last-
dispatched `(ExitProtocol, ExitID, VIPv4, VIPv6)` tuple per
client. Before sending a setup command, auto-routing handlers
check the cache; if the proposed decision matches, the command
is skipped. Cache is invalidated on disconnect so reconnects
always run fresh setup. Wired into WG, IPSec (all three exit
types), and OpenVPN paths.

#### 3. IPSec v6 pool used auto-derivation instead of DB column

Four code paths that send the swanctl pool config always
auto-derived v6 from v4 (`<IPSec shielded pool>` →
`fd0a:647e:0000::/112`) and ignored `virtual_ip_pool_ipv6` in
the DB. strongSwan handed clients addresses from the derived
range while source-based routing rules and ip6tables MASQ
entries were configured for the documented range — IPv6 went
through the wrong NAT path or leaked.

Fix: prefer the DB-configured v6 pool when non-empty in all
four paths. Auto-derivation stays as the fallback for legacy
interfaces.

#### Combined effect

- WireGuard reroute storm: 6–9 events/min → ~0/min steady state
- IPSec auto-routing on reconnect: no-ops when exit unchanged
- IPSec dual-stack: v4 and v6 VIPs come from the same
  configured pool; source rules and NAT entries match the
  documented configuration

---

## v0.8.1.192 (2026-05-06)

### Health monitor: decouple agent-disconnect from worker queue

The `agent_disconnected` notification fired when the gateway's
per-agent worker queue stalled — even though the WebSocket was
alive and frames were arriving. On a high-load morning (heavy
peer traffic, slow DB flushes, a 39k CrowdSec full-sync) the
per-agent queue overflowed, workers couldn't drain fast enough,
and lastSeen stopped advancing. 12 false-positive critical
alerts in three hours.

#### Fix

`UpdateAgentLastSeen` now fires inside the WebSocket read loop,
on every received frame, before queue enqueue. WS-level
liveness is the ground truth for "agent connected". Drops
surface as `vpn_metrics_stopped` (warning), the correct signal
for "data isn't flowing through the pipeline" — instead of
misreporting backpressure as a connectivity loss.

---

### Overlay routing: enforce parallel v4/v6 exit invariant

Shielded VPN clients route their traffic through an exit
namespace. Each client gets a per-client routing table with
a v4 default route and a v6 default route, both pointing to
the same exit namespace's veth.

When the agent re-routed a client to a new exit (geo policy,
exit health change), it could update v4 but skip v6 — leaving
the table with v4 on the new exit and v6 still on the previous
one. The client's v4 traffic left via one public IP/AS, v6 via
another. Backends that enforce v4↔v6 consistency (Cloudflare
bot fight, banking, captcha vendors) treated that as a session-
hijack signal and broke sessions silently — the user saw "no
internet" with the tunnel still healthy.

#### Fix

- **Agent (IPSec setup):** v6 default route + v6 namespace
  MASQUERADE are now always installed when v4 is, regardless
  of whether the client has an actual v6 VIP. Matches the WG
  handler that already did this correctly.
- **Agent (cross-protocol):** v6 route flush moved ahead of
  the link-local-found gate, so a transient kernel race on a
  freshly-up namespace can't leave a stale v6 default behind.
- **Agent (new tripwire):** `assertOverlayDefaultsAligned`
  reads v4 and v6 defaults from the per-client table, compares
  the outgoing device, and logs a critical warning on mismatch.
  Purely diagnostic — makes future drift visible immediately.
- **Gateway (IPSec routing API):** assign/remove handlers now
  pass `client_virtual_ip_ipv6` in agent command args. The
  remove handler also reads v6 from the DB so v4 and v6 source
  rules tear down symmetrically.
- **Gateway (IPSec connect handler):** persists
  `client_virtual_ip_ipv6` into `ipsec_connections.virtual_ip_ipv6`
  on every connect, so downstream code paths see the actual VIP
  strongSwan assigned (which can be from a pool not configured
  in the interface).

#### Impact

Renames, reroutes, exit-health flaps no longer leave shielded
clients with split v4/v6 exits. Future drift surfaces as a
single warning line in the agent log instead of a silent
user-visible breakage.

---

## v0.8.1.191 (2026-05-06)

### IPSec + OpenVPN: auto cert re-issue on client rename

Renaming an IPSec connection or an OpenVPN client through the
update endpoint previously left the underlying X.509 certificate
unchanged: the cert kept the old subject CN, the regenerated
profile carried the new identity, and the client could not
authenticate.

For IPSec the failure was hard — `AUTHENTICATION_FAILED` (RFC 7296
code 24) on the strongSwan responder because IDi did not match
the cert subject. For OpenVPN the failure was silent — the
tunnel came up but the CCD lookup (keyed off cert CN) didn't
find the new filename, so push directives like split-tunnel and
redirect-gateway never applied. Routing broke without warning.

Both update handlers now detect a name change and re-issue the
cert BEFORE writing the new name. On any reissue failure the
rename is aborted (HTTP 500) and the DB stays consistent with
the agent.

For IPSec the old cert is revoked with reason "superseded" (RFC
5280 code 4), every `ipsec_connections.remote_cert_id` referencing
the old cert is repointed to the new one, and the new cert is
pushed to the agent's swanctl directories. For OpenVPN the cert
is regenerated through the same agent command path used by the
explicit Regenerate Certificate action; the existing async CCD
update writes the new CCD file with the new name.

Known follow-ups: orphan CCD files for OpenVPN renames, formal
CRL entry for replaced OpenVPN certs, and a clean rename-lock
to avoid CCD-write races.

---

## v0.8.1.190 (2026-05-05)

### WireGuard peer edit modal: editable client-side AllowedIPs

Follow-up to v0.8.1.188. The previous release fixed read-only
display of the .conf-side AllowedIPs in peer lists and detail
views, but the **edit modals** still showed the server-side
cryptokey IPs (peer's own host IPs) — which duplicate the IPv4/IPv6
address fields and don't match what's in the user's .conf.

The edit modals now load the field from `peer.client_allowed_ips`,
making the displayed value match the downloaded .conf. The field
is editable in both full-tunnel and split-tunnel modes; editing in
full-tunnel mode auto-converts the peer to split-tunnel on save.
The form input persists to `peer.server_networks` (the canonical
source for .conf AllowedIPs in the runtime config generator), so
cryptokey routing IPs from the IPv4/IPv6 address fields stay
intact.

A bug in `PeersView.loadPeers()` was silently dropping the new
`client_allowed_ips` field on its way from API to UI state — fixed
by adding the field to the explicit map. UnifiedView didn't hit
this because its data pipeline preserves all fields.

The Generate button (with the existing AllowedIpsGenerator wizard)
is now wired into `WireGuardPeerEditModal.vue` as well; PeersView's
inline modal already had it.

---

## v0.8.1.188 (2026-05-05)

### UI shows client-side AllowedIPs matching the .conf

Viewing an existing WireGuard peer in the Unified View or WireGuard
Peers UI displayed an "Allowed IPs" value that didn't match the
peer's downloaded `.conf` file. The DB column stores the server-side
cryptokey routing IPs (the peer's own host IPs, e.g.
`<WG mobile VIP>, <WG mobile ULA>/128`) — those duplicate the Address
column and are not what the client routes through the tunnel. The
client-side `[Peer] AllowedIPs` is computed at download time from
`server_networks` + role + the v0.8.1.185 `::/0` default-claim.

A new field `client_allowed_ips` is added to peer / connection API
responses, computed via the same logic as the runtime config
generator. The UI now displays this value with a tooltip explaining
the difference. Excluded networks (peer_bypass_networks) are not
subtracted in the API field for efficiency; download the `.conf`
for the precise final value.

The edit-modal's `allowed_ips` form field is left unchanged — its
help-text inconsistency with the backend handler is a separate
issue that needs a live create-peer test before a safe fix.

---

## v0.8.1.187 (2026-05-05)

### Defensive route constraints + DoH provider dead-code finding

Sanity pass after v0.8.1.186. Investigated remaining `{id}` route
placeholders that were unconstrained.

DoH provider management API (`/domain-routing/doh-providers*`)
returned 404 because `RegisterDohProviderRoutes` is never called.
Audit confirmed the entire feature is dead code: the frontend
service file exports group/rule/preset/template helpers but no
doh-provider functions, no Vue view imports a doh-provider helper,
the backend repository is only referenced by the unused route file,
and the agent only mentions doh_providers in a comment. 29 enabled
provider rows in the DB are static seed data with no runtime
consumer. Decision: do not wire the dead routes; the files are
slated for removal in a future cleanup release.

Three remaining active `{id}` route placeholders received explicit
type constraints as defensive future-proofing:

- `/api/v1/domain-routing/doh-providers/{id}` → `{id:[0-9]+}`
- `/api/v1/services/{id}` and sub-paths → `{id:[0-9]+}`
- `/api/v1/oauth/providers/{id}` → `{id:[0-9a-fA-F-]{8,}}` (UUID)

Routes that intentionally accept arbitrary strings (`/users/{id}`
where ID is text, `/backup/{name}`, `/ssl/config/{domain}`) remain
unconstrained — their static siblings work via registration order
documented in code comments.

---

## v0.8.1.186 (2026-05-05)

### Backend route conflicts breaking geo views and other endpoints

User-reported broken geo views in the Unified Connections and
Unified Exit Points UI: HTTP 400 errors with `Invalid peer id`.
Audit uncovered a whole bug class — dynamic `{var}` routes
registered before static-name siblings in the router caused the
dynamic to catch the static path, then fail in the handler when
the literal name didn't parse as the expected ID type.

12 endpoints fixed in this release:

- `peers/geo-graph` (broke UnifiedConnectionsView and
  UnifiedExitPointsView geo tabs) plus the OpenVPN and IPSec geo
  endpoints.
- 6 static endpoints under `/interfaces`, `/exit-pools`,
  `/openvpn-overlay`, `/overlay/providers`, `/commands` that were
  silently caught by their numeric-id sibling.
- `/vpn/peers/lookup` and `/vpn/peers/handshake` that were caught
  by the UUID-typed `{peer_id}` sibling, leaving the database to
  reject the literal "lookup" / "handshake" as malformed UUID.
- Handler bug in `/commands/stats`: SQL `AVG(...)` returning NULL
  on empty 24-hour windows scanned into a non-nullable float64
  and crashed with 500. Wrapped in `COALESCE(..., 0)`.

The fix uses regex constraints on the dynamic route placeholders:
`{id:[0-9]+}` for numeric IDs and `{peer_id:[0-9a-fA-F-]{8,}}`
for UUIDs. Static siblings now match correctly without the
dynamic catching them first.

---

## v0.8.1.185 (2026-05-05)

### Fail-closed IPv6 leak prevention for WireGuard clients

Three coordinated fixes that close all remaining IPv6 leak vectors
for WireGuard clients on misconfigured tunnels.

**Gap 1**: split-tunnel WireGuard profiles previously generated
client configs with only IPv4 networks in AllowedIPs (e.g.
`10.100.0.0/16`). Devices with native global IPv6 routed v6 traffic
out the native interface instead of through the tunnel. Closed:
the generator now defaults `::/0` into AllowedIPs for any
non-router peer, claiming all IPv6 for the tunnel regardless of
split-tunnel configuration.

**Gap 2**: excluded-network subtraction was gated on a strict
equality check `AllowedIPs == "0.0.0.0/0, ::/0"`, which silently
dropped excluded networks for split-tunnel peers. Closed: the
subtraction now applies per-family to whatever AllowedIPs has been
computed.

**Gap 3**: when the WireGuard interface had no IPv6 server-network
configured, client tunnels had no v6 source address — without
`::/0` in AllowedIPs, traffic leaked to native; with `::/0` and no
v6 source, the kernel returns EADDRNOTAVAIL and apps fall back to
IPv4 via Happy-Eyeballs. The default-claim of `::/0` makes the
fail-closed behaviour consistent across all platforms (iOS WG,
Android WG, Linux wg-quick, macOS WG, wireguard-windows).

#### User-facing semantics

- Users who explicitly want a v6 prefix to bypass the tunnel can
  add it as an Excluded Network — the CIDR-subtraction honors the
  choice and removes the prefix from `::/0` via binary CIDR-split.
- Existing full-tunnel clients (`0.0.0.0/0, ::/0`) see no change.
- Existing split-tunnel clients (`10.100.0.0/16`) will pick up
  `10.100.0.0/16, ::/0` on next config download. IPv4 split is
  preserved; previously-leaked IPv6 traffic is now claimed by the
  tunnel.

#### Verification

8 unit tests added in `cmd/gateway/cidr_utils_test.go` cover the
edge cases including v6-CIDR-split fragment correctness. DB audit
before release confirmed 0 active end-user peers had drifted on
the leak-vector path.

---

## v0.8.1.184 (2026-05-05)

### IPv6 Leak Prevention for OpenVPN — Phase 1 follow-up + Phase 2

This release supersedes v0.8.1.183, whose GitHub release artifacts
were built from the wrong commit due to a CI tag-push sequencing
issue. Use v0.8.1.184 as the first shippable build of the IPv6 leak
prevention work.

#### Critical: missing IPv6 return route in cross-protocol exit namespaces

After Phase 1 was deployed, OpenVPN-shielded clients on dual-stack
interfaces lost IPv6 reachability altogether: outbound packets
reached the upstream provider and replies arrived back at the exit
namespace, but no reply ever made it back to the client. Discovered
via packet capture on both sides of the namespace veth pair.

The cross-protocol routing path added the source-side IPv6 rule
last month but never the symmetric return-side route inside the exit
namespace. WireGuard and IPSec used a different routing handler that
already wired the return route; OpenVPN silently skipped it. The
issue only became visible after Phase 1 forced the source-side rule
to be re-applied at startup, locking outbound to the namespace path
while the return path was still missing.

A new helper now adds the IPv6 return route inside the exit
namespace whenever a dual-stack OpenVPN client is wired up. A
backstop reconciliation runs once at agent startup and ensures
every active exit namespace has the return routes for every
OpenVPN tunnel's IPv6 prefix — covering already-connected clients
whose routing command isn't re-emitted by the gateway after a
restart.

#### Phase 2 — IPv6 excluded networks for OpenVPN

OpenVPN does **not** support `net_gateway` as the gateway parameter
of `--route-ipv6` in mainline 2.6 or 2.7 — verified by reading the
OpenVPN source on the `release/2.7` branch, the official man page,
and community ticket #1161. A patch that proposes the missing
piece exists upstream but has been in "Changes Requested" state
since 2022 and introduces a separate keyword `net_gateway_ipv6`.

This release emits `push "route-ipv6 <prefix> net_gateway_ipv6"`
for IPv6 excluded networks. Patched OpenVPN builds (rare today)
will route the prefix via the local IPv6 default gateway as
intended; mainline clients reject the unknown keyword with a soft
warning and the prefix falls back under the catch-all
`route-ipv6 ::/0` already pushed for shielded profiles, going
through the tunnel — the safer failure mode.

#### Operational note for v0.8.1.183

The v0.8.1.183 GitHub release artifacts were built from the
preceding commit due to a tag-push sequencing issue and do not
contain the Phase 1 code. They have been marked as superseded.
Pull v0.8.1.184; its binaries include both the Phase 1 work and
the namespace return route fix discovered shortly after deployment.

---

## v0.8.1.183 (2026-05-05) -- Superseded by v0.8.1.184

### IPv6 Leak Prevention for OpenVPN — Phase 1

When an OpenVPN client connected to a shielded interface, public
IPv6 traffic was leaking to the home network instead of going
through the VPN tunnel. Three feeding gaps closed in this release
(WireGuard and IPSec follow in Phase 2):

- **DB drift backfilled**: existing clients on IPv6-enabled
  interfaces had a real IPv6 on the wire (via the agent CCD push)
  but NULL in the gateway DB column. A new ensure-function on
  gateway startup derives the IPv6 deterministically from the
  IPv4 last octet and writes it. Idempotent; ran once on first
  startup and recovered 6 client rows.
- **Server-side auto-derive on create**: three of the four
  client-create modals had no IPv6 field at all and relied on
  the backend, but the backend never assigned IPv6. The create
  handler now auto-derives IPv6 whenever the parent interface
  has IPv6 configured.
- **Client-side leak prevention pushed via CCD**: when the
  interface has IPv6, the client now installs a `route-ipv6 ::/0`
  default forcing all v6 into the tunnel. When the interface has
  no IPv6, the client receives `block-ipv6` which installs
  reject-routes for ::/0 so apps fall back to IPv4 instead of
  using the native interface.
- **Frontend symmetry**: the IPv6 input in the Extended client
  modal now auto-fills the next-free IPv6 alongside the IPv4
  one, mirroring the IPv4 UX exactly.

WireGuard `AllowedIPs ::/0` policy and IPSec traffic-selector
policy land in upcoming releases. Per-agent global-IPv6
capability gating is also Phase 2; today the policy is decided
at the interface level only — packets on agents without global
IPv6 die at the agent, which is the desired no-leak outcome but
not yet functional public IPv6.

---

## v0.8.1.182 (2026-05-04)

### Hotfix: Ship Missing PKCS#12 Helper

Build-only hotfix for v0.8.1.181. The previous release committed a
new call site for an enhanced PKCS#12 bundle helper but forgot to
commit the helper itself; local builds succeeded because the
function lived in the developer's working tree, but CI's clean
checkout failed with an undefined-symbol error and the release
pipeline could not produce binaries.

This release commits the missing helper. The behaviour change it
enables (skipping the CA chain inside the PKCS#12 when the macOS
.mobileconfig already delivers the CA via a separate trust-root
payload) was the actual intent of v0.8.1.181 — it just shipped
half-implemented. No additional feature work in v0.8.1.182.

---

## v0.8.1.181 (2026-05-04)

### macOS-embedded `.mobileconfig` no longer ships OS-level OnDemand

Privycs Mac Pro v0.9.14.52+ drives Connect-on-Demand from the app itself via `NetworkMonitor` + `Settings.ConnectOnDemand`. The OnDemand block we inherited from the iOS template caused two OnDemand handlers to fight over the same VPN service on macOS — flapping connects, every IPSec pill click triggering a fresh install dialog.

Server-side: a new `SuppressOSOnDemand` flag in `MobileProfileParams` lets `buildSignedMacOSMobileConfig` strip the `OnDemandEnabled` / `OnDemandRules` keys from the generated profile. iOS endpoint unchanged — iOS Privycs still relies on OS-level OnDemand.

Existing macOS users: remove the previous profile (`sudo profiles remove -p com.privycs.vpn.profile.<uuid>`) and re-import the .sswan to pick up the new variant.

---

## v0.8.1.180 (2026-05-04)

### macOS Sequoia install fix — strip CA chain from the embedded macOS PKCS#12

`v0.8.1.179` shipped a server-signed `.mobileconfig` embedded in the `.sswan` so the Privycs Mac Pro install dialog reads "Verified". Install completed and the profile registered at system scope, but on Sequoia 15.x `scutil --nc list` came back empty afterwards — the VPN payload validated but never materialised as a network service. Diagnostic showed four `CSSM Exception: -2147415780 CSSMERR_CSP_INVALID_KEYATTR_MASK` errors during keychain ingestion — the symptom of a private-key import silently failing.

Root cause: our `.mobileconfig` carried the CA cert twice — once via the standalone `com.apple.security.root` trust-anchor payload AND again as a chain certificate inside the PKCS#12 bag. Sequoia's tightened keychain-import path treats the second copy as a duplicate-attribute conflict and silently drops the entire P12's private-key import — taking the IKEv2 service down with it.

Fix: `cmd/gateway/ipsec_pki_crypto.go` and `cmd/gateway/ipsec_mobile_profiles_api.go` gain `*WithOptions` variants that let the macOS-embed path emit a P12 WITHOUT the CA chain. The trust-root payload covers the CA; no need to ship it twice. Android and Windows P12s keep the chain (their consumers need it).

**Verified on Sequoia 15.x**: profile installs at system scope, no `CSSMERR_CSP_INVALID_KEYATTR_MASK` errors, `scutil --nc list` shows the VPN service, Privycs Mac Pro client's tunnel comes up via the standard `scutil --nc start`.

---

## v0.8.1.179 (2026-05-04)

### macOS desktop IPSec — server-signed `.mobileconfig` embedded in `.sswan`

Closes the "Unsigned Profile" warning that the Apple System-Settings install dialog showed for Privycs Mac Pro users importing an `.sswan` and letting the desktop client generate its own `.mobileconfig`. The gateway now signs the macOS-flavored profile with the same Let's Encrypt S/MIME cert the iOS endpoint uses and embeds it inline in the `.sswan` as a base64 `macos_signed_profile` field. Privycs Mac Pro v0.9.14.50+ writes those bytes to disk verbatim and hands them to System Settings, where the dialog now reads "Verified".

**Server side** — `cmd/gateway/ipsec_mobile_profiles.go` and `cmd/gateway/ipsec_mobile_profiles_api.go`:

- `SSWANProfile` and `MobileProfileParams` gain a `MacOSSignedProfileBase64` field. The Android-profile handler builds a complete iOS-style `.mobileconfig` via `generateIOSMobileConfig` (same template, the Apple IKE stack honours it identically on iOS and macOS), signs it with `signMobileConfig`, base64-encodes, and stamps it onto `params` so `generateAndroidSSWANProfile` carries it through to the wire JSON.
- A new helper `buildSignedMacOSMobileConfig` wraps the generate-then-sign sequence and returns an error when signing actually failed (cert missing, openssl smime broken). Callers treat that as "no embed, fall through to client-side generation" — we never ship an unsigned profile under the `macos_signed_profile` field.
- The Android handler also pre-fills `params.DomainSuffixes` / `params.DoTServerName` so the embedded macOS profile carries the same DoT and SupplementalMatchDomains payloads the iOS one does.

**Client expectations:**

The `macos_signed_profile` field is `omitempty` on the JSON side and unknown to clients older than v0.9.14.50; non-macOS clients ignore it. There's no compatibility risk for existing Android or older-Mac users — the worst case is the new field being downloaded and ignored.

---

## v0.8.1.178 (2026-05-04)

### `.sswan` carries `mtu` for overlay clients

Privycs VPN clients (Android since v0.9.14.46, desktop-Mac-Pro since v0.9.14.49) now consume an `mtu` field from the `.sswan` profile. With the field absent the client's IKE stack falls back to its own auto-detection — workable on most networks but brittle on overlay routes where IPSec frames ride on top of WireGuard exit tunnels. Two encapsulations on a 1500-MTU underlay leave no headroom for IKE/ESP header overhead and packets fragment at the WireGuard hop.

`cmd/gateway/ipsec_mobile_profiles.go` and `cmd/gateway/ipsec_mobile_profiles_api.go`:

- `SSWANProfile` gains an `MTU int` field (`json: mtu, omitempty`). `MobileProfileParams.MTU` plumbs the value through `buildMobileProfileParams` into the JSON renderer.
- `HandleDownloadIPSecAndroidProfile` sets `params.MTU = 1320` when `data.InterfaceRole == "overlay_clients"`. Non-overlay servers (server, site-to-site) leave MTU at zero so the client falls back to auto-detection — correct for a single-encapsulation path.
- iOS `.mobileconfig` and Windows PowerShell templates are not affected: iOS already uses a hard-coded 1320 in the overlay branch of `iosMobileConfigTemplate`; Windows IKEv2 picks MTU at adapter creation time and doesn't read this field.

---

## v0.8.1.176 (2026-05-04)

### Android IPSec PPK End-to-End

Brings the IPSec post-quantum (RFC 8784 PPK) defence introduced in
v0.8.1.173 to the Privycs Android client over the `.sswan` profile
download path.

When an IPSec interface is flagged PQ-Safe, the gateway now emits
`ppk_id` and `ppk_psk` fields inside the `local` block of the
Android profile. The Android client reads both fields and calls the
strongSwan-vendor `setPPKId()` / `setPPKPsk()` setters, which carry
the material through `libcharon` into the IKE_AUTH key derivation.
Older clients silently ignore the new fields thanks to JSON
unknown-field tolerance, so existing installs are unaffected.

The cross-client compatibility matrix (Admin Guide → Security &
Compliance → PQ Safety) has been updated: Android IPSec PPK moves
from "Verify" to "PQ-Safe" with a footnote that the remaining
acceptance step is a live `swanctl --list-sas \| grep ppk=`
confirmation on a real device.

iOS `.mobileconfig` and Windows profile paths are deliberately not
touched: Apple's NEVPN and Microsoft's IKEv2 stack do not implement
RFC 8784, so emitting PPK material there would not change anything
on the wire.

---

## v0.8.1.175 (2026-05-04)

### IPSec Wizard Agent Display + PQ-Safe in Wizard and Expert Mode

The IPSec setup wizard's Step 1 agent dropdown rendered each row
as just the green status dot with no name — the wizard read the
agent name from \`agent.agent_id\` but the agents API returns
\`{id, ...}\` without that field, so the label resolved to empty.
Looked like three unselectable green dots, blocked progress past
Step 1. Fixed by reading both \`agent_id\` and \`id\` with a
fallback in all three places the agent name is displayed.

The PQ-Safe (RFC 8784 PPK) toggle introduced in v0.8.1.173 only
landed on the standalone IPSec creation page, not on the wizard
or expert mode reached through the unified Add Interface flow.
Both modals now expose the toggle:

- **Wizard**: PQ-Safe block on Step 1, right below IKE Version.
- **Expert Mode**: PQ-Safe block on Tab 4 (Security & Options),
  below the existing MOBIKE and Autostart toggles.

Both default to off, ship the same strongSwan-only compatibility
warning, and POST \`pq_safe\` in the create-interface payload
(the gateway already handles the field since v0.8.1.173).

---

## v0.8.1.174 (2026-05-04)

### Unified Exit Point Edit Buttons

Clicking the edit button on either a WireGuard or OpenVPN row in
the unified exit-point view failed silently. Both branches
assumed the row's `id` was either a prefixed string
(`peer-1452804`) or a number, but the unified API returns it as a
bare numeric string (`"1452804"`), so the ID extraction returned
nothing and the modals never opened. The OpenVPN branch had a
second issue: it required a `provider_id` field on the row that
the unified API does not expose.

Fixed by introducing a single ID-extraction helper that handles
all three input shapes (geo-graph prefixed string, numeric
`original_id`, bare numeric string from the unified list). The
OpenVPN flow now resolves the provider linkage server-side via
`getExit(id)` instead of expecting it on the click event.

WireGuard and OpenVPN exit-point edit modals now open correctly
from the unified view.

---

## v0.8.1.173 (2026-05-04)

### Post-Quantum Safe IPSec (Opt-In)

Adds a PQ-Safe toggle to IPSec interface creation. When enabled, the
gateway generates a 256-bit RFC 8784 Postquantum Preshared Key on
interface create and pushes it to the agent at start time.
strongSwan mixes the PPK into the IKE_AUTH key derivation alongside
the classical elliptic-curve or modular Diffie-Hellman agreement, so
the tunnel stays confidential against future quantum attacks as long
as either input remains unbroken — the same defence-in-depth pattern
WireGuard uses by default via Noise IKpsk2.

**How to enable**: VPN > IPSec > Interfaces > Create Interface, walk
through the wizard normally, tick PQ-Safe on Step 4 (Advanced).

**Compatibility**: Requires strongSwan >= 5.9.6 on both ends. iOS
native VPN and Windows IKEv2 do not support PPK and would fail to
connect to a PQ-Safe interface, so the toggle defaults to off. Use
it for strongSwan-to-strongSwan deployments (Privycs gateway to
Privycs agent, site-to-site between two strongSwan hosts).

**Storage**: The PPK identifier is public and stored in plaintext.
The 256-bit secret is encrypted with the gateway master key
(AES-256-GCM, the same scheme used for WireGuard private keys),
decrypted server-side only at swanctl push time, and never
persisted in cleartext on the agent.

### Post-Quantum Status Documented Per Protocol

The protocol guides now answer the same question consistently with
explicit Harvest-Now-Decrypt-Later sections:

- **WireGuard**: PQ-Safe by default since v0.8.1.159 — every peer
  ships with a 256-bit PSK that the IKpsk2 handshake mixes into
  session-key derivation.
- **IPSec**: PQ-Safe opt-in per interface via the new toggle.
- **OpenVPN**: Currently classical-only. A PQ-Safe path
  (tls-crypt-v2 with rotation, then OpenSSL OQS-provider hybrid PQ
  KEM in TLS) is on the roadmap as a separate release.

---

## v0.8.1.172 (2026-05-04)

### Audit Log User Column Layout

The audit log table grew past its column header when an event row
carried a long email address, pushing the layout sideways. The User
cell is now hard-capped at a fixed width and shows a smart
abbreviation in the form `localpart...@domain` for emails (the
domain stays intact, only the local part is shortened). Non-email
identifiers fall back to a length cap with a trailing ellipsis. The
full original value is preserved in a hover tooltip on the cell so
nothing is lost.

### Per-Peer Lookup Endpoint

Editing a single exit point in the unified VPN view used to fetch
the entire peer list to find one row. The gateway now exposes a
`GET /api/v1/peers/{id}` endpoint that returns one peer with the
same field shape as the list endpoint, and the unified view uses it
to skip the O(N) scan on every edit click. No behaviour change for
end users; the saving is a single round-trip per edit.

### Unified View IPSec Edit Hand-Off

The IPSec branch of the unified exit-point click handler used to
log a console warning and do nothing. It now navigates to the IPSec
clients page with a deep-link query parameter that scrolls the
matching row into view and rings it for four seconds so the user
can confirm which connection they landed on. Mirrors the
established WireGuard interface deep-link pattern. IPSec connections
keep their own dedicated page because the field shape, API surface
and life-cycle differ enough that a unified edit modal would be a
copy that drifts.

### Status Pill in Shared Peer Edit Modal

Restored the quick-glance pill the previous minimal unified modal
exposed at the top of the dialog: a single row showing
Connected/Disconnected with a country flag chip on the right when
the peer's geolocation is known. Renders only when those fields are
populated, so editors opened from contexts that don't compute the
country show no empty chip.

---

## v0.8.1.171 (2026-05-04)

### Unified Exit-Point Edit Dialog Uses the Shared Modal

The exit-point edit dialog under the unified VPN view was a
stripped-down inline copy of the protocol-specific peer edit
dialog. The two surfaces drifted: the unified row showed a DNS
badge based on the dns_only flag, but the unified edit dialog
never copied that flag into its form, so the toggle was always off
when the dialog opened. Saving from the unified dialog would then
silently flip the flag back to false on the next save.

The unified view now opens the same WireGuard peer edit modal as
the protocol-specific page, fetching the full peer record so the
shared modal sees every field it needs (peer type, user assignment,
allowed IPs, peer/server networks, persistent keepalive, interface
role, dns_only, and the rest). Both surfaces now stay in lockstep
with the row badge and expose a dedicated DNS Only toggle. Net
code shrink because the inline duplicate is gone.

---

## v0.8.1.170 (2026-05-03)

### Nested Modal Close Cascade Fixed Across All Affected Modals

A long-running issue where a nested action modal (allowed-IPs
generator on WireGuard peer modals, push-routes calculator on
OpenVPN client modals) would close the parent dialog when the user
clicked Apply or Cancel inside the child has been resolved
structurally. The bug was that the nested modal was rendered as a
sibling of the parent dialog rather than a child of its panel, so
the parent's outside-click detection saw clicks inside the child as
"outside" and dismissed both. The fix is moving the nested modal
inside its parent's dialog panel so the DOM containment check
returns the right answer.

The structural fix has now been applied across all seven affected
parents -- WireGuard peer add (Simple, Extended, Add-from-Template,
Simple-Template), OpenVPN client add (Extended, Template) and the
peer/client edit dialogs. Earlier patches in the v0.8.1.162 through
v0.8.1.165 range tried defensive workarounds (event modifiers,
document-level capture-phase listeners, Teleport wrappers) that
never reached the root cause; those defensive paths have been
removed.

### WireGuard Peer Private Key No Longer Silently Dropped

Peers created through the Add-from-Template flow on the unified
view received an empty private key in the database, which broke
config download and config display ("Private Key Not Stored"
message). The frontend was sending the field under the wrong key
name -- the backend expects `private_key` (plaintext, encrypted on
the server before storage) and the frontend was sending it under
`private_key_encrypted`. Go's JSON decoder silently drops unknown
fields, so the request looked successful but the column stayed
empty. Three peer-create modals were affected; all are now using
the correct field name. Existing peers created during the broken
window can be repaired via the Import Private Key flow or recreated.

### Gateway CPU Display Race Window Cached

Concurrent metric collectors could each take a fresh `/proc/stat`
sample within milliseconds of each other and end up dividing busy
ticks by a tiny delta window, producing inflated CPU percentages on
the dashboard even when the actual system load was moderate. The
gateway now serves a cached CPU percentage to any caller that asks
within one second of the last sample, eliminating the race window.
Note that on a genuinely overloaded gateway VM the percentage will
still be high; the cache only fixes the artificial inflation, not
real load.

---

## v0.8.1.161 (2026-05-03)

### IPSec Connection Delete and OpenVPN Template Stability

Several issues with IPSec connection deletion in the unified view
have been resolved. The unified delete handler missed a case branch
for the `ipsec` protocol, the agent's terminate-connection routine
treated "no matching SAs" responses from swanctl as fatal errors
when they actually mean the SA is already gone, and the frontend
used a native `confirm()` dialog that didn't match the rest of the
app. All three are fixed: protocol routing in the unified delete,
soft-success handling on already-terminated SAs, and a themed
confirmation dialog.

The Add-from-Template flow for OpenVPN clients now correctly
populates routing fields, save toasts no longer fire twice, and
nested action modals (push-routes calculator) close cleanly without
dismissing the parent.

---

## v0.8.1.159 (2026-04-23)

### Post-Quantum Safe WireGuard Peers by Default

WireGuard peer creation now defaults to generating a 256-bit preshared
key (PSK) that protects every tunnel against Harvest-Now-Decrypt-Later
attacks by future quantum computers. The PSK is mixed into the Noise
IKpsk2 handshake alongside the existing Curve25519 exchange, so the
session stays confidential as long as either input remains unbroken --
a property that is not affected by Shor's algorithm on the classical
elliptic-curve side.

All three peer-create modals now display a prominent PQ-Safe panel:

- Simple and Extended modals carry an explicit on/off toggle with a
  clear visual distinction between the protected state (green shield,
  success styling) and the unprotected state (amber warning, rationale
  text). The toggle defaults to on and auto-generates a fresh PSK when
  the modal opens.
- The Template-based creation modal shows a compact PQ-Safe status
  indicator. For regular peers it confirms that the backend will
  auto-generate a PSK; for VPN provider imports it verifies the
  imported config contains a PresharedKey and offers a one-click
  generate button when a provider config omits one.

The PSK generation call is issued in the background as soon as the
modal opens, so the field populates within roughly twenty-five
milliseconds regardless of how slow other initialisation work
(template loading, next-available-IP suggestion) happens to be.

The change is pure UX: the underlying cryptographic mechanism has
been in place for some time and every peer created via the direct
API path has already been receiving a PSK. The modals were the last
remaining route that let administrators create a peer without one.

---

## v0.8.1.157 (2026-04-22)

### SSH Bouncer Chain Posture Check

Adds a dedicated posture check that confirms the full CrowdSec SSH
protection chain is active on each agent. The check returns compliant
only when all three required components are in place at once:

- The CrowdSec firewall bouncer service is running, so banned source
  addresses are actually dropped at the iptables layer.
- The sshd collection is installed, so SSH-specific scenarios are
  available to the detection engine.
- The sshd-logs parser is enabled, so journal entries from the SSH
  daemon are actually being fed into that engine.

A host that has CrowdSec running but is missing either of the sshd
pieces looks healthy from a basic service check, while in fact no
SSH attacks would ever be detected. This new check surfaces that
gap explicitly.

The check is file-stat based and does not invoke cscli, so it is
fast and does not require sudo. It is disabled by default;
administrators opt in by adding a rule referencing it to their
existing posture policies.

---

## v0.8.1.156 (2026-04-22)

### Ten Additional Device Posture Criteria

The compliance catalogue in the Device Posture section grows from
thirteen to twenty-three check types. The new criteria cover patch
compliance, hardening and operational health -- areas that were only
implicitly measured until now:

- **Pending security updates** (count of available security-tagged
  package updates)
- **Reboot required** (whether a pending kernel or core-component
  update needs a restart)
- **Days since last package index refresh** (how recently the host
  has seen the upstream catalogue)
- **Mandatory access control mode** (SELinux / AppArmor enforcing,
  permissive, disabled, or not installed)
- **Audit daemon active** (auditd, required by several compliance
  frameworks for forensic trail)
- **Time synchronisation state** (NTP-synced, vital for log
  correlation and certificate validation)
- **Free disk space on /** (percent, to catch hosts close to log or
  metrics collection failure)
- **IP forwarding enabled** (required for the Privycs routing role)
- **SSH root login disabled** (resolved through sshd's effective
  configuration, not file grep)
- **Active CrowdSec decisions count** (how many blocks are currently
  in place on the host)

All probes run under the same per-call timeout and tri-state
discipline introduced in the previous release, and they ship with
first-class support for Debian / Ubuntu, RHEL-family, SUSE and Alpine
agents. Probes that are not applicable to a host (package manager
mismatch, tool not installed) report as "not supported" and the
corresponding rules are skipped rather than counted as violations.

None of the new checks are active by default. Administrators opt in
by adding rules that reference them to their existing posture
policies.

---

## v0.8.1.155 (2026-04-22)

### Device Posture Robustness

Hardens the device posture pipeline so transient load on busy hosts --
Proxmox nodes in particular -- no longer produces false non-compliance
reports.

Previously the agent ran each system probe (systemctl, iptables, lsblk,
...) without a per-call timeout. On a busy host these calls can take
several seconds to return, and any exec error collapsed into a
"service inactive" reading. A single slow collection was then enough
to flip compliance status and trigger enforcement actions.

This release reworks collection and evaluation end to end:

- Every probe now runs under its own context timeout and in parallel,
  so the total collection time is bounded by the slowest single probe
  rather than the sum of all probes.
- Probes distinguish between "authoritatively false" (service inactive,
  binary missing) and "could not determine" (timeout, exec failure).
  Only the former counts against a policy; the latter is reported as
  a gap, not a violation.
- When the 1-minute load average on the host is high, probe timeouts
  are automatically widened so slow but healthy systems can still
  respond.
- When more than half of a report's probes error out, the report is
  flagged as degraded. The gateway records the degraded state but
  does not flip compliance status or trigger enforcement based on it.
- Compliance status now only transitions from compliant to
  non-compliant after several consecutive non-compliant reports,
  suppressing short-lived flaps. Recovery in the other direction is
  immediate.
- A grace period around agent reconnects and a cooldown between
  enforcement actions further prevent noisy re-enforcement loops.

The result is that the compliance dashboard and notifications now
reflect sustained posture issues only, not momentary collection
problems. Detection of real, ongoing non-compliance is delayed by at
most a few collection cycles in exchange for dramatically fewer
false alarms.

No schema changes visible to clients. No API surface changes.

---

## v0.8.1.153 (2026-04-22)

### Design-Token Cleanup Across the Frontend

A broad presentation-layer refactor that moves the interface onto a
single, consistent colour-token system. Previously many screens used
raw colour values scattered directly across components, which meant
the dark-mode polish, brand consistency, and overall visual uniformity
drifted over time as features were added.

The cleanup introduces four families of semantic tokens and migrates
every affected screen to use them:

- **Protocol identity** (WireGuard, OpenVPN, IPSec, generic) now comes
  from named brand tokens. Pages that display multiple protocols side
  by side -- connections, exit points, overlay providers, interfaces,
  certificates -- present each protocol with the same identity colour
  everywhere it appears.
- **Status colours** (success, warning, error, info) are now the only
  source for health indicators, progress bars, toggle states, and
  alert badges.
- **Surface and border tokens** now carry full dark-mode values, so
  cards, tiles, modals and toggle backgrounds adapt consistently when
  you switch theme, instead of relying on per-component overrides.
- **Modal backdrops** now use a single overlay token driven by the
  active UI theme. This also fixes a pre-existing issue in a few
  account settings dialogs that previously opened without any
  dimming layer at all.

No functional changes. No API, data, or backend modifications. This
is pure presentation work aimed at making future UI contributions
consistent by default, and the build now blocks any new code that
reintroduces raw colour values into the frontend.

---

## v0.8.1.152 (2026-04-22)

### Dashboard Updates Card Status Colour

The Updates tile on the main dashboard now reflects whether any updates
are actually pending. Previously the icon used a fixed warning colour
regardless of state, which suggested that action was required even on
systems that were fully up to date.

The tile icon is now green when there are no outstanding system
packages, no stale security rulesets, and no agents running an older
binary version. It turns amber as soon as any of those conditions
become true on any connected system. The per-system rows, totals, and
status dots are unchanged.

No data-plane or backend changes. Presentation only.

---

## v0.8.1.150 (2026-04-22)

### iPhone Tap-Event Regression Fix

Fixes a regression introduced in v0.8.1.148 where tapping cards and
buttons on several pages (most visibly the Dashboard and VPN overview
Quick Action cards) stopped responding on iPhone, while the same
elements continued to work on iPad and on desktop.

The cause was a body-scroll lock added alongside the new mobile
sidebar drawer: it applied an overflow-hidden state to the document
body while the drawer was open, which triggered a known iOS Safari
behaviour where tap events on nested elements inside scrollable
containers stop registering. iPad in landscape was unaffected
because its wider viewport does not engage the mobile drawer code
path at all. Removing the body-scroll lock restores tap behaviour
without affecting the drawer itself -- the drawer continues to auto-
close on navigation and on the Escape key as introduced in v0.8.1.148.

No other changes. No functional or data-plane changes.

---

## v0.8.1.148 (2026-04-22)

### Mobile and Dark-Mode UI Polish

A small round of interface refinements based on a frontend-wide review.
No functional changes to the platform -- these are presentation-layer
improvements aimed at usability on phones and accessibility in dark
mode.

- The primary navigation sidebar now closes automatically on mobile
  after you tap a destination, instead of staying open and covering
  most of the page. The drawer also closes on the Escape key and
  locks page scroll while it is open.
- The Sites overview quick-stats grid now collapses to two columns on
  phones so the IPv4 / IPv6 / FQDN values have room to render without
  clipping.
- The search input on the Exit Points view now expands to fill the
  row on narrow screens instead of sitting at a fixed width.
- The WireGuard brand red used in the Exit Points and Dashboard
  overview tiles now lightens slightly in dark mode so the logo meets
  the WCAG 2.1 AA contrast minimum against dark backgrounds.
- The inline WireGuard and OpenVPN logos on the Dashboard and Exit
  Points views now use the same shared logo component as the rest of
  the app, eliminating a handful of slightly off-brand copies.

---

## v0.8.1.146 (2026-04-22)

### Domain-Routing UI Improvements

The exit point selector in Connectivity / Domain Routing now shows every
configured exit with a small status dot indicating whether it is
currently connected. Previously the dropdown filtered out exits that
were disconnected or configured as DNS-only, which caused the routing
rules table to display an unresolved "exit #NNNN" fallback label for
any existing group that referenced one of those exits. Both the
dropdown and the routing-rules table now resolve the exit by name and
render a green dot for connected, red for disconnected.

Protocol icons in the routing-rules table are now the official brand
marks used elsewhere in the platform (WireGuard red, OpenVPN orange)
for visual consistency across the app.

### Faster Feedback on Routing-Rule Tests

Clicking the test button on a routing group now immediately shows the
full list of checks it will run, rather than a generic "Initializing"
placeholder. The check list is populated locally from the group's
rules and is updated with live results as each check completes. A
first-time test against a group whose upstream resolvers are slow
still takes as long as it did before, but the user now sees the plan
and live progress instead of an empty dialog.

### Internal

No changes to the data plane or the platform's routing behaviour —
these are presentation-layer and observability improvements only.

---

## v0.8.1.143 (2026-04-21)

### Overlay-Client Routing Cleanup Worker

Added a periodic background worker that keeps the kernel-level routing
state on each VPN server in sync with the platform's own view of which
clients should have routing active. Artefacts belonging to clients that
have been disconnected for more than 10 minutes, or whose records have
been removed from the platform, are now cleaned up automatically every
5 minutes. IPSec connections retain their existing protocol-level
grace-period teardown and are not affected by the new worker.

No customer-facing behaviour changes. A client that reconnects after
its routing state was cleaned up has its routing rebuilt automatically
by the normal connect handler.

Operations reference: `docs/OVERLAY_CLEANUP_WORKER.md`. A full-disable
kill switch is available via the `PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED`
environment variable.

---

## v0.8.1.142 (2026-04-21)

### Request-ID Header for Incident Debugging

Every HTTP response from the gateway now carries an `X-Request-ID` header
containing a short unique identifier. If the caller or an upstream proxy
supplies an `X-Request-ID` on the request, that value is honoured and
echoed back unchanged; otherwise the gateway generates a fresh one. The
same identifier is carried in the request's server-side context so
downstream handlers can include it in structured log output.

**Operational benefit:** A single identifier lets an operator grep log
entries that belong to one request, even across goroutine and handler
boundaries. Previously this correlation had to be reconstructed from
timestamps plus remote address, which is unreliable under concurrent
load or with client-side connection reuse.

No API-response shape or behaviour changes. Clients that do not care
about the header can continue to ignore it.

---

## v0.8.1.141 (2026-04-21)

### Production-Readiness Hardening — Observation Phase

Added internal telemetry markers on three administrative code paths so that
the platform can gather production data before the next round of hardening.
This release is intentionally behaviour-preserving — no API responses,
command results or HTTP status codes change. The instrumentation simply
records when tighter validation rules, planned for a future release, would
have refused a request that is currently accepted.

Operators see the new log entries prefixed with `WOULD-REJECT` and
`WOULD-500` in the gateway log. The log format is designed to be trivially
filterable by existing log-aggregation tooling. If a counter remains low
during the observation window the corresponding rule can be enabled in the
next release; if it is unexpectedly high, the source is investigated before
any enforcement change ships.

No customer-facing features change. Existing integrations continue to work
without modification.

---

## v0.8.1.140 (2026-04-21)

### Production-Readiness Hardening — Iteration 2 (Low-Risk with Preconditions)

Two further findings from the production-readiness audit are addressed in this release, plus a partial restoration of the test-suite build. Each code change is guarded by either a measured precondition or a hardcoded-literal-only call-site review, so no happy-path workflow changes behaviour.

### Gateway: Database Connection Pool Raised to 50 with Environment Override

Previous `MaxOpenConns` default of 25 was too conservative for the target load profile. The original review recommended raising to 100, but that value was rejected after a field check confirmed the Postgres default `max_connections` ceiling of 100 — a Gateway pool of 100 would have starved `pg_cron`, admin sessions, and backup jobs. A doubling to 50 was selected instead, which against the measured ceiling reserves roughly 40% headroom for non-Gateway clients at peak Gateway saturation. Deployments that have tuned Postgres to 200+ and deployed PgBouncer can raise the Gateway pool further by setting `PRIVYCS_DB_MAX_OPEN_CONNS` in the environment — no code or config-file change needed. The new helper `resolveMaxOpenConns()` reads the environment variable, validates it parses as a positive integer, falls back to the default on unset or malformed input, and logs a warning in the malformed case. Both `GetDefaultDatabaseConfig` and the YAML-loaded `extractDatabaseConfig` now route through the same helper. Post-restart `pg_stat_activity` shows 8 Gateway connections, well under the new cap. Affects `cmd/gateway/connection_pool_manager.go` and `cmd/gateway/gateway_core_utils.go`.

### Gateway: assertValidIdentifier Converted to Recoverable Error Return

The SQL-identifier safety helper previously panicked the entire Gateway process whenever its regex check failed. Current call sites pass only hardcoded string literals from in-tree slices, so the panic has never actually been triggered in production — the review flagged it as a latent hazard, not a live bug. The new `checkValidIdentifier` returns an error instead, and six call sites across `cmd/gateway/maintenance_helpers.go` and `cmd/gateway/interface_migration_service.go` were updated to log the error and fall through to a graceful degraded state (critical-tier status, empty time range, skipped column, default port — whichever is appropriate for the call site) rather than crash the process. The underlying regex is unchanged; this is purely a refactor of the failure mode.

### Test Suite: Context.Context Argument Restoration (Partial)

A broader pattern was discovered during the new-test drafting for P2-1: four existing test files across the Gateway package had call sites with stale method signatures dating from an earlier context.Context migration. The updated signatures landed in production code some time ago, but the tests were never updated, leaving `go vet` unable to complete a clean pass on the Gateway package and `go test` unable to build the test binary at all. CLAUDE.md's "Common Gotchas" section has referenced this as a known issue for months. Four files restored in this release: `dashboard_service_test.go`, `smtp_config_test.go`, `template_engine_test.go`, and `user_management_service_mutations_test.go`. Additional test files still have stale signatures; those will be addressed in a dedicated test-maintenance sprint. No test logic was changed in any of the four restored files — only the missing `context.Background()` first arguments and matching imports were added.

### Verification

`make gateway` build #2167 clean. Stack stopped and restarted with the new binary in Iteration-2 sequence. Post-restart the Gateway reports version 0.8.1.139 running (next release bump in this tag brings it to 0.8.1.140), 8 Postgres connections in use under the new pool ceiling, normal peer-traffic-metrics flow, and no panics or `invalid SQL identifier` log entries in the `checkTierStatus` / `getTableTimeRange` / migration paths. The four patched test files pass through the pre-commit hook cleanly; the full `go test ./cmd/gateway/...` remains blocked by the additional stale test files and will clear after the test-maintenance sprint completes.

### Rollout Position

Completion of Iteration 2 of the five-iteration rollout plan in `docs/Production_ready.md` Appendix A. Iterations 3 (observation-phase fixes for P0-1, P1-2, P1-5) and 4 (coordinated P0-2 legacy-token migration per ADR-007) remain ahead. A short test-maintenance sprint will be interleaved before Iteration 3 so that every further behavioural change can be guarded by a passing test suite.

---

## v0.8.1.139 (2026-04-21)

### Production-Readiness Hardening — Iteration 1 (Zero-Risk Pack)

Three targeted fixes against findings from the recent production-readiness audit, plus accompanying documentation that lays out the rollout plan for the remaining findings. Each change in this release is scoped strictly to failure paths or internal consistency — no observable change for any workflow that already succeeds today. The primary constraint driving the release shape is: no change may break existing features or functionality.

### Gateway: Fatal Exit on Startup Configuration Failure

Previously a failure in `LoadConfig()` or `NewGateway()` was only logged, after which execution continued and dereferenced a nil pointer on the next line — producing a misleading runtime panic stack trace that pointed at the follow-up line rather than the real cause. A duplicated log statement in the `createGateway` helper confirmed the area had not seen close review. Both functions now fail fast with a single clear message and `os.Exit(1)`. The happy path is untouched bit-for-bit; operators whose deployments currently start successfully see no change, operators who hit a misconfigured startup see a clean fatal exit instead of a confusing panic trace. Affects `cmd/gateway/main.go`.

### Gateway: Data-Race Fix on Connected-Agent Map Read

`HandleConnectGetGateways` read the shared `g.agents` map from an HTTP handler goroutine without holding `g.agentsMutex`, while the WebSocket connect and disconnect handlers write to that same map from other goroutines under the mutex. Under concurrent load Go's runtime would detect the violation and crash the process with `fatal error: concurrent map read and map write` with no recovery path. The handler now builds a lightweight snapshot of currently-connected agent IDs once under `RLock` before iterating the database rows, and consults the local snapshot inside the loop. Response shape unchanged, locking cost negligible, matches the established pattern in `agent_manager.go`. Affects `cmd/gateway/connect_enrollment_v2_api.go`.

### Gateway: Subnet-Validation Refactor Reduces Connection-Pool Pressure

`validateSubnetAvailable` previously stacked three `defer rows.Close()` calls inside three nested scopes of the same function, meaning all three `*sql.Rows` handles and their three database connections stayed checked out of the pool until the outer function returned. Each per-protocol overlap check (WireGuard, OpenVPN, IPSec) is now a separate method whose defer fires at method-return, so only one rows handle is live at a time. Queries, comparison logic, error messages, short-circuit behaviour and iteration order are identical; the observable change is purely a lower connection-pool footprint under concurrent validation load. Affects `cmd/gateway/subnet_validation.go`.

### Documentation: Zero-Break Rollout Plan and Legacy-Token Retirement Record

`docs/Production_ready.md` gained an Appendix A that replaces the earlier simple sprint table with a risk-grouped five-iteration rollout plan. The no-break constraint is encoded into the plan via a log-first deploy pattern: every tightening change is deployed first as a `WOULD-REJECT` or `WOULD-500` warning that logs but does not alter behaviour, and only flips to enforcement after production telemetry confirms that no legitimate integration is affected. The plan spans ten calendar weeks but only about three weeks of active engineering time; the remainder is observation windows.

A new Architecture Decision Record `docs/adr/ADR-007-retire-legacy-agent-tokens.md` documents the structured disposition of one finding that cannot be fixed in a single commit: the gateway's legacy `agent-token-` prefix authentication path. The ADR lays out a four-phase migration — inventory, agent dual-mode release with automatic re-enrollment over two to four weeks, gateway `WOULD-REJECT` logging phase, and a scheduled maintenance-window cut-over that finally removes the legacy branch. The agent's hardcoded TLS-skip flag will become config-driven with a default of `false` as part of the same migration. The ADR index `docs/adr/README.md` was updated to list the new record.

### Verification

`make gateway` build #2164 passes with no new vet warnings. Each fix was verified to be atomic, self-contained, and individually revertible — commit hashes in the release history make selective rollback trivial should any regression appear in staging or production.

---

## v0.8.1.137 (2026-04-20)

### IPv6 Bypass Networks Extended to OpenVPN and IPSec Shielded Clients

Follow-up to v0.8.1.136, which fixed IPv6 bypass networks for WireGuard shielded clients. The same defect class was present on two more protocols: OpenVPN shielded clients (which flow through the unified overlay-client command) and strongSwan IPSec connections (which have a dedicated bypass command). Both handlers accepted an IPv6 source address key, but the gateway never populated it, so every IPv6 bypass network was silently dropped by the agent's family-mismatch guard in addBypassNetworkRule. This release closes both remaining paths and makes the v6 bypass feature uniform across all three VPN protocols.

### OpenVPN Shielded Clients

`cmd/gateway/websocket_openvpn_client_connected_handler.go` now fetches `c.assigned_ip_ipv6` alongside the existing interface, client and routing metadata when an OpenVPN client connects on a shielded interface. When the gateway subsequently fires the `update_overlay_client_bypass_networks` command, the stripped v6 address (CIDR suffix removed, caller expects a bare IP) is passed as `client_ipv6`. The agent-side handler `updateOverlayClientBypassNetworksCommand` already understood this field (it was added in v0.8.1.136 for WireGuard), so no agent change was required for OpenVPN — only the missing gateway wiring.

### IPSec Connections

Three independent edits, mirroring the v0.8.1.136 WireGuard fix end-to-end:

- **Agent (cmd/agent/ipsec_overlay_client_routing.go):** `updateIPSecBypassNetworksCommand` now reads `client_virtual_ip_ipv6` from the command args. The network loop dispatches per family — IPv6 networks use the v6 VIP as the ip rule source, IPv4 networks use the v4 VIP. If no v6 VIP was supplied (dual-stack not configured on the connection), v6 networks are logged and skipped rather than silently family-mismatched. `removeBypassRulesForClient` is now also called for the v6 address so stale rules are cleaned up on re-sync.

- **Gateway (cmd/gateway/ipsec_overlay_client_routing_api.go):** Two DB queries (`HandleAssignIPSecConnectionRouting` and `syncIPSecBypassNetworksToAgent`) were extended to select `virtual_ip_ipv6` alongside the existing `virtual_ip` column. The `sendIPSecBypassNetworksToAgent` function gained a `clientIPv6` parameter and emits `client_virtual_ip_ipv6` in the outbound command. The helper strips the CIDR suffix so the address arrives in the same bare-IP form the agent expects for the v4 counterpart.

- **Gateway call sites (cmd/gateway/websocket_ipsec_client_connected_handler.go + cmd/gateway/overlay_client_routing_api.go):** Four existing call sites were updated to pass the client's v6 VIP. The three call sites inside `setupIPSecRoutingViaWireGuardExit`, `setupIPSecRoutingViaIPSecExit` and `setupIPSecRoutingViaOpenVPNExit` already had `clientVirtualIPv6` available as a function parameter — they now forward it through to the bypass sender. The IPSec branch of `triggerClientBypassNetworkUpdate` was extended with a new column scan on `ipsec_connections.virtual_ip_ipv6` and passes the stripped result through.

### Unified Behavior Across All Three Protocols

After this release the bypass-network semantics are identical for WireGuard, OpenVPN and IPSec shielded clients:

1. Gateway reads both v4 and v6 client addresses from the database when a shielded client connects or when bypass-network configuration is updated in the frontend.
2. Gateway sends the update command to the agent with both addresses in protocol-appropriate fields (`peer_allowed_ip` plus allowed_ips-derived v6 for WireGuard, `client_ip` + `client_ipv6` for OpenVPN, `client_virtual_ip` + `client_virtual_ip_ipv6` for IPSec).
3. Agent extracts both families from the command, walks the configured networks, and installs each ip rule with the matching-family source. IPv4 networks continue to use the v4 source (unchanged behaviour), IPv6 networks now correctly use the v6 source.
4. `addBypassNetworkRule` calls `ensureBypassRouteIPv6` (added in v0.8.1.136) which installs a destination-specific route in table 50 via the server's dynamically resolved IPv6 default gateway.

### Verification and Rollout

The v0.8.1.136 WireGuard fix was already verified end-to-end in production with a live shielded peer: kernel route-lookup before the fix resolved to the overlay exit table; after the fix the same lookup resolved to table 50 via eth0, MASQUERADE counters on POSTROUTING incremented, and ICMPv6 echo reached the target. The OpenVPN and IPSec extensions in this release use identical code paths and are activated automatically on the next client reconnect — no database backfill, no manual intervention needed. IPv4 bypass continues to work unchanged.

### Reverted: Client-Side Bypass Comments in .ovpn

A parallel approach that embedded `# PRIVYCS-BYPASS: <cidr>` comments into generated OpenVPN client configs (meant to be parsed by downloader-side Privycs apps so they could install local LAN-bypass routes) was explored in an earlier local change. It has been reverted in this release because the server-side fix obsoletes it: the gateway now routes bypass destinations via its own public interface with proper MASQUERADE, which works transparently for every client type including mobile native VPN apps that can't parse custom comment directives.

---

## v0.8.1.136 (2026-04-20)

### IPv6 Bypass Networks for Shielded Overlay Clients

Bypass networks (split-tunnel destinations that skip the overlay exit and go directly via the server's eth0) were only honoured for IPv4 on shielded WireGuard and OpenVPN clients. IPv6 destinations configured as bypass via the frontend silently went through the overlay exit instead of the server's public IPv6, which either produced a timeout (overlay exit without native IPv6 connectivity) or routed from a third-party egress IP that did not match the destination's access list. Three independent defects had to be fixed to close the path end-to-end:

- **Gateway sent only the IPv4 peer address in the bypass command.** `cmd/gateway/overlay_client_routing_api.go` resolved the peer's interface IP via `COALESCE(cp.wg_interface_ip, cp.allowed_ips)`, which preferred the single-family `wg_interface_ip` column (populated with the v4 address on shielded peers) and therefore never included the v6 VIP when both families were available. The query was split into two columns: `wg_interface_ip` is still used for the single-IP routing-setup command to preserve existing v4 behaviour, and the full `allowed_ips` string (carrying both v4 and v6 host addresses) is now passed separately to the bypass command. A new local `bypassPeerAllowedIP` fallback keeps the legacy behaviour when `allowed_ips` is NULL.
- **Agent dropped every IPv6 bypass network.** `updatePeerBypassNetworksCommand` in `cmd/agent/websocket_agent_overlay_client_routing.go` extracted only the first IPv4 address from `peer_allowed_ip` via `extractClientIP`. Every configured v6 bypass network was then fed to `addBypassNetworkRule` with an IPv4 source; the function's `isNetworkIPv6 != isClientIPv6` guard is correct (an ip rule cannot mix families) and silently returned, so the v6 rule never materialised. Added a second extractor `extractClientIPv6` that walks the comma-separated `allowed_ips`, skips link-local prefixes, and parses each candidate with `net.ParseIP`. The handler now dispatches v6 networks through the v6 source and v4 networks through the v4 source. If the peer has no v6 address (v4-only client), v6 networks are logged and skipped rather than attempted and silently dropped. `removeBypassRulesForClient` is now also called for the v6 address so stale v6 rules are cleaned up during a bypass-networks update.
- **Bypass routing table had no v6 routes for public destinations.** Even with the rule in place, the policy-routing walker dropped into `overlay_client_<peerID>` (priority 1000, source-only match, v6 default via exit namespace) whenever the bypass table lookup returned `no route`. Table 50 was populated for IPv4 from local main-table entries by `ensureBypassRoutingTable`, but had no equivalent initialisation for public v6 destinations and consequently no matching route. Added `ensureBypassRouteIPv6` and `getDefaultIPv6Gateway` in the same agent file: after every successful v6 rule installation the helper installs a destination-specific route in table 50 via the system's current IPv6 default gateway, dynamically resolved from `ip -6 route show default` so no host or provider-specific values are hardcoded. The helper is idempotent (returns early if the destination is already in the table, ignores `File exists` from the add), failure is non-fatal (the rule is kept, a warning is logged), and IPv4 bypass behaviour is untouched because all new logic sits behind `if isNetworkIPv6`.

### Coverage and Compatibility

The fix is protocol-agnostic: every handler that installs bypass rules — the WireGuard overlay-client command, the WireGuard round-robin rotation path, the OpenVPN overlay-client command, the IPSec bypass command, and the Shield-provider link command — funnels through `addBypassNetworkRule`, so shielded and non-shielded WireGuard clients, OpenVPN clients (including <OVPN tun device>/<OVPN tun device> exits) and strongSwan IPSec clients all benefit from the same fix. MASQUERADE, FORWARD ACCEPT and PRIVYCS-ACCESS chain entries were already correct in the install-time setup; the previous failure mode was never an iptables / ip6tables issue but a routing / rule-extraction issue.

### Verification

End-to-end traffic was verified on a shielded WireGuard client with a configured v6 bypass network. Before the fix, `ip -6 route get <dst> from <clientV6> iif an overlay-clients WireGuard interface` resolved to the overlay exit table. After the fix (and after the peer reconnected, which triggers the gateway sync), the same lookup resolved to `table 50 dev eth0 via <default-v6-gw>`, MASQUERADE on `POSTROUTING` incremented on eth0, and ICMPv6 echo to the target returned successfully. Non-bypass v6 destinations continue to resolve to the overlay-client table, confirming that the change is additive and does not affect overlay routing.

### Operational Notes

No manual intervention required on an already-running system: the gateway re-issues `update_peer_bypass_networks` on every peer reconnect, and the agent's startup / reconnect sequence installs rules and table-50 routes from scratch. Table 50 v6 routes are not persisted across kernel reboots by design — they are re-created on the next bypass-rule installation. IPv4 bypass continues to work unchanged; peers that were already using IPv4 bypass see no change in behaviour.

---

## v0.8.1.134 (2026-04-19)

### Peer Clone Between WireGuard Interfaces

Cloning a WireGuard peer from one interface to another previously failed with an unhelpful "1 peer failed" message in the UI. Two gateway-side changes make the flow work and surface clearer diagnostics when it does not:

- `cmd/gateway/peer_clone_move_service.go` now derives `wg_interface_ip` from the source peer's `allowed_ips` (first host-mask entry — /32 for IPv4, /128 for IPv6) when the database column is empty. Legacy peers created before the `wg_interface_ip` column was added carry an empty string in that field even though their allowed_ips correctly lists the host address; the agent's `peer.add` command rejects an empty interface IP with `validation failed: wg_interface_ip is required`, causing the clone to fail even though the necessary information exists on the peer. The fallback runs in the request path only, so no database backfill is required.
- Deploy-failure log output expanded from a bare `success=false` to a structured warning containing the peer ID, peer name, target agent/interface, sent payload keys, and the full agent-returned error chain (`[PeerCloneMove] Deploy failed: peer=... target=... payload_keys=... err=agent command failed: ...`). The frontend continues to show its generic failure toast; operators now see the root cause in `gateway.log` without needing to add debug instrumentation.

---

## v0.8.1.133 (2026-04-19)

### Shielded OpenVPN IPv6 Leak Fix (Security)

Shielded OpenVPN profiles generated by the gateway now push a full IPv6 default route in addition to the existing IPv4 split-default. Previously the gateway only emitted the IPv4 pair (`0.0.0.0/1`, `128.0.0.0/1`) and a plain `redirect-gateway def1 bypass-dhcp`, leaving dual-stack clients with a tunnel for IPv4 but no tunnel for IPv6. Modern consumer and mobile networks hand out native IPv6 via SLAAC, so those clients exited the VPN on the physical adapter's public IPv6 address -- every IPv6 flow bypassed the tunnel while the client UI reported "connected".

- `cmd/gateway/openvpn_clients_api.go` now appends `::/1,8000::/1` to the default push_routes list and switches the redirect-gateway directive to `redirect-gateway def1 ipv6 bypass-dhcp` whenever the OpenVPN interface has an IPv6 address configured. IPv4-only interfaces are unaffected.
- Fix applies to both the create and update client-config flows, and takes effect automatically on the next client-config regeneration. No manual per-profile edit required for new deployments.

### OpenVPN 2.7 `route-ipv6 net_gateway` Compatibility

OpenVPN 2.7 rejects `route-ipv6 <PREFIX> net_gateway` with `"Options error: route-ipv6 parameter gateway 'net_gateway' must be a valid address"`. Earlier OpenVPN versions silently skipped the directive, so the bad syntax had been present in client-config output without surfacing. Agent now skips IPv6 excluded networks that would use `net_gateway` and logs a warning explaining that client-side post-connect routing is required for IPv6 LAN bypass. IPv4 excluded networks continue to use `net_gateway` unchanged -- only the invalid IPv6 variant is suppressed.

### DNS Return-Routing After OpenVPN Server Start

Agent now calls `ensureVPNSubnetRoutesInTable100` after `openvpn_start` and `openvpn_restart` commands, not only during DNS / domain-routing / network-access sync. A restarted OpenVPN instance may create a new tun interface whose subnet is absent from routing table 100; without the new subnet, DNS responses from the gateway-local resolver would route out through the default gateway instead of back through the tunnel, and clients would see DNS time out without any log error. The helper now runs 2 seconds after each start to allow the tun device to settle, then reconciles table 100 with the current set of VPN interfaces.

### Config Generator Documentation

`cmd/agent/openvpn_config_generator.go` comment block clarifying the IPv6 default-route design was updated: the old note that "no catch-all IPv6 default route is pushed because of conflicts with `net_gateway` carve-outs on OpenVPN 2.5" no longer reflects the new behaviour, and `route-ipv6 ... net_gateway` was flagged as an invalid directive that must never be emitted.

---

## v0.8.1.132 (2026-04-18)

### Fixes: web-access reverse proxy end-to-end (nginx IPv6 upstream, cross-subdomain login, CSRF exemption, login-loop on external cookie)

Four independent but interleaved bugs that all surfaced when clicking the Web Access subdomain links on the admin dashboard. Before this release a user would either land on a 502, stay stranded on app.privycs.com after login, get a "CSRF token mismatch" on every form submit inside the proxied target app, or bounce between `/login` and `/dashboard` in an infinite redirect loop. After this release all four flows work cleanly on first-visit incognito sessions.

**1. nginx upstream `localhost` resolved to IPv6 `[::1]`, gateway only listens on IPv4** -- `/etc/nginx/sites-enabled/privycs.com` used `proxy_pass http://localhost:8090` for all seven of its `location` blocks (root SPA, auth endpoints, `/api/v1/*`, etc.). The gateway process binds to `127.0.0.1:8090` only; nginx's hostname resolution at config-load time on this host returned `::1 127.0.0.1` and round-robined between them per request. Half the API calls therefore failed with `connect() failed (111: Connection refused) while connecting to upstream, upstream: "http://[::1]:8090/..."` and the browser saw `502 Bad Gateway`. The `/web-access` admin page's three initial API calls (`/api/v1/web-access/resources`, `/domains`, `/stats`) happened to be in the failing half, so the sidebar badge stayed empty and the subdomain links produced "service unavailable" pages. Replaced all seven `localhost` occurrences with the explicit `127.0.0.1` literal and reloaded nginx. No gateway change needed -- the gateway binary was always IPv4-only; the fix is strictly in how nginx names its upstream.

**2. Cross-subdomain login redirect silently dropped** -- The browser-based reverse proxy redirects unauthenticated requests to a web-access subdomain (e.g. `https://n8n.vpn1.example.com/`) into the main-app login at `https://app.privycs.com/login?redirect=https%3A%2F%2Fn8n.vpn1.example.com%2F`. After a successful login the Vue SPA is supposed to navigate the user back to the subdomain. It did not, because `LoginView.vue` and `stores/auth.ts` had the same security-hardening guard: `redirect.startsWith(window.location.origin)` would only permit redirects whose URL shared the current origin -- which for the login page is `https://app.privycs.com`, never the subdomain. The guard silently dropped the redirect parameter on cross-subdomain returns; the user ended up on the main-app dashboard with no indication that the original destination was lost. Replaced the `startsWith(origin)` check with `isSafeRedirect(target)` / `isSameBaseDomainRedirect(target)` helpers: parse the URL, require http/https, and accept any hostname that is equal to the registrable base of the current host (`privycs.com`) or ends with `.`+base. Arbitrary external redirects (`https://evil.example/`) remain rejected, so the open-redirect protection is preserved in spirit without blocking our own legitimate subdomain flows. Affects all four redirect code paths in `LoginView.vue` (mount-time auto-redirect, password login, MFA-gated login, usernameless passkey) and the `completeLogin` store action.

**3. CSRF middleware blocked every POST into proxied apps** -- The gateway's `CSRFMiddleware` uses a double-submit-cookie scheme: every state-changing request must carry an `X-CSRF-Token` header whose value matches the `csrf-token` cookie. That policy makes sense for the Privycs own SPA (the frontend JS reads the cookie and echoes it in every fetch), but it is nonsensical for reverse-proxy traffic: when the user submits a form inside a proxied n8n / Grafana / Symcon, the external SPA has no knowledge of Privycs' CSRF scheme and cannot attach the header. Every state-changing request returned `403 Forbidden / CSRF token mismatch` and the proxied app appeared broken. The middleware now checks the request's `Host` header against the in-memory `WebAccessRepository` cache; if the host maps to a known web-access resource the CSRF gate is skipped and the request proceeds to the proxy handler (which applies its own authentication -- cookie-based JWT with optional MFA / allowlist). The third-party app's own CSRF protection (if any) is what ultimately guards the target. Wired via a new package-level `csrfWebAccessRepo` pointer and a `SetCSRFWebAccessRepo` setter that bootstrap calls in `registerServiceRoutes` immediately after the repo is created.

**4. Login-to-dashboard redirect loop on fresh sessions** -- The `LoginView.onMounted` hook had two auto-redirect paths: (a) if `localStorage.auth-token` was set, redirect to the `?redirect=` target; (b) if `/api/v1/auth/status` confirmed a valid HttpOnly cookie, also redirect. Path (b) was the loop trigger: the HttpOnly cookie cannot be read from JS, so the frontend could not mirror it into `localStorage`, but the router navigation guard for protected routes checks `!!localStorage.getItem('auth-token')` only. Sequence on a fresh browser that happened to still carry a valid `.privycs.com` cookie from a previous session: LoginView redirected to `/dashboard` (cookie valid), guard at `/dashboard` rejected because localStorage was empty, bounced back to `/login?redirect=/dashboard`, LoginView redirected again, ad infinitum -- visible as a URL bar flicker between the two paths and a completely unresponsive app. Removed path (b). Users whose localStorage is empty now see the login form and explicitly log in, which populates both localStorage and the cookie cleanly. The trade-off is one extra login on first visit in a fresh browser profile; the loop is gone.

**5. Passkey post-login failed for internal `/dashboard` redirects** -- Related but distinct from bug 4. The usernameless-passkey branch at `LoginView.vue:handleUsernamelessPasskey` treated every redirect uniformly: `if (redirect && isSafeRedirect(redirect)) window.location.href = redirect; return;`. That skipped the `authStore.loginWithPasskey(response)` call, which is the step that writes the token into localStorage. For a relative internal redirect (`/dashboard`) the browser then landed on the dashboard without localStorage populated, the router guard rejected, and the user bounced back to the login screen with "passkey login failed" even though the WebAuthn dance had succeeded. The branch now distinguishes relative vs absolute redirects: absolute cross-subdomain URLs skip localStorage (the HttpOnly cookie is all the proxy needs), relative internal paths go through `loginWithPasskey` to populate the store before the router pushes. Password-based and MFA-based login flows had the relative-path case covered via the earlier `redirect.startsWith('/')` branch and were not affected.

Operational note: Nginx config edit is hot-reloadable (`systemctl reload nginx`, already applied on production). Gateway binary change ships as `0.8.1.131` (CSRF exemption). Frontend bundle ships as `0.8.1.132` (redirect-guard + loop + passkey). All three deliverables landed in the same release tag.

---

## v0.8.1.129 (2026-04-18)

### Fixes: IPSec routing-policy edit end-to-end + random PKCS#12 password per bundle

Three gateway-side fixes that make the IPSec shielded-client experience actually usable for an admin editing routing rules from the web UI, plus a security tightening of how client certificate bundles are generated.

**1. IPSec shielded client routing policy save fails with "Provider interface not found"** -- The web UI's per-peer routing-policy editor (`PeerRoutingConfig.vue`) falls back to reading `overlay_provider_interface_id` from `GET /api/v1/interfaces/{id}` when the parent view did not pass it as a prop. The unified handler (`cmd/gateway/interfaces_unified_get_api.go`) had three branches -- one per protocol -- and the IPSec branch carried a comment claiming "no overlay fields on IPSec interfaces; keep minimal" and returned a six-field DTO. That comment reflected an earlier iteration where IPSec was site-to-site only; since IPSec shielded clients were introduced, `ipsec_interfaces` has the same `overlay_provider_interface_id`, `overlay_provider_vpn_type`, `overlay_routing_policy` columns as `wireguard_interfaces`. The handler's IPSec branch now SELECTs and returns these fields, matching the shape the unified UI expects. Without this fix the save action silently aborted in the browser with `error.value = 'Provider interface not found. Cannot save routing policy.'` on every IPSec shielded connection.

**2. IPSec bypass networks: admin UI shows empty list** -- Same editing context, different bug. `GET /api/v1/overlay/routing/peer/{peerId}/bypass-networks` called `OverlayClientRoutingManager.GetPeerBypassNetworks(ctx, clientID, networkType)`. For WireGuard and OpenVPN peers the code resolved the `networkType` variadic argument into a local `ntFilter` string and bound that to the `$2` SQL placeholder. The IPSec branch accidentally bound the VARIADIC slice itself (`networkType`, a `[]string`) instead of the resolved `ntFilter`, which the PostgreSQL driver serialised as `{"bypass"}` and compared against the scalar `network_type` column -- no row ever matched. The add and delete paths used a different local variable and worked correctly, so the user could add networks and the agent could read them (agent-side strongSwan config generation queries the DB directly), but the admin UI had no way to SEE, re-order, or prune existing entries. Fixed by passing `ntFilter` as intended. Comment added at the patch point so the next reader recognises the variadic-slice foot-gun.

**3. Random PKCS#12 password per bundle** -- Every generated `.sswan` / `.mobileconfig` client profile shipped with the same hardcoded PKCS#12 password (`privycs-vpn`). A single leaked profile therefore gave access to every other user's client certificate bundle, because the same static secret decrypted all of them. Replaced with a per-bundle 12-character password drawn from a URL-safe alphabet via `crypto/rand`. The password is embedded in the profile as before (`local.p12-password` for Android `.sswan`, `PKCS12Password` for iOS `.mobileconfig`, template parameter for Windows `.cmd` and Linux `.sh` setup scripts) so the client UI can pre-populate it before the Android KeyChain install dialog and the Windows Certutil import. Existing profiles need to be re-downloaded to pick up a fresh password. Files: `cmd/gateway/ipsec_mobile_profiles_api.go`.

The first two fixes are complementary: one restores the "can I save a rule at all?" path, the other restores the "can I see what rules exist?" view. Both surfaced testing a shielded client on the mobile side where the user tried to reconfigure the exit policy after noticing traffic was going the wrong way; neither bug affects the agent-side runtime (IPSec clients stay up and apply their existing rules correctly), only the admin UI.

---

## v0.8.1.127 (2026-04-18)

### Fixes: OpenVPN client IP-collision guard (handler + DB), desktop asset publishing pulls from privycs-vpn

Defensive release that adds server-side protection against duplicate OpenVPN client IPs and makes the release publish pipeline symmetric across the two repositories.

**1. OpenVPN client IP collision prevention** — The REST handlers for `POST /api/v1/openvpn/clients` (create) and `PUT /api/v1/openvpn/clients/{id}` (update) accepted the user-supplied `assigned_ip` / `assigned_ip_ipv6` / `static_ip` / `static_ip_ipv6` without any collision check, and the `openvpn_clients` table only had a UNIQUE constraint on `(interface_id, client_name)` -- nothing stopped two different clients on the same interface from ending up with the same ifconfig-push IP in their CCDs. Symptom: the second client to connect would either be rejected by the OpenVPN server's MULTI_sva subsystem or silently displace the first client's static IP lease, producing UI-visible "sometimes connected, sometimes not" flap without any clear error message. Field case: a user added a second shielded client and the client allocator handed out the IP that was already claimed by another active client. Two fixes in depth:

- `cmd/gateway/openvpn_clients_api.go`: Create + Update handlers now query `openvpn_clients` for an existing `(interface_id, assigned_ip)` or `(interface_id, assigned_ip_ipv6)` row that is not the current client's own row. If one is found, the request is rejected with `409 Conflict` and a message naming the colliding client (`Assigned IP 10.0.0.2 already used by client "other-client" on this interface`). Same logic for IPv6.
- `migrations/128_openvpn_clients_unique_ip.sql`: Adds partial UNIQUE indexes on `openvpn_clients (interface_id, assigned_ip) WHERE assigned_ip IS NOT NULL` and the IPv6 equivalent. Partial because many clients legitimately have no static IP and receive one dynamically from `ifconfig-pool` at connect time; those rows hold NULL and do not participate in the uniqueness check. Pre-flight block refuses to apply the migration if duplicates already exist, with a diagnostic that lists the colliding `(interface_id, IP)` pairs so the operator can reassign one of the clients before re-running.

The two fixes are complementary: handler-level validation gives a clean 409 with a helpful message for the common API path, the DB index is defense in depth against direct SQL paths (future migrations, debugging scripts, ad-hoc inserts).

**2. Desktop asset publishing follows the repository split** — Since v0.8.1.125 the desktop VPN client source lives in a separate repository (`privycs-vpn`) with its own release workflow. The Makefile's `publish-github-release` target still downloaded only from `hoep/privycs`, so tagged desktop releases published to GitHub did not propagate to `/var/www/privycs/downloads/` and the website's download page served stale binaries. The target now makes a second `gh release download` pass against `hoep/privycs-vpn` with an explicit `--pattern` list (linux, macOS amd64 + arm64, Windows portable + NSIS installer, each with their `.sha256`) so Android APKs co-hosted on the same release do not get published to the desktop downloads. A `desktop-version.txt` is written next to the existing `version.txt` so the two products can track independent tag cadences. Stale `privycs-vpn-{linux,darwin,windows}-*` assets are removed before the copy so a shrinking platform set (e.g. dropped macOS arm64 at some point) does not leave orphaned files. Files: `Makefile` (help comment updated: "Download latest GitHub release assets from privycs + privycs-vpn").

---

## v0.8.1.126 (2026-04-18)

### Fixes: shielded OpenVPN compatibility with older DSM clients, per-interface status-file, legacy push_routes guard, IPv6 catch-all removal

Operational release focused on shielded OpenVPN routes that surfaced during field-testing against older OpenVPN 2.5 clients (notably Synology DSM 7). Four separate but related fixes.

**1. `push "route-ipv6 2000::/3"` removed from the shielded server config template** — The `overlay_clients` server config used to emit `push "route-ipv6 2000::/3"` so all global IPv6 traffic went through the tunnel by default (shielding parity with the IPv4 `redirect-gateway def1` behaviour). In combination with per-client `route-ipv6 <excluded> net_gateway` carve-outs for bypass networks this worked correctly on OpenVPN 2.6+ clients but not on OpenVPN 2.5 clients whose pre-VPN IPv6 default gateway is a SLAAC-assigned link-local (`fe80::...`). The client could not resolve `net_gateway` into a `via <address> dev <iface>` form and silently skipped the carve-out route install. The broader `/3` route then won longest-prefix-match and every bypass target went through the tunnel regardless of configuration. The `/3` push is removed; shielded clients that want global IPv6 through the tunnel should push the specific prefixes they need. File: `cmd/agent/openvpn_config_generator.go`.

**2. `fragment 1300` replaced with `mtu-disc yes` for `overlay_clients`** — The OpenVPN server config for shielded clients used `fragment 1300 + push "fragment 1300"` so the OpenVPN layer could reassemble oversized UDP when the outer WireGuard overlay path could not carry full-MTU datagrams. On OpenVPN 2.7 server against OpenVPN 2.5 client the frag framing is incompatible: the 2.7 server emits fragment headers that the 2.5 client misinterprets as IPv4/IPv6 packet headers, producing `FRAG_IN error flags=0x4500003c: spurious FRAG_WHOLE flags`, `fragment buffer overflow`, `FRAG TTL expired` log entries and a stuck data channel that expires after the 240 s ping-restart timeout. The data channel was established but no payload ever flowed. Removing the fragment directive fixes data flow for all client versions. `mtu-disc yes` replaces it so the kernel still does PMTU discovery on the outer UDP socket; `mssfix 1260` continues to clamp TCP MSS for the dominant traffic fraction. File: `cmd/agent/openvpn_config_generator.go`.

**3. Per-interface OpenVPN status file** — The default status file path for OpenVPN server instances was hardcoded to `/var/log/openvpn/status.log` — a single shared file across every server on the agent. Each server's status update at `--status-interval` (10 s) overwrote the shared file with its own view of connected clients; whichever server wrote last "won" until the next interval. The agent's OpenVPN log monitor reads this file to build the periodic sync payload to the gateway, so the DB `openvpn_clients.is_connected` column flapped between connected and disconnected at random for every client whose server was not the last writer. Surfaced in the UI as sessions randomly appearing and disappearing in the connected list even though the underlying tunnels were stable. The default is now `/var/log/openvpn/status-<interface_name>.log`, which matches the `/var/log/openvpn/status-*.log` glob the log monitor already scans. Unique file per interface, no more clobbering, stable `is_connected` state. File: `cmd/agent/websocket_agent_openvpn.go`.

**4. Wide-prefix push_routes guard for `overlay_clients`** — The CCD generator for OpenVPN shielded clients emits `push "route <cidr>"` for every entry in the client's `push_routes` DB column. Some clients carried a legacy push-routes list from before the separate `excluded_networks` feature existed — a complement-of-RFC1918 expansion of ~45 entries like `route 0.0.0.0 248.0.0.0`, `route 8.0.0.0 254.0.0.0`, `route 11.0.0.0 255.0.0.0` covering everything except the private address space. On a modern `overlay_clients` role (where the server additionally pushes `redirect-gateway def1 bypass-dhcp` and separately emits `route X net_gateway` excludes via the `peer_bypass_networks` path) this stacked three redundant route-install layers: the `/1` pair from `redirect-gateway def1`, the 45-entry expansion, and the bypass `net_gateway` entries. On client OSes with smaller route-install budgets (Synology DSM kernel, some embedded Linux) the sheer route-add volume plus overlapping prefixes broke the CCD apply — all route installs rolled back mid-stream, the client never got a working default route, and IPv4 connectivity appeared to "disappear" after the connect handshake. Guard added in `updateOpenVPNClientCCDCommand`: on `interface_role=overlay_clients` with `redirect_gateway` active, `push_routes` entries whose prefix is `/8` or shorter (IPv4) or `/16` or shorter (IPv6) are now filtered out at CCD-write time with a `logger.Warning`. Narrow routes (`/24` LAN additions, `/64` IPv6 LANs) pass through unchanged; the `redirect-gateway` pair plus `excluded_networks` already covers the full IPv4/IPv6 address space so these wide-prefix legacy entries are strictly redundant on this role. Also introduces a `routePrefixLength` helper that accepts both CIDR notation (`10.0.0.0/8`) and OpenVPN's dotted-netmask form (`10.0.0.0 255.0.0.0`). File: `cmd/agent/websocket_agent_openvpn_client.go`.

Combined effect for the representative shielded DSM case: a client carrying 45 legacy push_routes + 25 peer_bypass_networks previously produced a 78-line CCD that collapsed on apply; the same client now produces a 34-line CCD (ifconfig-push + ifconfig-ipv6-push + push-reset + topology + redirect-gateway + route-gateway + DNS + 2 redirect-gateway split + 23 IPv4 net_gateway + 3 IPv6 net_gateway) that applies cleanly. Data channel holds, ping-restart no longer fires, UI status reflects reality, and bypass IPv6 prefixes route via the client's local IPv6 gateway once the client's SLAAC prefix is `preferred` (not `deprecated`).

---

## v0.8.1.125 (2026-04-17)

### Fixes: excluded networks IPv6 support, unified interface lookup, shielded OpenVPN MTU, IPv6 push-routes in config template, desktop split-off

Incremental release on top of v0.8.1.124. Focus is dual-stack IPv6 across the split-tunnel paths and a round of housekeeping.

**1. Excluded networks: IPv6 selectable in the peer edit modal** — The WireGuard peer and OpenVPN client edit modals use a shared `ExcludedNetworkSelector` component. It contained a hardcoded `includes(':')` filter that silently dropped every IPv6 entry from the picker — users could see IPv4 networks to exclude, IPv6 networks were simply not offered. The backend has supported IPv6 for a long time: `calculateExcludedAllowedIPs` in `cidr_utils.go` already splits excluded CIDRs by address family and subtracts IPv6 from `::/0`; the OpenVPN agent's CCD writer emits `push "route-ipv6 <cidr> net_gateway"` for every CIDR containing `:`. Only the UI filter blocked the whole pipeline. The filter is removed. After adding an IPv6 network in the modal the full auto-sync kicks in: DB INSERT in `peer_bypass_networks` → `triggerExcludedNetworkCCDUpdate` → agent rewrites the CCD with both IPv4 and IPv6 `route ... net_gateway` lines → next client connect pushes those routes. No reconnect required, no manual CCD edit.

**2. Unified interface-by-ID lookup** — `GET /api/v1/interfaces/{id}` used to query only `wireguard_interfaces` and returned HTTP 404 for OpenVPN and IPSec interface IDs. The frontend's unified connections view and the VPN Exit Routing modal both rely on this endpoint with just the bare `interface_id` from the joined list, so clicking the routing icon on an OpenVPN client raised `HTTP 404: Interface not found` and the overlay provider lookup failed. A new handler `HandleGetInterfaceByID` probes all three protocol tables (WG, OpenVPN, IPSec) and returns the first match as a protocol-agnostic JSON with `id`, `protocol`, `interface_role`, `overlay_provider_interface_id`, `server_network_ipv6` etc. The existing protocol-specific routes (`/api/v1/{wireguard|openvpn|ipsec}/interfaces/{id}`) remain available for full detail.

**3. Role-aware MTU default for shielded OpenVPN interfaces** — On `interface_role = overlay_clients` the OpenVPN config generator now emits `tun-mtu 1320`, plus `fragment 1300` and `mssfix 1260`, all three both as server-side directives and via `push` to the client. The 1320 default reflects the double encapsulation (OpenVPN inside WireGuard overlay exit): 1500 − 60 (WG outer) − 60 (OpenVPN header) − 60 (safety margin). The previous 1419 default assumed single-wrap and caused silent packet drops or fragmentation when the outer WG tunnel's path-MTU was tight, surfacing as "network slow even on LAN" reports from shielded clients. `fragment 1300` reassembles oversized UDP at the OpenVPN layer; `mssfix 1260` clamps TCP MSS to prevent PMTU blackholes behind NAT plus firewalls that drop ICMP "Fragmentation Needed". Gateway CREATE handler passes 1320 through to the DB on new `overlay_clients` interfaces so the correct value persists instead of relying on the 1420 column default.

**4. Per-client IPv6 CCD push for existing shielded OpenVPN clients** — Clients on a shielded interface had their IPv4 virtual address pushed (`ifconfig-push`) but no `ifconfig-ipv6-push`, even though the interface carried a dual-stack virtual-IP pool. Windows and Linux clients happily obeyed the pushed `route-ipv6 2000::/3` default and tried to route IPv6 through a tunnel they had no v6 VIP on — every AAAA-resolved request stalled in a 5–10 s IPv6 connect timeout before falling back to IPv4. The v0.8.1.122 per-client IPv6 code was not applied retroactively to pre-existing clients, so this release forces a refresh of every affected CCD through the regular update path. New clients are not affected.

**5. IPv6 push-routes in OpenVPN server config template** — The OpenVPN server config template treated every entry in the interface's `push_routes` array as IPv4, emitting `push "route <cidr>"`. IPv6 entries pasted in that list were silently invalid on the client side. The template now uses a small `containsColon` helper to detect IPv6 CIDRs and emit `push "route-ipv6 <cidr>"` for them; IPv4 and IPv6 entries can be mixed in the same list.

**6. Housekeeping**

- **Desktop client source split-off:** the entire desktop/ tree (Wails + Go backend for the Windows/macOS/Linux VPN client) has moved to its own repository (`privycs-vpn`) and is removed from this repo. The `.github/workflows/desktop-release.yml` GitHub Actions workflow is removed as well; desktop builds and tagged releases now run from the dedicated repo. This repository now focuses exclusively on the gateway, agent, frontend, and CLI tooling.
- The `frontend/src/components/peers/ExcludedNetworkSelector.vue` comment on the network filter was rewritten to make the rationale explicit so the IPv6 line does not come back the next time someone skims the filter for "obvious" cleanups.

---

## v0.8.1.124 (2026-04-17)

### Fix: IPSec certificate regenerate + deterministic peer-config match on Windows

Two long-standing classes of IPSec failures against Windows IKEv2 clients are eliminated in this release.

**1. Certificate regenerate endpoint and UI button** — New action on the Certificates view lets an admin re-issue a client or server certificate in place: `POST /api/v1/ipsec/certificates/{id}/regenerate`. The handler reads the existing certificate's CommonName, type, SANs and validity window, revokes the old certificate with RFC 5280 reason `superseded`, issues a fresh key pair through the current code path so the new certificate picks up every extension the codebase knows about (Client Authentication EKU, KeyUsage, CRL Distribution Points, IKE Intermediate OID), and deploys it to the agent. Motivation: older gateway code paths issued certificates without the Enhanced Key Usage extension that Windows IKEv2 requires, producing error 13806 "IKE failed to find valid machine certificate" on every connect. Before this endpoint the only remediation was to delete the enclosing IPSec connection (and lose its peer settings); now a single click regenerates just the certificate.

- `cmd/gateway/ipsec_pki_api.go`: `HandleRegenerateIPSecCertificate`, plus `repointIPSecCertReferences` which swaps `remote_cert_id` on connections and `local_cert_id` / `remote_cert_id` on interfaces so the mobile-profile generator stops serving the revoked PKCS#12 bundle after regenerate.
- `cmd/gateway/ipsec_pki_api.go`: `revokeIPSecCertificate` had a pre-existing SQL bug referencing a non-existent `updated_at` column on `ipsec_certificates`. The function also only set `revoked_at` and never `revoked = true`, so downstream queries that filter on `revoked = false` (e.g. mobile profile generator) did not notice the revocation. Both fixed.
- `frontend/src/views/vpn/certificates/UnifiedCertificatesView.vue`: refresh-style button next to Revoke on IPSec rows, confirmation dialog warns that the active session will drop and the client must re-download the profile.
- `frontend/src/services/ipsecApi.js`: `regenerateIPSecCertificate(certId)` wrapper.

**2. Deterministic peer-config selection via `cacerts` on the remote block** — When two or more IPSec interfaces used `remote_addrs = %any` (as all road-warrior configurations do), strongSwan matched incoming IKE sessions to whichever connection loaded alphabetically first. If the client's cert was signed by a different CA than that first connection's server cert, the wrong server certificate was presented to the client and Windows rejected the session with error 13801 "IKE-Auth credentials not acceptable". The swanctl config templates did emit `certs = ...` in the local block via the existing `LocalCerts` field, but `cacerts = ...` was never emitted on the remote block — the field existed on `SwanctlAuth` but was missing from the template.

- `cmd/agent/ipsec_config_generator.go`: template now writes `cacerts = ...` inside both `local {}` and `remote {}` blocks when the corresponding `CACerts` slice is populated.
- `cmd/agent/ipsec_commands.go`: `IPSecCommandRequest` gains a `RemoteCACerts` field parsed from the `remote_ca_certs` websocket payload and copied to `Remote.CACerts` on the SwanctlAuth struct.
- `cmd/gateway/ipsec_interfaces_api.go`: `HandleStartIPSecInterface` and `HandleRestartIPSecInterface` emit `remote_ca_certs` alongside the existing `ca_certs` on the outbound command, populated from the same interface-CA resolution path. With `cacerts` on the remote block, strongSwan restricts peer-config matching to clients whose certificate chain anchors in that specific CA — multiple road-warrior interfaces now coexist deterministically regardless of file-load order.

**3. Desktop client: silent IPSec connect on Windows via `rasdial`** — The Windows desktop client v0.9.0.17 had moved from `rasdial` to `rasphone -d` for IPSec connect because `rasdial` kept returning 13801 in the presence of the peer-config ambiguity described above. With that ambiguity fixed server-side, `rasdial` works cleanly — it is CLI-only with no "Connecting..." dialog and a synchronous exit code. v0.9.0.18 reverts the client to `rasdial` for silent connect; the 20-second async poll that `rasphone` required is dropped.

### Operational cleanup

Orphaned IPSec certificates that were left behind from earlier re-issue experiments (multiple typo-variants of the same CN, old server certificate versions, test-only entries) were removed from `ipsec_certificates` via a single bounded DELETE that excluded any row still referenced by `ipsec_connections.remote_cert_id`, `ipsec_interfaces.local_cert_id` or `ipsec_interfaces.remote_cert_id`. Seven certificates remain, all of them actively referenced.

---

## v0.8.1.122 (2026-04-17)

### Fix: OpenVPN dual-stack per-client IPv6 assignment + assorted cleanups

Follow-up release that closes the residual gaps exposed by the v0.8.1.121 IPv6 overlay work and bundles several small operational fixes.

**1. Per-client unique IPv6 via `ifconfig-ipv6-push`** — OpenVPN's `ifconfig-ipv6-pool` was silently handing the same pool-start IPv6 to every connected client because the CCD files had no `ifconfig-ipv6-push` directive (only `ifconfig-push` for IPv4). The server's status file showed every dual-stack client with the identical IPv6 — only one client's return route actually worked at a time.

Fix spans gateway + agent:

- `cmd/gateway/openvpn_ccd_ipv6.go` (new): `buildOpenVPNCCDIPv6Fields` derives a deterministic per-client IPv6 from the IPv4 last-octet mapping (e.g. `<OVPN shielded VIP>` → `<OVPN shielded ULA>`, `<OVPN shielded VIP>` → `<OVPN shielded ULA>`). Reads the interface's `server_network_ipv6` from the DB and returns both `assigned_ipv6` and `server_ipv6` so the agent can emit `ifconfig-ipv6-push <client>/<prefix> <server>`. Mapping collapses to empty when the interface has no IPv6 configured, so the function is safe to call from every CCD-update site.
- Wired into four existing CCD-update call sites: create in `openvpn_clients_api.go`, update in the same file, overlay-routing refresh in `overlay_client_routing_api.go`, and clone/move in `peer_clone_move_openvpn.go`. Each site calls the helper only when `assigned_ip` is present and merges the returned map into the CCD command.
- `cmd/agent/websocket_agent_openvpn_client.go`: emits `ifconfig-ipv6-push <addr>/<prefix> <server_ipv6>` when the CCD command carries both fields. Validates both values through the same IP-address sanitizer used for IPv4.

**2. OpenVPN server-side auto-generation of IPv6 pool on create** — `cmd/gateway/openvpn_interfaces_api.go` (HandleCreateOpenVPNInterface): when the user supplies an IPv4 `server_network` without an IPv6 equivalent, the handler now auto-generates `server_network_ipv6` using the existing `generateIPv6PoolFromIPv4` helper (same logic IPSec has used since an earlier release). Operators only have to fill in IPv4 for dual-stack to light up.

**3. Client-IPv6 backfill from agent status** — `cmd/gateway/websocket_openvpn_handlers.go` (handleOpenVPNStatusSync): the periodic status sync now reads the `VirtualAddressIPv6` column from the agent's report and backfills `openvpn_clients.assigned_ipv6` when the column is empty. Mirrors the v0.8.1.117 pattern for `server_network` — the agent is the source of truth for runtime state, the gateway DB heals passively.

- `cmd/agent/openvpn_log_monitor.go`: `OpenVPNClientInfo.VirtualAddressIPv6` added and populated from field 4 of the `CLIENT_LIST` status-file row. The parser now requires 8 fields (down from 7 previously) to guard against truncated lines.
- `cmd/gateway/websocket_openvpn_handlers.go`: matching struct field plus the backfill `UPDATE`.

**4. Frontend IPv6 CIDR validation on the OpenVPN edit modal** — `frontend/src/components/vpn/openvpn/OpenVPNEditModal.vue` adds an `isValidIPv6CIDR` check. Invalid input highlights the field and replaces the helper text with an explicit error explaining the expected `<addr>/<prefix>` form. The server-side `validateSubnetNotLocal` still does the authoritative rejection for public-range overlap; this is a UX layer so operators catch typos before a PUT round-trip.

**5. `go vet` warning cleared** — `cmd/gateway/crowdsec_api_broadcasts_test.go` called `repo.GetExpiredDecisions()` without the required `ctx` argument. Added `context` import and `context.Background()` arg. Pre-commit `go vet` now runs clean.

**6. Stale IPv6 rule cleanup** — Removed leftover `<OVPN shielded ULA /64>` FORWARD ACCEPT and POSTROUTING MASQUERADE rules from the pre-v0.8.1.120 `server-ipv6` shortcut layout. The new explicit `ifconfig-ipv6` pair puts the tunnel at `<OVPN shielded ULA>/64`; the `:1::/64` rules had 619 stale packets counted and are now removed at runtime. Agent will not re-install them since the code path that emitted the shortcut is gone.

### Memory note (developer-facing)

Added an architecture reference memo documenting the cross-protocol IPv6 routing pattern: all three protocols (WireGuard, OpenVPN, IPSec) converge on the same two helpers (`addClientRoutingRuleIPv6`, `ensureNATMasqueradeIPv6`) and the same `xproto_client_<N>` routing table. Future protocols only need to call the helpers with the client's v6 VIP after the v4 rule is installed.

---

## v0.8.1.121 (2026-04-17)

### Fix: OpenVPN shielded clients no longer leak IPv6 traffic around the overlay exit

**Symptom:** OpenVPN interfaces in the `overlay_clients` role were supposed to route their clients' traffic through an overlay exit (e.g. a Mullvad WireGuard namespace). IPv4 worked correctly — clients emerged from the overlay exit's IPv4 address. IPv6, however, fell through to the main network namespace default route and emerged from the Privycs server's public eth0 IPv6 instead of the overlay exit. Any dual-stack website that preferred IPv6 over IPv4 would therefore reveal the Privycs server's location, not the configured overlay exit's — a security leak for shielded connections.

**Root cause:** The cross-protocol routing handler on the agent (`applyCrossProtocolRoutingCommand` in `cmd/agent/websocket_agent_cross_protocol_routing.go`) installed IPv4 source-based routing (`ip rule from <client-v4>`) plus IPv4 MASQUERADE in the overlay namespace when an OpenVPN client connected. It never installed the IPv6 equivalents. WireGuard and IPSec client handlers already call `addClientRoutingRuleIPv6` and `ensureNATMasqueradeIPv6` for their own clients, but OpenVPN had skipped this step since the v4→v6 client mapping was not part of the command's arguments. Result: OpenVPN shielded clients had a complete IPv4 overlay path plus a direct IPv6 path out eth0.

**Fix:** Extended the cross-protocol routing command to install IPv6 source-based routing alongside the existing IPv4 rules whenever a dual-stack OpenVPN client is connected. The client's IPv6 is resolved from the live OpenVPN status file (the `Virtual IPv6 Address` column on CLIENT_LIST rows) by matching the known IPv4 VIP. The helpers `addClientRoutingRuleIPv6` and `ensureNATMasqueradeIPv6` are reused — they already correctly install the `ip -6 rule`, the `ip6tables mangle MARK`, and the namespace MASQUERADE for WireGuard and IPSec paths. The OpenVPN path now uses the same helpers, closing the protocol-parity gap.

### Agent changes

- `cmd/agent/websocket_agent_cross_protocol_routing.go`:
  - New helper `resolveClientIPv6(clientProtocol, clientID, clientIPv4)`: reads OpenVPN status files under `/var/log/openvpn/` and `/run/openvpn-server/`, matches the `Virtual Address` column against the supplied IPv4, returns the `Virtual IPv6 Address` from the same row. Returns empty for non-OpenVPN protocols (WireGuard / IPSec already handle IPv6 in their own command paths).
  - Step 2b in `applyCrossProtocolRoutingCommand`: after the IPv4 routing rule is installed, resolve the client's IPv6 and call `addClientRoutingRuleIPv6(clientIPv6, tableNum)` when a mapping is found. Logged at INFO level so the source rule is visible in the agent log.
  - Step 3b: always call `ensureNATMasqueradeIPv6(exitID, namespace)` so the overlay namespace has an IPv6 POSTROUTING MASQUERADE rule. The helper is idempotent and matches the pattern already used by the WireGuard / IPSec paths.

- `cmd/agent/openvpn_config_generator.go` (from earlier in the release cycle):
  - Template emits `push "route-ipv6 2000::/3"` whenever `ifconfig-ipv6` is set, so clients route IPv6 through the tunnel instead of their native uplink. The `server-ipv6` shortcut used to push this implicitly; when v0.8.1.120 switched to the explicit `ifconfig-ipv6` + `ifconfig-ipv6-pool` pair for gateway-address flexibility, the implicit push was lost and had to be restored explicitly.

### Verification

With the fix deployed, an OpenVPN shielded client running `curl -6 https://ifconfig.co` returns the IPv6 address of the overlay exit (M247 / Mullvad range), not the Privycs server's eth0 IPv6. Same behaviour as WireGuard and IPSec shielded clients.

Routing inspection from the server:

```
Before fix:
  route get <dest> from <openvpn-client-v6>
  -> via 2001:db8:a:1c61::2 dev eth0   # server's own uplink - LEAK

After fix:
  route get <dest> from <openvpn-client-v6>
  -> via fe80::...  dev v0-<exit-peer-id> table xproto_client_<client-id>
```

Traffic now enters the overlay namespace via the veth, is MASQUERADED inside it, and exits via the Mullvad WireGuard tunnel. Matches the IPv4 path and matches the WireGuard / IPSec behaviour for shielded clients.

### Why this was a protocol-parity bug, not a missing feature

The helpers `addClientRoutingRuleIPv6` and `ensureNATMasqueradeIPv6` were added in previous releases for WireGuard and IPSec, and the routing tables (`xproto_client_<id>`) already received IPv6 default routes during table setup. Only the invocation from the OpenVPN command path was missing. WireGuard and IPSec call the helpers from their own routing handlers with the client's VIP pair already known; OpenVPN needed to resolve the IPv6 from the live status file because the command only carries the IPv4 network. The fix closes that single missing call site.

---

## v0.8.1.120 (2026-04-17)

### Fix: OpenVPN IPv6 server address symmetric to IPv4 (ifconfig-ipv6 + ifconfig-ipv6-pool)

**Symptom:** An OpenVPN interface configured with `server_network_ipv6 = <OVPN shielded ULA>/64` (Privycs-WG convention: the gateway IP is the highest host in the /64) ended up with its tun interface bound to `<OVPN shielded ULA /64>` instead of the configured address. The 4th hextet was shifted from `0000` to `0001`, placing the tunnel on a different /64 than the one stored in the database. Clients like a shielded client saw a nonsensical gateway address.

**Root cause:** The agent's config generator emitted the OpenVPN `server-ipv6 <cidr>` shortcut directive. `server-ipv6` is a convenience wrapper that ignores the host portion of its argument and applies OpenVPN's internal pool-offset layout — it places the server in a sub-pool using the 4th hextet, giving `<OVPN shielded ULA /64>` regardless of what host bits were in the input. The IPv4 path uses `ifconfig <gw> <mask>` + `ifconfig-pool <start> <end>` — two explicit directives that let any address in the subnet act as the gateway. The IPv6 path had no such symmetry, so the Privycs convention (gateway = highest host in /64) could not be honoured.

**Fix:** Replaced the `server-ipv6` shortcut with the IPv6 analogue of the IPv4 pair: `ifconfig-ipv6 <server-addr>/<prefix> <peer>` + `ifconfig-ipv6-pool <start>/<prefix>`. The stored CIDR is parsed into four values (server address, prefix, peer, pool-start) and emitted across the two directives. Any Privycs-native form is accepted verbatim as the server address — gateway-IP form (`fd47::1/64`), network form (`fd47::/64`), or WG-style max-host form (`<OVPN shielded ULA>/64`) — and appears literally on the tunnel.

### Agent changes

- `cmd/agent/openvpn_config_generator.go`:
  - Added `parseIPv6Network(cidr)` helper that returns `(gatewayIPv6, prefix, peer, poolStart)` from any valid IPv6 CIDR. Preserves host bits when present; synthesises `::1` when the input is pure network form. Pool start always uses `<network>::1`, with automatic bump to `::2` when the server already occupies `::1`.
  - Extended `NetworkServerConfig` with four IPv6 fields (`GatewayIPv6`, `GatewayIPv6Prefix`, `PeerIPv6`, `PoolStartIPv6`, `PoolPrefixIPv6`) derived at parse time.
  - Template swap: the single `{{if .ServerNetworkIPv6}}server-ipv6 {{.ServerNetworkIPv6}}{{end}}` line replaced with the two-directive pair.
  - Argument parser (`parseNetworkConfig`) now derives and logs the effective IPv6 server/peer/pool values when `server_network_ipv6` arrives in an `openvpn_update_interface` message.

### Verification

an overlay-clients OpenVPN interface with DB `server_network_ipv6 = <OVPN shielded ULA>/64` after fix:

```
# /etc/openvpn/server/an overlay-clients OpenVPN interface.conf
ifconfig-ipv6 <OVPN shielded gateway ULA>/64 <OVPN shielded ULA>
ifconfig-ipv6-pool <OVPN shielded ULA>/64
```

```
# ip -6 addr show dev <OVPN tun device>
inet6 <OVPN shielded gateway ULA>/64 scope global
```

Tunnel now carries the exact address Privycs stored. Clients receive their IPv6 addresses from the `::1/64` pool and see `<OVPN shielded gateway ULA>` as the gateway — consistent with the WireGuard convention (`<WG shielded gateway ULA>` on an overlay-clients WireGuard interface).

### Why the asymmetry existed in the first place

The `server-ipv6` shortcut is convenient when you do not care about the exact server address — OpenVPN documentation recommends it for simple server setups. Privycs has its own address convention inherited from the WireGuard side (gateway = highest host in /64) and needs the explicit-directive pair to express it. IPv4 has always used the explicit pair; IPv6 now matches.

---

## v0.8.1.119 (2026-04-17)

### Fix: OpenVPN interfaces view bugs — exit-pool modal primary provider, table width, edit modal feature parity

Four related frontend bugs in the dedicated `/vpn/openvpn/interfaces` view and the shared exit-pool configuration modal.

**1. Exit pool configuration modal did not show the primary provider.** When opening the exit-pool modal on an OpenVPN overlay-client interface (e.g. an overlay-clients OpenVPN interface), the "Primary Provider" section displayed "No primary provider configured" even when one was linked. The modal routed the provider-lookup API call by `props.vpnType` (the CLIENT's protocol), not by the client's stored `overlay_provider_vpn_type` field (the PROVIDER's protocol). Because OpenVPN client interfaces typically have WireGuard providers, the modal fetched `/api/v1/openvpn/interfaces/<provider_id>` and received a 404. The helper `getProviderType()` had a parallel bug — it checked `primaryProvider.interface_type === 'openvpn'` but that field never contains literal "openvpn" (OpenVPN stores "server" / "p2p", WireGuard stores "overlay_providers"), so the display always said "WireGuard" even when the provider was OpenVPN. Fix: route the provider lookup and the display label by `interfaceData.overlay_provider_vpn_type`, falling back to `props.vpnType` only when the client record does not record it. Same bug affected `navigateToProvider()` — now uses the correct per-protocol route.

**2. OpenVPN interfaces table too wide.** The dedicated view's 9-column table used `px-6 py-3` padding on every header cell while body cells already used `px-3 py-4`. The mismatch plus the header padding pushed the table beyond its container on typical viewports. Fix: reduced header cell padding to `px-3` across all 9 columns (10 including Actions) so headers and body cells share the same horizontal spacing.

**3. Inline edit modal missing advanced fields.** The dedicated view rendered its own inline edit form containing only 5 fields (`protocol`, `listen_port`, `subnet`, `dns`, `push_routes`). The shared `OpenVPNEditModal.vue` component used by the Unified Interfaces view has all 15 fields including `server_network_ipv6`, `tun_mtu`, `description`, `autostart`, `cipher`, `auth_digest`, `compress`, `keepalive_interval`, `keepalive_timeout`, `max_clients`, `client_to_client`, and `log_verbosity`. Users editing in the dedicated view could not modify any advanced option and IPv6 pool edits were silently dropped. Fix: replaced the entire inline modal markup (172 lines) with the shared `OpenVPNEditModal` component. Both views now share one edit implementation — fixes applied to the component (v0.8.1.116 watch fix, IPv6 pre-fill) reach the dedicated view automatically.

**4. Primary provider bug also affected the dedicated OpenVPN view.** Same root cause as bug 1; resolved by the same fix to `ExitPoolConfigModal.vue` since both views instantiate the same component.

### Frontend changes

- `frontend/src/components/overlay/ExitPoolConfigModal.vue`:
  - `loadPrimaryProvider()`: route by `interfaceData.overlay_provider_vpn_type` (the provider's protocol, recorded on the client) with fallback to `props.vpnType` for legacy records.
  - New helper `getProviderVpnType()` centralises the "which protocol is the provider" decision for the label and navigation functions.
  - `getProviderType()`: returns "OpenVPN" / "WireGuard" / "IPSec" based on the provider's actual protocol instead of a never-matching string comparison on `interface_type`.
  - `navigateToProvider()`: routes to the provider's protocol-specific interfaces page (`/vpn/openvpn/interfaces/:id`, `/vpn/wireguard/interfaces/:id`, or `/vpn/ipsec/interfaces/:id`) based on the correct protocol.
- `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue`:
  - Table header padding reduced from `px-6 py-3` to `px-3 py-3` across all 10 columns.
  - Inline edit modal markup (172 lines) replaced with `<OpenVPNEditModal :open :interface-data @close @updated>` usage. The component handles prefill, validation, PUT, and loading state.
  - New `onInterfaceUpdated` handler refreshes the interface list and closes the modal after the component emits `updated`.
  - Imported `OpenVPNEditModal` component.

### Verification

- API response for an overlay-clients OpenVPN interface (OpenVPN overlay client) includes `overlay_provider_interface_id=2939` and `overlay_provider_vpn_type="wireguard"`. With the fix, the exit-pool modal now fetches `/api/v1/interfaces/2939` (WireGuard) instead of the 404-producing OpenVPN endpoint.
- The dedicated view's edit modal now opens with the shared component — all 15 form fields pre-fill from the API response, including `server_network_ipv6` and all advanced options.
- Table width visibly reduced on typical viewports (saves ~60px horizontally across the 10 header cells).

---

## v0.8.1.118 (2026-04-17)

### Fix: OpenVPN server_network stored as gateway-IP form + cross-protocol overlap + local-interface protection

**Symptoms (three related):**
1. After the v0.8.1.117 agent-to-gateway backfill, the DB stored `server_network` as the masked network address (`<OVPN mobile pool>`) instead of the Privycs-native gateway-IP form (`10.100.130.254/24`). The edit modal displayed the masked form and saving with it broke the config generator's pool-derivation logic, which expects the gateway IP as input.
2. Two VPN interfaces on the same agent could be assigned partially-overlapping IP pools (e.g., `10.100.0.0/16` alongside `10.100.5.0/24`) because the subnet-uniqueness check compared normalized strings rather than address ranges.
3. A VPN pool could be assigned a range that overlapped with the gateway's own local interface addresses (like the Hetzner public range or the eth1 management network), which would silently break routing when the tunnel came up.

**Agent changes**

- `cmd/agent/openvpn_config_introspection.go`: the `ifconfig` parser now preserves the host portion of the gateway IP when combining with the dotted-decimal netmask. A config containing `ifconfig 10.100.130.254 255.255.255.0` now produces `10.100.130.254/24` (Privycs-native form) instead of `<OVPN mobile pool>`. The `server-ipv6 fd42::/64` directive synthesizes `fd42::1/64` as the gateway-IP form for symmetry with IPv4 — OpenVPN auto-binds the server to `::1` within the pool, so this is the correct effective gateway address. Explicit `ifconfig-ipv6 <local> <remote>` is used verbatim when present.
- Helper function renamed from `networkAndMaskToCIDR` to `ipAndMaskToHostCIDR` to reflect that the host portion is kept, not masked away. New helper `ipv6NetworkToGatewayCIDR` converts `server-ipv6 NET/PFX` into `<NET>::1/PFX`.

**Gateway changes**

- `cmd/gateway/subnet_validation.go`:
  - New `subnetsOverlap(a, b)` helper does real CIDR overlap detection using `net.IPNet.Contains()` instead of exact string equality. Handles partial overlap, containment (`/16` containing a `/24`), and different storage formats of the same network (gateway-IP form vs network form).
  - `validateSubnetAvailable` rewritten to fetch every row from each protocol table and compare via `subnetsOverlap` — catches conflicts the previous exact-match implementation missed.
  - New `validateSubnetNotLocal(subnet)` helper rejects any CIDR that overlaps with the gateway's own interface addresses (global scope only — loopback and link-local are skipped). Reads `net.InterfaceAddrs()` on each call.
- `cmd/gateway/openvpn_interfaces_api.go` (HandleUpdateOpenVPNInterface): calls `validateSubnetNotLocal` for both `ServerNetwork` and `ServerNetworkIPv6` whenever they change. Combined with the existing `validateSubnetAvailable`, two different VPN interfaces can no longer claim overlapping ranges and no interface can claim a range that overlaps with a local physical IP.
- `cmd/gateway/ipsec_interfaces_api.go` (HandleCreateIPSecInterface / HandleUpdateIPSecInterface): same pair of checks added for `VirtualIPPool` and `VirtualIPPoolIPv6`.
- `cmd/gateway/interfaces_api.go` (HandleCreateInterface): same pair of checks for each address in the WireGuard interface's comma-separated `address` list.
- `cmd/gateway/interfaces_handlers_crud.go` (HandleUpdateInterface): same pair of checks for WireGuard address changes, with self-exclusion via the interface ID so keeping the current address never triggers a false conflict.

### Verification

```
POST /api/v1/ipsec/interfaces virtual_ip_pool=<OVPN mobile pool>  (OpenVPN has 10.100.130.254/24)
  -> HTTP 409 "subnet <OVPN mobile pool> overlaps with local interface address 10.100.130.254/24"

POST /api/v1/ipsec/interfaces virtual_ip_pool=203.0.113.0/29   (eth0 public range)
  -> HTTP 409 "subnet 203.0.113.0/29 overlaps with local interface address 203.0.113.7/32"

POST /api/v1/ipsec/interfaces virtual_ip_pool=10.100.150.0/24  (free)
  -> HTTP 201 Created
```

### Why this is safer than the IPSec v0.8.1.115 validation

IPSec had a specific failure mode — `start_action = trap` plus a catch-all traffic selector installed a kernel-wide xfrm policy that could drop every outgoing IPv4 packet on the host. That disaster class required dedicated validation (`validateIPSecSanity` in v0.8.1.115). OpenVPN cannot cause the same class of failure — it operates at the userland daemon level with a tun device, not at the kernel xfrm layer — so a bad OpenVPN pool is recoverable by just disabling the interface. The subnet-overlap checks added here are defence in depth: they prevent mis-configurations before they reach the agent, produce clean API error messages, and apply equally to all three VPN protocols.

### IPv6 routing and NAT on OpenVPN interfaces

Answering a diagnostic question raised during this work: when an IPv6 pool is assigned to an OpenVPN interface, the runtime routing / MASQUERADE / forwarding rules are auto-installed by existing agent machinery. `cmd/agent/websocket_agent_network_access.go` (`ensureVPNSubnetForwarding`) scans every `wg*` and `tun*` interface each time the network-access rules are synced and adds IPv6 FORWARD / MASQUERADE for any global-scope IPv6 address found. `ensureVPNSubnetRoutesInTable100` adds the table-100 route for DNS response routing. IPv6 global forwarding is enabled at agent startup via sysctl. The agent does not need a separate code path for OpenVPN IPv6 — the existing `tun*` scan already covers it as soon as the tun device acquires an IPv6 address.

---

## v0.8.1.117 (2026-04-17)

### Fix: OpenVPN server_network missing in edit modal (agent-to-gateway backfill)

**Symptom:** Clicking Edit on an existing OpenVPN interface showed empty values for `server_network` and `server_network_ipv6` even when the interface was running correctly with a real network on the agent. The edit modal's network fields showed defaults and any save operation would persist these empty values unless the user manually re-entered the network, silently wiping the existing IPv6 pool when IPv4 was re-entered alone.

**Root cause (gateway-only, not the agent):** Older Privycs create-flow code paths persisted `openvpn_interfaces` DB rows without populating the `server_network` / `server_network_ipv6` columns. The agent still received the network via the `openvpn_create_interface` WebSocket message, wrote a correct `/etc/openvpn/server/<name>.conf`, and ran the tunnel with the right configuration — the drift was purely between the agent's on-disk config and the gateway's database row. Subsequent UPDATE requests that coalesced missing optional fields with existing DB values preserved the empty string instead of learning the actual value from the agent. The API response uses `omitempty`, so an empty column produced no `server_network` field at all in JSON — which is why the edit modal had nothing to pre-fill.

**The agent had the correct values all along.** The gap was that no existing message flow carried the agent's view of the network back to the gateway. This fix introduces that return channel so the gateway can self-heal from drifted DB state without any manual intervention or migration script.

### Agent changes

- `cmd/agent/openvpn_config_introspection.go` (new): parses OpenVPN server config files from `/etc/openvpn/server/*.conf` to extract the effective `server_network` (from `server` or `ifconfig` + netmask, paired with `topology subnet`) and `server_network_ipv6` (from `server-ipv6`). Uses `execCommand("cat", ...)` because the agent runs as the unprivileged `privycs` user while config files are root-owned mode 0600.
- `cmd/agent/openvpn_log_monitor.go` (`sendFullStatusUpdate`): includes a new `interface_networks` array in every `openvpn_status_sync` message. Each entry is `{interface_name, server_network, server_network_ipv6}` derived from the on-disk config. Sent periodically alongside connected-client status, so no new message type or cadence is introduced.

### Gateway changes

- `cmd/gateway/openvpn_network_backfill.go` (new): `backfillOpenVPNInterfaceNetworks` fills `server_network` and `server_network_ipv6` columns from an agent-reported snapshot. Only updates rows where the target column is `NULL` or empty — never overwrites a non-empty DB value, so deliberate UI-driven changes remain authoritative.
- `cmd/gateway/websocket_openvpn_handlers.go` (`handleOpenVPNStatusSync`): reads the new `interface_networks` field from the sync message and invokes the backfill helper. The reconciliation is passive: every status sync cycle cross-checks the DB against the agent's on-disk view, so any row that ever had an empty network column gets healed on the next sync.

### Verification

After restart, the periodic sync from `the local agent` (fires roughly every 30 seconds) triggered the backfill on the next cycle. Gateway log:

```
Backfilled OpenVPN server_network for agent=the local agent iface=a server-role OpenVPN interface       -> <OVPN mobile pool>
Backfilled OpenVPN server_network for agent=the local agent iface=an overlay-clients OpenVPN interface       -> <OVPN shielded pool>
Backfilled OpenVPN server_network for agent=the local agent iface=an overlay-providers OpenVPN interface -> <OVPN providers pool>
OpenVPN network backfill complete for agent=the local agent: 3 field(s) repaired
```

DB after reconciliation: all three OpenVPN interfaces now carry the correct `server_network` value. The edit modal, which already correctly repopulates from the API response (fixed in v0.8.1.116), now shows the real network data. A later UI save that touches only other fields will preserve the network via the existing coalesce logic.

### Diagnosis answer to "is this a gateway or agent bug"

Gateway. The agent's on-disk config was always correct and the tunnel always ran with the right network. The gateway had stale DB rows and no mechanism to learn the correct values from the agent. Adding that return channel closes the loop.

---

## v0.8.1.116 (2026-04-17)

### Fix: OpenVPN edit modal pre-fill + port-conflict false positive on update

**Symptom:** Clicking Edit on an existing OpenVPN interface — in either the unified interfaces view or the dedicated `/vpn/openvpn/interfaces` view — opened the modal with empty form fields instead of the interface's current database values. Additionally, when editing an interface, the client-side and server-side port-conflict checks flagged the interface's current listen port as a conflict — making it impossible to save changes without picking a different port, even when the user only wanted to edit unrelated fields.

**Root cause (three independent issues):**

1. **OpenVPNEditModal.vue watched the wrong prop.** The modal used `watch(() => props.open, ...)` with `{ immediate: true }`. This fires when the modal's open state changes, but if the parent passes updated `interfaceData` after the modal is already open — or loads data asynchronously — the watch does not re-fire and the form remains at stale defaults. IPSecEditModal.vue uses the correct pattern `watch(() => props.interfaceData, ...)`.
2. **OpenVPNInterfaces.vue (dedicated view) used an inline modal with incomplete pre-fill.** The `openEditModal(iface)` function populated most form fields from the interface data but hardcoded `subnet_ipv6: ''` instead of reading `iface.server_network_ipv6`, so IPv6 pool was silently dropped on every edit.
3. **Port-conflict checks did not exclude the interface being edited.** Both the client-side `checkPortConflict()` (OpenVPNInterfaces.vue) and the server-side OpenVPN UPDATE handler (`cmd/gateway/openvpn_interfaces_api.go` HandleUpdateOpenVPNInterface) compared the new port against ALL interfaces on the agent without excluding the one being edited. Keeping the current port on an interface triggered a false conflict with itself.

### Frontend changes

- `frontend/src/components/vpn/openvpn/OpenVPNEditModal.vue`: changed the population watch to observe `props.interfaceData` instead of `props.open`, with `immediate: true` and `deep: true`. Matches the working IPSecEditModal pattern. The modal now repopulates whenever the parent swaps the edited interface or finishes an async fetch.
- `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue` (openEditModal): changed the inline pre-fill to read `iface.server_network_ipv6` into `formData.subnet_ipv6` so IPv6 pool edits persist correctly instead of being silently cleared.
- `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue` (checkPortConflict): added `iface.id !== editingInterface.value?.id` to the OpenVPN conflict predicate so the interface being edited is excluded from the check. Create flow is unaffected since `editingInterface` is null. The cross-protocol WireGuard check is left unchanged because a WireGuard interface can never self-conflict with an OpenVPN interface.

### Gateway changes

- `cmd/gateway/openvpn_interfaces_api.go` (HandleUpdateOpenVPNInterface): added explicit `validatePortAvailable()` calls for `listen_port` and `management_port` on UPDATE. Both calls pass the interface's own ID as `excludeID` so the self-exclusion is enforced at the database layer too. The check only runs when the port actually changes (`req.ListenPort != existing.ListenPort`). Previously this validation was missing entirely from UPDATE — ports could collide across interfaces without any server-side check.

### Verification

Tested against the live gateway after deploying 0.8.1.116:

| Scenario | Expected | Actual |
|----------|----------|--------|
| PUT a server-role OpenVPN interface keeping its current port 1194 | 200 OK | 200 OK |
| PUT a server-role OpenVPN interface with port 1195 (used by an overlay-clients OpenVPN interface) | 409 Conflict | 409 "port 1195 is already in use by an OpenVPN interface" |
| PUT a server-role OpenVPN interface back to 1194 | 200 OK | 200 OK |

The unified view (UnifiedInterfacesView.vue) reuses `OpenVPNEditModal` as a component, so the modal-pre-fill fix applies there without any additional changes.

---

## v0.8.1.115 (2026-04-17)

### Fix: IPSec interface validation (catastrophic configs can no longer be saved)

**Symptom:** Adding an IPv6 pool to an existing IPSec interface via the web UI killed the gateway's entire IPv4 network stack. The agent regenerated the swanctl configuration using stored database values, some of which were catastrophic (remote_addrs pointing to the gateway itself, catch-all traffic selectors, identical local/remote identities). strongSwan installed a kernel xfrm policy matching `0.0.0.0/0 -> 0.0.0.0/0` with `start_action = trap` and no matching SA, which black-holed every outbound IPv4 packet on the host.

**Root cause:** The gateway's IPSec CREATE and UPDATE REST handlers accepted any combination of `remote_addrs`, `local_id`, `remote_id`, `local_ts`, `remote_ts`, and `listen_port` without semantic validation. Input validation was limited to type checks; subnet overlap was only checked for pools that changed; port conflicts were only checked on CREATE; and IPSec's dual-port requirement (UDP 500 for IKE + UDP 4500 for NAT-T) was not enforced. The gateway relied entirely on the agent-side strongSwan/swanctl to reject invalid configurations, but strongSwan accepts many combinations that kernel-level xfrm treats as catch-all drop policies.

### Gateway changes

- `cmd/gateway/ipsec_validation.go`: new file with semantic validation for IPSec interfaces. Three sanity checks:
  - **Self-loop detection**: rejects `remote_addrs` values that resolve to the gateway itself (own hostname from `os.Hostname()`, `GATEWAY_HOSTNAME` environment variable, `GATEWAY_PUBLIC_IP`, or any global-scope IP bound to a local interface). Loopback addresses (`localhost`, `127.0.0.1`, `::1`) are also rejected. The wildcard `%any` is always allowed (road-warrior pattern).
  - **Identity collision**: rejects requests where `local_id` and `remote_id` are both set to the same value. With pubkey authentication, peer IDs must be distinguishable or cert validation becomes non-deterministic.
  - **Catastrophic trap policy**: rejects requests where `remote_ts` contains `0.0.0.0/0` or `::/0` on a roadwarrior / overlay_clients / overlay_providers interface with `start_action = trap`. This combination installs a kernel-wide xfrm policy that intercepts all IPv4 traffic; when no client SA is active, every matching packet is dropped at the xfrm layer. Road-warrior servers must use `remote_ts = ['dynamic']` so the policy is installed per-client lease instead of globally.
- `cmd/gateway/ipsec_validation.go`: new helper `validateIPSecPortAvailable()` that enforces IPSec's dual-port requirement. Checks both the configured `listen_port` (typically UDP 500) AND the NAT-T / ESP-in-UDP port (always UDP 4500 for strongSwan). Cross-protocol: rejects the configuration if either port collides with an existing WireGuard or OpenVPN interface on the same agent.
- `cmd/gateway/ipsec_interfaces_api.go` (`HandleCreateIPSecInterface`): calls `validateIPSecSanity()`, `validateSubnetAvailable()` for both IPv4 and IPv6 pools, and `validateIPSecPortAvailable()` before writing to the database. Previously CREATE checked only port and had no subnet check at all for IPSec.
- `cmd/gateway/ipsec_interfaces_api.go` (`HandleUpdateIPSecInterface`): calls `validateIPSecSanity()` on the EFFECTIVE (post-merge) config — catches cases where UPDATE restores a previously-saved broken config. Also calls `validateIPSecPortAvailable()` when the listen port changes. Previously UPDATE validated only subnet changes for pools.

### Existing catastrophic config corrected

The `a server-role IPSec interface` interface in the live database contained the broken values described above (`remote_addrs = vpn1.example.com`, identical IDs, `local_ts = 0.0.0.0/0` without `::/0`, `remote_ts = 0.0.0.0/0` instead of `dynamic`). The runtime swanctl configuration on the affected agent was repaired, and the database was updated to use the correct road-warrior pattern (`remote_addrs = %any`, distinct `local_id`, `NULL` for `remote_id` / `local_ts` / `remote_ts` so the agent falls back to safe defaults).

### Verification

Five request scenarios were tested against the new handlers:

| Request | Expected | Actual |
|---------|----------|--------|
| Create IPSec with `remote_addrs = <own IP>` | reject | 400 Bad Request — "resolves to this gateway (self-loop)" |
| Create IPSec with `remote_addrs = <own hostname>` | reject | 409 — port conflict caught first (also correct, port 500 was taken) |
| Create IPSec with `remote_ts = ['0.0.0.0/0']` + roadwarrior | reject | 400 — "installs a catch-all kernel xfrm policy" |
| Create IPSec with `local_id = remote_id = 'foo'` | reject | 400 — "local_id and remote_id must differ" |
| Create IPSec with correct road-warrior config | accept | 201 Created |

---

## v0.8.1.114 (2026-04-17)

### Fix: IPv6 through IPSec overlay exits (TCP hangs, IPv6-only tests failing on iOS)

**Symptom:** IPSec shielded clients reported that IPv6 test pages (test-ipv6.com, ipv6.google.com) showed IPv4 only. Gmail IMAP over IPv6, Microsoft Azure IPv6 endpoints, and Cloudflare IPv6 addresses all showed `SYN_SENT UNREPLIED` in conntrack — TCP SYNs left the tunnel but no SYN-ACK ever returned. UDP/QUIC over IPv6 worked. The issue appeared after v0.8.1.111 fixed the equivalent IPv4 bug; the IPv6 path had the same design but two additional gaps.

**Root cause (two issues):**

1. `getVPNIPv6Subnets()` in `cmd/agent/overlay_endpoint_routes.go` only collected IPv6 subnets from WireGuard interfaces (wg*). IPSec has no kernel interface (xfrm-based), so its IPv6 VIP pool (`fd63:43:45::/64`) was never discovered and never installed as a return route in overlay namespaces. Decapsulated reply packets destined for IPSec-assigned client IPv6 addresses fell back to the namespace default route and got sent back out through the overlay tunnel — silent drop, 30s TCP timeout.

2. The main-netns IPv6 MASQUERADE rule for IPSec VIP pools (`ensureVIPSubnetMasqueradeIPv6` in `cmd/agent/websocket_agent_overlay_client_routing.go`) was installed without an `-o` output-interface restriction. This was the correct design for direct xfrm traffic on Proxmox LXC (where the output interface may not be set when xfrm-decapsulated packets traverse nat POSTROUTING), but it matched too broadly: when an IPSec client is also an overlay client, the packet is routed through policy routing into an overlay namespace via the host-side veth (v0-*). The MASQUERADE rule matched this path too and rewrote the source from `fd63:43:45::1` to the main-netns eth0 IPv6 BEFORE the packet entered the namespace. Inside the namespace, the reply would then be un-NAT'd back to the eth0 IPv6 — an address the namespace has no specific route for — and fall through to the overlay tunnel default route (silent drop). The IPv4 path was not affected because its MASQUERADE rule uses `-o eth0` which excludes veth output naturally.

**Verification before fix:** Live tcpdump inside the overlay-exit namespace captured zero packets with source `fd63:43:45::/64` (the IPSec IPv6 pool). Instead, packets arrived at the namespace's host-side veth with source rewritten to the main-netns eth0 IPv6, proving pre-MASQUERADE had already happened in the main netns. Main-netns conntrack showed 35-55 `SYN_SENT UNREPLIED` entries for IPv6 TCP destinations and zero `ESTABLISHED` entries for any IPv6 TCP connection from the IPSec VIP.

**Verification after fix:** Same tcpdump filter inside the namespace captured 558 packets in 15 seconds of bidirectional IPv6 IMAP traffic with source `fd63:43:45::1` and corresponding ACKs from the destination.

### Agent changes

- `cmd/agent/overlay_endpoint_routes.go`: extended `getVPNIPv6Subnets()` to also collect IPv6 subnets from IPSec VIP pools via `m.agent.detectIPSecPoolSubnets()`, filtering for IPv6 results (`ip.To4() == nil`). This mirrors the IPv4 version and ensures all protocol stacks are covered equally. Overlay namespaces now receive return routes for `fd63:43:45::/64` during reboot recovery, fresh namespace creation, and periodic refresh.
- `cmd/agent/websocket_agent_overlay_client_routing.go`: extended `ensureVIPSubnetMasqueradeIPv6()` to install two ordered rules in the nat POSTROUTING chain instead of one. Rule 1 is a RETURN with `-o v0-+` match that skips MASQUERADE for all traffic destined into an overlay-veth output interface (overlay namespace entry). Rule 2 is the existing MASQUERADE without `-o` restriction, which catches all other outputs including direct xfrm paths where the output interface may not be set on Proxmox LXC. The ordering is enforced: RETURN is inserted at position 1, MASQUERADE is appended. Function docstring expanded to document the rationale.

### Architectural note: why IPv4 worked but IPv6 did not

The IPv4 MASQUERADE rule for IPSec VIP pools was traditionally installed with `-o eth0` because IPv4 xfrm behavior on Proxmox LXC did not exhibit the "output interface unset" symptom. The IPv6 rule was installed without `-o` specifically to work around that symptom. The unintended side effect was that the IPv6 rule matched v0-* output too, producing the pre-MASQUERADE bug described above. The fix preserves the intent of both rules (xfrm compatibility for direct traffic, no pre-MASQUERADE for overlay traffic) by splitting the concerns into two explicit rules.

---

## v0.8.1.111 (2026-04-17)

### Fix: Missing IPv4 return routes in overlay namespaces (30-second TCP hangs)

**Symptom:** Shielded WireGuard and OpenVPN clients experienced 30-second delays loading many websites. The delays were especially visible after a container restart that followed recent IPSec IPv6 experiments. Various sites and Microsoft Azure endpoints would hang for ~30 seconds before finally loading (or silently timing out). The issue affected both new and existing TCP connections and reproduced from iOS Safari, Android, and desktop browsers connected through shielded interfaces.

**Root cause:** Overlay namespaces (the per-exit-point network namespaces used for WireGuard Mullvad exits, OpenVPN provider exits, and domain-routing targets) lacked IPv4 return routes for the VPN client subnets. When a reply packet arrived from the internet and strongSwan/WireGuard/OpenVPN inside the namespace un-NAT'd the destination back to a client IP like `<WG shielded VIP>`, the namespace had no specific route for `<WG shielded pool>`. The packet fell back to the namespace's default route (the overlay tunnel itself) and was sent BACK out through the tunnel instead of returning via the veth pair to the host's main netns. This caused silent drops; the client's TCP stack retransmitted SYNs until the 30-second timeout, after which the kernel gave up. The issue was most visible for domain-routing rules that send one peer's traffic (e.g. Microsoft/Azure destinations) through a namespace that was not that peer's configured overlay exit, but it equally affected direct overlay traffic whenever the namespace's veth return routes were missing or stale.

**Verification (before fix):** Packet capture showed `8` SYN-ACK packets arriving at `the home overlay namespace` inside `ns-the home overlay namespace`, but `0` packets reaching `v1-83239` (the veth back to host). The namespace's route table contained only `<gateway LAN /24> via <veth gateway> dev v1-83239` (DNS subnet) — no route for `<WG shielded pool>` (an overlay-clients WireGuard interface client subnet) or any other VPN client subnet. `ip route get <WG shielded VIP>` in the namespace returned `dev the home overlay namespace src <client native LAN IP>` — meaning reply packets were routed back into the WireGuard tunnel instead of via veth. The working Mullvad namespace `ns-another overlay exit` had the correct route `<WG shielded pool> via <veth gateway> dev v1-32927`, proving the fix was already present in some namespaces but missing in others due to inconsistent setup code.

**Fix:** Added a new IPv4 return-route management system in `cmd/agent/overlay_endpoint_routes.go` that mirrors the existing `ensureNamespaceIPv6Routing` logic. The implementation is protocol-agnostic and discovers the veth interface inside each namespace by scanning for any `v1-*` link, which supports both WireGuard (`v1-<peerID>`) and OpenVPN (`v1-ovpn-<exitID>`) naming schemes without hardcoding either.

### Agent changes

- `cmd/agent/overlay_endpoint_routes.go`: added `ensureNamespaceIPv4Routing(namespace, vethHostIP)` which iterates all VPN client subnets on the agent and installs return routes via the namespace's veth. Routes already pointing to the correct veth are skipped; routes missing or misdirected are set via `ip route replace`. Uses `ip route replace` for idempotency so the function can be called repeatedly without side effects.
- `cmd/agent/overlay_endpoint_routes.go`: added `getVPNIPv4Subnets()` which collects VPN client subnets from three sources: WireGuard interfaces (`wg*`) in the main netns, OpenVPN interfaces (`tun*`) in the main netns, and IPSec VIP pools via `swanctl --list-pools`. The function uses the existing `ipToSubnet()` helper on WebSocketAgent to correctly round `/32` WireGuard gateway IPs (privycs convention for shielded interfaces) to the conventional `/24` client subnet.
- `cmd/agent/overlay_endpoint_routes.go`: added `findNamespaceVeth1(namespace)` which scans a namespace for its single `v1-*` interface. Unlike the previous approach of calculating the veth name from peerID, this discovers the actual name, working transparently for both WireGuard (`v1-<peerID>`) and OpenVPN (`v1-ovpn-<exitID>`).
- `cmd/agent/overlay_endpoint_routes.go`: added `getVethHostIPForNamespace(namespace)` which pairs the discovered `v1-*` to its host-side `v0-*` peer and reads the IPv4 address from the host interface. This allows callers (especially the OpenVPN recovery path) to call `ensureNamespaceIPv4Routing` without pre-computing the host veth IP; the function auto-discovers it.
- `cmd/agent/overlay_endpoint_routes.go`: added `RefreshAllNamespaceReturnRoutes()` which enumerates every `ns-*` network namespace on the host and refreshes both IPv4 and IPv6 return routes. Used for dynamic updates when a new VPN interface is added while the agent is running, so existing namespaces learn about the new subnet without requiring agent restart.
- `cmd/agent/overlay_endpoint_routes.go`: extended `ensureEndpointRouteForRunningNamespace()` with a new Step 5 that calls `ensureNamespaceIPv4Routing` during reboot recovery for every running WireGuard namespace.
- `cmd/agent/overlay_startup.go`: extended the WireGuard `startNamespace()` flow with a new Step 11 that calls `ensureNamespaceIPv4Routing` immediately after WireGuard comes up in a fresh namespace.
- `cmd/agent/ovpn_overlay_startup.go`: extended the OpenVPN `startExit()` flow with a new Step 13 that calls `ensureNamespaceIPv4Routing` (via the shared OverlayStartupManager on WebSocketAgent) after the namespace's NAT MASQUERADE rules are in place.
- `cmd/agent/ovpn_overlay_startup.go`: extended the OpenVPN startup-sync loop so that already-running OpenVPN exits (detected after agent restart) also get their return routes refreshed — not just newly-started ones. This closes the gap where agent restart would leave old running OpenVPN namespaces without return routes.
- `cmd/agent/websocket_agent_network_access.go`: added a goroutine-based call to `RefreshAllNamespaceReturnRoutes()` in `applyNetworkAccessRules()`, the handler that runs when the gateway synchronizes network access rules. This is the natural hook for "a new interface was added" events: whenever the gateway sends updated access rules (typically after an interface change), the agent refreshes return routes across all overlay namespaces asynchronously to avoid blocking the sync acknowledgment.

### Coverage verification (after fix)

123 overlay namespaces tested after agent restart with build 1208. All 123 namespaces (both WireGuard-based Mullvad exits and OpenVPN-based Private Internet Access exits) have correct IPv4 return routes for all 7 VPN client subnets on the agent: `<WG mobile pool>` (a server-role WireGuard interface), `<WG routing pool>` (a routing WireGuard interface), `<WG shielded pool>` (an overlay-clients WireGuard interface), `<OVPN provider pool>` (<OVPN tun device> OpenVPN), `<OVPN shielded pool>` (<OVPN tun device> OpenVPN), `<IPSec mobile pool>` (IPSec a server-role IPSec interface pool), `<IPSec shielded pool>` (IPSec an overlay-clients IPSec interface pool). Active packet capture showed SYN-ACK replies flowing correctly through the veth return path with ~45ms RTT instead of 30-second timeouts.

### Unrelated cleanup (rolled in)

- `cmd/agent/ipsec_commands.go`: removed leftover xfrmi-based IPSec experiment code that was reverted in a previous session but whose call sites were still present. The xfrmi approach (route-based IPSec with `XFRMA_OUTPUT_MARK`) was abandoned in favor of policy-based xfrm with `set_mark_in` because xfrmi introduced SA state issues on Proxmox LXC. The `ensureXfrmiInterface` calls in `ipsecCreateInterfaceCommand` and `ipsecUpdateInterfaceCommand` are removed, along with the companion helper code no longer referenced.
- `cmd/agent/websocket_agent_overlay_client_routing.go`: clarified `ensureVIPSubnetMasqueradeIPv6()` to document why the IPv6 VIP MASQUERADE rule has no `-o eth0` qualifier. On Proxmox LXC, xfrm-decapsulated IPv6 packets may not have the output interface set when traversing nat POSTROUTING, so `-o eth0` would miss policy-based xfrm traffic. The rule intentionally matches all outgoing interfaces.

### Architectural note: domain routing is global, not per-peer

As observed while investigating this bug: domain routing rules (e.g. the "Microsoft 365 / Azure" group routing all Microsoft traffic through the home network) take effect for ALL peers on the agent, not just the peer who owns the exit. `ip rule` priority 750 (domain routing) beats priority 1000 (per-peer overlay routing), so a domain routing rule globally overrides any peer's configured overlay exit for matching destinations. This is by design (consistent Microsoft/Teams/Outlook origin IP across all peers avoids MFA prompts and session-cookie invalidation), but it means a broken namespace for a domain-routing target affects every peer whose traffic is pulled into that namespace.

---

## v0.8.1.110 (2026-04-16)

### Feature: Complete VPN Interface Edit System Overhaul
- Fixed OpenVPN edit modal: `tun_mtu` and `description` were displayed in the form but silently discarded by the backend (fields existed in API types but not in the database). Added DB migration 127 to create the missing columns. Both fields now persist correctly on save.
- Fixed OpenVPN edit modal: added `server_network_ipv6` field for dual-stack configuration. Previously IPv6 was only configurable during interface creation, not editing.
- Fixed OpenVPN backend update handler: `server_network_ipv6` is now sent to the agent via WebSocket and correctly coalesced with existing values during updates.
- Fixed IPSec edit modal: added `virtual_ip_pool_ipv6`, `local_ts`, `remote_ts`, `ike_lifetime`, `esp_lifetime`, `mobike`, and `encap` fields. These were all stored in the database but had no edit UI.
- Fixed IPSec update handler: the WebSocket message sent to agents now merges request values with existing DB values instead of sending nil for unset optional fields. Previously, updating a single field (e.g., restart_required) would wipe all other fields in the agent config because nil pointer values were passed through without coalescing.
- Fixed IPSec API response: now includes `virtual_ip_pool_ipv6`, `local_ts`, `remote_ts`, `ike_lifetime`, `esp_lifetime`, `dpd_delay`, `dpd_timeout`, `mobike`, `encap`, and `address` fields that were stored but not returned.

### Feature: Smart Restart Logic (DB-only vs Config Changes)
- WireGuard: editing description or autostart no longer triggers a full `wg-quick down/up` cycle. The handler compares config-affecting fields (listen_port, mtu, address, dns, hooks) against existing values and skips the agent command when only DB-only fields changed.
- OpenVPN: config-affecting changes (listen_port, protocol, server_network, cipher, tun_mtu) now trigger a synchronous agent command with 30-second timeout instead of fire-and-forget async. Non-config changes (description, autostart, keepalive) are sent async.

### Feature: Cross-Protocol Subnet Validation
- New `validateSubnetAvailable()` checks IPv4 and IPv6 subnets across all three protocol tables (WireGuard address, OpenVPN server_network/server_network_ipv6, IPSec virtual_ip_pool/virtual_ip_pool_ipv6) before allowing interface creation or update. Prevents the same subnet from being assigned to multiple interfaces on the same agent.

### Feature: Configurable OpenVPN Tunnel MTU
- OpenVPN tunnel MTU is now configurable per interface (default 1420) instead of hardcoded. The value is stored in the database, sent to the agent in the update command, and applied in the generated server config. Overlay clients still default to 1320 for double encapsulation if no custom value is set.

### Feature: IPSec Route-Based VPN (xfrmi Interfaces)
- Switched IPSec from policy-based xfrm to route-based xfrm with xfrmi virtual interfaces. Each IPSec interface gets its own `xfrm-<id>` netdevice with a unique `if_id`. Decapsulated traffic now appears on a real interface instead of being invisible on eth0. This fixes IPv6 MASQUERADE on Proxmox LXC containers where policy-based xfrm packets bypass the netfilter nat POSTROUTING chain entirely.
- `set_mark_in` is now applied to ALL IPSec child SAs (previously only overlay_clients). Forces fresh FIB lookup after xfrm decapsulation for correct routing and NAT behavior.
- IPSec pool routes (IPv4 and IPv6) and table 100 DNS response routes now point to the xfrmi interface instead of eth0.

### Feature: IPSec IPv6 Dual-Stack Pool Support
- IPv6 pool configuration in swanctl now includes DNS servers and DNS domain attributes (IKEv2 attributes 25, 28674, 28675), matching the IPv4 pool. Previously the IPv6 pool had no DNS configuration, so clients could not resolve domains over IPv6.
- `detectIPSecPoolSubnets()` now detects both IPv4 and IPv6 pools from `swanctl --list-pools` output. Previously only IPv4 pools were detected, causing missing table 100 routes, FORWARD rules, and MASQUERADE rules for IPv6.

### Feature: Hourly Log Rotation Enforcement
- Agent log rotation handler now creates `/etc/cron.hourly/<service>-logrotate` scripts alongside logrotate config files. The system logrotate cron runs only once daily, which means `maxsize` is only evaluated once per day. With the hourly cron, maxsize is checked every hour, preventing fast-growing logs (e.g., Suricata eve.json at 6+ GB/day) from filling the disk between daily rotations.
- Cron scripts are automatically removed when a service's log rotation is disabled.

### Feature: Disk Usage Warning on Sites Page
- Sites view now displays a pulsing red exclamation triangle icon next to agent names when disk usage exceeds 90%. Hover shows the exact percentage (e.g., "Disk usage critical: 95%").

### Fix: OpenVPN Interface List Query (SQL Scan Mismatch)
- Fixed critical bug where the OpenVPN interface list query returned "expected 63 destination arguments in Scan, not 61" after the tun_mtu/description columns were added to the SELECT query but not to the multi-row scan function. This broke the entire metrics pipeline for all agents since OpenVPN interface loading failed on every metrics cycle.

### Fix: Suricata Log Disk Overflow on agent-privycs-edge2
- Root cause: Suricata eve.json grew 6+ GB/day, but logrotate only ran once daily via /etc/cron.daily. The maxsize directive was never checked between daily runs. Fixed by adding stats.log to the rotation config (was missing entirely at 1.2 GB), reducing maxsize to 200 MB, and installing hourly cron enforcement.

### Migration: OpenVPN Schema Extension
- Added `ensureOpenVPNExtendedSchema()` to gateway startup that creates `tun_mtu` and `description` columns via `ALTER TABLE ADD COLUMN IF NOT EXISTS`. Ensures both fresh installs and upgrades have the required columns without depending on manual SQL migration execution.

### Infrastructure: Proxmox LXC IPv6 NAT Requirement
- Documented that `ip6table_nat` kernel module must be loaded on the Proxmox host for IPv6 NAT to work in LXC containers. Added to persistent modules via `/etc/modules-load.d/ip6table_nat.conf`. Without this module, ip6tables nat rules are accepted but never executed.

---

## v0.8.1.108 (2026-04-15)

### Fix: DNS Resolution for All VPN Clients (Dual-Stack)
- Fixed DNS response routing for non-overlay OpenVPN and IPSec clients. DNS queries were sent through the tunnel and resolved by the DNS server, but responses were routed via the wrong interface (default gateway instead of the tunnel interface). Root cause: the DNS response routing table (table 100) was missing routes for OpenVPN tun interfaces and was only populated during the initial DNS sync, before OpenVPN/IPSec interfaces were fully started. Table 100 routes are now also refreshed during every network access sync cycle to catch late-starting interfaces.
- Added IPv6 routes to DNS response routing table (table 100) for all WireGuard interfaces with global IPv6 addresses. Previously only IPv4 routes were added.
- Added IPv6 DNS DNAT rules to redirect VPN client DNS queries to dnsmasq's IPv6 listen address. Previously IPv6 DNS was redirected to CoreDNS (port 5353) via per-interface REDIRECT rules, bypassing dnsmasq's domain routing logic. Now all DNS traffic (IPv4 and IPv6) flows through dnsmasq first, which forwards internal VPN domains to CoreDNS and applies domain-based routing rules for external queries.

### Fix: IPv6 IPSec Pool Firewall Rules
- Added automatic FORWARD ACCEPT and MASQUERADE rules for IPSec IPv6 pools (e.g., <IPSec shielded ULA>/112) detected from strongSwan pool configuration. Previously only IPv4 IPSec pools were covered. The pool parser now correctly determines IPv6 prefix length based on pool size (/112 for typical VPN pools, /64 for large pools).

### Fix: IPSec Mobile Interface Configuration
- Configured a server-role IPSec interface with virtual IP pool <IPSec mobile pool>, DNS servers (<gateway DNS IP>, <upstream DNS IP>), and proper traffic selectors (remote_ts = dynamic). Previously the interface had no pool, preventing clients from obtaining virtual IPs.

---

## v0.8.1.107 (2026-04-14)

### Fix: Internet Access for Non-Overlay VPN Clients (WireGuard, OpenVPN, IPSec)
- Fixed internet connectivity for non-overlay (non-shielded) VPN clients across all three protocols. Clients could connect to the VPN and reach internal networks, but internet-bound traffic was blocked. Shielded/overlay clients were unaffected.
- Root cause: the network access control firewall chain blocked traffic to destinations not in the access control matrix. Overlay clients had a bypass rule for their exit tunnel, but non-overlay clients had no equivalent rule for direct internet routing.
- Agent now automatically ensures FORWARD ACCEPT and MASQUERADE rules for all VPN subnets on every network access sync. Covers WireGuard interfaces (wg*), OpenVPN interfaces (tun*), and IPSec pools (detected via strongSwan pool configuration). Rules are idempotent and added before the access control chain.
- IPv6 dual-stack: FORWARD and MASQUERADE rules are applied for both IPv4 and IPv6 VPN subnets.
- IPv6 MASQUERADE in the WireGuard config generator is now always active when an IPv6 address is configured (previously behind an optional flag).

### Fix: OpenVPN Interface Port Conflict
- Fixed OpenVPN interface a server-role OpenVPN interface that failed to start due to a port conflict. Two interfaces were configured on the same listen port and management port. The overlay provider interface (virtual, no physical process needed) was disabled, freeing the ports for the actual server interface.
- Added cross-protocol port validation when creating new VPN interfaces. The system now checks WireGuard, OpenVPN, and IPSec port tables on the same agent before allowing interface creation, preventing future port collisions.

### Fix: OpenVPN Client Certificate Key Usage
- Regenerated OpenVPN client certificates with proper X.509 Key Usage and Extended Key Usage extensions required by OpenVPN 2.7+. New certificates include `keyUsage = digitalSignature` and `extendedKeyUsage = clientAuth`. Clients must download a new profile after regeneration.

### Fix: IPSec Mobile Interface Configuration
- Configured the IPSec mobile interface (a server-role IPSec interface) with a virtual IP pool (<IPSec mobile pool>), DNS servers, and proper traffic selectors. Previously the interface had no pool configured, preventing clients from obtaining a virtual IP.

---

## v0.8.1.106 (2026-04-14)

### Blog: Five Types of VPN Networks
- New blog post explaining the five VPN network routing concepts: Server Networks (AllowedIPs / split tunnel), Peer Networks (site-to-site routing), Exit Networks (overlay privacy providers), Bypass Networks (server-side exit skip), and Excluded Networks (client-side CIDR subtraction). Includes practical enterprise examples, security comparison table, and Mermaid diagrams with Privycs color scheme.
- Added Mermaid diagram rendering support to BlogPostPage.vue. Installed `mermaid` npm package and added `renderMermaidDiagrams()` function that finds `language-mermaid` code blocks after markdown parsing and renders them as SVG via `mermaid.render()`. Dark/light theme aware.

### Feature: WireGuard Excluded Networks (CIDR Subtraction)
- New "Excluded Networks" feature for WireGuard peers allows excluding specific networks from the VPN tunnel. When a full-tunnel peer has excluded networks configured, the system auto-calculates AllowedIPs by subtracting the excluded CIDRs from `0.0.0.0/0` and `::/0` using binary CIDR arithmetic. Traffic to excluded networks uses the client's local gateway instead of the VPN.
- Shared CIDR utility (`cidr_utils.go`): `subtractCIDRShared()`, `splitCIDRInHalfShared()`, `subtractMultipleCIDRs()`, and `calculateExcludedAllowedIPs()` -- extracted from IPSec mobile profiles and extended with IPv6 support. Both IPv4 and IPv6 exclusions handled correctly.
- Config generator (`wireguard_client_config.go`): queries `peer_bypass_networks` table with `network_type = 'excluded'` for the peer. Only applies when AllowedIPs would be `0.0.0.0/0, ::/0` (full tunnel). Split tunnel peers are unaffected.
- Peer edit modal (`WireGuardPeerEditModal.vue`): ExcludedNetworkSelector component shown when tunnel mode is "Full Tunnel" for all interface roles (server, standard, routing, overlay_clients). Loads existing excluded networks on open, saves via diff-based add/delete on submit.
- Add Extended Peer modal (`AddExtendedPeerModal.vue`): ExcludedNetworkSelector added, visible for full tunnel mode. Excluded networks saved after peer creation via API. Template application loads excluded_networks from template.
- Add From Template modal (`AddFromTemplatePeerModal.vue`): applies excluded_networks from template after peer creation.
- Template editor (`AddSimpleTemplateModal.vue`): ExcludedNetworkSelector in template creation form, included in save payload.
- Backend templates: new `excluded_networks TEXT[]` column on `peer_templates` table (migration 126). `PeerTemplate` entity and `CreateTemplate`/`UpdateTemplate` use cases updated. All template SQL queries (INSERT, SELECT, UPDATE) include excluded_networks.
- Reuses existing infrastructure: `peer_bypass_networks` table with `network_type = 'excluded'`, `overlayClientRoutingApi.js` excluded network CRUD functions, `ExcludedNetworkSelector.vue` component. Zero new API endpoints needed.

---

## v0.8.1.102 (2026-04-14)

### Feature: Connect on Demand (Desktop + Android)
- Replaced the simple "Auto-connect on start" toggle with a network-aware Connect on Demand system. VPN connects and disconnects automatically based on network conditions with granular control over when the tunnel should be active.
- **Network trigger selection:** WiFi only, Mobile only, or WiFi and Mobile. The VPN activates only when the device is connected to the selected network type.
- **SSID filtering (WiFi):** Three modes -- All SSIDs (connect on any WiFi), Only these SSIDs (connect only when on specific networks, e.g. untrusted public WiFi), Except these SSIDs (connect on all WiFi except trusted home/office networks). SSID matching is case-insensitive.
- **Desktop implementation:** Cross-platform network monitor (`network_monitor.go`) polls every 5 seconds using platform-specific SSID detection: `nmcli` (Linux), `airport -I` (macOS), `netsh wlan show interfaces` (Windows). Live status display in Settings showing current SSID, network type, and rule evaluation result.
- **Android implementation:** `NetworkMonitor.kt` using `ConnectivityManager.registerDefaultNetworkCallback()` for real-time network change detection and `WifiManager.getConnectionInfo().ssid` for SSID identification. Material 3 UI with SegmentedButtons for trigger and SSID mode selection, InputChips for SSID list management.
- **Backward compatible:** Existing `auto_connect_on_start = true` is automatically migrated to `connect_on_demand.enabled = true` with `trigger = wifi_mobile` and `ssid_mode = all`.
- Settings stored in `settings.json` (desktop) and DataStore Preferences (Android). Both platforms share the same data model: `ConnectOnDemandSettings { enabled, trigger, ssidMode, ssidList }`.

---

## v0.8.1.101 (2026-04-13)

### Fix: Desktop Client API Key Input Window Flicker (Windows)
- The API Key input field in desktop client Settings used `type="password"`, which triggered the Windows Credential Manager autofill overlay in WebView2 (Wails runtime). This caused windows to repeatedly open and close when the field received focus.
- Changed to `type="text"` with CSS `-webkit-text-security: disc` to display dots like a password field without triggering OS credential manager detection. Added `autocomplete="off"`, `data-form-type="other"`, and disabled spellcheck/autocorrect/autocapitalize to suppress all autofill heuristics.

### Fix: Desktop Client Gateway Configs Auto-Load
- Gateway configs panel now automatically loads configs when first opened (clicking the "Gateway" button). Previously required an additional click on "Refresh" after opening the panel. Subsequent opens reuse the cached list; Refresh button still available for manual reload.

---

## v0.8.1.99 (2026-04-13)

### Feature: API Keys Management Tab (Access Control)
- New "API Keys" tab under `/access-control/api-keys` with full CRUD for managing API keys across all users. Implemented as standalone `ApiKeysTab.vue` component following the existing AccessControlView tab architecture.
- Four stat cards: Total API Keys, Active Keys (non-revoked/non-expired), Total Requests (aggregated usage), Users With Keys (distinct users with active keys). Cards follow the existing stat card pattern with color-coded bottom bars and icon backgrounds.
- Keys list shows: key name, prefix (`pvcs_xxx...`), scope badges (read=green, write=yellow, admin=red), revoked badge, user email, request count, last used, expiry, creation date. All timestamps displayed as relative time.
- Create Key modal with HeadlessUI components: User dropdown (Listbox with all active users sorted alphabetically), key name input, scope checkboxes (read/write/admin), expiration dropdown (Never, 30d, 90d, 180d, 1y, 2y).
- Newly created key displayed in success banner with copy-to-clipboard button. Key shown only once after creation.
- Revoke button with confirmation dialog. Soft-delete (revoked_at timestamp).
- Admin can create API keys for any user via `user_id` parameter in `POST /api/v1/auth/api-keys`. Non-admin users can only create keys for themselves. Target user existence verified before creation.
- Backend `listAllAPIKeys()` now JOINs with users table to include `user_email` in the response for the admin key list.
- JSON field `key_prefix` (renamed from `prefix`) for consistent naming with frontend expectations.

### Feature: Desktop Client Import Button Fix
- Renamed "Import & Connect" button to "Import Config" in AddConnectionView. No auto-connect behavior on import.

---

## v0.8.1.94 (2026-04-13)

### Feature: User Self-Service Config API (API Key Authentication)
- New endpoint `GET /api/v1/connect/my-configs` returns all VPN configurations belonging to the authenticated user. Lists WireGuard peers (with stored private key), OpenVPN clients (non-revoked), and IPSec connections. Returns peer name, protocol, interface, agent, VPN IP, and status for each config.
- New endpoint `GET /api/v1/connect/my-configs/{protocol}-{id}` downloads a specific configuration with all secrets (private key, preshared key, certificates) -- identical to the admin download button in the web UI. Supports `wireguard-{id}`, `openvpn-{id}`, and `ipsec-{id}` formats. IPSec supports `?format=android` for .sswan profiles (default: iOS .mobileconfig).
- Both endpoints accept API Key authentication (`Authorization: Bearer pvcs_...`) in addition to JWT. The API Key is validated via the existing `api_keys` table and resolves to a `user_id`. Users can only access their own configurations -- ownership verified via `user_id` column in `wireguard_peers`, `openvpn_clients`, and `ipsec_connections` tables.
- WireGuard configs include: decrypted private key (AES-256-GCM), preshared key, server public key, endpoint with FQDN resolution, AllowedIPs (split/full tunnel), DNS from agent config, MTU (1420 standard / 1340 shielded), persistent keepalive, NAT traversal info.
- OpenVPN configs include: complete .ovpn file with embedded CA certificate, client certificate, and client private key.
- IPSec configs include: signed .mobileconfig (iOS) with PKCS#12 bundle, or .sswan (Android) with certificate chain.

### Feature: Desktop Client Gateway Sync
- Desktop client Settings now includes a "Privycs Gateway" section with Gateway URL and API Key input fields. API Key is stored locally in `settings.json` with restricted file permissions.
- "Verify & Sync" button validates the API Key against the gateway and displays the authenticated username and config count.
- Connections view shows a "Gateway" button (visible when API key is configured) that opens an overlay panel listing all available configs from the gateway. Each config shows protocol icon, peer name, interface, and VPN IP.
- Per-config "Import" button downloads the full configuration (with decrypted secrets) and imports it as a local connection. The Go backend builds a valid .conf file from the JSON API response including PrivateKey, PresharedKey, Address, DNS, MTU, Endpoint, AllowedIPs, and PersistentKeepalive.
- Authenticated username displayed in the app header next to the Privycs logo.
- Import button text changed from "Import & Connect" to "Import Config" (no auto-connect on import).

---

## v0.8.1.93 (2026-04-13)

### Production Readiness: Structured Logging Migration (Block 3)
- Migrated all 3357 `log.Printf`/`log.Println`/`log.Fatalf` calls across 336 Gateway source files to the structured `pkg/logger` package. Zero `log.Printf` calls remain in non-test Gateway code.
- Log level prefixes automatically mapped to structured levels: `log.Printf("ERROR: ...")` to `logger.Error(...)`, `log.Printf("WARNING: ...")`/`log.Printf("WARN: ...")` to `logger.Warning(...)`, `log.Printf("INFO: ...")` to `logger.Info(...)`, `log.Printf("DEBUG: ...")` to `logger.Debug(...)`, `log.Printf("SUCCESS: ...")` to `logger.Info(...)`.
- `log.Println(...)` mapped to `logger.Info(...)`, `log.Fatalf(...)` mapped to `logger.Error(...)`.
- Import statements updated in all 336 files: added `"github.com/hoep/privycs/pkg/logger"`, removed unused `"log"` imports where no direct `log.New`/`log.SetOutput` usage remained.
- Gateway logs now use consistent structured format: `2026/04/13 13:40:17 [INFO] gateway: message` instead of the previous unstructured `2026/04/13 13:40:17 INFO: message`.
- Log-level filtering now works across the entire Gateway codebase. Setting the global log level to WARNING suppresses all INFO and DEBUG messages, reducing log volume in production.
- The Agent already used `pkg/logger` (2208 calls). Both Gateway and Agent now share the same logging infrastructure with identical format and level semantics.
- This completes Block 3 of the Antigravity production readiness audit. All three blocks are now done: Block 1 (context propagation, 847 DB calls), Block 2 (error swallowing fix, 6 auth paths), Block 3 (structured logging, 3357 calls).

---

## v0.8.1.92 (2026-04-13)

### Legal Compliance: Impressum, Datenschutzerklaerung, DSGVO
- Added Impressum page (`/docs/impressum`) compliant with Austrian ECG SS 5 and MedienG SS 25. Contains the operator name (Privycs Maintainer), address, contact, business purpose and liability disclaimer.
- Added Datenschutzerklaerung (`/docs/datenschutz`) compliant with DSGVO Art. 13/14. Documents: server logfiles (30-day retention), localStorage usage (theme preference only, no cookies), no tracking/analytics, no third-party services, Privycs platform data processing, data subject rights (Art. 15-21), complaint right with Austrian DSB, and security measures (TLS 1.3, Hetzner ISO 27001).
- Added Legal section to documentation sidebar navigation in `docs.js`.
- Added footer links to Impressum and Datenschutz on the landing page with copyright notice.

### DSGVO Fix: Google Fonts Self-Hosting
- Removed external Google Fonts loading from `index.html`. Previously, every page visit sent the user's IP address to Google servers (fonts.googleapis.com, fonts.gstatic.com) without consent -- a DSGVO violation per EuGH ruling on Google Fonts (LG Muenchen I, Az. 3 O 17493/20).
- Downloaded Inter (weights 300-700) and Fira Code (weights 400-500) font files and now serve them locally from `/fonts/`. Zero external requests to third-party servers.
- Updated Datenschutzerklaerung to reflect that no external services are used.

### Fix: Desktop App Release Workflow (copy-previous job)
- Fixed `copy-previous` job in `desktop-release.yml` that failed with "release not found" when copying desktop artifacts from a previous release. The per-asset download-and-upload loop had no error tolerance on the upload step -- a single GitHub API timeout or missing `.sha256` file aborted the entire job.
- Replaced individual `gh release download --pattern "name"` calls with a single bulk download `gh release download --pattern "privycs-vpn-*"` that fetches all available artifacts at once.
- Upload loop now counts successes and failures instead of aborting on first error. Job only fails if zero artifacts could be uploaded despite downloads being available.
- Added download count logging and artifact listing for better CI debugging.

---

## v0.8.1.91 (2026-04-13)

### Fix: Shielded/Overlay Clients Internet Access Blocked by Default-Deny
- The per-client catch-all DROP rule introduced in v0.8.1.89 blocked ALL traffic not matching an explicit ACCEPT, including internet-bound traffic routed through overlay exit namespaces. Shielded clients (an overlay-clients WireGuard interface/another overlay-clients WireGuard interface) lost all internet connectivity because their traffic to external destinations (e.g., 8.8.8.8) did not match any internal network CIDR in the access_control_matrix and was dropped before reaching the overlay tunnel.
- Root cause: iptables FORWARD chain evaluates PRIVYCS-ACCESS before the kernel routes the packet to the veth pair (v0-*) leading into the overlay namespace. The per-client DROP at `-s client_ip -j DROP` fires before the packet reaches the overlay exit path.
- Fix: Added a single wildcard rule `-A PRIVYCS-ACCESS -o v0-+ -j ACCEPT` placed after DNS rules but before per-client rules. The iptables `+` suffix matches all interfaces starting with `v0-` (host-side veth pairs connecting to overlay namespaces). This allows internet exit traffic to pass while internal network access remains controlled by per-client ACCEPT/DROP rules.
- Agent detects overlay veth presence via `hasOverlayVethInterfaces()` which checks for any `v0-*` veth interface. The rule is only added on agents that actually run overlay namespaces.
- Applied to both IPv4 (`iptables`) and IPv6 (`ip6tables`) chains.
- Both `rules.v4` and `rules.v6` are automatically persisted after sync, containing the overlay exit rule for reboot survival.
- Security model preserved: access_control_matrix controls access to internal networks (10.x.x.x, 192.168.x.x). Internet exit routing through overlay providers is a separate layer controlled by namespace NAT/MASQUERADE rules.
- Verified: 612 packets / 463KB already traversed the overlay exit rule within seconds of deployment, confirming shielded clients have internet access restored.

---

## v0.8.1.90 (2026-04-13)

### Security Fix: Full Dual-Stack IPv6 Network Access Enforcement
- **Critical:** Network access control enforcement was IPv4-only. The `PRIVYCS-ACCESS` ip6tables chain existed but contained zero rules, meaning all IPv6 VPN traffic (fd42::/fd43::/ fd52::/fd53:: subnets) passed through unrestricted regardless of access_control_matrix grants.
- Gateway now extracts IPv6 addresses from WireGuard peer `allowed_ips` (e.g., `10.101.110.4/32,fd52:52:52::4/128` yields both IPv4 and IPv6) and sends `source_ipv6` alongside `source_ip` in the `network_access_sync` WebSocket payload.
- Agent builds parallel IPv4 and IPv6 rule sets from the same access control data. IPv4 rules applied via `iptables-restore --noflush`, IPv6 rules via `ip6tables-restore --noflush`. Network CIDRs are filtered by address family -- IPv4 CIDRs only go to iptables, IPv6 CIDRs only to ip6tables.
- IPv6 DNS rules correctly reference the server's global IPv6 management address (e.g., `2001:db8:a:1c61::150`) for DNS ACCEPT rules from VPN subnets.
- IPv6 VPN subnet detection via `ip -6 -o addr show` on wg*/tun* interfaces, excluding fe80:: link-local addresses.
- Per-client catch-all DROP rules enforced for both IPv4 (/32) and IPv6 (/128) source addresses.
- Refactored rule generation into `buildAccessRuleLines()` shared by both IPv4 and IPv6 paths, and `appendNetworkRules()` for per-access-type rule generation. Eliminated code duplication.
- Verified: 2336 IPv4 rules + 88 IPv6 rules applied on the local agent with 26 client rules.

### Fix: iptables/ip6tables Reboot Persistence
- Agent now automatically persists firewall rules to `/etc/iptables/rules.v4` and `/etc/iptables/rules.v6` after every network access sync via `iptables-save` and `ip6tables-save`. Previously, `rules.v6` was empty (0 bytes, dated August 2025) and `rules.v4` was stale (dated March 2026). Both are now updated on every sync cycle.
- Persistence runs as a background goroutine (`persistIPTablesRules()`) to avoid blocking the sync acknowledgment.
- Combined with the existing `iptables-restore.service` (enabled at boot) and WebSocket re-sync on agent connect, this provides three layers of protection: boot-time restore from disk, immediate WebSocket sync with latest DB rules, and automatic disk persistence after every rule change.

### Dual-Stack SQL Query for VPN Client Mappings
- `getVPNClientUserMappings()` now uses a CTE with `unnest(string_to_array())` to extract IPv6 addresses from the comma-separated `allowed_ips` field. Returns both `vpn_ip` (IPv4) and `vpn_ipv6` columns.
- `getUnassignedClientPeers()` uses the same CTE pattern for unassigned peer IPv6 extraction.
- OpenVPN and IPSec client mappings return empty `vpn_ipv6` (IPv6 for these protocols will be added when their clients support dual-stack VPN addressing).

---

## v0.8.1.89 (2026-04-13)

### Security Fix: Network Access Control Default-Deny Enforcement
- **Critical:** Changed PRIVYCS-ACCESS iptables chain from default-allow to default-deny. Previously, the chain ended with a `RETURN` rule, meaning any VPN client whose traffic did not match an explicit ACCEPT or DENY rule could reach any network unrestricted. Now, every VPN client with access rules receives a per-client catch-all `DROP` rule after their explicit ACCEPT entries. Traffic to destinations not explicitly granted in the access_control_matrix is blocked.
- Gateway now includes unassigned VPN peers (peers without user_id on client-facing interfaces) in the network_access_sync payload. These peers receive only the VPN subnet ACCEPT and catch-all DROP, preventing unassigned devices from reaching any internal networks. Overlay provider peers (vpn_exit nodes on <overlay-providers WG interfaces> interfaces) and site-to-site router peers (routing WireGuard interfaces) are correctly excluded from this restriction.
- New function `getUnassignedClientPeers()` in `network_access_sync.go` queries WireGuard peers without user assignment on non-provider, non-router interfaces and sends them as rules with empty AllowedNetworks.
- Verified: access_control_matrix grants (including user group to network group mappings) resolve correctly across all three query sources (direct user grants, group_network_access, access_control_matrix with network groups). The Family group grants via network groups (VPN Networks, Home Networks, Cloud Networks) produce 23 network CIDRs per user.
- Verified: per-agent enforcement works correctly when devices connect to different agents. Each agent receives its own set of rules with source IPs matching the peers registered on that agent's interfaces.

### Fix: Disk Usage Percentage Discrepancy Between Dashboard and Sites View
- Dashboard showed 71% disk usage while Sites view showed 68% for the same physical server. Root cause: two completely different data pipelines.
- Dashboard reads `disk_usage_percent` from `server_metrics_timeseries` table -- the exact float64 value from gopsutil `diskInfo.UsedPercent`.
- Sites view calculated percentage from `(root_disk_usage_gb / root_disk_total_gb) * 100` using values stored as `numeric(10,2)` in `system_metrics_timeseries` -- the 2-decimal-place rounding on GB values introduced up to 3.4 percentage points of error.
- Added new column `system_disk_usage_percent DECIMAL(5,2)` to `system_metrics_timeseries` table. The agent already sends the exact percentage as `disk_usage` in its WebSocket heartbeat; the gateway now stores it directly.
- Gateway metrics writer (`database_metrics_writer.go`) now writes `disk_usage` to the new column alongside the existing GB values.
- Agent system history API (`/api/v1/agents/{agentId}/system/history`) now returns `disk_usage_percent` in the response.
- Health ranking API (`/api/v1/sites/health/ranking/all`) now uses the stored exact percentage instead of recalculating from rounded GB values, with fallback to the old calculation for historical data.
- Sites overview (`ServerOverviewTab.vue`) uses the exact percentage when available, falling back to the GB-based calculation for backward compatibility.
- Column is automatically created at gateway startup via `ensureDiskUsagePercentColumn()` in the DatabaseMetricsWriter initialization.

---

## v0.8.1.87 (2026-04-13)

### Production Readiness: Full Context Propagation (Phase 2)
- Refactored 160+ method signatures across 86 files to accept `ctx context.Context` as first parameter, enabling proper request context propagation from HTTP handlers through service layer to database calls.
- Auth chain fully propagated: `auth_endpoints.go` passes `r.Context()` through `auth_service.go` and `auth_integration.go` to `auth_database.go` and `auth_database_sessions.go`. All 12 auth database methods, 5 auth service methods, 5 auth integration methods, and 3 session methods now accept ctx.
- Passkey chain fully propagated: `passkey_api.go` through `passkey_registration.go`, `passkey_login.go`, `passkey_usernameless.go`, `passkey_credentials.go`, and `passkey_user.go`. All 14 passkey methods accept ctx.
- TOTP chain: all 13 TOTP service methods propagate ctx from handlers through `totp_api.go` and `totp_api_challenges.go`.
- VPN core: `buildPeerConfigsForInterface`, `cleanupOverlayInterface`, 6 overlay subnet allocator methods all accept ctx with proper caller updates.
- Repository layer: alerts (8 methods), SMTP (7 methods), email (12 handlers), CrowdSec (11 methods), site latency (7 methods), database metrics reader, server metrics, API key service, user management (13 methods) all propagate ctx.
- HTTP handlers: exit pool (17 handlers), dashboard, peer clone/move, interface config/control, site-to-site wizard all pass `r.Context()`.
- Background workers correctly preserved `context.Background()`: ScheduledMaintenanceWorker, overlay executeMigration, CrowdSec WebSocket handlers, DNS sync workers, threat intel background services, autoban service, database operations.

### Production Readiness: Error Swallowing Fix (Block 2)
- Fixed 6 critical security-path instances in auth_service.go where DB errors were silently discarded. IncrementFailedAttempts, ResetFailedAttempts, RevokeAllUserSessions, UpdateJWTSecret errors now logged. Session cleanup uses proper error handling.

### Bug Fixes: Database Schema and Query Errors
- Fixed `column rp.latency_check_interval_minutes does not exist` in overlay health worker. Query referenced non-existent column; changed to `rp.rotation_interval_minutes`.
- Fixed `invalid input syntax for type inet: "udp4:IP:PORT"` in OpenVPN client connect handlers. Three IP parsing paths only stripped `udp:`/`tcp:` prefixes but missed `udp4:`/`tcp4:` which OpenVPN actually sends. Added `udp4:` and `tcp4:` to all three stripping code paths.
- Fixed `column "last_seen" of relation "wireguard_peers" does not exist` in peer disconnect handler. Removed non-existent `last_seen` column from UPDATE; `updated_at` already covers the timestamp.
- Fixed `null value in column "agent_id" of relation "routing_events"` in disconnect event logging. Added `agentID` parameter to `logDisconnectEvent` and included `agent_id` in the INSERT.
- Fixed `unsupported type []string` in OpenVPN interface upsert. `push_dns` and `push_routes` fields wrapped with `pq.Array()` for PostgreSQL text[] columns.
- Fixed `column ssl_expiry_date does not exist` in SSL certificate health monitor. Query updated to use existing `is_active` and `updated_at` columns instead of non-existent `ssl_expiry_date`.

### Bug Fixes: Shield Connection Status
- Fixed `valid_connection_status` check constraint violation. Agent `determineConnectionStatus()` returned "inactive" and "stale" which are not valid constraint values. Mapped to "disconnected" and "degraded".

### Bug Fixes: Fragmentation Aggregation
- Fixed `expected 2 destination arguments in Scan, not 4`. `aggregate_fragmentation_to_1min()` returns 2 columns but `runAggregation()` expected 4. Added fallback 2-column Scan.

### Bug Fixes: Agent Routing
- Fixed bypass rule netmask format error. Agent passed netmask notation ("169.0.0.0 255.128.0.0") to `ip rule add` which requires CIDR. Added `netmaskToCIDR()` conversion.
- CrowdSec WebSocket priority send channel buffer increased from 50 to 200 to prevent "channel full" errors during alert bursts.
- OpenVPN routing command timeout increased from 30s to 90s context / 60s command to handle loaded systems with namespace creation.

### Bug Fixes: DNS and Logging
- CoreDNS sync errors for agents without CoreDNS installed now logged as INFO instead of ERROR. "CoreDNS not installed" is an expected state, not a failure.

---

## v0.8.1.86 (2026-04-12)

### Production Readiness: Context Propagation (Block 1)
- Migrated 847 database calls across 151 files from `QueryRow`/`Exec`/`Query` to their `Context` variants (`QueryRowContext`/`ExecContext`/`QueryContext`). Zero non-context DB calls remain in the gateway codebase.
- All HTTP handler functions use `r.Context()` for request-scoped cancellation. Background/service functions use `context.Background()`.
- Prevents database connection pool exhaustion when clients abort requests during long-running queries.
- Files with highest call counts: `interface_migration_service.go` (109), `db_maintenance_api.go` (29), `ldap_sync_api.go` (21), `crowdsec_repository.go` (18), `database_metrics_writer.go` (18).

### Production Readiness: Error Swallowing Fix (Block 2)
- Fixed 6 critical security-path error swallowing instances in `auth_service.go`, `auth_database_sessions.go`, and `auth_integration.go`.
- `IncrementFailedAttempts()` and `ResetFailedAttempts()` errors now logged as WARNING instead of silently discarded. Ensures login lockout mechanism failures are visible in logs.
- `RevokeAllUserSessions()` error after password change now logged as ERROR.
- `UpdateJWTSecret()` error during gateway initialization now logged as WARNING.
- `RowsAffected()` errors in session cleanup and invalidation now handled with WARNING logs.
- Session cleanup replaced `fmt.Printf` with `log.Printf` for consistent logging.

### Bug Fixes
- Fixed shield connection status constraint violation (`valid_connection_status`). Agent `determineConnectionStatus()` returned `"inactive"` and `"stale"` which violated the DB check constraint. Mapped to valid values: `"inactive"` to `"disconnected"`, `"stale"` to `"degraded"`.
- Fixed fragmentation aggregation Scan mismatch. `aggregate_fragmentation_to_1min()` returns 2 columns (rows_inserted, time_taken) but `runAggregation()` expected 4. Added fallback 2-column Scan when 4-column Scan fails.
- Fixed bypass rule netmask format. Agent passed netmask notation (`"169.0.0.0 255.128.0.0"`) to `ip rule add` which requires CIDR. Added `netmaskToCIDR()` conversion function.
- Removed orphaned CA-VAN-MV-202 exit point (no DB entry, no Address in config, subnet allocation failed). Cleaned up config, namespace, and veth interfaces.

### Exit Points View Improvements
- Protocol filter dropdown now uses branded badges (WireGuard `#88171A`, OpenVPN `#EA7E20`) instead of generic Heroicons. Replaces the distorted WireGuard dragon SVG that rendered poorly at small sizes.
- Status filter now matches table display values: "Online", "Degraded", "Offline" instead of the previous "Healthy"/"Unhealthy" which did not correspond to any displayed status. Filter operates client-side using `getExitStatusIndicator()` for consistent matching.

### Checkbox Styling Consistency
- OpenVPN Clients, IPSec Clients, and Unified Connections views now use the same checkbox styling as WireGuard Peers: `absolute left-4 top-1/2 -mt-2` positioning with `dark:bg-surface dark:ring-offset-surface` theming.
- Fixed missing `relative` on `<th>` and `<td>` containers in Unified Connections view that caused checkboxes to render outside visible area due to `absolute` positioning without a `relative` parent.

### Connect Clients View Layout
- Restructured `/vpn/connect-clients` to match the standard page schema used by `/vpn/unified/connections`. Added header bar with icon badge and Live status indicator, `max-w-7xl` container wrapper. Removed duplicate stats cards (the ConnectClientsTab component already includes its own).

---

## v0.8.1.83 (2026-04-12)

### IPv6 Overlay Exit Routing (all platforms)
- VPN overlay clients now route IPv6 traffic through VPN exit points, matching existing IPv4 overlay routing. Previously only IPv4 was routed through exits; IPv6 was either dropped or went direct.
- New per-client IPv6 source routing rules (`ip -6 rule from <WG shielded ULA>X lookup overlay_client_N`) created automatically alongside IPv4 rules during overlay client routing setup.
- IPv6 default routes in overlay routing tables now use the namespace-side veth link-local address as gateway (`default via fe80::X dev v0-N`). Without a gateway, the kernel attempted NDP neighbor solicitation for internet destinations which never resolved.
- IPv6 forwarding enabled in all overlay exit namespaces (`sysctl net.ipv6.conf.all.forwarding=1`).
- IPv6 NAT MASQUERADE added in all overlay exit namespaces (`ip6tables -t nat -A POSTROUTING -o <exit-interface> -j MASQUERADE`) alongside existing IPv4 MASQUERADE.
- IPv6 FORWARD ACCEPT rules added in exit namespaces for forwarded traffic.
- IPv6 return routes added in all exit namespaces for VPN client subnets (e.g., `<WG shielded ULA>/64 via <host-link-local> dev v1-N`). Without these, reply packets from the internet were routed back through the WG exit (default route) instead of through the veth to the host and back to the client.
- IPv6 FORWARD rules added on host for traffic between WireGuard client interfaces (<overlay-clients WG interfaces>, <server-role WG interfaces>) and overlay veth interfaces (v0-*).
- All IPv6 configuration persists across server reboots via the overlay reboot recovery mechanism (`ensureEndpointRouteForRunningNamespace` → `ensureNamespaceIPv6Routing`).
- Helper functions: `getClientSubnetIPv6()`, `isIPv6()`, `determineIPFlag()`, `getVethLinkLocalIPv6()`, `getNamespaceVethLinkLocalIPv6()`, `getNamespaceVethLinkLocalIPv6ForExit()`, `getVPNIPv6Subnets()`, `getWireGuardClientInterfaces()`.
- `extractClientIPFromNetwork()` now accepts IPv6 addresses via `net.ParseIP()` instead of IPv4-only dot counting.
- `addSingleNamespaceRoute()` detects IP family and uses `ip -6` for IPv6 subnets.
- Existing `addClientRoutingRuleIPv6()` and `setupClientRoutingTableIPv6()` functions (previously unused) are now called during overlay client routing setup.

### Server: IPv6 NAT and Config Generator Fixes
- Fixed `getFirstIPv6Subnet()` returning raw host address instead of network address for MASQUERADE rules.
- Fixed `getFirstSubnet()` widening `/32` to `/24` for NAT MASQUERADE so client subnets are covered.
- Fixed `ensureVIPSubnetMasquerade()` creating MASQUERADE rules without `-o eth0`, causing NAT on the VPN interface itself. Added `detectExternalInterface()` to read default route.
- Deleted stale `<OVPN tun device>`/`<OVPN tun device>` fragmentation metrics from all timeseries tables.

### Desktop Client Improvements
- Config editor: "Edit Config" button opens modal textarea for raw protocol config editing. Save disconnects, applies changes, and reconnects automatically.
- Window height increased from 720 to 820px (min 700) to accommodate the config editor button.
- System tray menu updates now only trigger on connection state change instead of every 2 seconds. Fixes intermittent right-click menu not appearing on Windows and Linux caused by concurrent Hide/Show calls during menu display.
- WireGuard `wg-quick` path fix: config copied to `/etc/wireguard/` via `sudo tee`.
- Interface name collision fix: CRC32 hash suffix when truncating to 15 chars (IFNAMSIZ).
- Endpoint bypass routes injected automatically for both IPv4 and IPv6 (reverse DNS lookup for dual-stack).
- 120-second timeout for `wg-quick up` with large AllowedIPs configs.
- Kill switch cleanup on app start, wildcard interface matching, DHCP/local network allowance.
- Automatic sudoers installation via pkexec on first launch (Linux).

---

## v0.8.1.81 (2026-04-12)

### Desktop Client: Connection Reliability and Config Editor
- Added in-app config editor: "Edit Config" button on the connection view opens a modal with the raw WireGuard/OpenVPN/IPSec config in a monospace textarea. Save disconnects, applies the new config, and reconnects automatically.
- Fixed WireGuard `wg-quick up` failing with "config file must be a valid interface name". Desktop client now copies config to `/etc/wireguard/<name>.conf` via `sudo tee` and calls `wg-quick up <name>` by interface name.
- Fixed Linux interface name collisions: `sanitizeTunnelName()` now appends a 4-character CRC32 hash when truncating names to 15 characters (IFNAMSIZ). "Privycs Shielded" becomes `privycs-sh-335c`, "Privycs Shielded Roadwarrior" becomes `privycs-sh-5287`.
- Added automatic endpoint bypass route injection. Before `wg-quick up`, the desktop client parses the Endpoint from the [Peer] section, resolves both IPv4 and IPv6 addresses (including reverse DNS lookup for IP literals), and injects PostUp/PreDown rules for both address families. This prevents routing loops when AllowedIPs cover the VPN server's address range.
- Fixed `wg show` and `swanctl --list-sas` requiring `sudo` on Linux. Traffic stats and connection status now display correctly.
- Added 120-second timeout for `wg-quick up` using a dedicated context. Configs with hundreds of AllowedIPs subnets take 30-60 seconds for route setup and previously timed out.
- Connect mutex released during long `wg-quick up` operation so the UI stays responsive.
- Config in `/etc/wireguard/` no longer deleted on disconnect, preventing edit-save-reconnect flow from losing the config.
- Added `sudo mkdir -p /etc/wireguard` before config copy to handle fresh installs.

### Desktop Client: Kill Switch Improvements
- Kill switch cleanup on every app start: removes stale iptables rules from previous crash/kill that would otherwise block all traffic permanently.
- Kill switch now uses interface wildcards (`privycs+`, `tun+`) instead of hardcoded `privycs0` to match all WireGuard and OpenVPN interface names.
- Added DHCP port allowance (UDP 67:68) so WiFi lease is maintained while kill switch is active.
- Added local network allowance (10/8, 192.168/16, 172.16/12) so the VPN endpoint and local gateway remain reachable.
- Added all VPN protocol ports: WireGuard 51820-51823, OpenVPN 1194 TCP+UDP, IKE 500/4500.

### Desktop Client: System Tray Fix
- Replaced `getlantern/systray` v1.2.2 with `fyne.io/systray` v1.12.0. The unmaintained library caused SIGABRT crashes on GNOME desktops (Ubuntu, Zorin OS, Fedora) due to libdbusmenu-glib incompatibility. Tray can be disabled with `PRIVYCS_TRAY=0` if issues persist.

### Server: IPv6 NAT and MASQUERADE Fixes
- Fixed `getFirstIPv6Subnet()` in the config generator returning the raw host address instead of the network address. `<WG shielded ULA>/64` now correctly generates MASQUERADE for `<WG shielded ULA>/64` instead of the wrong subnet.
- Fixed `getFirstSubnet()` widening `/32` host addresses to `/24` for MASQUERADE rules. Previously, the PostUp rule only NATed the server IP (`<WG shielded VIP>/32`), not the client subnet (`<WG shielded pool>`).
- Fixed `ensureVIPSubnetMasquerade()` in the agent creating MASQUERADE rules without `-o eth0`. Without the output interface restriction, MASQUERADE applied on all interfaces including the VPN interface itself, causing NAT to rewrite source addresses incorrectly and breaking return traffic for all VPN clients.
- Added `detectExternalInterface()` to the agent that reads the default route to determine the correct output interface for NAT rules.

---

## v0.8.1.80 (2026-04-12)

### Desktop Client Fixes
- Replaced `getlantern/systray` v1.2.2 with `fyne.io/systray` v1.12.0 (maintained fork). The old library caused SIGABRT crashes on GNOME-based Linux desktops (Ubuntu, Zorin OS, Fedora) due to libdbusmenu-glib incompatibility. Tray can be disabled with `PRIVYCS_TRAY=0` if issues persist.
- Fixed WireGuard `wg-quick up` failing with "config file must be a valid interface name". Desktop client now copies the config to `/etc/wireguard/<name>.conf` via `sudo tee` and calls `wg-quick up <name>` by interface name instead of full path. Config is cleaned up from `/etc/wireguard/` on disconnect.
- Fixed Linux interface name length exceeding 15 character limit (IFNAMSIZ). `sanitizeTunnelName()` now truncates to 15 characters on Linux and macOS.
- Fixed `wg show` and `swanctl --list-sas` not returning data because they require `sudo` on Linux. Status checks and traffic stats now use `sudo wg show` and `sudo swanctl --list-sas`.
- Fixed WireGuard connect timeout with large configs (hundreds of AllowedIPs subnets). `wg-quick up` now runs with a 120-second timeout using a dedicated context instead of the Wails app context. The mutex is released during the long operation so the UI stays responsive.
- Added automatic sudoers installation on first launch (Linux). The app checks for `/etc/sudoers.d/privycs-vpn` and uses `pkexec` (graphical auth prompt) to create it with NOPASSWD rules for `wg-quick`, `wg`, `openvpn`, `swanctl`, `ip`, `iptables`, `tee`, `rm`, `chmod`, `mkdir`.
- Added Linux traffic stats for OpenVPN via `/sys/class/net/<OVPN tun device>/statistics/rx_bytes` and `tx_bytes`.
- Updated desktop client documentation with Linux prerequisite install command (`sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0 libayatana-appindicator3-1`).

---

## v0.8.1.79 (2026-04-12)

### Desktop Client: Kill Switch, Auto-Connect, Autostart
- Kill Switch now works on all three platforms. Linux uses iptables rules tagged with `privycs-ks` comment. macOS uses pf anchor rules at `/etc/pf.anchors/privycs_ks` loaded via pfctl. Windows uses netsh advfirewall rules prefixed with `PrivycsKS-`. All implementations allow WireGuard (UDP 51820), OpenVPN (UDP+TCP 1194), and IPSec (UDP 500/4500 + ESP) while blocking all other outbound traffic.
- Auto-connect on start implemented. When enabled in Settings, the app waits 3 seconds after startup, checks if a tunnel is already running, and if not, connects to the last active VPN using the last active protocol.
- Start at login (autostart) implemented for all platforms. Linux writes a `.desktop` file to `~/.config/autostart/`. macOS creates a LaunchAgent plist at `~/Library/LaunchAgents/com.privycs.vpn.plist` with `RunAtLoad`. Windows adds a Registry key at `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`.
- Settings view updated: Kill Switch shows "Block traffic if VPN disconnects" (no longer "Linux only"), Auto-connect shows "Connect VPN when app starts" (no longer "Coming soon"), new "Start at login" toggle added.
- `PlatformFeatures` updated: `KillSwitchSupported`, `AutoConnectSupported`, `AutostartSupported` now return `true` on all platforms.
- Blog post and Desktop Client documentation updated to reflect shipped features.

---

## v0.8.1.78 (2026-04-11)

### Security Analytics Agent Filter Fix
- Fixed agent selection dropdown in Security Analytics view not updating the selected agent. The `handleAgentChange` function was missing the `newAgentId` parameter after the Listbox-to-Menu migration, so clicking a different agent had no effect. Network and VPN Analytics were not affected (already had the parameter).

---

## v0.8.1.77 (2026-04-11)

### Peer Analytics: Correct Multi-Agent Filtering
- All peer analytics queries (metrics, traffic time-series, connection history, peer list) now filter directly on `peer_traffic_metrics.agent_id` and `peer_traffic_metrics.interface_name` instead of the previous `peer_public_key IN (...)` approach, which produced wrong results when the same WireGuard public key existed on multiple agents (site-to-site peers share keys across agents).
- Connection uptime timeline JOIN now matches peers through `interface_id` correlated with `ptm.agent_id`, ensuring "Branchsite" on the local agent is never confused with "Branchsite@Site2Site" on agent-wireguard-branch.
- Stat cards (Total Traffic, Active Connections, Avg Handshake, Stability) always use API-returned metrics which are pre-filtered server-side. Removed the broken client-side recalculation from snapshot peer data.
- Removed "All Agents" from agent filter dropdown. First agent is auto-selected on load.
- Search box positioned after peer dropdown, sized to match dropdown height (py-1.5 text-xs) at double width (w-56).
- Filter changes (agent, interface, peer) trigger a full API reload with the new filter parameters.

### Compact Dropdown Styling Across All Analytics Views
- Security Analytics, Network Analytics, VPN Analytics, Fragmentation Analytics: replaced HeadlessUI Listbox (large, py-2, min-w-[200px], with "Agent:" label) with compact HeadlessUI Menu buttons (inline-flex, px-3 py-1.5 text-xs, ring-1 border) matching the Peer Analytics dropdown style.
- Removed unused Listbox/ListboxButton/ListboxOptions/ListboxOption imports, replaced with Menu/MenuButton/MenuItems/MenuItem.
- Removed unused ChevronUpDownIcon and CheckIcon imports where no longer needed.

### Fragmentation Analytics Filter Fixes
- Deleted all remaining `<OVPN tun device>`/`<OVPN tun device>` entries from `fragmentation_metrics_1min` table (40,680 rows) that were missed in the initial DB correction.
- Interface filter now forces chart re-render via `:key="selectedInterface"` on all three v-chart instances (IP Fragmentation, TX Dropped, TX Errors).
- Chart titles show the selected interface name when a filter is active.
- Agent selection resets interface filter and reloads data.

---

## v0.8.1.71 (2026-04-11)

### Multi-Protocol Peer Analytics
- Peer Analytics now shows WireGuard peers, OpenVPN clients, and IPSec connections in a single unified view via UNION ALL query across `wireguard_peers`, `openvpn_clients`, and `ipsec_connections` tables.
- Added `agent_id` field to peer analytics API response, enabling the cascading agent filter to work correctly.
- Stat cards (Total Traffic, Active Connections, Avg Handshake, Stability) now recalculate from filtered peer data when agent or interface filters are active, instead of always showing unfiltered API aggregates.
- Peer comparison table now respects agent and interface filters.

### Fragmentation Analytics Fixes
- Fixed `<OVPN tun device>`/`<OVPN tun device>` kernel device names appearing instead of proper OpenVPN interface names (`a server-role OpenVPN interface`, `an overlay-clients OpenVPN interface`). Gateway now maps tun device indices to OpenVPN interface names via `buildTunDeviceNameMap()` at write time.
- Historical fragmentation data corrected in all timeseries tables (raw, 5min, hourly).
- Interface filter now affects all three charts (IP Fragmentation, TX Dropped, TX Errors) and the stat cards.
- IP Fragmentation chart respects `selectedInterface` instead of always using the first interface.

---

## v0.8.1.69 (2026-04-11)

### UI Polish and Filter Improvements
- BackupTab: Replaced 167 hardcoded Tailwind color classes (emerald, blue, green, red, amber) with semantic theme tokens (success, info, error, warning). All backup sections (database, gateway config, agent config, remote storage) now follow the unified theming system.
- VPN Analytics: Removed broken "All Agents" option from the agent dropdown. The option existed but the handler returned early with an empty result. Now only shows individual agents with auto-selection.
- Peer Analytics: Added cascading filter bar with agent dropdown, interface dropdown, text search input, and the existing peer selector. Selecting an agent filters available interfaces; selecting an interface filters available peers; text search further narrows the peer dropdown by name.
- Fragmentation Analytics: Replaced basic HTML `<select>` with HeadlessUI Menu dropdown for agent selection. Added interface filter dropdown for per-interface chart filtering. Replaced plain-text datapoint count with AdaptiveTableBadge component. Aligned time range buttons and refresh button layout with VPN and Network analytics views.
- Fixed hardcoded `border-blue-600` in Peer Analytics loading spinner (now `border-primary-600`).

---

## v0.8.1.68 (2026-04-11)

### Sites View Improvements
- Configuration button now navigates to `/sites/{agent-id}/config` instead of opening a modal dialog. Direct navigation is faster and shows the full config page.
- Replaced graph icon button with HD usage badge showing per-agent disk utilization percentage with color coding: green (< 75%), yellow (75-90%), red (> 90%).
- Health ranking API (`/api/v1/sites/health/ranking/all`) now includes `disk_usage_percent` and `disk_total_gb` per agent, computed from `system_root_disk_usage_gb / system_root_disk_total_gb` in `system_metrics_timeseries`.

### Log Rotation Fixes
- Agent deduplicates LogPaths before writing logrotate config, preventing "duplicate log entry" validation errors when the same path appears in both defaults and user input.
- ServiceLogRotationCard: replaced standard HTML checkboxes with HeadlessUI Switch components for Compress, Delay Compress, Missing OK, and Not If Empty options.
- Fixed hardcoded colors: `bg-purple-50` replaced with `bg-primary-50`, `text-info-600` replaced with `text-primary-600` throughout log rotation views.
- Save Configuration button: improved disabled state visibility with `opacity-60` and `text-text-secondary` instead of barely visible `text-text-tertiary`.

### Bulk Delete for All Protocols
- New unified bulk delete endpoint `POST /api/v1/vpn/connections/bulk-delete` supporting WireGuard, OpenVPN, and IPSec in a single request.
- Orphaned peer cleanup: WireGuard peers with `in_config_file=false` and revoked OpenVPN clients deleted directly from DB without agent contact.
- Multi-select checkboxes added to OpenVPN Clients view, IPSec Clients view, and Unified Connections view.

---

## v0.8.1.65 (2026-04-11)

### API Documentation
- Added bulk delete connections endpoint (`POST /api/v1/vpn/connections/bulk-delete`) to Unified VPN API reference with request/response examples, method field documentation, and orphan cleanup explanation.

---

## v0.8.1.64 (2026-04-11)

### Bulk Delete for All Protocols
- New unified bulk delete endpoint `POST /api/v1/vpn/connections/bulk-delete` supporting WireGuard, OpenVPN, and IPSec connections in a single request. Returns per-connection success/failure results with method indication (agent command vs direct DB delete for orphans).
- Orphaned peer cleanup: WireGuard peers with `in_config_file=false` and OpenVPN clients with `certificate_revoked=true` are deleted directly from the database without contacting the agent. This resolves the "ghost peer" problem where peers existed in the database but not in the running config, and could not be deleted through the UI because the agent command would fail.
- The existing WireGuard bulk delete (`POST /api/v1/vpn/interfaces/{id}/peers/bulk`) also checks `in_config_file` before sending agent commands, falling back to direct DB deletion for orphans.

### Multi-Select in Protocol-Specific Views
- OpenVPN Clients view (`OpenVPNClients.vue`): added checkbox column with select-all, bulk action bar with "Delete Selected" button. Selected clients are highlighted with a primary color background.
- IPSec Clients view (`IPSecClients.vue`): added checkbox column with select-all, bulk action bar with "Delete Selected" button, same visual pattern as OpenVPN.
- Unified Connections view (`UnifiedConnectionsView.vue`): added checkbox column with select-all and bulk delete across all protocols in a single operation.
- WireGuard Peers view already had bulk actions via the existing `PeerBulkActions` component.

---

## v0.8.1.62 (2026-04-11)

### Critical Fix: Interface Update Peer Preservation
- Fixed a critical bug where editing any WireGuard interface setting (DNS, MTU, NAT, routing policy) would destroy all peer configurations. The config generator produced only the `[Interface]` block -- peers were never appended. The agent then overwrote the complete config file, removing all `[Peer]` sections.
- Gateway now loads all existing peers from the database (including decrypted PresharedKeys via `agentKeyManager`) and appends them to the generated config before sending to the agent.
- Gateway now decrypts the PrivateKey from the database when not provided in the update request. Previously, interface edits produced configs without a PrivateKey, causing the interface to fail on restart.
- Agent now creates a `.pre-update` backup of the config file before every write. If `wg-quick up` fails with the new config, the agent automatically rolls back to the backup and brings the interface back up with the previous working config.
- Agent now writes config files via `sudo tee` instead of `os.WriteFile`, fixing "permission denied" errors when the agent runs as the `privycs` user and the config is owned by `root`.
- IPSec namespace manager now uses `sysctl` command instead of direct `/proc/sys` writes for IPv4/IPv6 forwarding, ensuring compatibility with non-root agent processes.

### Interface Edit Completeness
- Added missing database columns to the interface UPDATE query: `address`, `dns`, `overlay_routing_policy`, `overlay_provider_interface_id`, and `country_code`. Previously these fields were sent to the agent (config updated) but never persisted to the database, causing edits to revert on next sync.
- Fixed `address` and `dns` persistence: changing from 2 DNS servers to 1, or removing an IPv6 address, now correctly updates the database (direct assignment instead of COALESCE that preserved old values on empty input).

### IPv6 NAT Auto-Detection
- Interface GET API (`/api/v1/interfaces` and `/api/v1/interfaces/{id}`) now returns `nat_config` with `enable_ipv6_nat` derived from the actual PostUp commands in the database via `DetectNATFromPostUp()`. The UI now shows the real running NAT state instead of always displaying "disabled".
- Interface CREATE/UPDATE now auto-enables IPv6 NAT when the interface has an IPv6 address and the role requires NAT (`EnableIPv6NAT = requiresNAT && hasIPv6`). Previously defaulted to `false` regardless of IPv6 address presence.

### Role+Mode Validation Fix
- Removed Role+Mode validation from the interface UPDATE handler. The validation checked for peers with endpoints (hybrid mode requirement), but update requests never include peers -- they are preserved from the database. Validation is now enforced on CREATE only.
- Config generator passes `hasEndpoints=true` to the entity validator, preventing false "hybrid mode requires at least one peer with endpoint" errors during config regeneration.

### Agent Command Key Compatibility
- All 7 WireGuard agent command handlers (update, addPeer, removePeer, restart, start, stop, delete) now accept both `"interface"` (legacy) and `"interface_name"` (unified VPN API) via `getInterfaceNameFromArgs()` helper. Previously, the unified API sent `"interface_name"` but the agent only read `"interface"`, causing "interface name required" errors on restart/start/stop.

### OpenVPN MTU Override
- Added `push "tun-mtu 1320"` to overlay_clients server config template. OpenVPN 2.7 auto-appends `tun-mtu 1500` to PUSH_REPLY when a client advertises `IV_MTU=1600`, overriding the server-side `tun-mtu 1320`. The explicit push ensures the correct MTU reaches the client.

### Documentation
- New Desktop VPN Client admin guide with platform-specific installation instructions
- New Changelog with complete version history from v0.6.x through current release
- 6 new API reference documents covering 219 previously undocumented endpoints (Unified VPN, Overlay/Shields, Web Access, Tools, Connect Enrollment, Access Control)
- Updated installation guide with desktop client downloads for all platforms
- New blog post: "One App, Three Protocols" covering desktop client architecture
- Desktop client added to landing page feature grid and competitive comparison matrix
- All docs navigation menus updated in `docs.js`

### Cleanup
- Removed 283 `console.log` debug statements from 50 frontend source files
- Removed 78 obsolete files (25 MB) from `.obsolete/` directory in git tracking
- Created ESLint configuration with vue-eslint-parser
- Installed golangci-lint v1.64.8

---

## v0.8.1.58 (2026-04-11) -- Production Readiness

### Security
- CCD config injection prevention with IP/CIDR validation at 13 interpolation points
- PowerShell command injection prevention in desktop OpenVPN handler
- Data race fix on `a.connected` with mutex protection in system tray handlers
- Credential redaction in IPSec log output
- Removed `config/privycs.json` and ACME private keys from git tracking
- Full git history cleaned with `git-filter-repo` (1034 commits rewritten)
- Rotated database password and JWT secret
- Tightened Content Security Policy: removed `unsafe-inline` from `script-src`
- Fixed npm CVEs in vite and picomatch (runtime-relevant)
- Binary update checksum enforcement: reject empty SHA256 in both `privycs-connect` and `update.sh`
- SHA256 sidecar files auto-generated on every `make agent` and `make gateway`

### IPv6 Dual-Stack (all protocols)
- WireGuard: ip6tables FORWARD rules for all 6 interface roles (PostUp and PostDown)
- WireGuard: IPv6 MASQUERADE for overlay client mode, IPv6 routing table 100
- OpenVPN: IPv6 FORWARD rules in NAT up/down scripts, DNS REDIRECT in overlay namespaces
- OpenVPN: IPv6 MSS clamping for cross-protocol routing
- IPSec: IPv6 FORWARD, ESP protocol 50, IKE (UDP 500/4500) INPUT/OUTPUT rules
- All protocols: IPv6 PRIVYCS-ACCESS chain, posture enforcement, DoH cleanup
- DNS firewall protection for IPv6 (ACCEPT fd00::/8, DROP all external)
- DNS DNAT for IPv6 VPN clients in domain routing
- Total: 141 ip6tables references across 15 agent files

### Desktop Client
- Log file handle leak fixed with proper `Close()` in shutdown
- Goroutine leak prevention with `sync.WaitGroup`
- Status emitter panic recovery
- Platform feature gates: kill switch and auto-connect disabled on unsupported OS
- Frontend: user-friendly error messages, input validation, loading states, debounce
- OpenVPN management port extracted to constants
- Linux .deb post-install scripts for desktop database and icon cache

### OpenVPN
- Push `tun-mtu 1320` to override OpenVPN 2.7 auto-negotiated MTU 1500

---

## v0.8.1.53 (2026-04-10)

### Fixed
- Reverted dual DNS push format back to `dhcp-option DNS` only (broke Synology and older clients)
- Set `tun-mtu 1320` in server config for overlay_clients role (not per-client CCD)

### Added
- macOS DMG installer and Linux .deb package in GitHub release
- VPN IP display for OpenVPN and IPSec connections in desktop client
- strongSwan swan logo for IPSec protocol icon
- Instant protocol switching without waiting for slow status poll
- Privycs logo in desktop client header

---

## v0.8.1.50 (2026-04-09)

### Fixed
- Windows NSIS installer PATH configuration
- Release wait timeout increased from 5 to 10 minutes
- Direct force kill for OpenVPN disconnect (DCO ignores management SIGTERM)
- Reduced SIGTERM wait from 5s to 2s for faster disconnect
- OpenVPN disconnect-reconnect loop caused by `connectedAt` timestamp fallback
- Dual DNS format push for OpenVPN 2.5-2.7 compatibility on Windows

---

## v0.8.1.40 (2026-04-07)

### Added
- Windows NSIS installer with Privycs branding and icon
- macOS application bundle with proper Bundle ID
- Connection picker dropdown on Connect screen for multi-connection support
- Theme support: system default, dark, and light mode with HeadlessUI dropdowns
- App version injection from git tag via ldflags
- Skip desktop build when no desktop/ files changed (CI optimization)

### Fixed
- IPSec certificate re-import skipped when VPN connection already exists on Windows
- Routing rule FK violation for OpenVPN/IPSec clients
- Unified traffic stats for all protocols on Windows via .NET NetworkInterface
- OpenVPN found in standard Windows install paths with UAC elevation
- Light/dark theme across all views, HeadlessUI replacing native selects
- Peer clone dialog crash when `allowed_ips` is array instead of string
- OpenVPN disconnect on Windows via taskkill, auto redirect-gateway for overlay clients
- Disconnect deadlock from mutex held during PowerShell status queries
- Connection picker dropdown closing immediately from event bubbling
- Disconnect button blocked by pulse-ring CSS overlay

---

## v0.8.1.30 (2026-04-04)

### Added
- System tray icon with Privycs logo (Windows and Linux)

### Fixed
- Close button minimizes to tray consistently
- Protocol selection without auto-connect, IPSec traffic stats query
- Disconnect race condition, connection rename
- Comprehensive connect/disconnect/status/tray/logging fixes for all protocols
- Official protocol logos and brand colors (WireGuard red, OpenVPN orange, IPSec blue)
- Deadlock in protocol switch, `.sswan` import, tray quit tunnel cleanup
- macOS build failure from systray AppDelegate symbol conflict
- Windows tunnel status detection, disconnect, and file logging
- Windows console window flashing and WireGuard privilege escalation
- Desktop client UI aligned with web dashboard design system

---

## v0.8.1.20 (2026-03-31)

### Added
- Cross-platform desktop VPN client builds (Windows, macOS, Linux)
- macOS `.app` bundle packaging as zip archive
- Desktop release workflow in GitHub Actions

### Changed
- Desktop client rewritten from Tauri/Rust to Wails/Go with multi-protocol support

---

## v0.8.1.8 (2026-03-28)

### Added
- Configurable log rotation for gateway and agents
- systemd memory limits for services

---

## v0.8.1.4 (2026-03-26)

### Security
- Phase C defense-in-depth hardening
- Avatar upload fix
- UI security cleanup

---

## v0.8.1.1 (2026-03-25)

### Security
- Comprehensive security hardening Phase A and Phase B
- WebSocket origin validation
- CORS per-request validation
- JWT httpOnly cookie authentication with CSRF protection

---

## v0.8.0.1 (2026-03-20)

### Added
- Interface migration overhaul with concurrent write protection
- Security status reporting and whitelist sync UI
- Subnet calculator redesign with excluded networks as OpenVPN net_gateway routes
- Domain routing presets (Lufthansa Group) with HeadlessUI modal
- LDAP authentication with role override protection
- Table footers, latency chart colors, firewall rule theme compliance

### Fixed
- Overlay config sync with tunnel IP inclusion
- Domain routing bridge-generated ip rules preserved across syncs
- Overlay veth subnet mismatch detection and auto-fix
- Install script seeder password and account lockout reset
- CIDR rule test matching bare IP without /32 suffix
- Proactive DNS re-resolution for CDN services in domain routing
- OpenVPN push routes double-prefix in CCD and edit modal

---

## v0.7.7 (2026-03-10)

### Added
- Version bump to v0.7.7 with UI polish
- Network group management
- User group management with network access grants
- Domain-based routing with service templates
- Zero-trust web access proxy
- TCP tunnel forwarding
- Data retention with hot/warm/cold tiers
- NAT traversal configuration
- Peer health reporting
- Backup and restore system

### Fixed
- Various overlay routing stability improvements
- Domain routing serialization and ip rule verification
- Overlay key decryption before agent transmission

---

## v0.6.x -- v0.7.6 (2025-09 -- 2026-03)

### Major Features Added
- Multi-protocol VPN management (WireGuard, OpenVPN, IPSec/IKEv2)
- Privacy overlay routing with VPN provider chaining
- CrowdSec and Suricata threat detection integration
- Geolocation-based analytics and geo maps
- Site enrollment with one-liner install script
- Agent-gateway WebSocket communication
- Real-time monitoring dashboard
- Notification system (Telegram, webhook, email)
- SSL certificate management with Let's Encrypt
- Audit logging and compliance reporting

# Changelog

All notable changes to Privycs are documented here. Versions follow semantic versioning: `major.minor.patch.build`.

---

## v0.9.4.58 (2026-06-24) -- Current Release

### Features

- Suricata ruleset auto-update now runs at a fixed, per-agent nightly time
  instead of a relative interval. A new "Update time" field (hour:minute) in the
  agent's Suricata Auto-Update settings sets the wall-clock time; the agent runs
  the update there for daily-and-longer frequencies. The previous model used an
  interval timer that was reset on every reconnect/config push, so an agent that
  reconnected more often than its interval could postpone the update
  indefinitely. The schedule is now a wall-clock check with a persisted last-run
  timestamp, so it survives reconnects and restarts. Sub-daily frequencies (m/h)
  keep interval behaviour, where a fixed time has no meaning. Migration 054.

### Fixes

- Successful and recovery notifications now render as "success" (green) rather
  than "info" (blue). A completed scheduled backup and an "Agent Reconnected"
  event carried an info severity, which drove a blue email badge, a blue
  Telegram label and a low-priority Pushover sound on what is actually a
  success; they now use the success severity end to end (green badge, "magic"
  Pushover sound).

---

## v0.9.4.56 (2026-06-23)

### Features

- DNS content filter (ad / tracker / malware blocking), per agent. A new
  "Content Filter" tab in the agent DNS settings enables one or more curated
  blocklists (Hagezi Light/Normal/Pro, OISD Small/Big) on a chosen refresh
  schedule (units m/h/d/w/M/Y, default 1d). The agent downloads the selected
  lists into dnsmasq so blocked domains return NXDOMAIN for every VPN client.
  No list is selected by default; each list is described with its coverage and
  memory trade-off.
- "Send test notification" button in the user notification settings: dispatches
  a sample notification through the real pipeline to your own enabled channels
  (email, Pushover, Telegram, webhook) so you can verify your setup end to end.

### Fixes

- Saving general user settings no longer wipes the email notification channel
  configuration. The general-settings update previously overwrote the rich
  email-channel JSON, leaving only the last-configured channel working; the
  email channel config is now owned solely by its dedicated endpoint, so all
  enabled channels are served together.
- Notification emails are now actually delivered. They were written to a queue
  table that nothing drains (there is no queue worker), so they never went out;
  they are now sent immediately over the working SMTP path.

### Improvements

- Redesigned the notification email: a branded, responsive HTML layout using the
  app's design-system colors and Inter font, the Privycs logo as an inline image,
  a severity accent and badge, a details table, and a plain-text fallback.
- Cleaner Telegram notification format (bold title, severity and time, HTML
  escaped), without redundant branding in the message body.

---

## v0.9.4.53 (2026-06-23)

### Features

- OpenVPN tls-crypt-v2 as a selectable TLS-Protection mode (None / TLS-Auth /
  TLS-Crypt / TLS-Crypt-v2) in the interface create, edit, and setup-wizard forms.
  tls-crypt-v2 derives a per-client control-channel key from a per-interface
  server key, so a leaked client key no longer exposes the others, and it hides
  the OpenVPN handshake from passive deep-packet inspection. Switching an existing
  interface to tls-crypt-v2 re-keys its current clients; digital-twin/migration
  clones carry the server key so existing client keys stay valid. Requires
  OpenVPN 2.5+: the agent rejects the mode on older binaries with a clear message,
  and the forms hide the option for an agent whose detected OpenVPN is below 2.5.
- Small-subnet warning in the WireGuard/AmneziaWG, OpenVPN, and IPSec interface
  create forms: entering a /30, /31, or /32 address shows how few client addresses
  that leaves (4/2/1).

### Fixes

- WireGuard interface subnet drift is now surfaced instead of applied silently:
  when an agent's reported on-disk config would shrink the stored IPv4 mask
  (for example /24 to /32), the gateway logs a warning and raises a dashboard
  activity event rather than quietly narrowing the configured subnet.

### Notes

- Documented the VPN obfuscation strategy: AmneziaWG remains the primary
  anti-censorship transport, OpenVPN tls-crypt-v2 covers port-blocking and
  passive DPI, and Cloak is deliberately deferred (its client-side cost overlaps
  what AmneziaWG already solves).

---

## v0.9.4.49 (2026-06-22)

### Features

- Suricata per-agent automatic ruleset update: a toggle plus a free-form frequency
  (case-sensitive units m/h/d/w/M/Y, e.g. `1d`/`12h`/`1w`) on the Suricata security
  tab. When enabled the agent runs suricata-update on that schedule and persists the
  setting locally, so it survives agent restarts without a gateway re-push.

### Fixes

- WireGuard/AmneziaWG peer connect/disconnect detection no longer flaps. The agent
  derived "connected" purely from handshake age < 3 minutes, which an active peer's
  handshake crosses repeatedly even while traffic flows. It now uses the RX counter
  as the primary signal (a peer whose cumulative RX grew has sent traffic and is
  connected) with a time-based grace that bridges the ~25s gaps between keepalives,
  independent of the poll interval.
- OpenVPN client connect/disconnect events are emitted only on a real state
  transition, not on every agent reconnect/resync; and the dashboard activity card
  de-duplicates the same client surfaced via multiple sources (its shield interface
  plus the openvpn_client event). A single connect no longer shows two or three
  "connected" entries.
- Suricata configuration save no longer fails with a check-constraint error on a
  partial update: threshold_count/threshold_window are preserved from the existing
  config and defaulted for a new one.
- Suricata stream-engine anomaly events (SID 2210000-2210099) are suppressed via
  threshold.config. On a forwarding/NAT gateway these fire by the tens of thousands
  per day on asymmetric transit traffic (SYN-resend/invalid-ack) -- tracking
  artefacts, not threats -- and were drowning the security-event feed and bloating
  the database. Real ET/CINS/scan detections are unaffected.
- Create IPSec / OpenVPN interface: the agent dropdown now lists real agents (the
  IPSec form mapped a non-existent `agent_id` field, leaving it empty) and excludes
  the gateway-host pseudo-agent (`privycs-system`).

### Dashboard

- Security-events card is now per-agent-fair: each agent is capped per source so one
  noisy agent no longer crowds out the others, and events from every agent are
  visible.

---

## v0.9.4.46 (2026-06-22)

### Fixes

- Shielded-client DNS on a leaf / dnsmasq-only agent: the per-subnet DNS-interception DNAT targeted the
  agent's first interface IP, which on a leaf agent (no internal management NIC) is the PUBLIC eth0 IP --
  and the open-resolver firewall DROPs :53 on the public IP, silently black-holing the query. The DNS
  target is now always a PRIVATE (RFC1918) address, and a stale public-IP DNAT from an earlier build is
  removed on re-sync.
- DNS config sync is no longer gated behind CoreDNS. handleDNSConfigSync used to abort when CoreDNS was
  not installed, which skipped the entire dnsmasq-side configuration -- custom/synced DNS records, the
  open-resolver firewall, table-100 routes and the resolver-arpa block. On a dnsmasq-only agent (e.g. an
  ARM leaf without CoreDNS) the synced custom DNS records were therefore never written. CoreDNS is now
  best-effort: failures are logged and the dnsmasq-side config always applies; the dnsmasq-to-CoreDNS
  forwarding is written only when CoreDNS is actually active.

### UI

- Unified exit points (`/vpn/unified/exits`): exit points can now be deleted -- a per-row trash action and
  a multi-select bulk "Delete selected" bar, both behind a confirmation modal. Deletes dispatch per
  protocol to the existing agent-first endpoints, so the namespace and routing rules are torn down on the
  agent before the record is removed from the database.

---

## v0.9.4.44 (2026-06-21)

### Fixes

- Overlay exit re-activation now re-applies the pushed config on a surviving namespace. When an exit was
  re-imported (or its key/address changed) into a namespace that already existed, `wg-quick up` no-op'd
  with "already exists" and the interface kept its STALE private key and Address -- so the exit handshook
  with the wrong identity, and could even squat another agent's upstream peer slot, leaving that agent
  with 0 bytes received. The agent now tears the interface down and brings it back up whenever a fresh
  config was written, so the new key and Address always take effect.
- Overlay exit import with an empty `[Interface] PrivateKey` is now rejected -- in both the single
  add-exit-point path and the bulk importer -- instead of silently creating a keyless exit the agent
  would back-fill with a throwaway key the upstream does not recognise (handshake never completes).

### UI

- Domain Routing: the in-table selection checkboxes and the "Copy to agent" modal now use the shared
  AppCheckbox component for visual consistency with the connections overview, and the modal's
  "Keep learned IPs in sync" label spacing is corrected.

---

## v0.9.4.42 (2026-06-21)

### Fixes

- Agent DNS reachability -- every NEW agent could ping the LAN gateway (10.100.10.254) but NOT the
  gateway-host dnsmasq (10.100.10.150), so the host AND its shielded clients had no DNS. Two roots,
  both the return path on the gateway host: (1) `ipToSubnet` zeroed whole octets by /8,/16,/24
  boundaries, mis-computing every /31 site-to-site transit -- all agents collapsed to the same .0/31
  so only the first got a table-100 return route; now uses real masking (net.ParseCIDR). (2) table 100
  lacked the agents' shield-client subnets; added ensureVPNSubnetRoutesInTable100 Phase 1c that mirrors
  each /30|/31 point-to-point s2s link's routes into table 100 -- targeted by the point-to-point prefix
  so external-router /24 LANs are NOT pulled in (no Homesite regression). Plus a periodic refresh
  (every 2 min + on connect) so new agents self-heal and it survives restarts.
- Shielded-client DNS uses the central dnsmasq via the per-client mesh pin (robust), not a local
  PREROUTING REDIRECT (which fails on the conntrack reply path); the REDIRECT experiment is removed and
  any stale rule is cleaned up on reconnect.
- Digital-twin overlay-provider auto-detect: `resolveTwinOverlayProvider` selected
  overlay_provider_vpn_type, a column present only on openvpn/ipsec interface tables -- so for a
  WireGuard/AmneziaWG source the query errored and EVERY shield twin resolved to a NULL provider link.
  Now selects only the column that exists for the source table.
- API: the unified interfaces handler silently capped page_size at 100, truncating interface lists to
  the default 20; raised to 5000 so the client-side-paginated views fetch the full set.

### UI

- Interface tables (unified + WireGuard + OpenVPN + IPSec): top pagination with chevron controls,
  natural-numeric sort by interface name (wgX2 < wgX10), digital-twin cluster grouping preserved.

## v0.9.4.38 (2026-06-21)

### Features

- DNS stack deployment: a resolver stack (dnsmasq, optionally CoreDNS) can be deployed to any agent on
  demand -- multi-distro (apt/dnf/yum/zypper/pacman/apk) and arch-aware CoreDNS binary. New per-agent
  "Deploy DNS stack / Install CoreDNS" controls under Site Settings -> DNS, an admin endpoint, and an
  agent DNS-capability flag surfaced in the agents list (used to filter copy/sync targets).
- Custom DNS record sync: pull custom DNS records/aliases from per-agent AdGuard Home and/or Pi-hole
  sources (read-only), merge them (priority-ordered; domain-routing wins; highest-priority source wins
  on conflict), store them centrally, and push them to each agent's dnsmasq (host-record / address /
  cname). Credentials encrypted at rest (AES-256-GCM), set-only. A worker keeps each agent in sync at
  its configured interval. Site Settings -> DNS reorganized into tabs.
- Domain routing copy-to-agent: bulk multi-select, an agent filter above the table, and a "keep learned
  IPs in sync" option (worker mirrors learned IPs from a source group to its synced copies). The system
  pseudo-agent is hidden from the agent pickers.

### Fixes

- Security (open-resolver prevention): the agent verifies+repairs the DNS firewall (block :53 from the
  public IP, IPv4 AND IPv6) on EVERY reconnect when a resolver is present; rule application is fully
  idempotent, so a partial state (e.g. UDP blocked but TCP/IPv6 open) is healed instead of skipped on an
  early-return. Also applied in the deploy-stack path so a freshly installed dnsmasq is never an open resolver.
- Overlay client bypass routing: the agent bypass table (50) is now populated from ALL main-table routes,
  not just hardcoded `wgRouter*` interfaces -- bypass networks reachable via a site-to-site link
  (e.g. wg_DC1_US) or any other path now resolve, so shielded clients can reach those LANs.
- OpenVPN overlay veth subnet: agent applies the Gateway-sent CIDR verbatim instead of recomputing
  (extends the v0.9.4.34 single-source-of-truth fix to OpenVPN; IPSec uses a fixed pool, unchanged).
- UI: OpenVPN exit edit no longer shows name "unknown"; the geo multi-exit menu and the add-sync-source
  modal use opaque design-system backgrounds (var(--card)).

### Migrations

- 009 (dns-stack capability + learned-rules sync bookkeeping) and 010 (custom DNS sync tables) must be
  applied on rollout. 009 touches postgres-owned tables and needs the DB owner.

## v0.9.4.35 (2026-06-20)

### Features

- Domain routing: a routing group can now be copied to another agent directly from the
  `/connectivity/domain-routing` rules table (new "Copy to agent" row action). The copy targets
  a chosen agent and an exit point validated against the exits actually available on that agent
  (default gateway, or a WireGuard/OpenVPN/IPSec exit), duplicating the group and all its rules
  and triggering the normal sync to the target agent.

### Fixes

- OpenVPN exit points: the exit/provider name no longer shows "unknown" when editing an exit
  from the geo view -- the click handler matched on a non-existent `peer_name` field instead of
  `exit_name`.
- Exit-point geo view: the multi-exit selection menu now has an opaque background (it referenced
  a non-existent `--surface` token, so the teleported menu rendered transparent; now `--card`).
- Overlay-exit veth-subnet hardening (OpenVPN): the agent now applies the Gateway-sent veth
  subnet CIDR verbatim instead of recomputing it locally, extending the v0.9.4.34 single-source-
  of-truth fix to OpenVPN exits. IPSec uses a fixed overlay pool with no competing CIDR and was
  left unchanged.

## v0.9.4.34 (2026-06-20)

### Fixes

- Overlay exit points: fix a veth-subnet desync that left a freshly-created single exit point
  unreachable (handshake never left the host) when the agent's configured veth prefix is not
  /28. The single activation path sent only the subnet index and let the agent recompute the
  CIDR with a /28-centric formula, which diverged from the Gateway's /30 allocation (the
  endpoint route then pointed at a dead gateway). The Gateway now sends the allocated CIDR --
  exactly as the bulk autostart/reconnect paths already do -- and the agent applies it verbatim
  instead of recomputing. The agent has no DB access, so the Gateway/DB is the single source of
  truth for the configured overlay network.
- Dashboard system live-metrics chart: the CPU bars no longer replay the grow-from-zero
  animation on every refresh (the "jump"). The x-axis time labels change each refresh, so
  ECharts treated every update as an initial render; animation is now disabled so the bars snap
  to their values and the chart scrolls purely from the data shifting.

## v0.9.4.33 (2026-06-20)

### Exit-point geo view

- The Healthy / Degraded / Offline health legend moved from the top header to a bottom-centered
  position over the map (on the baseline of the PROJ·GEO·ECHARTS label). The provider legend
  stays in the header. Applied to all geo views that carry the legend (unified, OpenVPN overlay,
  WireGuard peers).

## v0.9.4.32 (2026-06-20)

### Exit-point geo view

- The exit hover tooltip now shows the exit name (it was "Unknown" -- it read a non-existent
  field instead of `exit_name`).
- Clicking a map location with MULTIPLE exit points now opens a small selection menu to choose
  which exit to edit, instead of jumping straight into editing one. Single-exit locations edit
  directly. Applies to all exit-point geo views (unified + protocol-specific).

## v0.9.4.31 (2026-06-20)

### Exit-point geo view polish

- Provider-interface colors on the exit-point geo map now come from the active theme palette
  (Settings) instead of a fixed built-in palette.
- The geo-view toggle/tab uses the globe icon across the exit-point views (was a map icon on
  the unified view; the OpenVPN geo tab gained the icon).

## v0.9.4.30 (2026-06-20)

### Exit-point geo view consistency

- The WireGuard (`/vpn/wireguard/peers` exitpoints/geo) and OpenVPN (`/vpn/openvpn/clients`
  exit-points/geo) protocol-specific exit-point geo views now use the SAME UnifiedGeoGraph
  component and data source as `/vpn/unified/exits`, so all three look and behave identically
  (provider-hue fill, health ring, agent-located hubs, 1px lines) and react to their filters.
  The OpenVPN exit-point geo (previously divergent/missing) is now present and consistent.

## v0.9.4.29 (2026-06-20)

### Exit-point geo view

- The exit-point geo map now reflects the active filters: it renders the same filtered list
  as the table/cards (it previously fetched its own unfiltered dataset and ignored the
  protocol / health / interface / search filters). Same fix for the OpenVPN exit geo.
- Reworked the map encoding to scale to many exits: each exit marker's fill is colored by its
  PROVIDER INTERFACE (a fixed palette), health is the marker ring (now a thicker, clearly
  visible green/amber/red border), and connection lines are 1px in the provider hue and faint
  at rest, brightening on hover. A two-section legend maps providers and health states.
- Provider-interface hubs are now placed at the geolocated PUBLIC IP of the agent that hosts
  the interface (previously they were drawn at the first exit's coordinates, so a provider
  could appear on the wrong continent). Applies to both the unified and OpenVPN exit geo views.

## v0.9.4.27 (2026-06-20)

### Fixes

- Bulk peer deletion now waits for the agent's confirmation and then hard-deletes the DB
  row (matching the reliable single-delete path), instead of fire-and-forget relying solely
  on the async WebSocket response -- a lost/dropped response left peers removed from the
  config but orphaned in the DB and still showing in the connections view.
- Dashboard system live-metrics chart: the CPU bars no longer re-grow from zero on every
  refresh (the "jump"). Real-time updates apply instantly; the right-to-left scroll comes
  from the data shifting. The initial render still animates.

## v0.9.4.26 (2026-06-20)

### Exit point count consistency (follow-up)

- The overlay-exit "connected" counts on the dashboard and /sites VPN Tunnels cards now use
  health_status = 'healthy' (an exit is connected when its tunnel is up AND healthy). The
  previous predicate (network_namespace) counted offline exits -- which still have a namespace
  -- as connected, so the cards showed e.g. 209/209 while four exits were offline. All count
  surfaces now agree with the exits view (230/234).

## v0.9.4.25 (2026-06-20)

### VPN exit points -- creation, isolation, and counting

- Fixed single exit-point creation ("Add Exit Point"): the per-exit network-namespace
  activation was tied to the HTTP request context and aborted the moment the response
  returned, so a newly created WireGuard exit often never got its namespace. Activation
  now runs on a background context, matching the bulk-import path. The same auto-activation
  gap is fixed for OpenVPN.
- Hardened against an overlay exit ever installing the host default route: the agent refuses
  to bring up on the host any config that sets a default route (it must run inside the exit's
  namespace), and the gateway no longer host-starts/restarts overlay-provider interfaces. A
  misconfigured exit can no longer hijack the host default route and sever connectivity.
- Overlay exit points are now counted consistently across the dashboard, /sites and
  /vpn/unified/exits. WireGuard overlay exits carry their live state in network_namespace
  (not is_connected, which the agent does not maintain for overlay-provider peers), so counts
  gated on is_connected dropped them; they now use the same predicate as the OpenVPN/IPSec
  exit counts.

### Agent reliability on root

- All agent system commands route through the sudo-aware exec helper, which runs commands
  directly when the agent is root instead of wrapping them in sudo. Wrapping in sudo as root
  triggered a hostname-resolution delay that, on slow DNS, timed out and corrupted output --
  causing Suricata to be reported as not running, CrowdSec/shield metrics to be misread, and
  overlay-exit is_connected to be reported false despite active handshakes. 57 hardcoded sudo
  call sites across the agent were converted.

### Bulk exit import

- New bulk exit-point import: upload a ZIP of WireGuard/OpenVPN/IPSec profiles; the protocol
  is auto-detected, exits are provisioned sequentially per agent with geo lookup, and a
  progress job reports per-exit success/failure with retry.

### DNS / install hardening

- Agent install now installs resolvconf while preserving a working resolver with public
  fallbacks, so installing resolvconf cannot leave the host without DNS. The agent's
  resolv.conf writer keeps public fallback resolvers so a reboot cannot deadlock when the
  VPN-internal resolver is unreachable.

### UI

- Filter stat cards across the VPN / interface / user views now reflect the active filter.
  The exits table shows the last latency-update timestamp under the latency value. Various
  modal migrations and counter-consistency fixes.

## v0.9.4.14 (2026-06-19)

### Exit points health card refinement

- The VPN exit points Healthy card now shows the healthy/total count (e.g. 185/188) beneath
  the health donut, and the donut is centered within the card.

## v0.9.4.13 (2026-06-19)

### Security fixes

- TOTP: the authenticator secret was provisioned with HMAC-SHA256 in the QR while the
  server verified with HMAC-SHA1, so codes from standards-compliant authenticator apps
  failed to verify. Provisioning is now SHA1 (the verifier's algorithm and the universal
  default); existing enrollments are unaffected.
- Account seeding: the default admin/system accounts are now created with a cryptographically
  random initial password, logged once for the operator to rotate, instead of a hardcoded
  weak default (CWE-1392). The idempotent update path preserves operator-changed passwords.
- Agent WebSocket auth: the connection identity is now bound to the agent_id cryptographically
  proven inside the verified JWT, and a message agent_id that disagrees with the token is
  rejected -- closing a cross-agent identity-confusion gap. The enrollment (no-JWT) path is
  unchanged; field agents reconnect without disruption.
- Overlay routing: the veth-infrastructure route filter inspected the wrong address octet and
  missed most veth subnets; it now exact-matches the agent's overlay-state allocations (with a
  corrected fallback heuristic), so veth infrastructure is reliably excluded from route
  discovery and sync.

### Dashboard & exits UI

- Dashboard system card: CPU is now rendered as bars and memory as a smooth spline (was a
  combined line chart).
- VPN exit points: the Healthy stat card now shows the health percentage as a mini donut
  (matching the dashboard health ring) instead of a raw count.

### Test coverage

- Added extensive unit tests across the gateway and agent (security-critical auth/JWT/PKI and
  enrollment paths, config generators, parsers, and overlay routing math). No functional
  change; several latent/dead-code parser limitations were documented in-test rather than
  masked.

## v0.9.4.11 (2026-06-19)

### Remove unused frontend files + agent-delete test fix

- Removed 37 unreferenced .vue files (dead code): abandoned overlay/openvpn-overlay
  routing UIs, old IPSec views, dashboard cards replaced in the console redesign, and
  unused analytics/chart/ui components. Build verified green. PasskeyLogin and the subnet
  calculator were kept as possibly-planned-but-unwired.
- Updated the agent-delete unit test to match the full agent-scoped-table purge.

## v0.9.4.10 (2026-06-19)

### Fix: autovacuum editor showed 0 after save

- The autovacuum editor read the wrong response field names -- the GET endpoint returns
  the API names (autovacuum_vacuum_threshold, ...), not the short display names -- so the
  inputs initialised to 0 and saving could push zeros. Now reads the correct field names;
  the GET -> edit -> save -> GET round-trip is verified. Live PostgreSQL settings were not
  affected (they stayed at the defaults).

## v0.9.4.9 (2026-06-19)

### Autovacuum tuning from the Database Maintenance UI

- The autovacuum parameters on /maintenance/database are editable again. Vacuum/Analyze
  threshold, Vacuum/Analyze scale factor (as %), and Naptime can be changed and applied
  (ALTER SYSTEM + reload), each with a recommended-value tooltip on hover. Max Workers /
  Cost Delay / Maintenance Work Mem stay read-only (Max Workers needs a server restart).
- Migration 050 grants the privycs role LEAST-PRIVILEGE `ALTER SYSTEM` on exactly those
  five autovacuum parameters plus `EXECUTE` on `pg_reload_conf()`, so tuning works without
  the gateway connecting as a database superuser. Verified that no other parameter (e.g.
  shared_buffers) becomes settable.

## v0.9.4.8 (2026-06-19)

### Site-to-site peers auto-whitelisted in CrowdSec (no more self-inflicted bans)

- A trusted site-to-site link's own traffic (e.g. an ICMP ping across the tunnel) could
  trip a noisy Suricata signature (GPL ICMP PING, SID 2100366) on one side, CrowdSec
  would then auto-ban the peer's IP, and the firewall would silently drop ALL packets
  from that peer -- including the WireGuard handshake -- so the tunnel quietly died with
  no obvious cause.
- The gateway now keeps every site-to-site peer's remote endpoint IP in the hosting
  agent's CrowdSec whitelist. A reconciler runs at startup and every 15 minutes
  (protecting all existing links), and deploying a link immediately whitelists both
  peers' endpoints. Only real site-to-site peers are whitelisted -- VPN-provider and
  client (shielded/mobile/router) peers are excluded.

## v0.9.4.7 (2026-06-19)

### Thorough agent deletion + multi-arch publish automation + system-agent display

- Deleting an agent now purges EVERY row it owns across all agent-scoped tables
  (time-series, logs, metrics, config), not just the handful covered by the old
  ON DELETE CASCADE. Retired agents previously left millions of orphaned rows behind.
  The sweep deletes the config row first (so background workers stop seeing the agent)
  and repeats until no trigger-generated rows remain.
- Migration 049 drops the foreign key `dns_config_audit.config_id ->
  dns_configurations.id`. An audit table must not reference the table it audits: the FK
  made every `dns_configurations` row -- and therefore any agent owning DNS config --
  impossible to delete.
- Build: `make agent` and `make gateway` now always publish BOTH linux/amd64 and
  linux/arm64 to the download server (previously only the host arch, so ARM agents
  could not self-update). `make publish-github-release` refreshes the multi-arch
  binaries too, and the downloads-retention prune now covers the arm64 binary families.
- The dashboard Site Health count and the Analytics agent selector now exclude the
  gateway's own system pseudo-agent (`privycs-system`, which carries host metrics, not a
  real site), so the dashboard agrees with /sites.

## v0.9.4.6 (2026-06-19)

### Security: close P0-2 (agent authentication bypass + default TLS verification)

- Removed the legacy `agent-token-` authentication bypass on BOTH the agent WebSocket
  path (`validateJWTToken`) and the HTTP API (`ValidateAuthToken`). They accepted any
  token with that prefix without a cryptographic check, allowing an on-network attacker
  to impersonate any agent. Only per-agent enrollment JWTs are accepted now. Agent
  enrollment is unaffected (separate `enroll_auth` path with a validated enrollment
  token); agents without a JWT must (re-)enroll.
- The agent now VERIFIES the gateway's TLS certificate by default. `skip_tls_verify`
  is a new agent config field (default false); it was previously hardcoded to skip,
  which left a man-in-the-middle channel open. Set `skip_tls_verify: true` only for a
  gateway with a self-signed / internal certificate the agent host does not trust.
- Together these close the coupled agent-impersonation + MITM exposure.

## v0.9.4.5 (2026-06-19)

### Realtime metrics rate sanity + analytics tab spacing

- The realtime metrics Network card no longer shows absurd RX/TX spikes (e.g.
  "119 GB/s"). Rates are computed only over real >= 1s windows, the last value is held
  while the byte counters are unchanged, and any computed value above 5 GB/s -- which
  means the cumulative byte counter jumped (aggregate over a changing agent set, a
  reconnect, or a source switch) rather than real traffic -- is rejected.
- The Analytics section tabs now keep the standard 28px gap to their subpage content
  (it previously stuck directly to the tabs) across all analytics subpages.

## v0.9.4.4 (2026-06-18)

### Dashboard network card + WebSocket connection resilience

- The dashboard Network KPI card now shows cumulative RX/TX traffic in the large
  tile format (matching the realtime metrics card) instead of a tiny inline display.
  Live per-second throughput continues to live in the realtime metrics Network card.
- Agent WebSocket connections are more resilient to short host-CPU spikes: the
  heartbeat timeout was widened from 180s to 300s, and a protocol-level ping now
  counts as a heartbeat. A transient read-loop stall (e.g. heavy parallel builds on
  a shared host) no longer drops otherwise-healthy connected agents.

## v0.9.4.3 (2026-06-18)

### ARM64 (aarch64) support for the gateway and agent

- The gateway and agent now build, publish and run on arm64 (aarch64) in addition
  to amd64. Both are pure-Go static binaries; `make publish-server-multiarch`
  cross-builds and publishes privycs-{agent,gateway}-linux-{amd64,arm64}.
- Fixed an architecture correctness bug: the namespace-checker subprocess used a
  hardcoded amd64 `setns` syscall number (308). It now uses the architecture-correct
  number via `unix.SYS_SETNS`, so shielded-client / overlay connectivity checks work
  on arm64 (308 on amd64, 268 on arm64).
- Agent self-update, auto-update, version-check and binary-download now serve the
  binary matching each agent's reported architecture, with the checksum and Ed25519
  signature computed over that same file — so arm64 agents self-update correctly and
  amd64 behaviour is unchanged.
- The agent rollout flow (web-UI enrollment command -> install script -> gateway
  download) serves the arm64 agent to arm64 hosts; the install/enrollment scripts
  already detected the architecture.
- The CrowdSec RHEL repository URL is now architecture-aware (no hardcoded x86_64).

## v0.9.4.2 (2026-06-18)

### Site-to-site topology rework, multi-link selector, rename-safe status/traffic, and route failover

- The network topology was reworked from a fixed star into a real graph: the hub is
  now always anchored on the Privycs server itself (matched by hostname), external
  (router / FRITZ!Box) sides appear as their own nodes, and each link is drawn as an
  edge between its actual two endpoints instead of a line to the hub.
- Clicking a topology node that belongs to more than one link now opens a selector to
  choose which connection to edit, instead of arbitrarily picking one.
- Site-to-site link status and latency/transfer are now keyed on the stable interface
  id (backfilled automatically), so renaming a link no longer breaks its live status
  or metrics — a rename intentionally never renames the underlying interface.
- Overlapping site-to-site routes from different links now coexist via a per-link
  route metric (external/direct links preferred), so deleting one link fails over to
  the alternate path automatically instead of leaving an orphaned route.
- The agent logs page time filter now uses the same segmented control as the
  dashboard alerts card (1h / 24h / 7d / 30d).

## v0.9.4.1 (2026-06-18)

### Live site-to-site link status, latency/transfer, topology for external sides, and hybrid dialing

- Site-to-site link status now updates continuously from the agent's WireGuard
  metrics stream (the latest peer handshake), instead of being checked only once for
  a few seconds right after deploy. External/router links — which you configure on
  the device AFTER deploying — now flip from "deploying" to "connected" on their own
  once the first handshake arrives, even minutes later. They previously stayed
  "deploying" forever despite a live tunnel.
- Per-link latency and transfer are now read from the live metrics stream for every
  site-to-site link. The previous source held no rows for site-to-site interfaces,
  so latency and transfer always showed zero; they are now populated for all links.
- The network topology now renders external (router / FRITZ!Box) sides as nodes, so
  links to a non-agent device appear in the diagram and stay clickable to edit.
- Hybrid dialing for external links: when the device's reachable endpoint is provided
  (e.g. a MyFRITZ!/DynDNS address with the WireGuard port open), the agent also dials
  the device — so the tunnel can come up from either side and the handshake is more
  reliable. The endpoint field is now available even when the agent is the server.

## v0.9.3.238 (2026-06-18)

### Site-to-site to existing-keypair routers (FRITZ!Box), idempotent routing, and Connect Clients action fix

- Site-to-site to a router that already carries WireGuard peers (e.g. a FRITZ!Box,
  which keeps a single device keypair) gained an "Add peer" mode: instead of a full
  configuration file, Privycs renders just the new `[Peer]` block to add to the
  device, so the import no longer fails with "a key pair already exists". The peer
  block's public key and endpoint are read from the deployed agent interface, and
  its AllowedIPs are sanitized (transit address plus the validated networks behind
  the agent, de-duplicated).
- Routing (site-to-site) interfaces now install their peer routes idempotently
  (`Table = off` plus `ip route replace`). Previously, if a remote subnet was
  already reachable via another link, the deploy aborted with
  "RTNETLINK answers: File exists" and rolled the interface back. An explicit
  direct link now wins for its announced subnets without a hard failure.
- Site-to-site link deletion now cleans up orphaned interfaces by name on both
  agents, and a link's configuration can be downloaded again after creation.
  Clicking a node in the network topology opens that link's edit dialog.
- Connect Clients: the per-client actions (edit, delete, manage routing) were dead
  on the standalone page because its events were never wired to handlers. The menu
  entry now routes to the unified connect tab, where those actions work.
- The site-to-site delete confirmation dialog was migrated to the console design
  system with a proper header.

## v0.9.3.230 (2026-06-18)

### Self-service portal redesign, page-spacing alignment, and Headless-UI toggle consistency

- The end-user self-service portal (Dashboard, My Devices, Security) was rebuilt
  on the console design system with its own sidebar + header shell, real stat
  cards, and a real per-user recent-activity feed.
- Security hardening: changing a local password is now disabled for users whose
  identity is managed externally (LDAP/Active Directory or OAuth/SSO). The
  Change-Password card is hidden with an explanation, and the API rejects such
  changes server-side regardless of the client. Two-factor (TOTP setup and
  passkey enrollment) is wired to the real flows.
- Page layout: removed an inflated gap between the breadcrumb and the page
  header, and between the header (and tabs) and the first content/stat cards,
  so all pages match the reference spacing.
- Replaced the remaining hand-rolled toggle switches across device, peer,
  interface, certificate and migration dialogs with the shared Headless-UI
  switch component, for consistent behavior and theming.

Frontend plus gateway self-service endpoints; no API removals.

---

## v0.9.3.225 (2026-06-18)

### LDAP login diagnostics, authentication method-chain hardening, and login fixes

- LDAP authentication failures are now surfaced with their exact directory reason
  (invalid password, account disabled, password expired, must-change-password,
  account locked, and similar) in the server log and audit trail, instead of being
  silently swallowed. The user-facing message stays generic.
- LDAP user authentication binds on a dedicated connection and maps Active
  Directory result sub-codes to readable reasons.
- The login method chain was hardened: each configured method is tried in turn
  (LDAP bind, then local password), the local-password check runs only when a
  local password is actually set, and only genuine wrong-password failures count
  toward the account lockout -- an LDAP outage or account-state error no longer
  locks accounts.
- A temporary account lockout is now shown distinctly on the login screen, with
  the reason and the approximate time remaining.
- Fixed an infinite reload loop on the login page (perpetual spinner) that could
  occur after logout when an unauthenticated startup request returned 401.

Backend (gateway) and frontend; no API removals.

---

## v0.9.3.223 (2026-06-17)

### Remaining modal dialogs migrated to the console design system; dropdown and shielded-client fixes

- All remaining modal dialogs across the app were migrated to the console design
  system: the VPN management screens (IPSec and OpenVPN clients/interfaces/PKI/CA,
  overlay provider import/link/exit, add-provider/exit dialogs), the shared
  confirmation/alert host, the agent module/config modal, and the peer download/
  connect, network-group, access-control, site-to-site, security and maintenance
  dialogs. Native selects were replaced with Headless-UI dropdowns and switches
  throughout.
- Dropdowns (AppListbox) now render in a portal so they are never clipped by a
  scrollable modal or card; they flip up when there is no room below and stay
  within the viewport.
- Shielded clients are now shown by their friendly name in the top-talkers view
  (e.g. "Alice Workstation Shielded") instead of the internal routing
  identifier, with the real shield interface.

Frontend plus one gateway query change (top-talkers friendly-name resolution);
no API or behaviour changes.

---

## v0.9.3.222 (2026-06-17)

### Agent detail and Configuration redesigned on the console design system

The `/sites/{agent}/...` agent-detail experience was migrated to the console
design system:

- New agent header (icon, KPI strip for IPv4/IPv6/FQDN/Endpoint) and top tabs
  (Overview / Configuration / Routing / Updates / Logs).
- The Configuration area has a grouped, deep-searchable sub-navigation (Network /
  VPN & Security / System): searching now matches the settings INSIDE each
  section (built from an automatic build-time phrase index), shows the matched
  settings as sub-entries, and jumps to and highlights the setting.
- All configuration sections rebuilt on console panels and form controls
  (Headless-UI dropdowns and switches throughout, no native selects): Endpoints,
  System, VPN Software, DNS, Monitoring, Firewall, Security (CrowdSec / Suricata
  / Whitelist), Drift, History, NAT Traversal, Overlay, IP Rules, Log Rotation,
  Logging. The Routing, Updates and Logs tabs were rebuilt to match.
- Overview charts: network traffic is now a spline-area chart with TX mirrored
  below the zero line on a symmetric axis; CPU stays bars and memory is a spline
  on its own auto-scaled axis.
- VPN Software cards use the shared protocol brand logos.
- NAT Traversal "Add Tunnel" uses a centered dialog (no clipped dropdown).
- The whitelist table now uses the standard console table format, and the
  agent-config modal dialogs were migrated to the new design.

Frontend only; no backend, API or behaviour changes.

---

## v0.9.3.217 (2026-06-17)

### Settings, User Settings and all dialogs migrated to the console design system

Completes the settings redesign begun in v0.9.3.209 and extends it across the
application:

- All remaining /settings pages rebuilt on the console design system: System
  Config, System Updates, Email, DNS, NAT Traversal, Data Retention, DB
  Maintenance, Disk Cleanup, Log Rotation, Tools, Web Access, Digital Twin
  Autosync and Compliance Reporting -- console cards, Headless-UI dropdowns
  instead of native selects (no clipped dropdowns), and consistent form controls
  and tables.
- /user-settings rebuilt to match: a left settings rail plus the Profile,
  Security, Preferences, Notifications and API Keys tabs on the same cards,
  controls and dialogs.
- Settings search now searches inside the pages, not just the menu labels. An
  in-page phrase index is built automatically at build time from each page's
  field labels, section titles and placeholders; matched settings appear as
  sub-entries, and clicking one opens the page and highlights the setting. The
  search term is preserved when opening a result.
- All remaining dialogs and embedded panels migrated, app-wide: the shared
  confirmation dialog, the timezone picker, the chart-theme selector, the
  passkey manager, the data-retention policy/aggregation/snapshot dialogs, and
  the notification-threshold, Telegram and storage-history panels.
- Typography is now driven entirely by the design system; the settings views no
  longer carry hardcoded font sizes.

Frontend only; no backend, API or behaviour changes.

---

## v0.9.3.209 (2026-06-17)

### Settings redesigned on the console design system (foundation + Security + Email)

The /settings area is being migrated to the console design system, in batches.
This release covers the foundation and the Security group plus Email:

- A grouped, searchable settings sub-navigation (Security / System / Data &
  Storage / Operations), replacing the flat list.
- SSL/TLS, OAuth Providers, Threat Intelligence and Encryption rebuilt with
  console cards, console form controls and Headless-UI dropdowns (no native
  selects, no clipped dropdowns). The OAuth provider create/edit dialog is split
  into Connection / Appearance / Settings tabs.
- Email & SMTP rebuilt to match.
- The main sidebar scrollbar is hidden (still scrollable) and the menu-entry
  spacing tightened to the design.

The remaining settings pages (System, Data, Operations) follow in later releases.

---

## v0.9.3.201 (2026-06-17)

### Fix: Suricata engine events no longer auto-ban legitimate mobile/IPv6 clients

Suricata built-in engine events -- decoder, stream and app-layer protocol
anomalies (signature IDs 2200000-2299999, e.g. "STREAM 3way handshake SYN resend",
"STREAM packet with invalid timestamp") -- are protocol noise, not attacks. They
false-positive heavily on legitimate mobile, IPv6 and asymmetric traffic, where a
single anomalous packet could trigger a multi-hour ban of the source and lock real
users out of the server. Two independent ban paths fed on these events; both are
fixed:

- The gateway auto-ban engine now treats Suricata engine events as alert-only and
  never bans on them. Real threat signatures (ET / ETPRO / CINS / Dshield, IDs
  outside that range) still auto-ban normally.
- CrowdSec is restored to a pure bouncer for Suricata: the agent idempotently
  disables the native CrowdSec Suricata log acquisition on every start (and keeps
  it disabled), so detection and ban policy live solely in the documented path
  Suricata (sensor) to gateway (policy) to CrowdSec (enforcement). The community
  blocklist and the non-Suricata scenarios are unaffected.

---

## v0.9.3.200 (2026-06-16)

### Site-to-Site links to external routers and FRITZ!Box

Site-to-site links can now connect a Privycs agent to an external WireGuard device
that is not running an agent -- a standard router (UniFi, OPNsense, pfSense, and
similar) or a FRITZ!Box. A new "Add External Link" wizard, in the New Link menu on
the /vpn/unified/connections/site-to-site page, walks through it:

- Pick the local Privycs agent and the remote device type.
- Choose which side listens, so the agent can be the server (the device dials in)
  or the client (the agent dials the device). A FRITZ!Box behind CGNAT stays the
  dialing client.
- When the agent is the server, either generate a ready-to-import WireGuard .conf
  for the device and download it, or just provide the device's public key.
- When the agent is the client, upload the config the router exported for this
  peer: the agent adopts that identity and adds the router as its peer, so the
  tunnel comes up with no key exchange and no changes on the router.

The generated FRITZ!Box file is deliberately minimal (no DNS/MTU/Table/hooks) and
uses the box's own LAN address, which FRITZ!OS requires -- it silently rewrites or
rejects anything else. Generated configs are stored encrypted at rest. The
existing agent-to-agent quick-link flow is unchanged.

---

## v0.9.3.198 (2026-06-16)

### Maintenance Center redesigned on the console design system

The /maintenance area and all three tabs (Data Aggregation, DB Maintenance,
Backups) were rebuilt on the console design system: KPI cards, aggregation tier
grid + completeness table, DB maintenance operations + storage-health donut +
autovacuum panel + table statistics, and the backups area (automatic backups,
remote storage, and the database/gateway/agent backup tables). Every dialog
(gap details, backfill, DB operation, backup confirm) moved to the console modal
design. The per-gap backfill button is properly sized and no longer collapses
to an icon while running.

### Backup storage usage + collapsible backup panels

- The Remote Backup Storage donut now shows real disk usage: the backup-mount
  status endpoint reports total/used/percent (via df), not just free space, so
  the gauge and Free/Used/Capacity reflect the actual mount.
- "Automatic Backups" and "Remote Backup Storage" are now collapsible panels,
  collapsed by default, so the page leads with the backup tables.

### Aggregation completeness no longer counts not-yet-aggregatable data as missing

The aggregation worker runs with a safety window, so the most recent interval(s)
cannot have been aggregated yet. Completeness now stops counting "expected"
points at NOW()-2*interval (matching the gap detector's buffer) and scales the
measurement window to the interval, so healthy tiers read 100% instead of being
dinged. In particular the Hourly to Daily tier, which a fixed 24h window could
not measure, now reports correctly instead of 0%.

### Tools redesigned (Subnet Calculator + MTU Discovery)

Both /tools tabs were rebuilt on the console design system: the Subnet
Calculator (base/excluded inputs, defined-networks picker, cloud-IP fetcher,
WireGuard/OpenVPN/plain result formats) and MTU Discovery (KPIs, target
selection, per-protocol interface MTU configuration with overhead bars, and the
discovery results table). The cloud-provider/service and MTU agent selectors use
the standard Headless UI dropdowns, and the WireGuard brand logo no longer
clips.

### Site-to-Site topology view

The /vpn/unified/connections/site-to-site tab was redesigned as a hub-and-spoke
topology: KPIs, an SVG mesh map (the hub is derived as the most-connected agent,
spokes laid out on 45-degree diagonals), a Link Health summary, and a dense
links table. Per-link latency and transfer are now real values -- the links API
joins the WireGuard peer stats (latency, rx/tx) for each link's interface. The
routed-subnets column is compact (count + first network, full list on hover),
and the New Link wizard uses the console modal design.

## v0.9.3.188 (2026-06-16)

### Analytics Center redesigned on the console design system

The /analytics area and all five tabs (Security, Network, VPN, Peer,
Fragmentation) were rebuilt on the console design system: icon-chip section tabs
with a teal underline, a unified toolbar (agent/interface/peer selectors,
segmented time range, refresh, data-source badge), KPI accent cards and framed
chart cards. The data-source badge is now a single dynamic indicator that
reflects the adaptive table selection -- it shows "Raw Data" (blue) when a query
hits the raw tables and "Aggregated Data" (teal) for rollup tables -- replacing
the previous duplicate/contradictory badges. Each tab's time-range selection
persists across reloads.

### Analytics traffic, bandwidth and stability charts fixed

- The RX/TX traffic and bandwidth charts now use a symmetric vertical axis
  (positive RX, negative TX of equal height with a centred zero line) and
  compact, magnitude-aware axis labels, so small values no longer collapse to
  "0" and the plot is no longer clipped inside its card.
- Connection stability is rendered as a CSS-grid heatmap (peers by time, with
  connected/disconnected/no-data cells) matching the Access Control topology
  matrix.

### Audit Log redesigned, with security incidents and persistence

- The /audit-log page was redesigned on the console design system (KPI cards,
  toolbar filters, event table, detail dialog).
- The audit log now surfaces security incidents (unauthorised access attempts
  and rate-limit violations) alongside authentication and user-account events by
  unioning them from the activity store; high-volume autoban churn is
  deliberately excluded so the log stays focused on identity and intrusion.
- The time-range filter selection persists across reloads.

### Consistent page width across the console

All console pages now align to the same left edge: the redundant
max-width/centering wrapper was removed from 46 views so every page sits flush
against the layout padding, matching the Dashboard and Sites pages (previously
those had a visibly smaller gap from the sidebar than the rest).

### Alphabetical dropdowns

All entity/data dropdowns across the app (agents, interfaces, users, networks,
peers, templates, providers, certificates, groups, exit points and more) now
sort alphabetically (case-insensitive, natural-numeric) by their visible label,
with any "All ..." option kept first. Ordered enums (time ranges, severity,
cipher strength, log levels, durations, key sizes) keep their logical order.

## v0.9.3.179 (2026-06-16)

### Security Alerts: medium/low events, live feed, blocked repeats, denser layout

- The agent now forwards medium and low Suricata events to the gateway (previously
  only high/critical were sent), so the Security Alerts feed surfaces them; the
  severity legend defaults to all four severities and a fifth Low KPI card was added.
- /alerts gets a true live feed: it subscribes to the per-alert
  `suricata_security_alert` broadcast and prepends new alerts on every time range
  (previously a 1h-only count-triggered reload).
- Repeat offenders (already-banned IPs that re-attack) now appear as their own
  low-severity entries with a "Banned" badge -- the same stream the dashboard
  Security Events card shows as "low" -- seeded from the persistent
  security-events feed and kept live over the WebSocket.
- The alert feed is more compact (agent shown next to the threat category, tighter
  spacing) and the time-range + severity filter selection persists across reloads.

### Suricata source-IP whitelist suppression

Suricata alerts whose SOURCE IP is on the CrowdSec whitelist (most importantly the
host's own public addresses, which trip rules on their own outbound traffic) are
now dropped at gateway ingestion -- before storage, auto-ban evaluation and
broadcast -- rather than only being exempt from bans. Only the source is checked
(never the destination), and the whitelist entry itself is the control.

### Exit-point health changes persist in the activity feed

Exit-point health changes were broadcast live but vanished on reload because the
activity endpoint did not read the `overlay_endpoint_history` table where they are
persisted. The `/api/v1/activity` feed now includes them (with old/new status), so
they survive reload with the same healthy/offline colouring as the live events.

### Sites: agent update badge triggers the update

On /sites the agent "update" badge is now a button that triggers the binary
update (it previously bubbled to the card and only opened the agent settings) and
shows the live update/restart progress in place.

## v0.9.3.169 (2026-06-15)

### Security Alerts page redesigned on the console design system

The Security Alerts page (/alerts) was rebuilt on the console design: a clickable
severity legend that doubles as the severity filter, time-range segments, an
agent selector and refresh in the page header; four severity KPI cards
(Critical / High / Medium / Total); and a console event feed with severity-tinted
shield icons, the source IP (with country flag and geolocation hover), severity
and event-count badges, the signature and SID, the threat category, the
originating agent and a relative timestamp. Presentation-only -- the severity
filter, time-range, agent filter, pagination, geolocation lookups and real-time
WebSocket alert refresh are all preserved.

## v0.9.3.168 (2026-06-15)

### Security Center redesigned on the console design system

The entire Security Center (Metrics, Bans, Intrusion, Analytics, Audit, Geo) was
rebuilt on the console design: icon-chip section tabs, KPI strips, console tables
and panels. Presentation-only -- every metric, table, chart, filter, sort,
pagination and management action is preserved.

- Metrics: KPI cards plus a Protection Overview (donut + blocklist/banlist
  breakdown bars). The breakdown bars now share one denominator (the combined
  blocked+banned total) so the four bars are comparable and sum to 100%.
- Bans: both Active Decisions tables (manual + CrowdSec) on console tables with
  agent/IP/origin/expiry cells and a pager; the Scenario column is width-capped
  and clamps to two lines with the full text on hover.
- Intrusion: clickable severity legend (acts as a filter) and time-range
  segments, severity KPI cards, and a Recent Alerts panel; alert rows use the
  console alert-row layout (severity badge, source/dest, protocol/category
  pills, SID, auto-ban tags).
- Analytics: data-source toggle (Consolidated/CrowdSec/Suricata) and time-range
  segments, a Total-Bans chart card with Current/Average/Peak, six threat
  category mini-charts, and a ban-domain distribution panel.
- Audit: an overall-score ring hero, four category score cards (Detection keeps
  its detailed score-breakdown popover), Action Items and Audit Summary panels,
  and the external threat-intelligence summary.
- Geo: rebuilt around the world map -- a dark base map with value-coloured,
  glowing aggressor points and animated attack vectors that converge from each
  aggressor onto the agent location (geolocated from the agent's public IP); the
  Top Aggressor KPI now shows the country's true share of the total.

## v0.9.3.154 (2026-06-15)

### Connectivity area redesigned on the console design system

The whole Connectivity area (Networks, Network Groups, Route Templates, Agent
Groups, Route Assignments, Domain Routing and Service Discovery) was rebuilt on
the console design: page headers, KPI strips, console tables and per-tab
toolbars. Presentation-only -- all data, sorting, pagination and management
actions are preserved.

- Every dialog in the area (Create Agent Group, Add Routing Rule, Create
  Template, Add/Edit Service, service detail) uses the standard console dialog
  header (kicker + title + subtitle + close) with a compact body/footer;
  in-modal dropdowns no longer clip.
- The Add Routing Rule and Add Service dialogs lay related fields out
  side-by-side so the common cases fit without scrolling.
- Domain Routing tables: the Routing Rules and Service Templates tables use a
  fixed column layout so they no longer overrun their container; the service
  name truncates to one line and the description clamps to two lines with an
  ellipsis.

### Per-service "Skip TLS verification" toggle for health checks

HTTPS health checks can now skip TLS certificate verification per service, for
internal hosts that present self-signed or internal-CA certificates (previously
only a global agent-wide environment switch existed).

- New `health_check_skip_tls` column on services (migration 007), threaded
  through the gateway service catalog, the agent health dispatch and the agent
  HTTPS checker (OR-combined with the existing global env switch). Default is
  off, so every existing service keeps strict verification.
- A "Skip TLS verification" toggle appears in the Create Service and Edit
  Service dialogs when the check type is HTTPS, and round-trips through the API.

### Web Access redesigned on the console design system

The Web Access page (clientless reverse-proxy resources) was rebuilt on the
console design: page header with live indicator, KPI cards, search/status
toolbar and a console resource table with health dot, target and per-row
actions. Presentation-only -- search, status filter, sorting, pagination,
add/edit/delete, health-check and open-in-browser are all preserved.

- The large Add/Edit Resource editor (nine tabs) was migrated to the design
  system: console dialog header, the pill segmented tab control used by the
  interface expert dialogs, console form fields across all tabs, and standard
  footer buttons. Every tab, field and validation is preserved.

## v0.9.3.147 (2026-06-15)

### Access Control redesigned on the console design system

The Access Control area (Network Access / Firewall Rules / Access Topology /
Device Posture / Traffic Flows / API Keys) was rebuilt on the console design:
KPI strips, console tables, access matrix, the topology heatmap, the API-key
cards and the per-tab toolbars. Presentation-only -- all data, sorting,
pagination and management actions are preserved.

- All dialogs in the area (Grant Access, Add/Edit Policy, report detail, Create
  API Key) use the standard console dialog header (kicker + title + subtitle +
  close) with a compact body/footer; in-modal dropdowns no longer clip.
- The access topology matrix is rendered as a CSS-grid heatmap (rows grouped by
  user group, columns by network) instead of the chart canvas, with per-cell
  hover detail.
- Topology fix: a user who belongs to several groups now appears under EACH
  group with the rights granted in that group's context, instead of being
  collapsed to a single row (so newly added groups always show up). The tab also
  refetches on each visit so new groups/grants appear without a manual reload.

### Stat cards + tabs consistency

- The KPI stat-card child styles (icon chip, large value, bottom accent bar) are
  now defined globally, so the redesigned pages render their stat cards
  consistently instead of appearing flat.
- Tab buttons are single-row and no longer wrap to two lines when a tab bar has
  many tabs.
- Dashboard Security Events: medium-severity events now use the amber (warning)
  badge that matches their row icon instead of the red high-severity badge.

### Site-to-site: a link rename no longer breaks the tunnel

Renaming a site-to-site link changed the derived WireGuard interface name, so a
re-deploy created a second, differently-named interface that collided with the
old one's routes ("RTNETLINK answers: File exists") and left the link in error.
The re-deploy now reads the live interface name by interface id and keeps it
stable; the link display name is decoupled from the interface name.

---

## v0.9.3.142 (2026-06-15)

### Users page redesigned on the console design system

The Users area (Users / AD-LDAP / User Groups / Devices) was rebuilt on the
console design: KPI strips, table+card views with a view toggle, role pills,
security badges, and per-tab toolbars. Presentation-only -- all data fetching,
sorting, pagination, role/group/device management and modals are unchanged.

- Tabs carry live count badges; buttons use the inline console button sizing.
- All dialogs (Create/Edit User, Create/Edit Group, Manage Members, Delete
  Group) adopt the standard console dialog header (kicker + title + subtitle +
  close) and a compact header/body/footer, matching the Create Interface dialog.
- Headless-UI dropdown panels (role filter, role menu, device user assignment)
  use the console menu styling and no longer clip inside the card.
- Security badges render inline; the card view now also shows the LDAP/AD badge.
- The AD/LDAP configuration (LDAPSyncSettings) was restyled to the accordion +
  Connection/Search/Mapping/Schedule sub-tabs layout, bindings preserved.
- Long device address lists are truncated in the table.

### Site-to-site peers: meaningful names + stale-peer cleanup

Every site-to-site peer was stored with the hardcoded name "S2S Peer", and a
re-deploy/edit (which regenerates the WireGuard keys) inserted a new peer row
without removing the superseded one, so dead peers accumulated on an interface
and polluted the device list.

- Peers are now named from the link and the remote site, e.g. `DC1-DC2 -> nbg`.
- A new prune step removes superseded routing peers (different public key) on the
  interface during (re)deploy, so orphans no longer accumulate.

---

## v0.9.3.138 (2026-06-15)

### Dashboard Security Events card now reads a persistent unified feed

Low-severity security events vanished from the dashboard Security Events card on
reload: the card stitched its feed from active (expiring) CrowdSec decisions plus
ephemeral WebSocket pushes, and the activity endpoint it used explicitly excluded
the high-frequency `suricata_threat_blocked` events. The underlying data was
already persisted -- the card just wasn't reading it.

- New admin endpoint `GET /api/v1/admin/security-events?range=&limit=` returns a
  persistent, all-agents, all-sources feed: a single indexed UNION over Suricata
  alerts, CrowdSec alerts, CrowdSec decisions (including expired ones, flagged
  `active:false`) and security-relevant system audit events (including
  `suricata_threat_blocked`), normalised to one shape and ordered by time.
- A dedicated `idx_suricata_alerts_timestamp` index (created CONCURRENTLY at
  startup) keeps the global newest-N query fast on the large alerts table.
- The Security Events card now reads this endpoint, so low-severity events
  persist across reloads; the range switcher refetches and live WebSocket pushes
  still prepend instantly.

---

## v0.9.3.137 (2026-06-14)

### Scroll affordance standardised as a global directive

The dashboard scroll-hint introduced in v0.9.3.136 is now a reusable global Vue
directive, `v-scroll-hint`, so any card can opt in with a single attribute (no
import, no markup). It injects a bobbing down-chevron and a soft fade pinned to
the card's bottom-right, shown only while content overflows and hidden once
scrolled to the bottom.

- Core logic extracted to a framework-agnostic tracker (scroll + subtree
  mutation + resize, batched per animation frame); the directive pins the chevron
  to the nearest card panel, including Tailwind-utility cards.
- The four dashboard cards were migrated from the per-card composable to the
  directive, and the affordance was rolled out to the genuine card scroll areas
  across the app (alerts streams, the documentation list, the upgradable-package
  lists, and the MTU target list). Modals, dropdowns, listboxes, table scrollers
  and log viewers are deliberately excluded -- they are not cards.

---

## v0.9.3.136 (2026-06-14)

### Dashboard cards: scroll affordance + Updates summary in the title

- The **Updates** and **Certificates** dashboard cards now show a small bobbing
  down-chevron (with a soft fade) in the bottom-right corner while more content
  sits below the fold. It only appears when the list actually overflows and hides
  once scrolled to the bottom, so short lists stay uncluttered. Backed by a
  reusable `useScrollHint` composable that tracks overflow via scroll, subtree
  mutation, and resize, batched per animation frame.
- The **Updates** card moves its summary (pending package total and security
  count) into the card title; the redundant totals row was removed from the
  scrollable body. The full breakdown (systems / packages / security) is shown in
  the title's tooltip.

---

## v0.9.3.135 (2026-06-14)

### Network catalog: VLAN tag could not be saved or cleared

Editing a network in Connectivity > Networks raised a native browser validation
popup ("value must be greater than or equal to 1") and silently failed to persist
the VLAN tag. Two backend bugs and one frontend cause were fixed:

- `CreateNetwork` never listed `vlan_id` in its INSERT and `UpdateNetwork` never
  listed it in its UPDATE, so a VLAN tag was silently dropped (the API returned
  success while the DB stored NULL). Both statements now persist `vlan_id`, so a
  tag can be set, changed, and cleared.
- A VLAN id of `0` is now coalesced to NULL ("no VLAN tag") before persistence, so
  an untagged subnet no longer trips the `vlan_id >= 1` check constraint.
- The shared number input no longer emits native HTML5 `min`/`max` attributes, so
  optional numeric fields (such as the VLAN id) no longer raise the browser's
  native validation bubble. Range is still enforced in the form's own validation
  and the stepper buttons still clamp to the configured bounds.

### Auto-update: a stuck pending state no longer blocks re-triggering

An agent whose binary update stalled in a non-terminal state (e.g. `pending`)
could be blocked from ever being re-triggered, because the 5-minute staleness
expiry existed only in the status endpoint, not in the worker's eligibility
check. `classifyEligibility` now applies the same 5-minute expiry, so a stale
in-flight state is marked failed and the agent becomes eligible again.

---

## v0.9.3.134 (2026-06-14)

### AmneziaWG install: actionable kernel-headers error

When installing AmneziaWG (which builds a DKMS kernel module), the agent installs
the headers matching the running kernel. On cloud images the booted kernel can be
older than the current repo kernel, so the exact `linux-headers-<kernel>` package
is missing and `apt` exits 100. The agent now:

- retries the exact headers package once after a fresh `apt-get update` (handles a
  stale index), and
- on persistent failure returns an actionable message (cloud / Proxmox / generic)
  with the exact fix command (e.g. `apt-get install -y linux-image-cloud-amd64
  linux-headers-cloud-amd64 && reboot`) instead of the generic "not available?".

It deliberately does NOT fall back to a meta headers package: DKMS must build
against headers matching the running kernel, not the latest one.

---

## v0.9.3.133 (2026-06-14)

### Protocol list views aligned to the unified console design

- **Interface and client tables** (WireGuard / OpenVPN / IPSec) aligned to the
  unified views: the IP/Address column was dropped from the interface tables (it
  is not in the unified table), and every table's Actions column is now
  sticky-right so action buttons (download, edit, delete, …) are never clipped on
  wide tables.
- **Geo views** -- the OpenVPN and IPSec client geo maps were rebuilt on the
  console design (dark/light `mappanel`, `effectScatter` ripple markers, animated
  routes, glow-dot legend), matching the WireGuard geo view, each with its brand
  colour (OpenVPN `#EA7E20`, IPSec `#2563EB`).
- **Templates tabs** -- the WireGuard, OpenVPN and IPSec Templates tabs were made
  consistent with the unified templates page: KPI stat-card strip, a toolbar with
  a table/cards view-toggle + search + create, and both table and card views.
  Fixed the table sticking against the toolbar (an inline `margin:0` was
  overriding the `space-y` top gap).
- **Certificate CA detail modal** rebuilt on the console design (mono-kicker
  header, token fields, teal tabs).
- **Table header icons** -- the WireGuard and OpenVPN client-table headers now
  show the protocol logo (matching IPSec) instead of a generic user icon, and the
  WireGuard table header reads "WireGuard/AmneziaWG Peers".

---

## v0.9.3.126 (2026-06-14)

### Console design consistency: number steppers, hovers and dropdowns

- **Number inputs unified on the console stepper** -- the global rule that
  suppressed native number-spinner chrome had left some fields as plain inputs
  (no increment control). All bare `<input type="number">` were replaced with
  the `NumberInput` component (restyled to the console design: rounded-10px,
  surface-2, teal focus, teal up/down chevron buttons), so every numeric field
  keeps its up/down control in the right style. Fields that already had a custom
  stepper were left as-is.
- **Hovers and dropdown menus normalised** -- across 61 files the hover/active
  states that used the Tailwind `primary` scale (`hover:bg-primary-50/100`,
  `hover:text/border/ring-primary-*`, and dropdown `active ? 'bg-primary-50
  text-primary-700'`) were converted to the console tokens (translucent
  `rgba(0,205,171,…)` backgrounds, `var(--teal)` text, `var(--line-teal)`
  borders). Solid teal button hovers (`bg-primary-600 hover:bg-primary-700`) and
  neutral surface row-hovers were deliberately preserved.

### Dashboard VPN Tunnels card

- The "VPN Tunnels" card (top-left) now breaks the **peers** and **exits**
  figures down **per protocol** with small protocol icons (matching the
  interfaces breakdown in the same card): WireGuard / OpenVPN / IPSec, each as
  connected-and-healthy / total, instead of a single summed `exits N/M`.

---

## v0.9.3.124 (2026-06-14)

### Edit dialogs on the console design + native "system" controls eliminated

- **All edit dialogs rebuilt on the console design** -- the WireGuard peer,
  OpenVPN client/interface and IPSec connection/interface edit modals were
  reskinned to match their create-dialog counterparts (paged `.tabs2` layout,
  console fields, mono-kicker headers). These modals are shared by the unified
  and protocol-specific views, so both views update at once. Every input was
  preserved (verified field-set-diff: zero fields dropped).
- **No more native browser controls** -- a codebase-wide sweep replaced the
  browser "system" form widgets with on-brand, theme-aware (dark/light)
  components:
  - native number-spinners suppressed app-wide (one global rule);
  - native checkboxes -> new `AppCheckbox` (`role=checkbox`, indeterminate
    support for select-all headers);
  - native range sliders -> new `AppSlider` (teal-fill, fully re-skinned track/thumb);
  - native colour inputs -> new `AppColorPicker` (swatch + Headless-UI popover
    with hex field and preset swatches, no OS colour dialog);
  - visible native file buttons -> new `AppFileButton` (styled trigger + hidden input);
  - native `<details>` -> Headless-UI `Disclosure`; datetime fields console-skinned.

### Dialog sizing and the peers card

- Paged add/edit dialogs now have a capped, scrollable body (`max-h`) so the
  footer stays reachable on small screens, and are wider (`max-w-3xl`) so the
  Connectivity network chips wrap horizontally instead of stacking tall.
- The WireGuard clients card view dropped the overflowing AllowedIPs/networks
  line (matching the unified connections card); long split-tunnel lists no
  longer stretch the card across the screen.

---

## v0.9.3.119 (2026-06-14)

### WireGuard interfaces page, calculator and per-client IPv6 on the console design

- **WireGuard Interfaces page** (`/vpn/wireguard/interfaces`) -- both the table
  and card views were rebuilt on the console design system, matching
  `/vpn/unified/interfaces` exactly (shared global `.if-*` classes: KPI strip,
  view toggle, `table.tbl` rows with twin-cluster connectors, and `.if-card`
  roundels coloured by protocol/obfuscation). All actions preserved.
- **Network calculator** (`AllowedIpsGeneratorModal`, shared by WireGuard Allowed
  IPs and OpenVPN push routes) -- reskinned to the console design: mono kicker
  header, teal preset/exclusion chips, rounded-10px surface fields, and teal/
  danger/warn token result panels. All calculation logic unchanged.
- **Dropdown clipping fix** -- removed the `overflow-hidden` panel + inner
  `max-h/overflow-y-auto` body clipping from all paginated add/template dialogs,
  so dropdowns on lower fields no longer get cut off (the outer dialog scroll is
  the fallback). z-index cannot escape an `overflow` ancestor; removing the clip
  is the fix.

### Per-client IPv6 and interface DNS exposed (backend was always ready)

- **OpenVPN simple client** -- added the per-client IPv4/IPv6 address section with
  the same client-side next-free auto-suggest as the extended dialog (the
  interface is the key: used IPs come from the interface's clients, IPv6 derived
  from the matching octet). Blank fields keep the existing server auto-assign.
- **IPSec setup wizard + expert** -- exposed the IPv6 virtual IP pool (with the
  auto-derived ULA `/112` shown as a placeholder) and the DNS-servers push list.
  Blank IPv6 pool still auto-derives server-side. IPSec clients continue to lease
  their VIPs from the interface pool at connect (unchanged, by design).

### Smaller fixes

- The WireGuard "DNS Only" toggle now renders only for VPN-provider (exit-point)
  interfaces, matching the Endpoint field's gating.
- The AmneziaWG per-peer junk override (Jc/Jmin/Jmax) fields drop the native
  number-spinner chrome for a clean console look.

---

## v0.9.3.114 (2026-06-14)

### Add-client/peer dialogs paginated and rebuilt on the console design

The add-connection flow now mirrors the add-interface experience end to end:

- **Protocol picker** -- the Add Client/Peer entry uses the same
  `ProtocolSelectorModal` as Add Interface (mono kicker, `ProtocolLogo` cards,
  teal hover), and all eight add dialogs (WireGuard simple/extended/from-template,
  OpenVPN simple/extended/from-template, IPSec simple/extended) were reskinned to
  the console design -- not just the chrome but every form field (rounded-10px
  surface-2 inputs, teal focus ring), dropdown, label and hint.
- **Multi-page layout** -- every add dialog is now split across `.tabs2` pill
  pages (minimum three) with Back/Continue/Create navigation and a step counter,
  so no single page needs to scroll. Tall pages were split finely: WireGuard
  simple now separates Keys from Network; OpenVPN simple is a three-page
  Basics/Configuration/Options flow; the empty OpenVPN-extended routing page was
  removed (Identity/Network/Connectivity).
- **Connectivity tab** -- bypass networks, excluded networks and
  networks-behind-peer/client moved into a dedicated **Connectivity** page, and
  the `BypassNetworkSelector`, `ExcludedNetworkSelector` and `NetworkSelector`
  components were restyled to the console design (teal chips and accents). The
  WireGuard-extended routing tab was renamed to **Network**.
- **Device-type and obfuscation controls** -- the `PeerTypeSelector` dropdown and
  the AmneziaWG `PeerObfuscationOverrideSection` (per-peer Jc/Jmin/Jmax override)
  were brought onto the console design; the override section continues to render
  only for AmneziaWG-enabled interfaces.

### Connected-clients geo map

- The Connections-overview and Exit Points geo maps now aggregate all three
  protocol endpoints (WireGuard, OpenVPN, IPSec) instead of WireGuard only, so
  live OpenVPN and IPSec connections appear on the map.
- The map shows only **connected** peers/clients, and interface and client
  markers/routes are coloured by their protocol's brand colour. The stray
  "Other" bucket was removed. The map panel honours light/dark mode.

---

## v0.9.3.103 (2026-06-13)

### VPN setup dialogs and geo maps rebuilt on the console design

Every VPN create/configure dialog now uses the console design with a live
configuration preview:

- **Setup wizards** -- `InterfaceSetupWizard` (WireGuard), `OpenVPNSetupWizardModal`
  and `IPSecSetupWizardModal` use a guided step rail with a live `server.conf` /
  `swanctl.conf` preview pane. The OpenVPN wizard adds a Stealth Mode switch
  (TCP/443 HTTPS disguise) using the already-wired protocol + listen_port fields.
- **Expert dialogs** -- `InterfaceRoleModeModal` (WireGuard, 4 tabbed pages),
  `OpenVPNExpertModeModal` (2 pages) and `IPSecExpertModeModal` (4 pages) split the
  full configuration across `.tabs2` pill tabs with Back/Continue/Apply navigation,
  each with a live preview.
- **Create Template flow** -- `TemplateCreationModal` (protocol/type picker) and all
  six template form modals (`AddSimpleTemplateModal`, `PeerTemplateModal`,
  `AddSimpleClientTemplateModal`, `ClientTemplateModal`, `AddSimpleIPSecTemplateModal`,
  `IPSecTemplateModal`) reskinned to the console design with teal accents.
- **Geo distribution maps** -- `UnifiedGeoGraph` (Exit Points) and `PeersGeoGraph`
  (Connections overview) rebuilt as a dark `.mappanel` with `effectScatter` ripple
  markers, animated routes, a glow-dot legend and theme-aware (light/dark) surface.

Also: hover glow on the `.if-kpi` VPN stat cards, the Exit Points stat strip forced
to a single 6-column row, and a fixed-width fix for the clipped Migration Jobs
progress bar.

---

## v0.9.3.83 (2026-06-13)

### Every VPN list page rebuilt on the console design

The remaining VPN list pages were migrated to the console design system, matching
the unified interfaces page: Exit Points (`UnifiedExitPointsView`), Certificates
(`UnifiedCertificatesView`), IPSec Interfaces/Clients, OpenVPN Interfaces/Clients,
and WireGuard Peers (`PeersView`) -- `.tbl` tables, `.if-card`/`.if-kpi` cards,
icon-chip card headers, Headless-UI filters, and the violet AmneziaWG mark. The
per-page Templates tabs (`PeerTemplatesTab`, `ClientTemplatesTab`,
`IPSecTemplatesTab`) and the embedded Exit Points tabs were migrated too. Markup +
classes only; component logic preserved.

---

## v0.9.3.80 (2026-06-13)

### Unified Connections rebuilt on the console design (all tabs)

The VPN Connections page (`UnifiedConnectionsView`) and every tab -- Connections,
Connect (`ConnectClientsTab`), Templates, Site-to-Site (`SiteToSiteTab`), Gap
Analyzer (`GapAnalyzer`), Migration Jobs (`MigrationJobs`) -- were migrated to the
console design system: `.tbl` tables, `.if-card`/`.if-kpi` cards, icon-chip card
headers, tab icons, Headless-UI filters, and the violet AmneziaWG mark.

### Guided WireGuard/AmneziaWG interface wizard redesigned

`InterfaceSetupWizard` rebuilt as a four-step guided flow (Use Case, Configuration,
Network, Review) with a step rail, use-case cards, live recommendation summary, and
review table. Template + scoped styles only; logic/validation preserved.

### Fixed

- Interface wizard AmneziaWG detection: `selectedAgentAWGCapable` read
  `wizardData.agentId` without `.value` (a `ref`) so it was always undefined ->
  the DPI Bypass toggle stayed disabled. Now reads `wizardData.value.agentId`.
- Advanced interface dialog (`InterfaceRoleModeModal`) light mode: the scoped
  styles redefined the whole token set to dark hardcodes (forcing dark); now only
  the genuinely-missing tokens are set, the rest inherit the app theme. The live
  config preview is theme-aware too.
- `/api/servers` (`getConfiguredAgentsFromDB`) now enriches each agent with
  `awg_capable` from `agent_configurations`, consistent with `/api/v1/agents`.
- IPv6 NAT defaults to on in the advanced interface dialog.
- Add Digital Twin dialog: Listbox button/option font sizes normalised to 14px.

---

## v0.9.3.72 (2026-06-13)

### Add Interface: redesigned advanced WireGuard/AmneziaWG dialog

The expert (advanced) Add-Interface dialog for WireGuard/AmneziaWG (`InterfaceRoleModeModal`)
was rebuilt on the console design system as a two-column layout: the form (Identity,
Behavior, Network Addresses, Advanced Options) alongside a live config-preview sidebar
that renders the generated interface `.conf` as you type, with a copy button and a
role/mode/NAT/autostart summary. All existing functionality is preserved -- role/mode
selection with per-role NAT behaviour, overlay-provider routing, NAT toggles, hook
scripts, firewall mark, routing table, validation, edit-mode prefill, and AmneziaWG/
DPI-bypass with kernel-module availability checks. Template + scoped styles only; the
script logic is unchanged apart from the live-preview computed and a copy handler.

---

## v0.9.3.70 (2026-06-13)

### Fixed: interface autostart toggle now persists (gateway)

Toggling autostart on a WireGuard/AmneziaWG or OpenVPN interface from the unified
interfaces view enabled/disabled the systemd unit on the agent correctly but never
wrote the new value to the database, so the toggle reverted to its old state on the
next load -- only the IPSec branch of `HandleSetUnifiedInterfaceAutostart`
persisted. The WireGuard and OpenVPN branches now also persist `autostart` (and the
`systemd_enabled` flag) to the database.

---

## v0.9.3.69 (2026-06-13)

### Fixed

- VPN Interfaces card view: removed a stray blue ring drawn around each protocol
  logo -- the generic `ring` class collided with the Tailwind `ring` utility;
  renamed the card roundel to `.if-ring` (the donut was already fixed as
  `.dx-ring`).

---

## v0.9.3.68 (2026-06-13)

### VPN Interfaces, dialogs, and a unified card-header style

The VPN Interfaces page was rebuilt on the console design system in both table and
card view -- sortable headers and digital-twin clusters preserved, Headless-UI
filters, and the correct violet AmneziaWG mark throughout. The Add Interface and
Add Digital Twin dialogs were restyled to match. Across the Dashboard, Sites and
VPN overview, all card headers now share one style (a teal icon chip + mono label,
via `.ph .hl`/`.gi`). Inter and Fira Code are now self-hosted under `/fonts/`, so
the typography renders identically regardless of the font CDN.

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
  WireGuard, OpenVPN and IPSec, with exit points excluded
  (`GET /api/v1/vpn/top-talkers`).

---

## v0.9.3.30 (2026-06-12)

### Fixed: shielded-client cross-protocol routing and internet egress (agent)

Shielded WireGuard clients routed to an OpenVPN/IPSec exit could end up with no
egress when the exit was handed to the agent as a device-name veth rather than an
IP -- the gateway IP failed to resolve and the source routing rule was never
installed. The agent now resolves the namespace gateway correctly and hard-errors
instead of silently continuing. In addition, every shielded client now gets an
explicit FORWARD accept (IPv4 and IPv6) ahead of the per-client default-deny ACL,
so clients that also carry LAN-access rules no longer have their internet traffic
dropped. A periodic reconciler re-asserts these accepts after an agent restart and
realigns any IPv4/IPv6 default-route divergence in the overlay tables onto a single
exit.

### Changed: prefer WireGuard exits for shielded-client pool selection (gateway)

When selecting an exit from a mixed pool, the selector now filters to WireGuard
exits first and only falls back to OpenVPN/IPSec when no WireGuard exit exists.

### Fixed: OpenVPN interfaces list shows the live connected-client count (gateway, UI)

The interfaces list now derives the connected-client count from the live
`openvpn_clients.is_connected` source (matching the dashboard) instead of showing 0.
Long IPv6 addresses in the list collapse to the network prefix with the full value
on hover.

### Fixed: digital-twin auto-sync now propagates the assigned user (gateway)

Auto-syncing a digital twin now carries the assigned user from source to clone for
WireGuard, OpenVPN and IPSec peers and connections.

### Changed: TV /link page redesigned to the console card layout (UI)

The device-linking page adopts the auth console card layout.

### Changed: marketing /app pages reworked to the console design (web)

The /app/{android,ios,windows,macos,linux} subpages use the console design system
with real per-platform content; the standalone /app/pricing page is removed and its
comparison details are integrated into the subpages.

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
in-UI way to install just the kernel module. Verified end-to-end: triggering it
built and loaded the AmneziaWG module on the target host.

---

## v0.9.3.24 (2026-06-11)

### Added: per-protocol manual kernel-module install commands on the VPN-software page

The WireGuard and AmneziaWG cards on `/sites/{agent}/config/vpn-software` now show a
collapsible "manual install commands" block (with a copy button) when the kernel
module is missing but installable -- i.e. not loaded AND the host is not a container.
The block lists the exact shell commands (AmneziaWG: the Amnezia PPA + DKMS build,
selecting `proxmox-headers` for `-pve` kernels else `linux-headers`; WireGuard:
`modprobe` / package install). It stays hidden inside LXC containers, where the
module is provided by the host and cannot be installed in the container.

---

## v0.9.3.23 (2026-06-11)

### Fixed: site-to-site / routing traffic was dropped by the access-control firewall

The routing-role PostUp appended its FORWARD ACCEPT rules (`iptables -A FORWARD`),
placing them AFTER the PRIVYCS-ACCESS ACL chain (per-client default-deny). That
chain dropped site-to-site forwarded traffic before it reached the accept rules --
so a remote site could establish the tunnel (handshake + traffic flowed) but could
not actually reach hosts on the other site's LAN. The rules are now INSERTED at the
top of FORWARD (`iptables -I FORWARD 1`), before the ACL, so routed/site-to-site
traffic is forwarded. Verified end-to-end with a packet trace (request forwarded to
the LAN, reply returned through the tunnel). Re-create existing site-to-site links
to pick up the corrected rules.

---

## v0.9.3.22 (2026-06-11)

### Changed: site-to-site is now a proper server/client model with a user-defined tunnel network

Site-to-site links now match the standard WireGuard site-to-site model. You define
one shared virtual tunnel network and each side's gateway IP within it (e.g. Site A
= 10.100.50.254/24, Site B = 10.100.50.253/24, both in 10.100.50.0/24), and pick
which side is the server (listens) vs the client (dials it with a keepalive). Each
interface's Address is its gateway IP in the shared network; each peer's AllowedIPs
is the remote gateway /32 plus that side's LANs. This replaces the previous
auto-allocated /30 transit with /32 addresses. The wizard and edit modal gain a
"Tunnel Address (CIDR)" field per site and a server/client selector; the role is
persisted (migration 047). Verified end-to-end: create and edit both reach a
handshake with traffic flowing.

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
(Verified end-to-end: create -> handshake + traffic; edit add-network -> the new
network appears in the config and the tunnel stays up.)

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

Internal maintainability release. Pure validation, defaulting,
normalization, and config-assembly logic was extracted from the gateway
HTTP handlers into a dedicated, independently unit-tested service layer
(`internal/gateway/services`). Behavior-preserving and byte-identical at
every step -- no API endpoints, request/response shapes, or features
changed. Adds characterization tests and an apply-path smoke-gate harness
guarding the VPN configuration paths against regressions. No action
required; existing interfaces, peers, and connections behave as before.

---

## v0.9.1.4 (2026-06-02)

### Fixed: OpenVPN-shielded clients lacked periodic IPv6 return-route self-heal

Follow-up to v0.9.1.3. OpenVPN was the only shielded protocol without a
periodic self-heal for its exit-namespace IPv6 return routes. They were
set at boot (`ReconcileOVNIPv6ReturnRoutes`, startup-only) and per-connect
(cross-protocol Step 4a), but the 5-min `RefreshAllNamespaceReturnRoutes`
did not cover them — `getVPNIPv6Subnets` enumerated only wg/awg + the
IPSec pool, never OpenVPN `tun` `/64`s. So a lost OpenVPN v6 return route
stayed missing until the next agent restart, while wg/awg/IPSec healed
every 5 min.

Fix: `getVPNIPv6Subnets` now also enumerates OpenVPN `tun` `/64` prefixes
(via existing `discoverOpenVPNTunIPv6Prefixes`); the 5-min reconciler
re-installs them idempotently (`ip route replace`, never `del`). All four
shielded protocols (wg/awg/OpenVPN/IPSec) now at parity across boot,
per-connect, and periodic self-heal.

---

## v0.9.1.3 (2026-06-02)

### Fixed: AmneziaWG-shielded clients had no IPv6 over the privacy-overlay exit

AWG shield clients got IPv4 but no IPv6 through the privacy-overlay exit
(WireGuard worked on both). The IPv6 return route inside each exit
namespace (client /64 via the overlay veth) was only installed by the
periodic namespace-route reconciler, whose interface match was `: wg`
and skipped `: awg` — so the AWG /64 was never added to the desired set
or self-healed. IPv4 worked because the per-client provisioning path
adds the v4 return route protocol-agnostically; the v6 step was missing
from that path. v6 replies fell through the namespace default route out
the exit uplink instead of back via the veth.

Two-layer agent fix:
- `setupOverlayClientRoutingCommand` now installs the IPv6 namespace
  return route + v6 catch-all MASQUERADE at connect time (mirrors the
  cross-protocol/IPSec paths; protocol-agnostic, covers WG + AWG).
- Reconciler enumerates AWG too: `getVPNIPv6Subnets` matches `: awg`,
  `getVPNIPv4Subnets` matches `awg` prefix, `getWireGuardClientInterfaces`
  adds `awgShield`/`awgMobile` (parse-then-HasPrefix, since `awgShield1`
  contains substring `wgShield`). Self-heals via `ip route replace`
  (never `del`) after namespace rebuild.

OpenVPN/IPSec/WireGuard shields unaffected. No client-side change.

---

## v0.9.1.1 (2026-05-30)

### Tier-1 §1.3 closed: gosec G104 = 0 + hard CI gate on HIGH/MEDIUM

Minor-version bump (0.9.0 -> 0.9.1) marks closure of the unhandled-
error work item from the production-readiness plan. The "786 G104
findings" turned out to be stale data — the May 22 dead-code removal
(~32,850 LOC) + 216 subsequent commits had cut the live count to 1.
That one was a stray `rows.Close()` in twin_autosync.go from v0.9.0.52;
fixed in place with proper error logging.

Eight regressions also fixed since the 2026-05-22 Tier-0 §0.2 triage:
- 2× G115 in pkg/logger/logger.go (LogLevel enum int32 cast)
- 1× G101 in agent_signing.go (file path mis-flagged as credential)
- 1× G201 in audit_log_api.go (missing #nosec on count Sprintf)
- 3× G202 in interface_migration_service.go (internal whitelist tables)
- 1× G202 in agent_ip_rules_repository.go (ternaryString + SQL || operator)

All annotated with `// #nosec G<rule> -- <rationale>`. Net gosec
total: 9 -> 0.

NEW REQUIRED CI GATE: .github/workflows/ci.yml adds a `security-gate`
job that runs `gosec -severity=medium -confidence=medium ./...` and
fails on any unannotated HIGH/MEDIUM finding. The original `security`
job stays continue-on-error for LOW + govulncheck visibility.
Structurally prevents the next Tier-0 §0.2 regression — new findings
either get fixed or get explicit `// #nosec` annotation in the same
PR (the `#` is mandatory; gosec silently ignores `//nosec` without it).

---

## v0.9.0.59 (2026-05-30)

### Live security signal restored: blocked-threat events + INT32 dependent-FK fix

Two unrelated regressions caused by the 2026-05-28 `crowdsec_decisions.id`
INTEGER->BIGINT migration converge in this release.

**Duplicate-suppression starved the Live Activity card.** Pre-migration,
INT32 overflow on `crowdsec_decisions.id` silently failed every Suricata
ban INSERT, so `CheckExistingBan` returned false for every IP and every
alert created a fresh ban + activity event. Post-migration, writes
succeeded, ban list grew to 76k+, and every new alert hit "already
BANNED - duplicate suppressed" with no activity row. Fix: emit a new
`suricata_threat_blocked` activity event on the duplicate-suppression
path, rate-limited per IP to 1 per 5 min via a package-level sync.Map
(per-instance field would reset every call — NewSuricataAutoBanService
is constructed per-alert). LoadOrStore makes check-and-set atomic.

**INT32 overflow on dependent FK columns.** The 2026-05-28 migration
widened `crowdsec_decisions.id` to BIGINT but missed:
- `suricata_auto_bans.crowdsec_decision_id` (INTEGER)
- `suricata_alerts.crowdsec_decision_id` (INTEGER, live max 2,147,476,586
  — 7,061 below 2^31)

Symptom: brand-new Suricata-triggered bans dropped from the audit trail
with "out of range for type integer". Parent crowdsec_decisions row
succeeded; audit/correlation linkage lost. Migration
`004_widen_decision_id_fks.up.sql` widens both. Gateway restart needed
to clear cached prepared statement plans.

**Security Events card overhaul.** Merges `suricata_threat_blocked`
activity events with active CrowdSec decisions into a single unified
threat stream (no UI distinction between ban and block). Real-time
WebSocket subscriptions on `system_activity_update` and
`security_ban_created` prepend instantly. 200-entry global cap.

**Live Activity card cleanup.** `suricata_threat_blocked` filtered out
in both DB-load and `handleSystemActivityUpdate` WebSocket paths.

**Layout.** Security Events card content uses `space-y-3 max-h-96`
matching Live Activity so both cards render at the same visual height
when stacked.

**Activity API.** Exposes top-level `signature` field extracted from
`metadata->>'signature'` so security entries render with the threat
name instead of a generic fallback.

---

## v0.9.0.52 (2026-05-29)

### Full twin PKI rotation parity: IPSec + CRL propagation closes

The remaining four pieces of "PKI rotation propagates through the
cert-clone path" land in one release. Twin autosync now covers the
complete PKI lifecycle across both OpenVPN and IPSec.

Four new propagation helpers in `cmd/gateway/twin_autosync.go`,
each invoked async from its source handler:

- **`propagateOpenVPNRevokeToTwins`** (wired into
  `HandleRevokeOpenVPNClientCert`) — sends `openvpn_revoke_cert` to
  every clone agent matched to the source interface so the clone
  OpenVPN server actually stops accepting the revoked cert. DB-flag
  was already syncing via `syncOpenVPNClientFields` (v0.9.0.50);
  this closes the agent-side enforcement gap.
- **`propagateOpenVPNCRLToTwins`** (wired into
  `HandleUpdateOpenVPNCRL`) — walks source CA → source ifaces →
  twins → clone ifaces → clone CAs, sends `openvpn_update_crl` to
  each distinct clone agent. CRL file on every clone gets
  regenerated.
- **`propagateIPSecCertRevocationToTwins`** (wired into
  `HandleRevokeIPSecCertificate`) — finds clone CAs via the twin
  chain, sets `revoked = true` on matched clone-side
  `ipsec_certificates` row by CN. IPSec has no agent CRL push —
  strongSwan resolves revocation from DB at swanctl reload.
- **`propagateIPSecCertRegenToTwins`** (wired into
  `HandleRegenerateIPSecCertificate`, paired with the revocation
  propagation) — finds clone CAs via twin chain, INSERTs a new
  clone-side cert row with the new cert PEM verbatim + private key
  re-encrypted for the clone agent (`reEncryptIPSecKey`), repoints
  matched clone `ipsec_connections.remote_cert_id`, deploys to
  clone agent via `deployIPSecCertToAgent`. Paired with revoke so
  the clone is never left without a valid cert mid-rotation.

Crypto correctness for IPSec regen: source cert is signed by source
CA private key. Clone CA cert and key are byte-identical to
source's (cloned at initial twin time), so the same cert PEM
validates on the clone without re-issuance. Only the at-rest key
envelope gets re-sealed for the clone agent.

All four helpers follow the conservative pattern from v0.9.0.51's
`propagateOpenVPNClientCertToTwins`: async goroutines, `recover()`
panic-guard, idempotent and no-op when no twin, source-side success
path unchanged.

CA rotation remains out of scope by design — requires explicit
twin re-link.

---

## v0.9.0.51 (2026-05-29)

### OpenVPN cert-regenerate propagates to twin clones

A small but operationally important PKI hole closed.

When an admin called `HandleRegenerateOpenVPNClientCert` on the
source after a twin already existed, the new cert blob was
written only to the source row. The clone kept the original
cert. Client connectivity was not broken (CA shared from
initial twin time → server-side validation continues to accept
new certs), but the clone's download endpoint served a stale
cert and the revoked-cert + CRL story was incomplete.

- New `propagateOpenVPNClientCertToTwins` in
  `cmd/gateway/twin_autosync.go`.
- Called async after a successful source-side regenerate; never
  fails the source-side regen.
- Verbatim verbose copy of `certificate_pem`,
  `private_key_encrypted`, `certificate_serial`,
  `certificate_fingerprint`, `certificate_issued_at`,
  `certificate_expires_at` onto each matched clone-side row
  (`client_name`).
- Encryption envelope is gateway-wide master-key, so no
  re-sealing is required; `decryptKeyMaterial` on the clone
  side is tolerant.
- Skips silently when the clone has no matched row yet — the
  next autosync reconcile will add the row via the clone path,
  which already copies the cert columns verbatim from source.

Not yet in this release (tracked as follow-up sprints):
- IPSec cert regenerate propagation
  (`HandleRegenerateIPSecCertificate` has no twin path).
- CRL file push to clone agent after revocation — the
  `certificate_revoked` flag already propagates via the v0.9.0.50
  field-sync helper; the CRL file does not.
- CA rotation is out of scope — requires explicit twin re-link.

---

## v0.9.0.50 (2026-05-29)

### OpenVPN matched-client field-level autosync — full parity reached

Closes the last gap in twin autosync: OpenVPN matched-client UPDATEs
now propagate from source to clone. WG/AWG already had rich verbose
sync; IPSec had field-level sync + interface re-deploy; OpenVPN was
presence-only on matched clients.

- New `syncOpenVPNClientFields` helper in
  `cmd/gateway/twin_autosync.go` mirrors the proven
  `syncIPSecConnectionFields` pattern. Copies 14 source-of-truth
  columns to the clone (push_routes, iroute, ccd_config, push_reset,
  ifconfig_push_netmask, persistent_tunnel, user_id,
  client_country_code, client_type, static_ip, expires_at, and the
  three cert-revocation columns). Guarded by `IS DISTINCT FROM` so a
  no-op reconcile costs zero database writes.
- `reconcileTwinAddUpdate` OpenVPN branch tracks the clone-client IDs
  whose fields actually changed and post-loop calls
  `triggerExcludedNetworkCCDUpdate` on each one — incremental CCD
  update via the same path the normal "edit a client" UI flow takes.
  No OpenVPN daemon restart. Per-client best-effort.
- NOT in the field-sync list: PKI material (separate cert-clone
  path), runtime stats, and the `assigned_ip*` columns. The
  assigned_ip exclusion is deliberate — those were re-homed at
  initial twin time with host-octet arithmetic; ongoing re-home on
  edit is a non-trivial step deferred from this engine.

Per-protocol parity after v0.9.0.50:

| Protocol | Field-sync helper | Agent push |
| --- | --- | --- |
| WG/AWG | `executePeerSync` (rich verbose) | per-peer synchroniser |
| IPSec | `syncIPSecConnectionFields` + `syncIPSecInterfaceFields` | full clone interface re-deploy |
| OpenVPN | `syncOpenVPNClientFields` | per-client CCD update |

The `/blog/digital-twin-autosync` post has been updated to reflect
this — the Per-Protocol Honesty section no longer draws the OpenVPN
line.

---

## v0.9.0.49 (2026-05-29)

### Twin-Cluster UI — visible parent/twin grouping in interface lists

Digital twins no longer appear as separate top-level rows. Each
twin is nested under its master with a connector line + elbow
in a gutter column. Pure line-only design (no marker icons) —
the connection itself carries the semantic relationship.

- **Cluster pattern in four list views** (table + card variants
  each): WireGuard, OpenVPN, IPSec, and unified. Chevron in
  gutter column toggles per-cluster expand/collapse; state
  persists in localStorage.
- **Agent-filter fallback:** when filtering by a specific agent,
  twins fall back to standalone rows so the operator sees what
  is actually deployed on that agent. The relationship link
  remains via the existing `∞` chip pill menu.
- **Column order harmonised** across all four tables:
  `gutter → Name → Agent → Role → Port → Connections → Status →
  Autostart → [protocol-specific] → Actions`. Protocol-specific
  extras (Mode/Address for WG/OpenVPN, IKE-Ver/Address for
  IPSec) preserved at position 9, before Actions. Header labels
  unified: Interface → Name, Peers/Clients → Connections, Listen
  Port → Port, IPSec Type → Role.
- **Agent shown as full ID** (`agent-privycs-<host>`) instead of
  stripped short form. Tooltip removed since the displayed value
  carries the full information now.
- **TwinChipMenu dropdown** font sizes bumped from `text-xs`/
  `text-sm` to `text-sm`/`text-base`; width 256→288px; icons
  16→20px. Pill chip itself stays compact (inline).

New shared frontend pieces:
- `frontend/src/components/vpn/unified/TwinClusterConnector.vue`
  (SVG component, 3 variants, currentColor)
- `frontend/src/composables/useClusterGrouping.js` (cluster
  grouping + localStorage collapse state)

---

## v0.9.0.46 (2026-05-28)

### IPSec full-tunnel + bypass routing semantics fixes

Three independent IPSec configuration / DB-update bugs that
quietly broke split-tunnel semantics for shielded clients.

- **push_routes no longer narrows local_ts:** the fallback in
  `HandleStartIPSecInterface` / `HandleRestartIPSecInterface` /
  `buildIPSecStartPayload` that copied push_routes into the
  agent's `local_ts` payload silently forced split-tunnel at the
  IKE layer (only push_routes destinations went through the
  tunnel). push_routes is reserved for client-side route
  injection only. Default `local_ts` is now `0.0.0.0/0, ::/0`
  (full-tunnel). Per-connection bypass-conns continue to handle
  per-identity SA-level exclusions unchanged.
- **Symmetric v4 + v6 clear on disconnect:**
  `websocket_ipsec_client_connected_handler.go` previously
  cleared `virtual_ip` on disconnect-grace-expiry and
  stale-VIP-claim but left `virtual_ip_ipv6` populated.
  `pruneOrphanBypassRules` reads both columns when building the
  valid-VIP set, so v6 bypass ip-rules survived for long-gone
  clients while v4 rules were pruned. Both columns are now
  cleared atomically; stale-claim WHERE matches either family.
- **is_running written on successful start:**
  `HandleStartIPSecInterface` set `status='active'` but not
  `is_running=true` on success; dashboard kept showing "not
  running" while swanctl actually had the connection loaded.
  Both columns are now written, mirroring the
  `deployIPSecToAgent` pattern (Sprint A).

Architecture memory `project_bypass_excluded_architecture.md`
documents the uniform Privycs bypass model so future audits
don't re-explore the same confusion (excluded == bypass at the
agent layer; bypass is agent-side ip-rule routing, not TS
narrowing; push_routes is client-side route injection only).

---

## v0.9.0.45 (2026-05-28)

### OpenVPN + IPSec twin parity with WireGuard

Cross-agent digital twin gets a complete pass across the three
protocols. The WG path was the reference; OpenVPN and IPSec had
shorter inline sequences that missed rows on the happy path and
leaked orphan rows on every error.

- **Rollback symmetry:** new `rollbackOpenVPN` and `rollbackIPSec`
  helpers mirror `rollbackWireguard`. On any error branch in
  `migrateOpenVPN` / `migrateIPSec` they stop the interface on
  the agent, delete the config, clean pool-assignments where
  allowed, and drop the `*_interfaces` row (CASCADE handles
  children). The "failed to copy clients" / "failed to copy
  connections" branches no longer leak orphan interface rows.
  `interface_migration_jobs.rollback_data` now persists the
  in-flight tracking struct for the public `Rollback()` endpoint.
- **IPSec EAP-user copy:** `ipsec_eap_users` rows now travel with
  the IPSec twin; previously an EAP-MSCHAPv2 / EAP-MD5 setup lost
  every configured username on the clone. The re-encrypt pass
  (`reEncryptIPSecConnectionSecretsForAgent`) now also walks
  `ipsec_eap_users.password_encrypted` for cross-agent twins.
- **Pool-assignment generalisation:** `copyInterfacePoolAssignments`
  -> `copyInterfacePoolAssignmentsForType(vpnType)`, filtered by
  `interface_vpn_type` and called from both the WG and OpenVPN
  twin paths. IPSec skips it (CHECK constraint).
- **IPSec bypass-network helper extraction:** the inline INSERT
  in `migrateIPSec` is now `copyIPSecConnectionBypassNetworks`,
  in line with the WG/OpenVPN bypass-copy helpers. Behaviour
  unchanged -- both `bypass` and `excluded` `network_type` values
  are copied identically (was already at parity).

Confirmed at parity by column-level bulk `INSERT ... SELECT`
(no new helpers needed): behind-peer networks (`allowed_ips` /
`iroute` / `local_ts`+`peer_networks`), behind-server networks
(`peer_networks`+`server_networks` / `push_routes`+`push_dns` /
`push_routes`+`remote_ts`), per-peer/client/connection routing-
rule remap, PKI clone + key re-encrypt, overlay-provider
re-pointing.

Explicitly out of scope: provider-interface twinning (manual per
agent by design); Privycs Connect enrollment (WG-only by schema
-- FKs reference `wireguard_peers` / `wireguard_interfaces`
exclusively).

#### Cleanup parity scope

The new rollback helpers match the operator-driven "Delete
Interface" UI flow -- same WS commands, same filesystem reach.
Three preexisting cleanup gaps survive equally in both paths and
are documented as follow-up items: IPSec `overlay_clients` netns
+ ip-rules (addressed by separate `ipsec_overlay_delete`),
OpenVPN `PostUp`-installed iptables rules (cosmetic; tunnel is
down), and PKI files written between `clone*PKIForInterface` and
a failed deploy. Fixing these in the agent-side
`*_delete_interface` handlers benefits both the manual delete
flow and twin rollback automatically.

---

## v0.9.0.42 (2026-05-25)

### IPSec bypass rules survive the cleanup worker (race-against-prune hotfix)

`pruneOrphanBypassRules` built its "valid client VIPs" set from
`wireguard_peers` + `openvpn_clients` only. Every priority-500
bypass rule installed for an IPSec client (e.g. shielded LAN access
via the agent's eth1 backhaul) was treated as an orphan and dropped
on the next 5-minute prune tick. Symptom: bypass works for ~5
minutes after every connect, then stops.

Fix: include `ipsec_connections.virtual_ip` + `virtual_ip_ipv6`
in the valid-VIP query. Existence-based, not liveness-filtered.
AmneziaWG already covered via `wireguard_peers`.

Operator diagnostic endpoint extended to also dump priority-500
bypass rules + bypass routing table 50 so this class of race is
observable without SSH.

---

## v0.9.0.41 (2026-05-25)

### Twin-clone hardening: cross-agent DNS, overlay-provider override, Windows split-tunnel correctness

Sealed the long-tail set of bugs that surfaced once IPSec digital
twins started carrying real traffic on a non-gateway agent host.
See `web/public/docs/changelog.md` for the full text — duplicated
there for the in-app docs viewer.

Highlights:
- Cross-agent DNS pinning now preserves the `via <next-hop>` token
  parsed from `ip route get`, with companion `POSTROUTING
  MASQUERADE` so the receiver knows how to route the response back.
  An earlier DNAT-to-127.0.0.1:53 prototype is now cleanup-only.
- IPSec interface API serializes `overlay_provider_vpn_type` so the
  Exit-Pool modal can dispatch provider lookups by the correct
  protocol.
- Add-Twin modal uses the unified `/api/v1/vpn/interfaces` endpoint
  with fresh fetch on open, exposes overlay-provider override when
  the target agent has multiple candidates.
- `/vpn/ipsec/interfaces/:id` redirects to the unified detail path
  so the protocol-agnostic component actually receives a protocol
  param.
- Windows IPSec setup script merges `bypass` and `excluded` network
  rows into a single client-side exclude list; iOS/Android/Linux
  unchanged.
- New admin endpoint `/api/v1/admin/agents/{id}/overlay-inventory`
  dumps live ip-rules, overlay tables, and iptables-nat counters
  via WebSocket — SSH-less ground-truth verification.

---

## v0.9.0.36 (2026-05-24)

### Headless-UI sweep phase 3d-final: 310 tooltips via Vue AST migration

The Vue-template-aware redo of the tooltip sweep that the regex
attempt broke in v0.9.0.22. 310 title= callsites across 78 files
now wrap their elements in AppTooltip; build stays green.

Tooling: Node.js script using @vue/compiler-sfc + @vue/compiler-dom
to parse the .vue file and template AST, magic-string for surgical
source-level edits.

Safety rules: lowercase HTML tags only (no PascalCase components,
their title= is a prop); static title only (no :title expression);
SKIP v-if/v-else-if/v-else branches (chain-must-be-direct-siblings
invariant); skip empty/quote-containing titles.

Result: 310 wrapped, 49 v-if-chain native, 95 dynamic untouched,
3 own components excluded.

End-of-sweep status: every architectural Headless-UI wrapper exists
and is in use. Every replaceable native control has been replaced.
Remaining native primitives are all by-design (table multi-select,
form-conventions, v-if chains, dynamic expressions, native browser
color/file pickers).

---

## v0.9.0.22 (2026-05-24)

### Headless-UI sweep phase 3-final: CheckboxGroup + RadioGroup slot

New AppCheckboxGroup wrapper for multi-select-from-list (toggle items
in an array). AppRadioGroup extended with per-option `option` slot for
rich-content cards.

4 final migrations: ApiKeysTab scopes, UserSettingsView newKeyScopes,
UsersView user-groups inclusion, InterfaceRoleModeModal role+mode
pickers (rich NAT badges).

Tooltip mass-migration postmortem: regex-based script wrapped 348
title= across 83 files but broke build (v-if/v-else-if chain
breakage + component-prop confusion). Full revert. AppTooltip wrapper
is ready; remaining 423 title= callsites deferred to a future pass
using @vue/compiler-sfc AST tooling (half a day of careful work,
not the 1-hour script attempt it got).

Status: every Headless-UI wrapper component now exists and is in use.
Tooltip long-tail remains as documented follow-up.

---

## v0.9.0.21 (2026-05-24)

### Headless-UI sweep phases 3c + 3d-start: pickers + AppTooltip

Phase 3c: file + color pickers audited; no source change required.
- File inputs already use the styled-label/hidden-input pattern; the
  underlying OS file dialog is unavoidable
- Native color pickers stay; replacing with a Headless-UI HSL/RGB
  picker is a multi-day rebuild deferred for now

Phase 3d start: new AppTooltip.vue (~75 LOC) using @floating-ui/vue
for placement, Teleport for overflow-escape, theme-token bubble.
Wraps any trigger via default slot.

Initial migration: 2 callsites in InterfacesView (view-toggle
buttons) - proves the pattern. Remaining ~423 title= callsites
documented as follow-up batch migration.

GeolocationTooltip + HelpTooltip preserved per operator request.

This concludes planned Headless-UI sweep content in this session.
Follow-up sessions can run a batched migration of the remaining
title= callsites against the new AppTooltip wrapper.

---

## v0.9.0.20 (2026-05-24)

### Headless-UI sweep phase 3b: native radio -> AppRadioGroup

26 native radios converted across 12 files. New AppRadioGroup wrapper
(Headless UI RadioGroup + Option + Label + Description). Two layouts:
card (default, tile-pick UX) and inline (horizontal dots). Options
accept {value, label, description, disabled} objects.

2 radios intentionally kept native (InterfaceRoleModeModal cards have
rich content the wrapper doesn't render).

Phase 3c (v0.9.0.21): file/color pickers
Phase 3d: title tooltips (GeolocationTooltip preserved)

---

## v0.9.0.19 (2026-05-24)

### Headless-UI sweep phase 3a: native checkbox -> AppSwitch (complete)

92 native toggle checkboxes converted to AppSwitch across 30 files.
New shared AppSwitch.vue wrapper (Headless UI Switch + SwitchGroup +
SwitchLabel + SwitchDescription). Two size presets (sm/md), label
prop or slot, optional description.

23 checkboxes intentionally kept native because Switch ≠ correct UX:
- 14 table-row multi-select (select-all + per-row)
- 4 list-item multi-toggle
- 2 array-membership multi-select (scopes, groups)
- 2 form-validation conventions (terms, remember-me)
- 1 false-positive (AppSwitch.vue's own comment match)

Phase 3b (v0.9.0.20): 28 native radios -> RadioGroup
Phase 3c: file/color pickers
Phase 3d: title tooltips (GeolocationTooltip preserved)

---

## v0.9.0.17 (2026-05-24)

### Headless-UI sweep phase 2: all native `<select>` replaced

53 callsites across 23 files. New shared `AppListbox.vue` wrapper
(Headless UI Listbox + ListboxButton/Options/Option) keeps each
callsite a single tag. Supports single-select (default) and
multi-select (`multiple` prop). Includes loose-equality matching so
number-bound v-model works correctly with string-emitted option values.

The 2 multi-selects in IPSecTemplateModal (IKE/ESP proposals) also
migrated via `multiple` prop -- replaces the "Ctrl+Click to select
multiple" UX with proper checkbox-style toggle.

Phase 3 (v0.9.0.18) targets native checkbox/radio, date/color/file
pickers, browser tooltips.

---

## v0.9.0.15 (2026-05-24)

### Headless-UI sweep phase 1: all system dialogs replaced

16 `confirm()` + 1 `alert()` swept across the frontend. Replaced
with the existing `ConfirmationModal` Headless UI component (16 sites)
or Toast (1 alert that was a validation message). Pattern: trigger
sets reactive modal state + stashes args in target ref; @confirm
callback runs the actual action. Files: ServiceDetailModal,
InterfacesView, UnifiedInterfacesView, OpenVPNInterfaces,
IPSecInterfaces, GapAnalyzer, ApiKeysTab, DevicePostureTab,
SiteToSiteTab, SiteToSiteView, IPSecTemplatesTab, ExitAssignmentPanel,
IPSecConnections, IPSecOverlay (×2), AutoUpdateSettings, BackupTab.

Phase 2 (v0.9.0.16) targets the 53 native `<select>` elements.

---

## v0.9.0.14 (2026-05-24)

### Auto-update worker: periodic interview ticker

v0.9.0.7..0.13 auto-update worker fired only at gateway-start, toggle-
OFF->ON, and manual trigger. Remote agents that connect after the start
snapshot were never caught (operator report: "auto-update never works").

v0.9.0.14 adds a periodic interview ticker: every interval_seconds the
worker re-snapshots the connected fleet, classifies each, pushes to any
behind. Interval is UI-configurable in /settings/system (default 300 s,
range 60..3600). All safety skips remain in place. Existing triggers
stay additive. Empty-fleet ticks are silent.

---

## v0.9.0.13 (2026-05-24)

### Critical hotfix: ip_rules_sync no longer auto-deletes kernel rules

v0.9.0.12 introduced an ip-rule reconciler that, on receiving an empty
desired-set, deleted every kernel rule in the priority window 1..32765
that wasn't in the desired set. That window overlaps every other agent
subsystem (domain routing at 750, overlay clients at 500/999/1000, VPN
DNS source-rule at 100). The push removed rules including the
source-rule that made VPN-internal addresses reachable.

Hotfix removes auto-delete entirely, mirroring routing_sync_handler.go.
Reconciler only adds new and replaces drifted; never auto-deletes.

---

## v0.9.0.12 (2026-05-24)

### Per-agent IP Rules (Policy Routing) -- slice E of 5

The last piece of the /connectivity/templates review. ip rules are
inherently per-host (priority slots, fwmark IDs, and routing tables are
machine-local), so the data model intentionally skips the template /
assignment indirection that the route side uses. Every row in the new
`agent_ip_rules` table IS the rule for one agent.

**Selectors and actions.** A rule selects packets by `from`, `to`, and/or
`fwmark` (at least one required, enforced by DB CHECK). Action is one of
`lookup <table_id>`, `blackhole`, `unreachable`, or `prohibit`. The
lookup/table-id pairing is also enforced by a DB CHECK.

**Priority window.** Privycs claims the priority range 1..32765. The
kernel-managed slots (0=local, 32766=main, 32767=default) are never
touched. Inside our window the agent reconciles to the desired state,
including deleting drift.

**UI lives in the existing /sites/{id}/config/routing stub.** Reuses the
`RoutingConfig.vue` placeholder. Adds an "IP Rules" entry to the
per-server config sidebar. Routes (the existing /sites/{id}/routing tab)
and Rules (/sites/{id}/config/routing) stay cleanly separated -- routes
= "where packets go", rules = "which table to consult".

**Sync path.** Same pattern as routes: gateway pushes the enabled-set on
agent connect (`ip_rules_sync` WebSocket message); the agent diffs
against `ip rule list`, applies `ip rule add` / `ip rule del`, and acks.
API mutations trigger an asynchronous resync to the connected agent.

---

## v0.9.0.11 (2026-05-24)

### /connectivity/templates: multi-network per template + UX cleanup (slice D of 5)

Operator-requested: "ein template fuer alle VPN routen fuer edge2".
Now possible -- pick N networks in one template; the template installs
one kernel route per network on every assigned agent.

**Multi-network junction (migration 002).**

New table `route_template_networks(template_id, network_id, created_at)`
with FK + `ON DELETE CASCADE` to route_templates. Existing templates with
`destination_network_id IS NOT NULL` are backfilled into the junction
(one row each) so they keep producing the same single expanded route
after the migration -- byte-identical agent behaviour.

The view `agent_routes_expanded` is rewritten as `UNION ALL` of two
paths:
- Path A: templates WITH junction rows -> fan out one expanded route
  per network in junction (multi-network).
- Path B: templates WITHOUT junction rows -> fall back to the legacy
  `destination_cidr` / `destination_network_id` pair.

Both paths produce the SAME 24-column shape -- the existing Go scanner
(`GetAssignedRoutesForAgent`) needs zero changes. Agent-side
`addRoute` / `removeRoute` also unchanged: they just see N route rows
instead of one and call `ip route add` N times.

**Repo + API.**

`GetTemplateNetworkIDs / SetTemplateNetworkIDs` added in a new
`routing_repository_template_networks.go`. The SET function is
transactional (DELETE all + INSERT desired) so the junction stays in
sync with whatever the form submits.

`handleListRouteTemplates`, `handleGetRouteTemplate` hydrate
`RouteTemplate.NetworkIDs` from the junction before responding so the
frontend can pre-fill the multi-select on Edit and render the network
list in the table without per-row fetches.

`handleCreateRouteTemplate` / `handleUpdateRouteTemplate` accept
`network_ids: []uuid` in the request body. When non-empty, the
legacy single `destination_network_id` is nulled (junction wins),
then `SetTemplateNetworkIDs` is called to persist the list. Empty
list on Update clears the junction (template returns to Path B).

**Frontend.**

- The Network field becomes a multi-select Headless UI Listbox bound
  to `formData.network_ids`. Old single-select Listbox removed.
- The Custom CIDR field is now CONDITIONAL: only shown when no
  Networks are picked. This resolves the v0.9.0.10 "is it network OR
  CIDR?" confusion -- Networks is the primary mechanism; Custom CIDR
  exists only for one-off routes that don't fit a defined Network.
- The table's Network column stacks multiple networks vertically (one
  per line). Templates with a single legacy `destination_network_id`
  still render correctly (auto-hydrated into `network_ids`).
- The redundant "N assignments" badge text is removed -- the column
  header already says "Assignments", so just the count remains. Frees
  horizontal space and stops the badge from spilling into the
  Network column.

**Backward compat: NO data migration required.**

Existing templates work unchanged. Templates created before this
release auto-load their `destination_network_id` into the multi-select
on Edit; saving them via the new form upgrades them into the junction
seamlessly.

---

## v0.9.0.10 (2026-05-24)

### Hotfix-of-hotfix: Edit-save self-regression + clipped modal dropdowns

Two bugs that landed because v0.9.0.8 added an "auto-fill CIDR from
network" watcher that fought the backend's "exactly ONE of
(network_id, cidr)" constraint, and v0.9.0.5 era modal panels used
`overflow-hidden` which clipped any Listbox dropdown extending past
the modal edge. Both reported in operator review of v0.9.0.9.

**1. Edit-save no longer errors.** The v0.9.0.8 watcher copied the
selected network's CIDR into `destination_cidr` for UX nicety. But
the backend enforces a mutual-exclusion check (`destination_network_id
IS NOT NULL XOR destination_cidr IS NOT NULL`), and the form's own
client-side validation says "Cannot specify both Network and CIDR".
Result: as soon as a user picked a network in Edit mode, the auto-fill
filled the CIDR, the user clicked Save, validation refused. Watcher
reverted; picking a network leaves the CIDR empty (and vice versa),
exactly matching the validation rule.

**2. Modal Listbox dropdowns no longer clipped.** Both
RouteTemplatesView.vue (Network dropdown) and RouteAssignmentsView.vue
(Agent + Agent Group dropdowns) used `<DialogPanel class="...
overflow-hidden ...">`. The Headless UI Listbox renders its option list
absolutely-positioned relative to the panel; when the list extended past
the panel, `overflow-hidden` clipped it. Changed to `overflow-visible`
in both panels. Rounded corners unaffected because the panels have no
content overflowing their border-radius.

---

## v0.9.0.9 (2026-05-24)

### /connectivity/templates table-width hotfix + interface badge dark-mode fix

v0.9.0.8 added `max-w-xs` + nested wrappable description, but the
underlying root cause -- mismatched `whitespace-nowrap` between header
(absent) and body cells (present everywhere) -- still let body cells
overflow the header column width on certain content. Plus a second
hardcoded-color bug surfaced in the Interface badge.

**1. Deterministic column widths via `table-fixed` + colgroup.**
The Templates table now uses `table-fixed` with explicit per-column
widths (`w-1/4 w-32 w-32 w-28 w-16 w-40 w-32 w-24`). Body cells lose
`whitespace-nowrap` and gain `break-words` / `break-all` so long
content wraps within the column instead of stretching it. The Actions
column keeps `whitespace-nowrap` so the edit/delete icons stay on one
line. Headers all get `whitespace-nowrap` so labels never wrap. Result:
body width is ALWAYS the column width, never wider than the header.

**2. Interface badge dark-mode fix.**
Hardcoded `bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300`
in the Interface column badge replaced with dark-mode-safe theme tokens
`bg-surface-tertiary text-text border border-border`. Same class of bug
as the v0.9.0.7 panel fix.

---

## v0.9.0.8 (2026-05-24)

### /connectivity/templates: layout + UX + persistence transparency (slice A+B+C of 5)

First slice of a 5-part review of the Route Templates feature. This
release fixes three UI-level issues; the schema-level work (multi-network
per template) and the new `ip rule` policy-routing tab will follow as
v0.9.0.9 and v0.9.0.10.

**A. Table-body cells no longer overflow the header.**
The template-name `<td>` previously had `whitespace-nowrap` AND held the
description (long descriptions blew the column wider than its header).
Now: name keeps `whitespace-nowrap`, description sits in a nested div
with `whitespace-pre-line break-words mt-1` and a `max-w-xs` cap on the
cell. The row is `align-top` so the description tail does not push the
name baseline down.

**B. Description-newline handling.**
`{{ template.description }}` rendered without `whitespace-pre-line`, so
newlines collapsed to spaces. Now wrapped properly; multi-line operator
comments render as written.

**B-bonus. Network-selector now auto-fills the CIDR.**
The Network Listbox in the add/edit modal already existed (lines 513-549
of `RouteTemplatesView.vue`); v0.9.0.8 adds a `watch()` on
`formData.destination_network_id` that copies the chosen network's
`network_cidr` into the destination_cidr field IFF the field is empty.
Removes the "pick a network AND type the CIDR" double-entry. Doesn't
clobber a manually-tweaked CIDR.

**C. Persistence-via-reconnect documented inline.**
New info-box at the top of the Templates page explains the actual
behaviour: routes live in the kernel routing table only; on agent
restart/reboot they are re-pushed on re-authentication; sync is
add-only (deletes only happen through the UI delete-assignment flow).
No more guessing whether routes survive a reboot.

**Operator note: auto-update toggle state.** v0.9.0.6 left enabled=true
in `system_config` from an integration smoke; v0.9.0.7 documented it as
"cleared" but the row stays per-environment. If your gateway's auto-update
toggle is on and you didn't enable it deliberately, clear it manually:
`DELETE FROM system_config WHERE key='auto_update.config';`. Future
fresh installs are not affected (no row -> defaults apply).

**Coming next:**
- v0.9.0.9: multi-network per template (junction table + UI multi-select
  + agent-side expander; 1 template + N networks -> N actual ip routes).
- v0.9.0.10: `ip rule` policy-routing tab parallel to Routes (new
  `rule_templates` table + agent-side `ip rule add/del` + UI).

---

## v0.9.0.7 (2026-05-24)

### Auto-Update worker: UX + behaviour fixes from v0.9.0.6 review

Four fixes that came out of operator review of the v0.9.0.6 panel; no
schema or API changes, behaviour adjustments only.

**1. Panel moved into `/settings/system`.** The dedicated
`/settings/auto-update` route and sidebar entry are removed; the panel
now lives as a card-block inside the System Configuration tab (where it
was originally specified to live). One less navigation hop, consistent
with the existing "all related settings under one tab" pattern.

**2. Dark-mode-safe styling throughout the panel.** All hardcoded color
shades (`bg-info-50` / `bg-warning-50` / `text-info-900` etc.) replaced
with the project's theme tokens (`bg-surface-secondary`, `border-border`,
`text-text`, `text-text-secondary`). Accent stripes use
`border-l-4 border-primary-500` / `border-warning-500`. Now renders
correctly in both light and dark modes without the white-on-white box
that broke the v0.9.0.6 panel in dark mode.

**3. Trigger semantics: proactive sweep on toggle OFF->ON, not on
reconnect.** v0.9.0.6 wired auto-update into `handleAgentAuth`, which
meant every agent reconnect attempted an update push. This caused
push-storms on flaky-link agents and force-updated agents that had been
intentionally pinned to an older version. v0.9.0.7 removes the
reconnect-trigger and instead sweeps all currently-connected agents
when the operator flips `Enabled` from OFF to ON via the API
(`handleUpdateAutoUpdateConfig` detects the flip and runs the rollout
in a goroutine). The start-time `MaybeEnqueueOnStart` sweep is kept.

**4. Default-OFF preserved.** v0.9.0.6 left the persisted config in
`enabled=true` state from an integration smoke test. v0.9.0.7 ships with
no row in `system_config` for `auto_update.config` (Default-OFF restored)
and documents that operators must consciously opt in via the UI toggle.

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
  signature verify anyway). This is exactly the case the v0.9.0.4 drift
  detection surfaces; the worker honours it.
- Skip-same-version -- agents already on the target version are skipped.
- Skip-in-flight -- agents with an active update command are skipped to
  prevent duplicate concurrent pushes.
- Skip-no-embedded-pubkey -- legacy agent builds without an embedded
  pubkey are skipped (no way to verify their signing chain).

**Configurable rollout knobs:**
- `enabled` (bool, default false) -- master switch.
- `canary_agent_id` (string, optional) -- if set, push this agent FIRST
  and wait for `state=installed` before proceeding. Caps blast radius.
- `canary_timeout_seconds` (int, default 90) -- canary-wait deadline;
  on timeout the canary is declared failed.
- `stagger_seconds` (int, default 30) -- delay between successive pushes;
  caps the outbound bandwidth burst (each agent downloads ~19 MB).
- `stop_on_failure` (bool, default true) -- on first `state=failed` in
  the rollout, halt remaining pushes.

**Telemetry:** every completed rollout writes back the timestamp, version,
succeeded/failed/skipped counts, and the list of skipped agent IDs to the
same `system_config` row. The UI renders the "Last rollout: ... -- N/M
succeeded -- skipped: [...]" panel from this.

**New endpoints:**
- `GET  /api/v1/admin/auto-update/config` -- read settings + telemetry
- `PUT  /api/v1/admin/auto-update/config` -- update settings
- `POST /api/v1/admin/auto-update/trigger` -- manual one-shot rollout

**New files:**
- `cmd/gateway/auto_update_config.go` -- load/save AutoUpdateConfig
- `cmd/gateway/auto_update_worker.go` -- rollout logic + safety classifier
- `cmd/gateway/auto_update_api.go` -- 3 REST handlers
- `frontend/src/views/settings/AutoUpdateSettings.vue` -- the UI panel
- new sidebar entry in `SettingsLayout.vue`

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

On hosts where both strongSwan service units ran — the legacy
strongswan-starter alongside the swanctl-based strongswan — IPSec
clients could not connect: every connection attempt was rejected at
the first handshake step with "no proposal chosen". The two daemons
split the work — one held the loaded VPN connections, the other held
the UDP listener sockets — so incoming connections reached a daemon
that had no configuration to match.

The agent now disables the legacy strongswan-starter service whenever
it loads an IPSec configuration, leaving the single swanctl daemon
authoritative. This is applied automatically on the agent's next IPSec
deployment; no action is required.

Agent update required (agents auto-update). No schema change.

---

## v0.8.4.81 (2026-05-21)

### Fix: OpenVPN client deletion in the unified view; modal confirm dialogs

- Deleting an OpenVPN client from the unified Connections view (single
  or bulk) reported success but left the client in place — it
  reappeared on the next refresh. The unified delete handlers sent the
  removal command to the agent but never deleted the database row for
  OpenVPN (the IPSec path already did this). Both the single and bulk
  unified delete now remove the client row and its routing rules.
- Bulk-delete confirmations in the unified Connections view and the
  OpenVPN clients view used the browser's system dialog. They now use
  the in-app modal dialog, consistent with the WireGuard views, and a
  failed bulk delete shows an in-app notification instead of a system
  alert.

Gateway + frontend change. No schema change.

---

## v0.8.4.80 (2026-05-21)

### Fix: IPSec twin-clone CA — config download no longer fails

Downloading a connection profile for a cloned IPSec interface failed
with "400 failed to load CA". The cloned certificate authority was
created without its issued-at / expires-at timestamps, and the CA
loader scanned those into non-nullable fields, so the load crashed.

- The CA clone now copies the issued-at, expires-at and validity-days
  values, so a freshly cloned CA is complete.
- The CA loader tolerates missing timestamps, so already-existing
  cloned CAs load correctly too -- the download works immediately,
  without re-creating the twin.

Gateway-only change. No schema change.

---

## v0.8.4.79 (2026-05-21)

### Fix: clone address re-homing; twins grouped in interface tables

- Cloning an OpenVPN or IPSec interface did not apply the IPv4/IPv6
  subnet override, and dropped IPv6 addresses entirely: the interface's
  IPv6 pool and every client/connection IPv6 address were not copied,
  and the re-homing step silently failed on the IPv4-typed columns. The
  migration now copies the IPv6 pool and all client/connection IPv6
  addresses, and re-homes both IPv4 and IPv6 onto the entered subnet
  (host part preserved). Verified end to end with a real clone.
- Interface tables now keep digital twins together: a cloned interface
  always appears in the row directly below its source, in the unified
  Interfaces view and in the WireGuard/OpenVPN/IPSec views, regardless
  of the column the table is sorted by.

Gateway + frontend change. No schema change.

---

## v0.8.4.78 (2026-05-21)

### Fix: IPSec digital-twin CA clone + clearer twin name field

- Creating an IPSec digital twin failed with a database scan error
  while cloning the source certificate authority. The CA certificate
  is stored in one column but the clone code read another (always
  empty) one. It now reads the correct column and writes the cloned
  CA certificate to both, so the IPSec twin's PKI clones correctly.
- The "Add Digital Twin" dialog's name field was a cramped, easily
  missed entry squeezed next to the subnet fields. It is now a clear,
  full-width "New interface name" field with its own label and
  guidance text, so the clone reliably gets the name you intend.

Gateway + frontend change. No schema change.

---

## v0.8.4.77 (2026-05-21)

### Fix: OpenVPN/IPSec clone honours name and subnet overrides

Cloning or migrating an OpenVPN or IPSec interface ignored the name and
the IPv4/IPv6 subnet entered in the dialog: the clone kept the source
interface's name and address space verbatim. Only WireGuard applied
those overrides.

- The clone now takes the name typed in the dialog.
- The clone is re-homed onto the entered subnet: the interface's own
  subnet and every client/connection address (IPv4 and IPv6) move onto
  the new prefix, with the host part preserved (e.g. a client on
  10.8.0.5 becomes 10.101.114.5). OpenVPN client config-dir entries are
  re-homed too.
- Applies to both the digital-twin clone and the Migrate/Clone dialog,
  which share the same migration path. WireGuard was already correct
  and is unchanged.

Gateway-only change. No schema change.

---

## v0.8.4.76 (2026-05-21)

### Fix: consistent key-material handling (OpenVPN twin deploy + others)

OpenVPN interface migrations and digital-twin clones could fail at the
deploy step with "failed to decrypt with any agent key". The root cause
was a class of bug, not a single defect: some key/secret columns store
their value as plaintext and some as an encrypted envelope, and code
paths that assumed one form failed on the other.

- A single tolerant key-material accessor now backs every place the
  gateway reads a stored key or secret: plaintext key material passes
  through, an encrypted envelope is decrypted, and a value is only
  rejected when it is a genuinely broken envelope. Every affected path
  was routed through it in one pass rather than patched individually.
- Fixes, beyond the OpenVPN twin deploy: the IPSec twin clone no longer
  aborts on a connection's pre-shared key or EAP secret; the IPSec
  certificate download now returns a usable key instead of the raw
  envelope; the OpenVPN overlay-provider config no longer silently
  drops the client key; and the Connect enrollment flow decrypts client
  keys correctly (an old guard meant the decryption never ran).

Gateway-only change. No schema change.

---

## v0.8.4.75 (2026-05-21)

### Fix: Migration Jobs deletion and geolocation rate limiting

Two fixes for the Migration Jobs page.

- Deleting a migration job record returned "404 Not Found" for any
  finished job. The handler only removed jobs still in the pending
  state; it now deletes pending, completed, failed and rolled-back job
  records, and refuses (with a clear conflict response) only a job that
  is actively deploying.
- Batch geolocation lookups could fail with "429 Too Many Requests".
  The lookup endpoints are POST requests purely to carry a batch of IPs
  and perform no writes, but were counted against the write rate limit;
  they are now exempt. Genuinely state-changing endpoints stay limited.

Gateway-only change. No schema change.

---

## v0.8.4.74 (2026-05-21)

### Fix: domain routing for newly added VPN client interfaces

Traffic from a VPN client interface created after the server's exit
namespaces were already built could fail to reach domain-routed
destinations: the exit namespaces had no return route for the new
interface's subnet, so reply packets were dropped and the TCP
connection never completed. Ordinary (non-domain-routed) traffic was
unaffected.

- The agent now runs a periodic, idempotent self-heal that re-applies
  client-subnet return routes into every exit namespace. An interface
  added while the agent is running converges automatically, instead of
  depending on a specific create-path event firing.
- This complements the existing per-namespace route application done at
  agent start and on namespace (re)build.

Agent update required (agents auto-update). No schema change.

---

## v0.8.4.73 (2026-05-21)

### Digital Twin: working OpenVPN twin deploy

OpenVPN interface migrations and digital-twin clones failed at the
deploy step ("agent did not respond to openvpn_create_interface").
They now deploy correctly.

- The OpenVPN migration deploy sent a near-empty, wrong-keyed payload
  over a non-functional command transport, so it always failed. It now
  loads the full interface config and PKI and uses the working
  transport.
- New agent command openvpn_deploy_pki writes a cloned interface's CA,
  server certificate/key, DH parameters, TLS-Auth key and CRL to disk.
  OpenVPN agents could previously only generate their own PKI, so a
  clone whose PKI lived only in the gateway database could not be
  brought up on another agent.
- The clone's server key is decrypted and the CA re-used so the cloned
  interface trusts the same client certificates as the source.
- Client config-dir entries (static IP, routes) are pushed for every
  cloned client.

This completes the digital-twin deploy fixes across all three
protocols. Gateway and agent update required (agents auto-update). No
schema change.

### Migration Jobs tab

The Migration Jobs view added in v0.8.4.71 has moved into the VPN
Connections page as a tab next to Gap Analyzer, and job records can now
be cleared in bulk.

- Reachable at VPN -> Connections -> Migration Jobs; the standalone
  sidebar entry is removed.
- Rows can be multi-selected and deleted together; the per-row delete
  and roll-back actions remain.

---

## v0.8.4.71 (2026-05-21)

### Migration Jobs page

Interface migrations and digital-twin clone jobs now have a dedicated
page, reachable from the VPN section of the sidebar.

- New "Migration Jobs" view lists every migration and digital-twin
  clone job across all agents: protocol, mode, source and target
  agent, live status and progress, and the user who started it.
- The list filters by status and auto-refreshes, so an in-progress
  clone advances without a manual reload.
- Per-job actions: roll back a completed or failed migration, or
  delete the job record -- both confirmation-gated.
- The digital-twin "track progress in Migration Jobs" message now
  points at a page that exists.

Frontend-only change.

---

## v0.8.4.70 (2026-05-21)

### Digital Twin: working IPSec twin + twin-pill UI fixes

The IPSec digital twin is now functional, and the twin connector pill
has follow-up UI fixes.

IPSec twin (gateway-only; no agent update):
- IPSec autosync had never run: the engine's connection-enumeration
  query referenced a column that does not exist and silently returned
  nothing. It now enumerates connections correctly. The same defect
  had also disabled OpenVPN autosync, which is fixed as well.
- A twin clone previously deployed a near-empty configuration to the
  agent, leaving the cloned IPSec interface with an all-default,
  non-working swanctl config. The clone now reuses the full
  interface-deploy path and receives the complete configuration --
  certificates, address pools, proposals, PSK/PPK and EAP users.
- Autosync now propagates IPSec connection additions, removals and
  in-place field edits, plus interface-level configuration changes, to
  the clone by regenerating its swanctl config.
- Connection PSK and EAP secrets are now re-encrypted for the target
  agent on a cross-agent twin instead of being copied unusable; a
  re-encryption failure now aborts the clone instead of being ignored.
- request_virtual_ip is no longer dropped when a connection is cloned.

Twin connector pill:
- Fixed a false "Failed to create interface" error shown after
  starting a digital-twin clone -- the clone job had in fact started.
- The connector pill now renders on a centred second line under the
  interface name in every interface table.
- The pill now also appears in the WireGuard interface view, not only
  the unified and per-protocol OpenVPN / IPSec views.

Gateway update required. Agent unaffected. No schema change.

---

## v0.8.4.69 (2026-05-21)

### Digital Twin: pair-connector visual, per-protocol display, 1:N support

Twin links are now drawn as a connector between the two interfaces and
appear in every interface view.

- The twin indicator is now a pair connector that names both ends --
  the source interface, an infinity glyph, then the clone -- instead of
  a plain "twin source / twin clone" badge. The interface's own side is
  emphasised, so the same connector on the source row and on the clone
  row shows at a glance which half is being viewed.
- Twin links now also render in the per-protocol OpenVPN and IPSec
  interface lists (table and card view), not only in the unified
  interface view.
- A source interface linked to multiple clones is now fully manageable
  from the source side: the connector shows the clone count and its
  menu lists every clone with its own Gap Analyzer, autosync toggle and
  unlink actions. Previously a multi-clone source could only be managed
  from each individual clone.
- New read-only endpoint GET /api/v1/interfaces/twins returns all twin
  links with both interface names resolved; the interface lists overlay
  it to draw the connector.

Gateway update required. Agent unaffected. No schema change.

---

## v0.8.4.68 (2026-05-19)

### Digital Twin: full OpenVPN/IPSec certificate parity + IPSec key-at-rest encryption

Digital twins now reproduce OpenVPN and IPSec PKI faithfully, and IPSec
private keys are encrypted at rest.

- OpenVPN autosync now mirrors the source client certificate verbatim
  (same cert, key re-encrypted for the target agent) instead of issuing
  a new one. The same client profile validates against source and clone.
- IPSec twins are now functional for certificate auth: the CA, server
  certificate and per-connection remote/client certificates are cloned
  to the target agent, deployed, and the interface/connection
  references are re-pointed. Idempotent, so the backstop may re-run.
- IPSec CA and certificate private keys are now AES-256-GCM enveloped
  at rest with the per-agent key (the same scheme already used for
  WireGuard keys), instead of being stored as plaintext PEM. They are
  decrypted gateway-side only at the point of use (cert signing,
  deployment, mobile profile export); the agent protocol is unchanged.
  A one-time, idempotent startup migration enveloped existing keys.
- The OpenVPN interface clone now also re-encrypts the copied server
  and client keys for the target agent (previously copied verbatim).

Gateway-only change (no agent update required). No schema change.

---

## v0.8.4.67 (2026-05-18)

### Digital Twin: unlink and runtime autosync toggle

A linked twin was previously a dead-end - there was no way to release it
or to change autosync after linking (re-linking returned 409 "interface
is already twin"). Both are now possible at any time.

- Unlink (release-only): removes the twin relationship. The clone
  interface and all its peers/clients/connections are kept and become
  editable again immediately; autosync stops. Nothing is deleted.
- Autosync can be toggled on or off on an existing twin at any time,
  without re-linking.
- Available from two places: a dropdown on the twin chip in the
  interface list (table and cards) and the Gap Analyzer, which now
  detects an already-linked pair and shows a live autosync switch plus
  an Unlink button instead of the Link button.

New admin endpoints `POST /api/v1/interfaces/twin/unlink`,
`POST /api/v1/interfaces/twin/autosync`, and
`GET /api/v1/interfaces/twin/status`. The unified interface payload now
also exposes `twin_autosync`. No schema change.

---

## v0.8.4.66 (2026-05-18)

### Digital Twin Autosync: delete propagation

Source deletions now propagate to the clone, completing the autosync
loop. Removal reuses the same tested per-protocol delete handler a
manual delete uses (peer / OpenVPN client / IPSec connection),
including the agent-side teardown - no new delete path was introduced.

- Backstop-only: only the periodic backstop removes entities, never the
  bursty event path, so each confirm pass is a time-separated
  observation.
- Confirmed removal: a clone-only entity is deleted only after it has
  been observed clone-only for `delete_confirm_passes` consecutive
  backstop ticks; if the entity reappears on the source the counter
  resets. With defaults (2 passes, 15 min) removal lands ~15-30 min
  after the source entity is gone.
- In-flight safe: entities whose delete is already in progress
  (`pending_deletion`) are excluded from detection, so an in-flight
  delete is never re-issued; re-invocation is idempotent on all
  protocols.
- Event path unchanged: still add/update plus drift flagging only.

No schema or API change. The provisioned "Delete Confirm Passes"
setting is now active; the settings page and docs reflect live
behaviour.

---

## v0.8.4.65 (2026-05-18)

### Digital Twin Autosync (event engine + backstop + settings)

The digital-twin autosync engine introduced dormant in v0.8.4.64 is now
live for add/update propagation, with a periodic safety-net and a
configurable settings page.

- Event-driven autosync: a successful add or update on a source
  interface (peer/client/connection/bypass/interface settings, all
  protocols) now schedules a debounced reconcile of its autosync
  clones. Wired centrally so the clone-lock guard and the propagation
  trigger share one path; the engine writes the clone via direct
  service calls so it never re-enters the guard (no loop).
- Backstop reconcile worker: a periodic, stale-only safety-net for
  twins the event path missed (restart mid-debounce, failed reconcile,
  external DB change). Add/update plus drift flagging only, bounded per
  tick, never overlapping a twin already in flight.
- Delete propagation remains deferred: clone-only entities are detected
  and flagged as drift, never auto-removed. A dedicated, test-backed
  increment will enable deletion later.
- New "Digital Twin Autosync" settings page: event master switch,
  debounce window, backstop enable/interval/per-tick cap, and a
  provisioned delete-confirm-passes value. Hot-tunable; an environment
  kill-switch hard-disables either subsystem without DB access.

Additive: new `twin_autosync_settings` table (migration 137), new admin
endpoints `GET` and `PUT /api/v1/interfaces/twin/settings`. Existing
flows unchanged when no autosync twin link exists.

---

## v0.8.4.64 (2026-05-18)

### Interface Digital Twins (phase 1)

Interfaces can now be managed as digital twins of each other across
agents.

- New "Add Digital Twin": clone an existing interface (any protocol,
  incl. all peers) onto a different agent. Addresses are re-homed into
  the target subnet with the host identity preserved; entry points in
  the unified interface view and the OpenVPN / IPSec interface views.
- Marry existing interfaces retroactively: from the Gap Analyzer, link
  a source and an already-existing interface as a twin pair (with an
  optional autosync flag), no clone needed.
- A managed twin clone is read-only: the server rejects edits to the
  clone interface and its peers/clients/connections/bypass across all
  protocols (the source is the single point of change).
- The interface overview shows a twin chip (source / clone) that opens
  the Gap Analyzer pre-selected on that pair for diff and resolve.
- The autosync engine is present but dormant in this release (no
  behaviour until a later phase wires it); event-driven convergence and
  full delete propagation ship next.

Additive: new `interface_twins` table (migration 136), new admin
endpoints `POST /api/v1/interfaces/twin` and `/twin/link`; existing
flows unchanged when no twin link exists.

---

## v0.8.4.59 (2026-05-17)

### Gap Analyzer reworked into a focused digital-twin view

The interface Gap Analyzer was refocused on the only question that
matters when validating a clone: are two interfaces a digital twin, or
are there gaps?

- Drops the all-fields dump. Per matched peer pair it now checks only:
  VIP host identity (a pure subnet-prefix shift is expected and shown
  as "twin OK"; a host-octet/suffix mismatch or a VIP outside its own
  interface subnet is a gap), routed AllowedIPs, bypass networks,
  excluded networks, networks-behind-peers, networks-behind-server, and
  client AllowedIPs. Network definitions must match verbatim; address
  fields are subnet-relative.
- A single sortable table styled exactly like the Users table, plus a
  top verdict banner ("DIGITAL TWINS - no gaps" vs "GAPS - N"). Missing
  individual entries are highlighted per item using the standard theme
  accent tokens (correct in light and dark; no hardcoded palette).

### Per-peer digital-twin synchronizer

From the Gap Analyzer you can now resolve gaps, not just see them.

- Matched peer pair: "Sync -> Clone" / "Sync -> Parent" updates the
  chosen side in place via a new admin endpoint
  `POST /api/v1/peers/sync`. Network definitions are copied verbatim;
  the VIP is re-homed into the target interface subnet with the host
  identity preserved (never copied verbatim - the clone-bug guardrail);
  the target interface is regenerated and redeployed.
- Peer present on one side only: a direction-correct "(create)" action
  clones it onto the missing interface via the existing clone endpoint,
  which re-homes the addresses into the target subnet and falls back to
  the next free address on a host collision.
- WireGuard/AmneziaWG only in this phase (IPSec/OpenVPN rejected by the
  endpoint); idempotent (an already-twin pair is a no-op); the sync
  planner has unit coverage for the verbatim-vs-re-home rules.

---

## v0.8.4.49 (2026-05-17)

### Fix: bypass-rule reconcile was skipped by a query type error

The v0.8.4.48 bypass-rule reconcile never executed: its OpenVPN-client
lookup applied COALESCE(..., '') directly to inet-typed address columns,
which PostgreSQL rejects ("invalid input syntax for type inet"). The
worker's fail-safe correctly skipped the prune on the query error
(rather than acting on an incomplete set), so nothing was cleaned and
nothing was damaged -- but the housekeeping never ran.

- The OpenVPN address columns are now rendered with host() before
  COALESCE; the one character-varying column keeps a plain COALESCE
  (host() rejects non-inet input). Both lookups were validated against
  the live schema.
- No behaviour change beyond enabling the v0.8.4.48 reconcile to
  actually run. Same fail-safes apply.

---

## v0.8.4.48 (2026-05-17)

### Stale per-client bypass rules are now reconciled away automatically

After a cross-agent clone (before the v0.8.4.45 remap fix), a target
agent could keep priority-500 bypass policy rules whose source is a
client address that no longer exists there. These rules are inert (no
client matches them) but they clutter the routing policy and never
self-clean, because removal was only ever triggered for a client's
current address, never its retired ones.

- The gateway cleanup worker now also reconciles bypass rules by source
  IP: it derives the authoritative set of valid client addresses for
  the agent from the database (every WireGuard peer and OpenVPN client
  on the agent's interfaces, existence-based so an offline-but-valid
  client is never affected) and asks the agent to drop priority-500
  bypass rules whose source is not in that set.
- Removal reuses the existing exact-source deletion primitive -- it is
  never a broad rule sweep. Two independent fail-safes: the gateway
  skips the prune entirely if any database lookup fails, and the agent
  treats an empty valid set as a no-op.
- Runs on the existing periodic reconcile cadence, so both the existing
  backlog and any future stragglers are cleaned without operator
  action. Protocol/interface agnostic; IPSec is unaffected (it uses a
  separate traffic-selector mechanism, not these rules).

---

## v0.8.4.47 (2026-05-17)

### Bypass return-path SNAT is now universal across egress devices

The v0.8.4.46 bypass return-path SNAT was restricted to plain L3
uplinks (eth*/en*). That fixed agents reaching internal networks via a
next-hop gateway, but left agents whose bypass destinations egress a
site-to-site tunnel (or any other non-eth uplink) still broken: the
client tunnel address was not source-NATed there and the far side has
no route back for the client subnet, so replies were dropped.

- The egress eligibility is now a universal denylist instead of an
  eth*/en* allowlist: the client return-SNAT is installed on whatever
  device the bypass routing table actually uses -- plain uplinks,
  site-to-site routers and any other forwarding device alike.
- Only devices where SNAT is provably wrong are excluded: overlay exit
  veths, the client shield/mobile tunnel interfaces and the OpenVPN
  exit tunnel (and loopback). The bypass table never resolves to those
  for a destination, so the exclusion is a safe guard, not a
  limitation.
- Still protocol/interface agnostic (WireGuard, AmneziaWG, OpenVPN);
  IPSec bypass remains unaffected (separate traffic-selector path).

---

## v0.8.4.46 (2026-05-17)

### Shielded/overlay client bypass networks: return path now reliable

Bypass (split-tunnel) networks were unreachable for shielded/overlay
clients on agents that reach internal networks through a plain next-hop
gateway rather than a return-routing site-to-site tunnel. The forward
path (per-client policy rule + bypass routing table) was correct, but
the client's tunnel address was not source-NATed on the egress uplink,
so the upstream had no route back and replies were dropped. Agents whose
bypass destinations egress a return-routing site-to-site tunnel were
unaffected (the tunnel carries the client subnet back transparently),
which is why this only surfaced on some agents.

- The agent now installs an idempotent MASQUERADE for the client on the
  egress device the bypass table actually uses for each destination,
  restricted to plain L3 uplinks (eth*/en*).
- Site-to-site/WireGuard/AmneziaWG tunnels, OpenVPN tunnels, overlay
  veths and shield interfaces are deliberately left untouched, so the
  transparent site-to-site case and the overlay exit are not regressed.
- Protocol/interface agnostic: keyed on the resolved egress device, so
  it applies to WireGuard, AmneziaWG and OpenVPN bypass across all
  interfaces. IPSec bypass is unaffected -- it uses server-side
  traffic-selector narrowing, a separate mechanism.

---

## v0.8.4.45 (2026-05-17)

### Cross-agent clone no longer strands peers in the source subnet

When a WireGuard/AmneziaWG interface was cloned to another agent with an
address override, the per-peer subnet remap (allowed_ips and the routing
helper field) ran before the peers were copied to the target interface,
so it matched zero rows and the cloned peers kept the source interface's
subnet. The server interface config masked this (it re-derives peer
addresses from the interface subnet), but downloaded client configs and
the target agent's per-client policy routing used the stranded address,
so shielded clients on the cloned interface could not route.

- The peer subnet remap now runs after the peers are copied (new clone
  phase), so it actually rewrites them onto the target subnet (host part
  preserved). No-op when source and target subnets match.
- Defense-in-depth: the client-config download now re-homes the peer
  address into the parent interface subnet, so a stranded value can no
  longer leak into a downloaded config. No-op when already aligned.

### AmneziaWG interface restart no longer fails

Restarting an interface from the VPN management view always invoked
wg-quick. For AmneziaWG (obfuscated) interfaces -- managed by awg-quick
with a separate config path -- the restart failed with a server error.

- The agent now selects awg-quick or wg-quick from the interface's
  obfuscation flag (same contract already used by config apply and
  autostart). Vanilla WireGuard is unchanged.
- Both restart entry points now pass the obfuscation flag, and the
  unified interface lookup now returns it (it previously omitted it, so
  the flag was always false) -- the underlying root cause.

---

## v0.8.4.44 (2026-05-17)

### VPN software: kernel-module install is now container/VM aware

The VPN-software page offered the "install kernel module" option for
WireGuard and AmneziaWG even on container-based agents, where it is
meaningless -- containers (LXC/docker) share the host kernel and cannot
load modules. The agent would silently skip it (AmneziaWG) or try and
fail (WireGuard), which was confusing.

- Agents now report on registration whether they run inside a container
  (via `systemd-detect-virt --container`) vs a host/VM.
- The VPN-software view disables the "install kernel module" checkbox for
  WireGuard and AmneziaWG on containers, defaults to userspace tools
  only, and shows an explanatory note. On hosts and VMs the option stays
  available and the default is unchanged.
- The agent-side installer now also skips the kernel module on containers
  for WireGuard (parity with AmneziaWG, which already did this).
- New `agent_configurations.is_container` column (migration 135), mirroring
  the existing `awg_capable` capability flow.

---

## v0.8.4.43 (2026-05-16)

### Cross-agent AmneziaWG clone no longer degrades to vanilla WireGuard

Cloning an obfuscated AmneziaWG interface to another agent copied the
obfuscation settings into the database but the migrate/clone deploy path
hand-built the interface config and never emitted the AmneziaWG fields, so
the cloned interface silently ran as plain WireGuard (no DPI resistance).
The deploy path now reuses the same obfuscation resolver as the client
config path; clones keep their AmneziaWG configuration.

### Shielded IPv6 restored -- veth link-local sinkhole fixed

All shielded clients on an exit could lose IPv6 entirely (IPv4 unaffected).
The overlay veth setup runs an address flush that also removes the kernel
auto-assigned IPv6 link-local, and the kernel does not regenerate it on an
already-up interface. With no link-local the IPv6 default route and the
namespace return route were deliberately omitted (leak-prevention sinkhole),
blackholing all shielded IPv6.

- The link-local lookups now deterministically ensure a link-local exists
  (assign one if the flush stripped it) before use, idempotently.
- This runs on both a cold namespace rebuild (reboot) and the runtime
  routing re-sync, so the existing IPv6 default + return-route logic works
  reliably again. No behaviour change when a link-local is already present.

---

## v0.8.4.42 (2026-05-16)

### IPSec split-tunnel: IPv6 excluded networks now honored across all client profiles

Networks marked as excluded (client routes them off-tunnel via its own
path, e.g. a site-to-site link) were silently tunnelled for IPv6 on every
generated IPSec client profile. A shielded client therefore could not
reach IPv6 networks it was meant to reach off-tunnel. IPv4 was already
correct; only the IPv6 path was hardcoded to a full tunnel.

- Windows: the unconditional `2000::/3` route is replaced with the IPv6
  complement (2000::/3 minus the IPv6 excluded networks), mirroring the
  existing IPv4 logic. DNS servers inside an excluded range stay on the
  VPN via host routes (/32 IPv4, /128 IPv6).
- Linux: `remote_ts` now uses the dual-stack complement (IPv4 from
  0.0.0.0/0 and IPv6 from ::/0) instead of appending a blanket ::/0.
- iOS / macOS: `IncludeAllNetworks` is gated off when excluded networks
  exist (Apple ignores ExcludedRoutes otherwise); the profile now emits
  IPv4/IPv6 ExcludedRoutes with OverridePrimary plus DNS host routes.
- No behaviour change when no excluded networks are configured;
  full-tunnel profiles remain byte-identical. Android was already
  correct. Superseded helper retained commented out; unit tests added.

---

## v0.8.4.41 (2026-05-15)

### Overlay namespace startup race fixed

Fixed a latent data race that could leave VPN exit-point namespaces
permanently stuck after an agent restart (`no Gateway subnet`, tunnels
never established).

The agent's in-memory namespace store used an unconditional overwrite.
Partial-entry paths (single-peer activation, local discovery) could run
after config sync delivered the allocated veth subnet and clobber it
back to empty. Harmless while a local subnet fallback existed; once that
fallback was removed (Gateway is single source of truth for
collision-free subnet allocation), the clobbered subnet became a hard
startup failure with no self-healing path.

- Namespace store now uses merge semantics: existing entries updated in
  place, Gateway-sourced fields never overwritten with empty values.
- Config sync self-heals peers left in error state once a valid subnet
  arrives.

After restart all overlay exit-point namespaces come up correctly;
restart-timing dependency eliminated. Remaining non-handshaking exits
are unreachable upstream provider endpoints (separate concern).

---

## v0.8.4.40 (2026-05-15)

### Gap Analyzer + OpenVPN proto/Happy-Eyeballs + DNS-pin-route

Mixed release with one new operator tool and two long-standing
OpenVPN config bugs.

**Interface Gap Analyzer.** New tab under `/vpn/unified/connections`
that picks two interfaces via Headless UI Listbox and renders a
peer-by-peer DB-row diff. 17 fields compared per peer (allowed_ips,
endpoint, keys, networks, latency, …), matched by name with
public-key fallback, list-valued fields use Set-compare with
`only in parent` / `only in clone` tooltips. Sections collapse
via Disclosure, default-collapsed when no diffs. Show-only-diffs
Switch (default on). Theme-token-only styling for dark/light
parity. Component lives in
`frontend/src/components/vpn/unified/GapAnalyzer.vue`.

**OpenVPN client `proto udp6` → `proto udp`.** Generated client
`.ovpn` inherited the server-side `udp6` value, which on the
client side forces AAAA-only resolution with no v4 fallback.
Windows clients with broken v6 hit `Cannot resolve host address
... [AF_INET6]` infinite restart loop. Client config generator
now normalizes — trailing `6` stripped so `udp6→udp`, `tcp6→tcp`.
Server stays `udp6` for Linux dual-stack listening
(`IPV6_V6ONLY=0`). Inner-tunnel dual-stack unchanged.

**DNS-server `/32` (or `/128`) tunnel-exception push.** Gateway
pushed `route 10.x.y.0 255.255.255.0 net_gateway` for the LAN
containing the DNS server. The DNS server's own IP was inside
that range → DNS bypassed the tunnel → clients with site-to-site
WG-tunnels hit asymmetric routing → stateful home-firewalls
dropped DNS replies. Fix: every `dhcp-option DNS <ip>` push is
now followed by `route <ip> 255.255.255.255 vpn_gateway`
(longest-prefix-match wins over the `/24 net_gateway`). IPv6
DNS gets the matching `DNS6` push plus `route-ipv6 <ip>/128
vpn_gateway`. Unconditional — no-op without site-to-site, fix
for those who have it. Three code paths fixed in lockstep:
agent server.conf template, agent CCD writer, gateway
client.ovpn download.

No client redownload required for the pin-route — server pushes
via PUSH_REPLY at every reneg. Windows clients hitting the
`proto udp6` resolver bug do need a new `.ovpn` profile.

---

## v0.8.4.37 (2026-05-14)

### Cross-protocol routing trigger + routing-policy consistency completion

Follow-up release closing the silent-fail in cross-protocol routing
setup that v0.8.4.36's policy-consistency sweep exposed.

**Cross-protocol auto-routing fixed for WG-peer → OpenVPN-exit.**
`triggerRoutingUpdate` JOINs `wireguard_peers ON ep.id = exitPeerID`
which returns no rows when the exit is OpenVPN. Setup command
was never dispatched, no priority-1000 ip-rule on the host,
peer routed without an exit. Now branches on `exit.ExitProtocol`:
WG-exit keeps current `setup_overlay_client_routing` path,
non-WG exit uses the existing `apply_cross_protocol_routing`
command + agent's `applyCrossProtocolRoutingCommand` handler.
The reverse direction (OpenVPN-client → WG-exit) was already
wired; the two flows are now symmetric.

**Defensive fallback for unknown routing policies.** All three
routing engines (`OverlayClientRoutingManager`,
`UnifiedRoutingEngine` x2) returned `unknown routing policy: <x>`
and aborted exit selection on any string mismatch. Now warn-log
and fall back to `lowest_latency`. String drift between
frontend/backend/DB can never again take the routing pipeline
offline for a peer.

**Frontend `geo` → `geo_nearest` completion.** v0.8.4.36's backend
sweep migrated DB rows but missed two frontend paths:
- `PeerTemplateModal.vue` had four `routing_policy: 'geo'`
  defaults — templates created since v0.8.4.36 still wrote
  the legacy literal.
- `PeerRoutingConfig.vue` had `normalizePolicy()` that ACTIVELY
  mapped `geo_nearest → geo` before API send, undoing the
  backend migration. Direction reversed.
Plus six remaining backend `'geo'` literals in workers/clone-readback
COALESCE defaults migrated to `'geo_nearest'`.

**Migration error-log includes both decrypt candidates.**
`cannot decrypt interface private key` now reports both target
and source agent IDs and which keys were tried (loud ERROR log
also added to the cross-protocol JOIN no-rows case, so future
drift stops being invisible).

---

## v0.8.4.36 (2026-05-14)

### Cross-agent AmneziaWG clone end-to-end + routing-policy consistency

Backend release closing the issues that prevented an actual
cross-agent AmneziaWG clone from completing and being visible
in the management UI.

**Cross-agent clone deploy decrypt with target-key fallback.**
`reEncryptKeysForTargetAgent` re-encrypts the target row's
private-key blob with the target agent's key before
`deployWireguardToAgent` runs. The deploy step then read that
same row but still decrypted with the source-agent-key, failing
with "message authentication failed". Now tries target-key first,
falls back to source-key, then master-key.

**Clone persists `systemd_enabled=true` after autostart ACK.**
Target row INSERT hardcoded `systemd_enabled=false`. The
`set_interface_autostart` command did enable the unit on the
host but the ACK was discarded. UI showed an "autostart disabled"
badge on an actually-enabled interface. Now UPDATE on success.

**Routing-policy global rename to `geo_nearest`.** Frontend emitted
`geo_nearest`, backend `OverlayClientRoutingManager` only accepted
`geo`. Any AWG interface hit "unknown routing policy" → no
overlay-client-routing setup → no priority-1000 `ip rule` → shield
collector skipped the peer → not in `/vpn/active-shields`.
Constants unified, 13 hardcoded `"geo"` literals replaced, DB
migrated across 8 tables (276+ rows), CHECK constraints rebuilt.

**Shield-connection upsert refreshes `routing_policy` + `routing_via`.**
`ON CONFLICT DO UPDATE` omitted these two columns. NULL set on
first INSERT (when `peer_routing_rules` row didn't yet exist)
stayed NULL forever. Active-Shields SELECT scanned NULL into a
non-nullable `string` → `converting NULL to string is unsupported`
→ row dropped + every row after it in the same result set lost.
Upsert now uses `COALESCE(EXCLUDED.x, table.x)`; SELECT wraps
COALESCE for defense-in-depth on legacy NULLs.

**Generator `%i` substitution + PreDown semantics.**
`InterfaceConfigGenerator` switched all hardcoded interface names
in generated PostUp/PostDown to wg-quick `%i`. PreDown introduced
for interface-bound cleanup (`ip route del ... dev %i`) so it
runs before the link is deleted — eliminates the
`Cannot find device` / `|| true` workaround pattern.

**AmneziaWG label in unified-connections card view.**
`getProtocolDisplayName` accepts `obfuscation_enabled` second
arg and returns "AmneziaWG" for obfuscated WG peers. Both call
sites updated.

**Migration error-log now identifies which keys were tried.**
"cannot decrypt interface private key" log line now includes both
target and source agent IDs so future failures are one-line
diagnosable.

---

## v0.8.4.34 (2026-05-14)

### Peer edit modal fixes + IPv6 test page score breakdown

Frontend bugfix release.

**Full-Tunnel-with-Excluded peers no longer mis-classified as Split.**
`WireGuardPeerEditModal` treated any non-empty `server_networks` as
Split. The CIDR check now distinguishes `0.0.0.0/0`/`::/0`
(Full-Tunnel intent) from specific subnets (Split intent). A second
guard upgrades `tunnel_type` to `'full'` when the API actually
returns excluded rows — hard data wins over the heuristic.

**Excluded networks load unconditionally.** Previous gate on
`tunnel_type === 'full'` chained with the bug above to suppress
loading entirely.

**Bypass-network delete from edit modal now persists.** Loop passed
`networkEntry.id` to `deletePeerBypassNetwork(peerId, cidr-string)`
instead of the CIDR. Backend matched no row, returned success,
entries reappeared on next open. Excluded-delete one block below
got it right, which is why excluded-delete worked and
bypass-delete silently no-op'd.

**UnifiedConnectionDetail loads excluded networks for WireGuard.**
Was OpenVPN-only.

**IPv6 test page score breakdown.** `/ipv6-test` (www.privycs.com)
replaced its flat 6-test list with a two-column per-side breakdown.
Each row shows its scoring rule, point weight, status and detail —
non-10 scores now point directly at the missing rule (typically
the dual-stack preference going the other way via Happy Eyeballs).
Scoring computeds derive from the same breakdown arrays — score
and visible rows cannot drift.


---

## v0.8.4.32 (2026-05-13)

### AmneziaWG icon: tintable silhouette matching the client apps

`AmneziaWGIcon.vue` switched from `<img>` rendering of the full
multi-colour mk16.de brand mark to the CSS `mask-image` pattern
used by the client apps (Desktop / Android / iOS). The SVG asset
stays byte-identical between server and client repos; the
component renders a `<div>` with `backgroundColor: tint` and the
SVG as an alpha mask. All multi-colour composition, internal
masks, and backgrounds in the source are discarded — net result
is a tintable single-colour silhouette.

Default tint is AmneziaWgIndigo `#6366F1` (matched to the Android
theme). Optional `tint` prop accepts any CSS colour. The 11 call
sites need no changes — `sizeClass` prop signature preserved.


---

## v0.8.4.31 (2026-05-12)

### Interface PUT robustness + AWG autostart variant + DNS reply routing

Bugfix release closing a cluster of bugs uncovered while re-deploying
an AmneziaWG overlay-client interface. Same root cause (partial PUTs
collapsing untouched fields to Go-zero values) was producing several
distinct symptoms.

**Partial PUT no longer wipes interface state.**
`interfaces_handlers_crud.go` now overlays the request with the live
DB row before the config generator runs. PrivateKey was already
handled; ListenPort/MTU/Address/DNS/InterfaceRole/Mode now follow
the same pattern. Eliminates symptoms: ephemeral ListenPort,
missing PrivateKey, legacy PostUp fallback (no table-100 route, no
accept_local, generic 0.0.0.0/0 MASQUERADE), empty Address column.

**Agent table-100 safety net for AWG.**
`ensureVPNSubnetRoutesInTable100()` now runs after every successful
`awg-quick`/`wg-quick up`. Idempotent backup for when PostUp lines
miss. Without this, dnsmasq replies leave on the wrong interface
(asymmetric routing), looks exactly like "DNS unreachable" inside
the tunnel.

**Autostart variant selection (5 paths).**
`set_interface_autostart` always picked `wg-quick@` for AWG
interfaces. Three gateway paths now resolve and pass
`obfuscation_enabled`. Agent-side `StartAutostartInterfaces` and
`IsSystemdEnabled` probe both variants.

**Peer-create no longer self-loops endpoint.**
For non-VPN-provider peers, `insertPeerToDB` forces endpoint = "".
Server-side `[Peer]` blocks waiting for incoming handshake should
have no Endpoint; the kernel auto-learns it.

**Stuck pending_deletion force-delete.**
Operator-retried `DELETE /api/v1/peers/{id}` on a row where phase-2
agent ack was lost now short-circuits to a hard delete.

**Peer-add IP suggestion: actionable warnings.**
`AddSimplePeerModal` / `AddExtendedPeerModal` no longer return
silently when the parent interface has no Address — emit
`console.warn` instead.


---

## v0.8.4.30 (2026-05-12)

### AmneziaWG profiles + install hardening + dialog/chart fixes + IPv6 test page

Combined release covering AmneziaWG operator-experience polish, two
defects that surfaced during in-session testing, and a new IPv6
connectivity-test landing page on the marketing site.

#### AmneziaWG recommendation profiles (default + aggressive)

`GET /api/v1/wireguard/amneziawg/recommended` now accepts `?profile=`:

- `default` (current behaviour) — `Jc=7 Jmin=16 Jmax=80` with modest
  padding `S1-S4 = 24/32/16/8`, `I1-I5` empty. Safe for ISP-level
  blocking, low bandwidth overhead. Returned when the parameter is
  absent (backward compat).
- `aggressive` — values tuned for active-DPI environments
  (Russia TSPU, China GFW, Iran): `Jc=15 Jmin=40 Jmax=500`, max
  padding `S1-S4 = 64/64/32/24`, plus an `I1` mimicry blob that makes
  the first packet on the wire look like a TLS 1.2 ClientHello so
  censor active-probing sees a TLS-shaped reply instead of
  WireGuard-shaped silence.

Frontend wires a second button next to "Generate Recommended"
labelled "Aggressive (DPI)" with a `warning` accent + tooltip
explaining the use case. H1-H4 stay randomised per call in both
profiles.

#### AmneziaWG install routine self-contained

`installAmneziaWG()` in the agent's VPN-software-install path is no
longer dependent on a bundled `scripts/install_amneziawg.sh` reaching
the agent (which the agent install package never delivered).
Replaced with inline setup:

- `systemd-detect-virt --container` to detect LXC and skip the kernel
  module install path entirely. In containers we install only
  `amneziawg-tools` because module loading must happen on the host.
- Modern apt-keyring setup: fetch the PPA signing key from
  `keyserver.ubuntu.com`, dearmor to `/etc/apt/keyrings/amnezia.gpg`,
  write `/etc/apt/sources.list.d/amnezia.list` pinned to the
  ABI-stable jammy pocket.
- Headers package chosen per kernel (`proxmox-headers-` for `-pve`
  kernels, otherwise `linux-headers-`).
- Verbose `[ok]` / `[warn]` per-step output that the
  VpnSoftwareConfig UI shows on failure for actual troubleshooting.

#### AmneziaWG clone & migrate carry `obfuscation_overrides`

Three INSERT paths that copy `wireguard_peers` rows during
peer clone, peer move, or full-interface migration were
dropping the per-peer `obfuscation_overrides` JSONB (Jc/Jmin/Jmax
overrides — the mobile-roaming use case). Fixed in
`peer_clone_move_api.go`, `peer_clone_move_service.go`, and
`interface_migration_service.go`. `peerSourceData` struct gained
`ObfuscationOverrides sql.NullString` and the source-loader
SELECT/Scan was extended accordingly. Interface-level
`obfuscation_enabled` + `obfuscation_config` were already
round-tripped since AWG v1.

#### AmneziaWG install card on Server-Settings / VPN Software page

New card on `/sites/{agent-id}/config/vpn-software` next to
WireGuard, OpenVPN and strongSwan. Uses the official AmneziaWG
logo and brand teal (`#1ed9b7`). Status pills for kernel module +
tools, install button with checkbox options, version readout.
Mirrors the existing tool-card layout exactly.

#### Variant-switch warning dialog — expanded coverage

The existing on/off toggle confirmation was misleading
("connected peers will reconnect automatically") AND only fired
when `obfuscation_enabled` flipped — not when the operator
switched the recommendation profile (default ↔ aggressive) or
hand-edited any tunnel-wide field. Per the AmneziaWG spec
H1-H4, S1-S4 and I1-I5 must match server and ALL peers, so any
change to those fields invalidates every existing peer .conf.

`variantWillSwitch` computed now also detects changes to
Jc/Jmin/Jmax/S1-S4/H1-H4/I1-I5 when obfuscation stays enabled.
Dialog text rewritten to accurately explain that operators must
re-download and redistribute the fresh `.conf` (or QR) for every
peer before they will be able to reconnect. Peer identity
(private key, allowed IPs, name) is preserved; only the
`[Interface]` section changes.

#### TDZ fix in InterfaceRoleModeModal

Operators visiting `/vpn/unified/interfaces` saw a JavaScript
"Cannot access 'r' before initialization" error in the modal
script. Root cause: `formData` was `const`-declared after a
closure that read it, and `useInterfaceValidation`'s
`usedNames` computed invoked the closure during
`formData`'s own initial-value computation (via
`suggestedName.value` → `suggestAvailableInterfaceName()` →
`usedNames.value`).

Fixed with a mutable wrapper (`agentIdGetterRef.current`) that
returns `null` until `formData` is initialised, then re-points
at the real getter. Subsequent reactive recomputations scope
name suggestions per selected agent correctly.

#### WireGuardPeerEditModal converted to Headless UI Dialog

The peer-edit modal used a hand-rolled
`<div role="dialog">` wrapper instead of `@headlessui/vue`
`Dialog` + `TransitionRoot` + `TransitionChild`, which broke
the project's "Headless UI for all interactive components"
guideline and also meant no focus-trap / no ESC handler.
Refactored to the same structure as `AddSimplePeerModal` and
the other peer-add modals. Visual layout preserved verbatim.

#### SitesLatencyMiniChart fixed time-axis

The Site Health card mini latency chart used
`xAxis.type: 'category'` with array indices for x positions,
so per-series with different point counts (one agent missing
samples during a network outage) ended visually short of the
right edge of the chart, looking like "no current data".
Switched to `type: 'time'` with `[timestamp, value]` tuples.
Tooltip formatter updated to read the y-component from the
tuple.

#### IPv6 connectivity test page on the marketing site

New `/ipv6-test` route on www.privycs.com mirroring
test-ipv6.run's test battery (without the globe visualisation
or country statistics). Six tests run directly from the
browser against `api.ipify.org` / `api6.ipify.org` /
`api64.ipify.org` / `ipv6.google.com` / `ipapi.co` — no data
ever touches a Privycs server. Two side-by-side score cards
(IPv4 and IPv6, each 0/10), per-test result cards with bold
status-coloured borders (PASS = privycs primary teal, FAIL =
danger red, RUNNING = secondary blue), detail panels per
stack with ISP/ASN/location, recommendation box,
Headless UI `Disclosure` for the methodology section. On-page
theme toggle + back-to-docs link in the toolbar so the page
works as a standalone deep-link from anywhere.

Added `success` colour family (already in the app frontend) to
the web Tailwind theme tokens (originally rolled with the
generic green palette before this release standardised on the
existing `primary` for OK status).

#### Docs: AmneziaWG install instructions corrected

The Proxmox + installation guides told operators to
`curl -O https://www.privycs.com/install_amneziawg.sh` but the
file was never published there. Removed the broken quick-install
section. Manual instructions rewritten to use the modern
keyring approach (`keyserver.ubuntu.com` + `gpg --dearmor` →
`/etc/apt/keyrings/amnezia.gpg`) instead of the fragile
direct `.deb` download of `amneziawg-keyring_1.0_all.deb` which
hard-coded a version that no longer exists in the PPA pool.
LXC sub-section now has the complete container-side install
steps inline so operators do not have to cross-reference
multiple docs.

---

## v0.8.4.26 (2026-05-12)

### AmneziaWG — VPN Software install card + clone-routine completion

Two-part AmneziaWG follow-up to v0.8.4.x carry-over items.

#### VPN Software install page — AmneziaWG card

`/sites/{agent-id}/config/vpn-software` now exposes AmneziaWG
alongside WireGuard / OpenVPN / strongSwan. Same card layout as the
existing protocols — kernel-module + userspace-tools checkboxes,
live status pills (kernel module loaded, awg/awg-quick present),
install button, version readout.

- Backend `vpn_software_api.go`: new `AmneziaWGStatus` struct, added
  to `VPNSoftwareStatus`. `"amneziawg"` added to the `validSoftware`
  map for install POSTs.
- Agent `vpn_software_commands.go`: `getAmneziaWGStatus()`
  (probes `awg`, `awg-quick`, `lsmod | grep amneziawg`),
  `installAmneziaWG()` (prefers `scripts/install_amneziawg.sh` for
  DKMS + PPA setup; falls back to direct `apt-get install
  amneziawg-dkms amneziawg-tools` when the script is missing).
  Enable/disable handlers documented as per-interface
  (`awg-quick@<iface>`).
- Frontend `VpnSoftwareConfig.vue`: AmneziaWG card with the official
  AmneziaWG logo (`AmneziaWGIcon`) and brand teal accent
  (`#1ed9b7`).

#### Clone routines — full obfuscation_overrides round-trip

Three INSERT paths that copy `wireguard_peers` rows during clone /
move / interface-migrate were dropping the per-peer
`obfuscation_overrides` JSONB (Jc / Jmin / Jmax overrides for AWG
mobile-roaming use case from AWG Phase 5).

- `peer_clone_move_service.go`: `peerSourceData` struct gained
  `ObfuscationOverrides sql.NullString`; `loadSourcePeer` SELECT
  and Scan extended; the cross-agent INSERT carries it forward.
- `peer_clone_move_api.go`: matching INSERT extension.
- `interface_migration_service.go`: the bulk peer-copy
  `INSERT … SELECT` now includes `obfuscation_overrides` in both
  the column list and the SELECT list, so full-interface migrations
  preserve per-peer overrides.

Interface-level fields (`obfuscation_enabled`,
`obfuscation_config`) were already round-tripped since AWG v1; this
release closes the peer-side gap so cloned AWG peers retain their
custom junk profiles.

---

## v0.8.4.25 (2026-05-12)

### Performance + Observability — log coalescing, Suricata cpuset auto-tune, cgroup-aware metrics

On a heavily-loaded operator deployment the gateway was burning 1+
CPU core (107% in `ps`) and the Suricata IDS on a site agent was
dropping 62.8% of packets at the AF_PACKET ring buffer because
`threads: auto` resolved against the host's CPU count (16) instead
of the container's cpuset (6). This release fixes both classes and
makes them self-healing for future agents.

#### Gateway: security alert broadcast coalescing

Each Suricata alert received by the gateway used to fire a
`broadcastSecurityAlertCount()` immediately, which itself ran a
per-agent SELECT against `crowdsec_alerts` + `suricata_alerts` over
the last hour. Under steady alert load (~17/s) this meant ~22
broadcasts/s and ~132 alert-table SELECTs/s — the dominant gateway
CPU sink.

A new `StartAlertCountBroadcastWorker` goroutine drains an
`atomic.Bool` dirty-flag at 1 Hz. Callers (`broadcastSecurityAlertCount`)
now just `Store(true)` and return — nanoseconds vs. a database
round-trip. Worst-case frontend badge latency: 1 second. No feature
loss.

Effect under load: gateway CPU 107% → 23.6% (-78%).

#### Logger: new TRACE level (-1) below DEBUG

Several hot debug paths (Suricata alert ingest, GetAlerts query
parameters, peer traffic counter stores) emitted ~518 log lines/s
even at DEBUG level. Adding a TRACE level (`LogLevel = -1`) below
DEBUG lets those paths stay in the source but skip the
`fmt.Sprintf` + write at the standard log level.

Files: `pkg/logger/logger.go`, `pkg/logger/structured.go`.
Migrated hot-paths: Suricata repository GetAlerts trace lines,
Suricata WebSocket event handlers, peer traffic metric stores,
`broadcastSecurityAlertCount` final emit.

Effect: gateway log volume 518/s → 59/s (-89%).

#### Log rotation: Suricata defaults include `stats.log` + correct postrotate

Default `LogPaths` in `cmd/gateway/log_rotation_types.go` now
includes `/var/log/suricata/stats.log`. Postrotate command switched
from `systemctl reload suricata` (which maps to SIGUSR2 — rules
reload, NOT log reopen) to `suricatasc -c reopen-log-files` with
fallback to the systemd reload for older Suricata versions.

The frontend default in `LogRotationConfig.vue` mirrors the same
values so new agents get the corrected config out of the box.
Existing agent rows are bumped via a one-shot SQL on deploy.

Without this, `stats.log` on a long-lived Suricata install grows
unbounded (multi-GB) since `logrotate` was never told to touch it.

#### Suricata auto-tuning subsystem

New WebSocket-driven subsystem that auto-detects each container's
effective core count via `cgroup.cpuset.cpus.effective` and rewrites
`/etc/suricata/suricata.yaml` so worker count matches the cpuset.
Same architecture as the log-rotation sync — `agent_config_modules`
table, `module_name = 'suricata_tuning'`, push-on-connect via
WebSocket, idempotent apply with backup + `suricata -T` validation
+ audit log.

Files (new):
- `cmd/gateway/suricata_tuning_types.go` — DTO + defaults + validation
- `cmd/gateway/suricata_tuning_repository.go` — DB layer
- `cmd/gateway/suricata_tuning_websocket_handler.go` — push + ack
- `cmd/agent/suricata_tuning_manager.go` — capability + apply flow
- `cmd/agent/suricata_yaml_editor.go` — scoped line-edits of af-packet
- `cmd/agent/websocket_agent_suricata_tuning.go` — message handler

Files (wiring):
- `message_protocol.go` — new `suricata_tuning_config_sync` / `_ack`
- `websocket_message_router.go` — ack dispatch
- `websocket_auth_handler.go` — push-on-connect (both first-connect
  and re-enrollment paths)
- `websocket_agent_connection.go` — agent switch case

Tuning defaults:
- `threads`: detected effective cores
- `ring-size`: 8192
- `block-size`: 131072
- `cluster-type`: `cluster_flow` (cluster_cpu / cluster_ebpf are
  rejected at validation — they break TCP reassembly)

Safety: backup of suricata.yaml before each apply, rotated max 5
deep. `suricata -T` config-test must pass before
`systemctl restart suricata`. Idempotent — if YAML already matches
desired, no-op + no audit entry.

Capability-gated: only fires when `/etc/suricata/suricata.yaml`
exists AND `suricata.service` systemd unit exists AND env var
`PRIVYCS_DISABLE_SURICATA_AUTOTUNE != 1`.

Effect on a representative site agent: kernel_drops 62.8% → 0%
(full detection coverage restored), Suricata CPU 302% → 9.5% via
even distribution across 6 workers on 6 cores instead of 5 of 16
thrashing.

#### Cgroup-aware system metrics (CPU + core count)

The dashboard CPU widget previously read `cpu.PercentWithContext`
(gopsutil → `/proc/stat`) which inside an LXC reflects the HOST's
CPU, not the container's. Two containers on the same physical node
reported Hundertstel-identical CPU values — proving they were both
reading the host counter.

New file `cmd/agent/system_metrics_cgroup.go`:
- `CgroupCPUPercentDelta()` — reads `cpu.stat` `usage_usec` and
  computes delta against last reading, normalized to effective core
  count
- `CgroupEffectiveCores()` — reads `cpuset.cpus.effective`
- `CgroupCPUPressure()` / `CgroupMemory()` — implemented but
  unused (semantic shift would require gateway schema update)

`system_metrics_collector.go` now prefers the cgroup path with a
gopsutil fallback for bare-metal hosts. `cpu_cores` derives from
cpuset, no more `/proc/cpuinfo` "physical id" parsing that
collapsed to 1 inside an LXC.

Memory and load-average left unchanged (cgroup `memory.current`
counts page cache → 92-97% reading misleadingly; PSI for load
would change the field's semantic from queue-depth to
stall-percentage — both deferred to a schema-aware follow-up).

Effect: each agent now reports its own container-scoped CPU usage
and accurate core count.

#### Frontend: SitesLatencyMiniChart time-axis fix

The Site Health card mini latency chart used `xAxis.type: 'category'`
with array indices for x positions and per-series `data: [values]`.
Series with different point counts (e.g. one agent missing samples
during a network outage) ended visually short of the right edge of
the chart, looking like "no current data".

Switched to `xAxis.type: 'time'` with `[timestamp, value]` tuples
per point. Each point now renders at its true wall-clock x position;
real gaps in the data show as line breaks, not as compressed-index
shifts. Tooltip formatter updated to read the y-component from the
tuple.

---

## v0.8.4.23 (2026-05-12)

### Hotfix: `/api/v1/vpn/connections` 500 — missing Scan dest in ListConnections

v0.8.4.22 added `obfuscation_enabled` to the connections SELECT but
forgot to wire it through `ListConnections.rows.Scan(...)` — pq
returned `sql: expected 26 destination arguments in Scan, not 25`,
the handler emitted HTTP 500 "failed to list connections", and the
Unified Connections view + sidebar count both broke.

The sibling `GetConnection` and `GetInterfaceConnections` Scan calls
were already updated in v0.8.4.22; only the paginated list path was
missed.

Fix: `unified_vpn_repository.go::ListConnections` Scan now binds
`&conn.ObfuscationEnabled` as the 26th destination.

---

## v0.8.4.22 (2026-05-12)

### AmneziaWG logo on connection/peer/shield surfaces

Per-row WireGuard logo now swaps to the AmneziaWG variant on three
operator-facing views when the parent interface is AmneziaWG. Before
this release, operators saw the plain WireGuard logo on AWG-shielded
clients in every overview list, making it impossible to tell at a
glance which connections used DPI bypass.

#### Backend additions

  * `UnifiedVPNConnection` struct gained `ObfuscationEnabled bool`.
    `unified_vpn_connections` DB view joins
    `wireguard_interfaces.obfuscation_enabled` for WireGuard rows;
    OpenVPN/IPSec rows hardcode false (no AmneziaWG analog).
    Repository SELECT + scan + 3 callsites updated.
  * `ShieldConnection` struct + `shieldConnectionDB` gained
    `ObfuscationEnabled bool`. All three UNION branches of the active-
    shields SQL (`shield_api.go`) emit the column: WireGuard branch
    via `COALESCE(wi.obfuscation_enabled, false)`, OpenVPN + IPSec
    hardcode `false`. Scan + `toShieldConnection()` updated.

#### Frontend

  * `UnifiedConnectionsView.vue` (table) — per-connection WG logo SVG
    swaps to `AmneziaWGIcon` when `conn.obfuscation_enabled` is true.
    The static protocol-filter dropdown stays vanilla-WG (it's a
    generic protocol label, not a per-row instance).
  * `ActiveShields.vue` (table AND card view) — both per-shield WG
    logo blocks swap to `AmneziaWGIcon` for AWG-obfuscated parents.
    `AmneziaWGIcon` import added.
  * `PeersView.vue` — no change needed; that view uses `PeerAvatar`
    (device-type icon) rather than a per-protocol logo.

---

## v0.8.4.21 (2026-05-12)

### AmneziaWG variant-switch full sweep — monitoring + lifecycle paths

Comprehensive audit of every `wg show`, `wg-quick`, and `/etc/wireguard/`
callsite in the codebase, adding AmneziaWG fallbacks where AWG
interfaces were silently invisible. Live-verified `wg show interfaces`
returns nothing for AWG interfaces (separate netlink family), so every
monitoring path that only called wg was blind to AWG peers — no
traffic stats, no handshake detection, no connected-flag updates, no
disconnect alerts.

Documented in `awg_variant_audit.md` (committed alongside).

#### Critical — Monitoring/Metrics blind to AWG

  * `cmd/agent/infrastructure/wireguard/monitor_metrics.go::getActiveInterfaces`
    now queries both `wg show interfaces` AND `awg show interfaces`,
    unions results (dedupe via seen-map). Namespace iteration tries
    both binaries too — namespace peers typically vanilla, but
    the awg fallback covers customised deployments.
  * `cmd/agent/infrastructure/wireguard/monitor_metrics.go::getInterfaceStats`
    tries `wg show <name> dump` first, falls back to `awg show <name>
    dump` on "Operation not supported" error. Dump output format is
    identical, parser unchanged.
  * `cmd/agent/vpn_metrics_collector.go::collectInterfaceMetrics` runs
    both `wg show all` and `awg show all`, concatenates outputs. AWG
    binary missing is tolerated (no error log spam on non-AWG hosts).
  * `cmd/agent/vpn_metrics_collector.go::collectNamespaceInterfaceMetrics`
    falls back to `awg show all` per-namespace.
  * `cmd/agent/infrastructure/vpn/gateway_discovery.go::getRoutingSubnets`
    wg → awg fallback.
  * `cmd/agent/infrastructure/wireguard/monitor_utils.go::isInterfaceActive`
    tries both binaries.

#### High — Peer-lifecycle conf-path fallbacks

  * `cmd/agent/websocket_agent_overlay_delete.go` — conf-path
    fallback to /etc/amnezia/amneziawg/ when vanilla missing; removeConfig
    rm -f both paths.
  * `cmd/agent/websocket_agent_overlay_rename.go` — detects which
    directory the source conf lives in, renames within that same dir.
  * `cmd/agent/overlay_health_recovery.go` — conf-path fallback for
    DNS re-resolve.
  * `cmd/agent/shield_metrics_collector.go::collectShieldMetrics`
    conf-path fallback for role-marker lookup.
  * `cmd/agent/websocket_agent_autostart.go` — overlay peer autostart
    conf-path fallback.
  * `cmd/agent/mtu_discovery.go` — probe both conf paths, pick matching
    quick binary; on `wg-quick up` failure retry with `awg-quick up`.

#### Medium — Gateway-side cleanup paths

  * `cmd/gateway/interfaces_handlers_crud.go` (delete-interface
    cleanup) — per-peer cleanup rm -f both paths; main-iface cleanup
    adds /etc/amnezia/amneziawg/ to configPaths, picks quick binary
    based on conf dir, best-effort fallback to other binary on `down`
    failure.
  * `cmd/gateway/exit_recovery_worker.go` — vanilla-first conf-path
    probe with AWG fallback; matching `quickBin` for up/down inside
    namespace.

#### Low / Documentation

  * `internal/vpn-service/infrastructure/system/interface_manager.go`
    — confirmed dead code (no external callers), added TODO(awg)
    doc-comment instead of code change.
  * `cmd/agent/websocket_agent_overlay.go::syncWireGuardConfig` —
    confirmed only used by commercial-provider endpoint switch
    (Mullvad/Surfshark etc., always vanilla). Added rationale comment.
  * `cmd/agent/overlay_dns_resolution.go` — confirmed per-peer
    namespace context, vanilla correct. Added rationale comment.

#### Verification

After restart, `peer_traffic_metrics` table now receives rows for
AWG peers — verified live with an AWG-server-connected client:
`is_connected=true`, non-zero rx_bytes/tx_bytes, and handshake age
flowing through. Before the fix the same peer had zero rows because
the metrics-collector never saw the AWG interface.

---

## v0.8.4.20 (2026-05-12)

### AmneziaWG peer.add variant fix + /interfaces AWG fields

Two bugs surfaced during smoke testing of a new peer on an AWG
interface (`awgShield1`): the peer was persisted to the DB but never
appeared in the running interface's `.conf` or in `awg show`. Root
cause split across two layers:

#### `peer.add` agent handler hardcoded the WireGuard path

`websocket_agent_peer_add.go` always read/wrote
`/etc/wireguard/<iface>.conf` and called `wg-quick strip` +
`wg syncconf` — regardless of whether the parent interface ran
awg-quick. For AWG interfaces the conf lives at
`/etc/amnezia/amneziawg/<iface>.conf` and reconfig requires
`awg-quick strip` + `awg syncconf`. The result: peer.add silently
succeeded (no file to write, no syncconf error to surface), and the
running awg interface never saw the new peer.

  * `AddPeerPayload` struct gained `ObfuscationEnabled bool` so the
    agent picks the right variant.
  * New `syncVariantConfig(variant, name)` helper dispatches to
    `wg-quick strip + wg syncconf` (WG) or `awg-quick strip + awg
    syncconf` (AWG); legacy `syncWireGuardConfig` is preserved as a
    thin shim for callers that don't carry a variant.
  * Conf path now resolved via `InterfaceVariant.ConfigPath(name)`.

#### Gateway peer.add senders did not propagate the variant

Four call sites send `peer.add` to the agent (interfaces_peers_api,
connect_enrollment v1+v2, peer_clone_move_*). All four now query
`wireguard_interfaces.obfuscation_enabled` for the parent and include
`obfuscation_enabled` in the command args. The websocket-payload
struct `AddPeerWebSocketPayload` gained the field; older agents that
predate this release ignore it and keep the historical /etc/wireguard
behaviour.

#### `/api/v1/interfaces` list response now carries AWG fields

`InterfaceResponse` struct + the list query gained `obfuscation_enabled`
and `obfuscation_config` columns. Peer-create modals
(`AddSimplePeerModal`, `AddExtendedPeerModal`,
`AddFromTemplatePeerModal`) consult these to decide whether to render
the per-peer Jc/Jmin/Jmax override section — without them every parent
looked vanilla-WG and the override UI never appeared, even on awg
interfaces.

---

## v0.8.4.19 (2026-05-11)

### Connect-surface AmneziaWG completion (`/my-configs` list)

Final close-out item for the connect-surface AWG mapping. The
`/api/v1/connect/my-configs/{id}` download endpoint was already
AmneziaWG-aware via the v0.8.4.18 fix (it delegates to
`handleGetPeerClientConfig`). The LIST endpoint (`GET /my-configs`)
gained a per-entry `obfuscation_enabled` flag so a self-service user
view can swap the WireGuard badge for an AmneziaWG one in the list,
matching the admin-side `UnifiedInterfacesView` pattern.

  * `MyConfigEntry` struct gained `ObfuscationEnabled bool` (JSON
    field `obfuscation_enabled`).
  * WireGuard query SELECT joins `wi.obfuscation_enabled` via the
    same `wireguard_peers JOIN wireguard_interfaces` path already in
    the function.
  * Scan extended; OpenVPN and IPSec rows leave the field as Go's
    zero value (false) — neither protocol has an AmneziaWG analog.

This closes the audit of the connect surface: all endpoints (enroll
v1, enroll v2, enroll/qr, config/{protocol}, my-configs list,
my-configs/{id} download) now return AWG-correct data when the
parent interface runs awg-quick.

---

## v0.8.4.18 (2026-05-11)

### AmneziaWG peer/connection-side completion

Closes the peer-side gap that v0.8.4.15-17 left open: the .conf the
user downloads from the admin UI (and the QR code that embeds it) AND
the mobile self-enrollment endpoint now BOTH carry the full AmneziaWG
Jc/Jmin/Jmax/S1-4/H1-4 lines when the parent interface runs awg-quick.
Before this release the toggle persisted in DB and the server-side
generator rendered the AWG block at agent-side bring-up — but the
client-side .conf went out as plain WireGuard, so a peer scanning the
QR on a stock AmneziaWG mobile app would connect without DPI bypass.

#### Peer config download (`/api/v1/peers/{id}/client-config`)

  * SELECT extended with `p.obfuscation_overrides`, `i.obfuscation_enabled`,
    `i.obfuscation_config`. Merges per-peer override (Jc/Jmin/Jmax only,
    H/S/I stay tunnel-wide per AWG spec) on top of interface defaults.
  * New response field `obfuscation_config_lines` — pre-rendered
    `Jc = 7\nJmin = 16\n...` block ready for the frontend to splice
    into the [Interface] section verbatim.
  * Frontend `ClientConfigDownloadModal.vue` appends the block to the
    generated .conf when `obfuscation_enabled=true` on the response.
  * Frontend ID-card next to the QR-code section shows an "AmneziaWG"
    badge when the parent is obfuscated, plus an inline hint that
    only AmneziaWG-compatible apps can read the config.

#### QR-code generation tuned for AWG

AWG configs roughly double the .conf size (~250 → ~600 chars) from
the extra Jc/Jmin/Jmax/S/H lines. The QR generator now:

  * Bumps error-correction-level L → M when payload >400 chars or
    when `obfuscation_enabled=true`. Higher error correction tolerates
    minor camera mis-reads at the higher module density.
  * Bumps render width 220px → 280px so each module has enough
    physical area to be readable from typical phone scan distances.
  * Visible canvas container grows from h-64 to h-80 when the parent
    is obfuscated.

#### Per-peer override gating (API + UI)

Frontend already gated the override section behind the parent's
`obfuscation_enabled` via `v-if`. This release adds the API-level
matching guard:

  * `POST .../peers` rejects 400 if request carries
    `obfuscation_overrides` AND parent interface has
    `obfuscation_enabled=false`.
  * `PUT/PATCH /api/v1/peers/{id}` enforces the same. Clearing
    (null / empty object) is always allowed because it's a no-op for
    vanilla-WG peers and cleans up legacy rows that pre-date the gate.

#### Connect-enrollment paths now AWG-aware

The mobile self-enrollment endpoints emit the AWG block alongside the
peer config:

  * `cmd/gateway/connect_enrollment_v2_api.go` — both `HandleConnectEnrollV2`
    and `getConnectWireGuardConfig` call a new helper
    `resolveAWGObfuscationLines(ctx, interfaceID, peerID)` that fetches
    interface defaults + peer override and returns merged rendered
    lines. Safe on any error (returns "" so the .conf stays valid
    vanilla WG).
  * `cmd/gateway/connect_enrollment_api.go` (v1) wires the same helper.
  * `ConnectInterfaceConfig` struct gained `Obfuscation` field (JSON
    `omitempty`) so older clients ignore it transparently.

#### Peer edit modal + extended/template create modals

  * `AddExtendedPeerModal.vue` + `AddFromTemplatePeerModal.vue` gained
    the `PeerObfuscationOverrideSection` component — same gating
    pattern as `AddSimplePeerModal.vue`. Rendering is `v-if`-gated by
    the selected parent interface's `obfuscation_enabled` flag, so
    vanilla-WG interfaces don't expose the option.
  * `WireGuardPeerEditModal.vue` (already had the section) verified to
    pre-fill `formData.obfuscation_overrides` from the peer's DB value
    via `props.peer.obfuscation_overrides` and to send the value in
    the PUT body.
  * `cmd/gateway/peers_api.go::HandleGetPeer` extended to return
    `p.obfuscation_overrides` so the edit modal pre-fills correctly.

---

## v0.8.4.17 (2026-05-11)

### Agent-side local-subnet reservation (audit M-5 close-out)

Closes the last open item from the interface-dialog sanity-check audit:
the gateway can now reject a VPN-interface create whose tunnel subnet
would collide with a PHYSICAL interface on the AGENT host (not just on
the gateway host).

Before this release, `validateSubnetNotLocal` only checked the gateway
process's own interfaces. When an agent ran on a different machine and
the operator picked an overlapping subnet, the create API returned 200,
the row landed in the DB, and the agent then failed at `wg-quick up` /
`openvpn` / `swanctl` bring-up with a confusing "address already in
use" — the same "API said OK, runtime broken" pattern this release
cycle has been chasing.

  * **Agent enumerates non-VPN local subnets at registration.** New
    `cmd/agent/local_subnets.go::EnumerateLocalSubnets()` returns the
    network-form CIDRs of physical / VLAN / bridge interfaces. Filters
    out interfaces named after the VPN protocols we manage (wg*, awg*,
    tun*, tap*, xfrm*, ipsec*, veth*, ns-*) and common container/
    orchestrator bridges (docker*, br-*, cni*, flannel*, calico*) —
    those should NOT block legitimate VPN-subnet reuse.
  * **Auth payload carries `local_subnets`.** Added to the authenticate
    Data map in `websocket_agent_connection.go`. Older agents that
    pre-date this field send no value; gateway stores an empty array
    and falls back to gateway-only checks for those.
  * **Gateway persists to `agent_configurations.local_subnets JSONB`.**
    DB migration runs `ALTER TABLE agent_configurations ADD COLUMN
    local_subnets JSONB NOT NULL DEFAULT '[]'::jsonb`. The auth
    handler UPSERTs the value alongside `awg_capable` on every
    reconnect — operator-side network changes propagate without
    needing a re-enrollment.
  * **New `validateSubnetNotLocalForAgent(ctx, agentID, subnet)`.** Wraps
    the existing gateway-local check and adds a per-agent subnet
    lookup. All ten callsites across WG/OpenVPN/IPSec create + update
    handlers now use the new variant. Best-effort on DB lookup
    failures — a transient query error never blocks a valid create.

---

## v0.8.4.16 (2026-05-11)

### Interface dialog sanity-check sweep + GitHub Actions hardening

Closes the audit findings from the interface create/edit dialog review:
4 Critical backend gaps, 5 High client-side gaps, 6 Medium UX
inconsistencies, 3 Low polish items. Also fixes the release workflow
to survive force-pushes of the same tag.

#### Critical backend gap-fills

  * **WG `HandleCreateInterface` now calls `validatePortAvailable`.** Previous code
    accepted a listen_port already bound by an OpenVPN or IPSec
    interface on the same agent; the second interface failed at agent-
    side bind() and left an orphan DB row.
  * **WG `HandleUpdateInterface` now validates listen_port on change
    AND re-runs `ValidateRoleModeCombination`** with `hasEndpoints`
    loaded from `wireguard_peers`. A previously-valid interface could
    be edited into an invalid role/mode combo because the update path
    skipped the validator entirely.
  * **OpenVPN `HandleCreateOpenVPNInterface`** now mirrors the update
    handler's full validation block: `validateSubnetAvailable` for
    both v4 and v6 server_network, `validateSubnetNotLocal` for both,
    `validatePortAvailable` for listen_port AND management_port.
  * **IPSec `HandleCreateIPSecInterface` now validates IPv6 VIP-pool
    overlap.** `CreateIPSecInterfaceRequest` gained `virtual_ip_pool_ipv6`
    and overlay-link fields (`overlay_provider_interface_id`,
    `overlay_provider_vpn_type`, `overlay_routing_policy`) to enable
    parity with the WG/OpenVPN create payloads.

#### `overlay_clients` requires a provider link

All three protocol create handlers (and WG update) now reject
`interface_role=overlay_clients` with `overlay_provider_interface_id=null`
at the API boundary. Previously the interface was silently created
without an upstream link, and operators had to discover the missing
routing themselves.

#### Frontend cross-protocol awareness

  * `UnifiedAddInterfaceModal` and `UnifiedInterfacesView` build a
    merged `allInterfaces` list (WG + OpenVPN + IPSec) and pass it as
    `existing-interfaces` to every sub-modal. Sub-modals can now warn
    on a port or CIDR collision against any protocol on the same
    agent, instead of only same-protocol.
  * `OpenVPNEditModal` + `IPSecEditModal` accept `existing-interfaces`
    and run client-side port + CIDR conflict checks with self-exclude.
    Backend 400/409 errors are surfaced inline next to the offending
    field, not as a generic toast.
  * `useInterfaceValidation` gained an exported `cidrOverlap()` helper
    (parses IPv4 + IPv6, masks both sides to network address, returns
    true if any address is in both). Replaces the previous naive IP-
    literal equality check that missed e.g. `10.0.0.1/24` vs
    `10.0.0.254/24` (same subnet, different host bits).
  * `usedNames` in the same composable is now filtered by `agent_id`
    — Linux netdev names are per-host, so the same interface name on a
    different agent is a valid (not a conflict) state.
  * OpenVPN wizard / expert / `AddOpenVPNInterface` port-collision
    checks now filter `agent_id` before comparing `listen_port`.
    Previously a port bound by an OpenVPN interface on a DIFFERENT
    agent showed up as a false-positive conflict.
  * WG wizard adds MTU validation parity with Expert mode.
  * `UnifiedAddInterfaceModal` resets sub-modal selection on protocol
    switch to avoid stale state leaking across dialogs.
  * `IPSecSetupWizardModal` defaults `remote_ts='dynamic'` for
    roadwarrior interfaces (was `0.0.0.0/0`, which `validateIPSecSanity`
    rejects as a catch-all-trap pattern that drops all matching
    traffic).

#### GitHub Actions release workflow

  * `Prepare SemVer-compatible temporary tag` step now uses `git tag -f`
    so a re-run after a force-push of the original release tag does
    not fail on "tag already exists".
  * `Cleanup temporary tag` step now also deletes the temp tag from
    the remote (`git push --delete origin`). GoReleaser pushes the
    release-associated tag to GitHub; without remote cleanup the temp
    tag lingered, causing the next run of the same version to fail at
    the prepare step. Also cleaned up two stale temp tags
    (`v0.8.4+9`, `v0.8.4+15`) that pointed at pre-force-push SHAs.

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
    endpoints). Replaced with direct ListenPort / Mode invariants and
    a clear comment on why the per-request endpoint count belongs to
    the API handler, not the renderer.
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
  * **App-level liveness threshold relaxed 45s → 180s.** The 45s window
    raced with idle-gateway phases on any agent that doesn't get a
    constant config-sync stream.
  * **Inbound dispatch decoupled from WS reads.** New `inboundQueue`
    (256-slot buffered channel) + `inboundDispatchWorker` goroutine
    fan-out: the read loop now only does `ReadJSON` and a non-blocking
    channel send; heavy synchronous handlers (system_config,
    routing_sync, overlay_config_update) no longer pin the socket and
    let pong/data frames pile up in the OS recv buffer (observed ~68KB
    Recv-Q before the fix; commands dropped silently until the next
    reconnect).
  * **Worker dispatches via goroutine.** The single sequential worker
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
    `getInterfaceProtocolName(iface)` helper. The old table-view AWG
    text badge next to the interface name was removed (redundant with
    the logo swap).
  * **IPSec card-view icon** restored to the StrongSwan SVG (was
    falling back to a generic KeyIcon).

#### Edit modal pre-fill + submit

  * `interfaces_unified_get_api.HandleGetInterfaceByID` returns the
    full edit-mode field set (listen_port, address, dns, mtu, fw_mark,
    autostart, pre/post hooks, obfuscation_enabled, obfuscation_config,
    interface_mode).
  * `InterfaceRoleModeModal`'s `watch(props.open)` reset path now keeps
    the `obfuscation` field — previously the initial `ref()` default
    included it but the open-time reset object did not, dropping AWG
    pre-fill on every edit interaction.
  * `UnifiedInterfacesView.handleWireGuardEditSubmit` now includes
    `obfuscation_enabled` and `obfuscation_config` in the PUT payload;
    omitting them collapsed AWG to off on every save and tripped the
    json-syntax UPDATE abort described above.
  * `ObfuscationSection` toggle thumb uses `bg-white` instead of
    `bg-surface` so the indicator stays visible against the active
    background in dark mode.

#### Frontend error surfacing

  * `handleInterfaceCreated`, `handleWireGuardEditSubmit`, `handleStart`,
    `handleStop`, `handleRestart`, and `toggleAutostart` in
    `UnifiedInterfacesView` now display the backend error message in a
    toast instead of just logging it; the previous silent-swallow
    pattern hid 500-class responses (including the role+mode
    validation that wedged the AWG creation flow) behind a no-op modal
    close.

---

## v0.8.4.9 (2026-05-11)

### Fix: `/api/v1/agents` now exposes `awg_capable`

Follow-up regression from v0.8.4.8. The capability-gating UI shipped
in v0.8.4.8 reads `agent.awg_capable` from the agents list to disable
the AmneziaWG toggle on hosts without the kernel module. The flag was
already in the database (agent collects it via lsmod + which awg,
gateway persists it in `agent_configurations.awg_capable`), but the
`GET /api/v1/agents` endpoint never propagated it into the JSON
response. Frontend read undefined, strict `=== true` returned false,
toggle greyed out for every host — including hosts that actually had
AWG installed.

Fix: `GetConnectedAgents` now selects `awg_capable` alongside the
DNS columns and emits it in the response. Verified live against
production: capable hosts return true, non-capable hosts return false.

File: `cmd/gateway/agent_manager.go`.

---

## v0.8.4.8 (2026-05-11)

### AmneziaWG closeout: capability gating UI, variant-switch warning, insert-path persistence, DKMS CI

Closes the four v0.8.4.x carry-over items from the AmneziaWG integration:

  1. **Capability-Gating UI** — wizard + expert modal grey out the
     obfuscation toggle when the selected agent's `awg_capable=false`.
     New `agentDetails` prop carries full agent objects from the parent;
     `selectedAgentAWGCapable` looks up `awg_capable` for the selected ID.
  2. **Variant-switch warning modal** — flipping `obfuscation_enabled`
     on an existing interface now opens a Headless UI confirmation dialog
     before submit: "Restart interface to switch obfuscation mode?
     wg-quick@ ↔ awg-quick@ swap briefly disconnects connected peers."
  3. **Insert-path persistence** — 5 sibling INSERT paths
     (`overlay_interface_import_api`, `websocket_wireguard_sync`,
     `interface_migration_service`, `websocket_shield_handler`,
     `internal/overlay-service/.../import_overlay_interface`) now include
     `obfuscation_enabled` / `obfuscation_config` columns. The
     round-trip sync path deliberately preserves existing AWG state in
     the ON CONFLICT branch (agent payload has no AWG info); migration
     copies source AWG config to target.
  4. **DKMS CI resilience** — two new Makefile targets:
     `make test-awg-install` (bash -n + shellcheck + URL probes,
     informational), `make test-awg-install-container` (full userspace
     test in ephemeral Debian 12 Docker container).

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
the Linux installation guide (Step 3b) and the Proxmox deployment
guide (Step 2b). Covers Debian/Ubuntu (+ Proxmox VE 9 / Trixie) via
`ppa:amnezia/ppa` with modern apt-keyring, Fedora/RHEL via COPR
`amneziavpn/amneziawg`. Includes LXC-in-container guidance (kernel
module on host, userspace tools in container), agent capability
detection flow, and post-kernel-upgrade DKMS rebuild procedure.

The `install_amneziawg.sh` installer script is now publicly served
at `https://www.privycs.com/install_amneziawg.sh` (no auth required).

Files: `web/public/docs/installation.md`,
`web/public/docs/proxmox-guide.md`.

---

## v0.8.4.5 (2026-05-11)

### AmneziaWG peers fully integrated into agent statistics + monitoring

Closes a latent functional gap: wg and awg userspace tools each use a
distinct kernel netlink family and are mutually blind. The agent
previously called only `wg show` for every state query, so any AWG
interface would have produced empty cache rows, missing peer counts,
zero transfer bytes, and no kernel-handshake events. This release
closes that gap before any production AWG-interface is enabled.

Adds `wgShowInterface` helper (tries wg, falls back to awg) used by 9
per-interface query sites. `updateWireGuardCache` now runs both
`wg show all dump` AND `awg show all dump` and merges them. Parser
distinguishes interface headers (5 cols WG, 22 cols AWG) from peer
rows (9 cols) by exact column count. Kernel-monitor regex patterns
updated from `wireguard: ...` to `(?:wireguard|amneziawg): ...` so
all 14 event types are recognised for both modules. 5 stats/health
collector sites plus 5 infrastructure subpackage call sites updated
to merge both tools' output.

Additive change: WG-only environments behave identically (missing
awg binary returns empty output, concatenated as nothing). AWG-aware
behavior activates only when an AWG interface exists.

Files: `cmd/agent/wg_show_helper.go` (new),
`cmd/agent/wireguard_cache_manager.go`,
`cmd/agent/wireguard_kernel_monitor.go`,
`cmd/agent/overlay_state.go`,
`cmd/agent/overlay_dns_resolution.go`,
`cmd/agent/overlay_endpoint_routes.go`,
`cmd/agent/mtu_discovery.go`,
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

Reverts v0.8.4.3 after measured production regression: desktop client
download 444→431 Mbit/s (-3%), upload 440→387 Mbit/s (-12%), mobile
10-20% lower. Root cause: fq_codel's per-flow fair scheduling
fair-shares bandwidth between ACK return-path and bulk data-path,
throttling the data flow on asymmetric workloads. Default `noqueue`
on veth pairs is the better choice for nested-tunnel topology in
normal operation.

Reverts to `noqueue` everywhere, matching v0.8.4.2 behavior. Live
qdisc state was reset on existing veths via `tc qdisc del dev <iface>
root` before the binary swap, so the regression was undone without
waiting for an agent restart. v0.8.4.3 tag remains on GitHub for
history.

Files: `cmd/agent/qdisc_tuning.go` (removed),
`cmd/agent/websocket_agent_overlay_namespace.go` (reverted),
`cmd/agent/websocket_agent_domain_routing.go` (reverted).

---

## v0.8.4.2 (2026-05-11)

### Restore shielded-client throughput: O(1) domain-routing via ipset+fwmark

Single-stream throughput through shielded overlay clients had regressed
from historical 600+ Mbit/s peak down to ~25-30 Mbit/s. Root cause: the
domain-routing implementation accumulated thousands of destination-based
ip rules at priority 750 (one per resolved CDN/streaming IP). Linux's
`fib_rules_lookup()` walks that list linearly on every forwarded packet,
costing ~300 µs CPU per routing decision at 5000+ rules and capping
single-stream traffic at ~30 Mbit/s per CPU core.

Domain routing now uses a two-piece O(1) mechanism instead: one
mangle PREROUTING MARK rule per group matches the per-group `dr-N`
ipset and sets a fwmark in the form `0x80000000 | groupID`; one
fwmark-matching ip rule per group at priority 750 looks up the
`domain_route_N` routing table. Bit 31 is reserved as the
domain-routing marker so per-peer source marks (which live in bits
0-21) survive the OR-combine in mangle PREROUTING.

CIDR rules (~50 well-known CDN ranges) remain as destination-based ip
rules since they are few and never grow. The dnsmasq ipset population
path is unchanged. XFRM/IPSec compatibility is preserved because
mangle PREROUTING fires before the FIB routing decision and the
existing `set_mark_in` in swanctl.conf forces a fresh FIB lookup
post-decap.

`cleanupLegacyPerIPDomainRoutingRules` runs at the end of every domain
routing sync to remove pre-existing per-IP /32 rules atomically AFTER
the new fwmark infrastructure is installed (no routing gap during
migration). Existing tunnels stay up across the agent restart; no
client reconnect required.

Measured: ip rules priority 750 5644→57, total 6024→437, Vienna exit
single-stream 26→375 Mbit/s, Stockholm 29→434 Mbit/s, 4-parallel
aggregate 48→449 Mbit/s.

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

Each WG interface now carries an `obfuscation_enabled` boolean plus an
`obfuscation_config` JSONB blob with Jc/Jmin/Jmax junk packets, S1-S4
padding, H1-H4 dynamic magic headers, optional I1-I5 mimicry packets.
When the toggle is off the agent runs vanilla `wg-quick@` exactly as
before — pre-AWG behaviour is byte-identical. When on, the agent runs
`awg-quick@` against the amneziawg kernel module and writes the conf
to `/etc/amnezia/amneziawg/`.

Per AmneziaWG specification only Jc/Jmin/Jmax may differ between
server and individual peers — useful for mobile-roaming scenarios.
Peers carry an optional `obfuscation_overrides` JSONB; the gateway
rejects any non-Jc/Jmin/Jmax field at decode time so a hand-crafted
curl cannot silently corrupt tunnel-wide config.

Ships migration 134, distro-aware host installer with LXC-detection,
gateway CRUD/WebSocket plumbing, agent variant-aware apply, reusable
Vue components for interface and peer forms with theme-aware styling
and Headless UI. Status banner in the peer config download modal
warns when the config is obfuscated and links to the AmneziaWG iOS
and Android apps. Capability detection at every agent reconnect so an
operator who runs `scripts/install_amneziawg.sh` on a live host sees
the UI toggle enable within one minute.

Backward-compatible. Pre-existing interfaces remain on vanilla
WireGuard. Toggling obfuscation off resets the interface cleanly.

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

Per-agent toggle that translates into iptables rules in a new
`FORWARD` sub-chain `PRIVYCS_DNS_ENFORCE`. Closes the recurring
operator complaint where AdGuard / blocklists "don't filter ads"
on certain devices — root cause is the device using DoH (Chrome
Secure DNS, Firefox TRR, Brave, etc.) or DoT (Android Private
DNS, iOS Private Relay, system-level DoH profiles) to bypass the
gateway-pushed resolver entirely.

Three modes:
- `off` — current behaviour, no enforcement.
- `block_bypass` — DROP forwarded TCP/UDP 853 (DoT) and DROP
  forwarded TCP/UDP 443 to a curated ipset of well-known public
  DoH resolver IPs (Cloudflare, Google, Quad9, OpenDNS, AdGuard
  public, AliDNS, NextDNS, ControlD, CleanBrowsing, Comodo,
  Verisign — ~22 v4 + ~10 v6 entries).
- `force_via_redirect` — currently same as `block_bypass`; the
  broader DNAT path is deferred to a follow-up to avoid conflict
  with existing per-pool DNAT rules during rollout.

Chain is rebuilt atomically on every `system_config` receipt
from the gateway, so a UI change takes effect within one
WebSocket round-trip after Apply.

Files:
- `migrations/133_agent_dns_enforcement_mode.sql`
- `cmd/agent/dns_enforcement.go`
- `cmd/agent/websocket_agent_handlers.go`
- `cmd/gateway/agent_dns_enforcement_api.go`
- `cmd/gateway/agent_config_routes.go`
- `cmd/gateway/websocket_auth_handler.go`
- `frontend/src/views/servers/config/DnsConfig.vue`

API:
- `GET  /api/v1/agent/{agent_id}/dns-enforcement`
- `PUT  /api/v1/agent/{agent_id}/dns-enforcement`

UI: `Server > <site> > Configuration > DNS > DNS Bypass
Enforcement` — three radio modes plus Apply.

Realistic scope: curated IP set covers ~95% of practical bypass
attempts. Apps that hardcode DoH endpoints behind general
Cloudflare 443 infrastructure may still slip through; the next
layer (SNI inspection) is out of scope for this release.

Live verification: enabling `block_bypass` on a working agent
showed `60 pkts / 3600 bytes` already DROPPED on the DoH rule
within seconds — a forwarded VPN client had been actively
attempting DoH to a public resolver, exactly the bypass class
this release closes.

---

## v0.8.2.4 (2026-05-09)

### Fix v0.8.2.2 phantom-terminate self-trigger on SA reappear

The phantom-IPSec-SA cleanup added in v0.8.2.2 had a missed branch:
when an SA briefly disappeared from `swanctl --list-sas` (rekey /
MOBIKE roam / VICI hiccup) then reappeared while the disconnect was
still pending, the agent's "reappear-while-pending" path wrote the
freshly-parsed SA into `m.known` and set `LastSeen` but forgot to
re-initialize `LastInboundGrowthAt`. The freshly-parsed state has a
zero-value timestamp on that field, so the phantom-cleanup loop
later in the same `checkSAChanges()` saw `time.Since(zeroTime) ≈
MaxInt64` duration, declared the SA "stale", and issued
`swanctl --terminate --ike-id <id> --force` against a SA that was
in fact alive and carrying real traffic.

Client auto-reconnect re-established the SA, the same poll path
fired again 5–10 min later, and the cycle repeated indefinitely. A
client with a parallel OpenVPN session active appeared "connected
via two protocols simultaneously" because IPSec was flap-cycling
under it.

Fix in `cmd/agent/ipsec_sa_monitor.go`: the reappear-while-pending
branch now sets `LastInboundGrowthAt = time.Now()` symmetrically
with the genuine new-SA branch, plus snapshots `BytesIn` to the
freshly-observed value so the next poll's "did inbound grow?" check
has a sensible baseline.

The agent log was a clean fingerprint of the bug —
`phantom-terminate ... idle = 2562047h47m16s` is exactly
`time.Duration(math.MaxInt64)` and unambiguously means the timestamp
was the zero value. Worth adding a sanity check at the
phantom-decision site for future regressions: refuse to terminate
when `LastInboundGrowthAt.IsZero()` and log a Warning instead.

---

## v0.8.2.3 (2026-05-09)

### Close v6-leak gap on `server`-role OpenVPN + remediation runbook

v0.8.2.2 fixed the per-client CCD writer for the `overlay_clients`
role (e.g. `an overlay-clients OpenVPN interface`). Audit revealed two more leak paths:

1. **`server` role at template level** (`a server-role OpenVPN interface` and any other
   InterfaceRole=server interface). The
   `cmd/agent/openvpn_config_generator.go:235` template hardcoded
   `push "redirect-gateway def1 bypass-dhcp"` (v4-only). Even with
   `server-ipv6` set, dual-stack clients never got v6 redirected
   and leaked v6 via underlying network. Fix: template now emits
   `push "redirect-gateway {{if .GatewayIPv6}}ipv6 {{end}}def1
   bypass-dhcp"` — `ipv6` flag conditional on the interface
   actually having v6.

2. **Existing CCDs don't auto-regenerate.** Gateway only sends
   `openvpn_update_client_ccd` on lifecycle events (create, edit,
   routing change, peer-clone). Plain reconnect doesn't trigger
   regeneration. So v0.8.2.2's fix only reached NEW clients; six
   existing `an overlay-clients OpenVPN interface` clients (`a shielded client`,
   `a shielded client`, `a shielded client`,
   `a shielded client`, `a shielded client`,
   `a shielded client`) kept their stale v4-only CCDs.

   Live remediation applied via deterministic in-place sed:

   - Per-client CCDs: `sed -i 's|push "redirect-gateway |push
     "redirect-gateway ipv6 |' /etc/openvpn/server/<iface>/ccd/*`
     (gated on `ifconfig-ipv6-push` to confirm dual-stack
     capability).
   - Server.conf: same sed against `redirect-gateway def1
     bypass-dhcp` line, then `systemctl restart
     openvpn-server@<iface>.service`.
   - Each connected client must reconnect once.

   The longer-term hardening (CCD-resync on agent register) is
   tracked but deferred — adds correctness questions about race
   with in-flight client connects and ordering vs first periodic
   sync. Surgical template fix + runbook ships now so operators
   can recover existing systems immediately.

#### Files

- `cmd/agent/openvpn_config_generator.go`

#### Verification

- `the affected client` reconnect after CCD rewrite confirmed:
  IPv6 traffic exits via `an overlay exit` exit prefix, not home
  `the underlying network's IPv6 prefix`.
- `a server-role OpenVPN interface.conf` picks up the new directive on next service
  load; current state has no connected clients to exercise.

#### Affected scope (audit)

```
an overlay-clients OpenVPN interface   (overlay_clients) → 6 clients had v4-only CCD; fixed in-place
a server-role OpenVPN interface   (server)          → server.conf was v4-only; fixed + service restart
providers-only OpenVPN interface (no v6 enabled)   → not affected
```

---

## v0.8.2.2 (2026-05-09)

### Phantom-SA cleanup, dual-stack v6 leak, inbound-only freshness

Bug 1 (dual-protocol "connected"): activity-state triggers (migration 131)
combined `bytes_in + bytes_out` to refresh `last_byte_delta_at`. Server-
emitted DPD probes on quiet IPSec tunnels increment `bytes_out` and falsely
refresh — phantom SAs (922 bytes_in over 78 min) look fresh and the UI
shows the same client connected via two protocols. Migration 132 fixes
all three triggers (WG / OVPN / IPSec) to track INBOUND counter only.
Server-emitted traffic doesn't count; only client data refreshes the
timer.

Plus active phantom-SA termination: `cmd/agent/ipsec_sa_monitor.go`
scrapes per-child-SA inbound bytes + IKE_SA unique ID, refreshes
`LastInboundGrowthAt` only on inbound growth, and after 5 minutes of
flat inbound issues `swanctl --terminate --ike-id <id> --force` to
surgically drop the zombie. Targeting by unique ID (not connection
name) prevents collateral damage to other clients on the interface.
strongSwan's own DPD eventually does this too — observed taking 1+
hour in the wild. The 5-minute threshold is the design point for "the
user has clearly switched protocols and wants the IPSec tunnel gone".

Bug 2 (Mac OVPN shielded, v6 leaks via home prefix): the per-client
CCD-writer in `cmd/agent/websocket_agent_openvpn_client.go` re-emitted
the gateway-supplied `redirect-gateway` directive verbatim after
`push-reset`. The DB-stored directive is `redirect-gateway def1
bypass-dhcp` (v4 only), so on dual-stack clients OpenVPN never got v6
redirected. Mac kept its native v6 default and all v6 traffic exited
via the home WAN's prefix instead of the VPN exit. Fix: when the
client has just had `ifconfig-ipv6-push` written (i.e., is dual-
stack), the agent inserts the `ipv6` flag into the redirect-gateway
directive at CCD-write time, making it `redirect-gateway ipv6 def1
bypass-dhcp`. OpenVPN then redirects BOTH families.

WG and IPSec aren't affected: WG's `AllowedIPs = 0.0.0.0/0, ::/0` is
per-peer and dual-stack by default; IPSec's `buildSwanctlConfigFromRequest`
explicitly defaults `local_ts = ["0.0.0.0/0", "::/0"]` with the comment
"Without `::/0`, dual-stack clients (especially Windows 11) leak IPv6
traffic outside the tunnel". Only the OpenVPN per-client CCD path was
v4-only.

#### Files

- `migrations/132_inbound_byte_delta_only.sql`
- `cmd/agent/ipsec_sa_monitor.go`
- `cmd/agent/websocket_agent_openvpn_client.go`

---

## v0.8.2.1 (2026-05-07)

### Shielded-client routing: unify on Bypass + DNS-pin (BREAKING)

Removed the silent auto-copy of host main-table routes into per-
shielded-client overlay_client_<id> tables. After this release the
table contains exactly: veth subnet, /32 pin per pushed-DNS server
(via main-table egress dev), and the default-via-exit. Anything
beyond that requires an explicit Bypass entry on the connection.

This brings WG and IPSec shielded clients in line with the OpenVPN
shielded-client model that has been working this way all along.
The mismatch surfaced when users noticed that empty Bypass on an
IPSec connection still routed all RFC1918 / <routing WG interfaces>-reachable
subnets internally, contradicting the documented Bypass semantic
("subnets to keep on the local network instead of sending out the
VPN exit").

#### DNS pin rationale

Shielded clients are pushed an internal DNS IP (e.g., <gateway DNS IP>
for an overlay-clients IPSec interface). Without a per-client /32 route to that IP, a DNS
query would follow the new exit-only default → out the third-party
VPN exit's public egress → unreachable → name resolution dies →
"internet appears dead even though the tunnel is up". The /32 pin
keeps DNS local-side regardless of the user's Bypass configuration.

#### Behavioural change

Existing WG and IPSec shielded clients that relied on implicit
internal reachability with an empty Bypass list will lose that
reachability after the next setup event (reconnect / route change
/ round-robin rotation). Admins must populate the Bypass list with
every internal subnet they want shielded clients to reach. The
previous "everything implicit, everything reachable" mode was a
silent footgun — the new "explicit per subnet" mode makes the
admin's intent visible in the connection config.

#### Implementation

Agent (`cmd/agent/websocket_agent_overlay_client_routing.go`):
`setupClientRoutingTable` accepts a `pinnedDNS []string`. New
`pinPushedDNSRoutes` resolves egress dev via `ip route get` from
main, installs `/32` (v4) / `/128` (v6) host routes, refusing
overlay-veth devs to prevent loops. Old `copyLocalRoutesToTable`
removed.

Domain routing (`cmd/agent/websocket_agent_domain_routing.go`):
keeps its own auto-copy (legitimate — domain-routing tables match
by destination CIDR, packets could target any internal subnet).
Helper renamed to `copyLocalRoutesToDomainRoutingTable` and moved
next to its sole caller so the scope is unambiguous.

Gateway: 7 senders (`overlay_client_routing_api.go`,
`ipsec_overlay_client_routing_api.go`,
`websocket_ipsec_client_connected_handler.go` × 3,
`round_robin_rotation_worker.go` × 3) now include `pushed_dns`
in the agent commands, sourced from `wireguard_interfaces.dns`
or `ipsec_interfaces.push_dns`. Round-robin rotations carry the
list so the flush-and-rebuild during rotation doesn't drop pins.

---

## v0.8.1.199 (2026-05-07)

### IPSec connection edit 500: missing Scan destination

PUT `/api/v1/ipsec/connections/{id}` and every other handler that
went through `getIPSecConnectionByID` were returning HTTP 500 with
`sql: expected 27 destination arguments in Scan, not 26`. The
v0.8.1.195 idle-tracking work added `c.last_byte_delta_at` to the
SELECT but the matching `&conn.LastByteDeltaAt` never made it into
the Scan list — only the list-getter twin was updated.

Cascade visible to the user:
- Rename PUT failed with 500.
- The cert-reissue-on-rename pre-step (which queries the connection
  first) couldn't read the row.
- The bypass-networks add/list/delete handlers all 500'd because they
  load the parent connection before mutating.

#### Fix

`cmd/gateway/ipsec_connections_api.go::getIPSecConnectionByID`:
insert `&conn.LastByteDeltaAt` between `&conn.ConnectedSince` and
`&conn.BytesIn`. Verified locally with a live PUT returning 200
and the full payload.

Future-proofing note: the row-getter and rows-getter share an
identical column list maintained by hand. The next migration to
touch `ipsec_connections` should hoist the column list to a single
constant or face the same diff pitfall.

---

## v0.8.1.198 (2026-05-07)

### CrowdSec batch upsert: per-batch scenario classification cache

Right after the v0.8.1.196 batch-upsert deployment a NEW
Postgres hot-path surfaced: `SELECT t.threat_domain, …` queries
against `crowdsec_taxonomy_mapping` were dominating
`pg_stat_activity`. Cause: in the new `UpsertDecisionsBatch`
loop I classified EVERY decision in the chunk by calling
`taxonomyRepo.ClassifyCrowdSecDecision(scenario)` — even for
unchanged decisions that the conditional WHERE-clause would
no-op skip. With ~27k decisions/sync × 12 syncs/min × 3 agents
= ~1 million taxonomy lookups per minute. Trade: I'd swapped
the old N+1 (decision UPDATE) for a new N+1 (decision
classification SELECT).

#### Fix

Per-batch in-memory `map[string]classified` cache. CrowdSec
full-syncs ship many decisions, but the *unique scenario*
count is tiny — typically 50–200 distinct scenarios across a
27k-decision batch (mostly `crowdsec/community-blocklist`,
plus a handful of `Suricata IDS Alert …` variants). Each
scenario maps deterministically to one classification, so we
look up each scenario at most once per batch and apply the
result to every decision sharing it.

Net effect on the taxonomy SELECT volume per sync:
~27,000 → ~200 (-99 %). The classifier itself is unchanged —
just stops being called redundantly. Cache lifetime is the
chunk; outside the chunk we don't carry state (cheap to drop,
re-warmed on each sync, no risk of cross-batch staleness).

#### Implementation

`cmd/gateway/crowdsec_repository_batch.go`: wrapped the
existing classifier call in a `classifyScenario(string)`
closure backed by a chunk-local map. First call for a given
scenario hits the DB; subsequent calls hit the map. The
classified-record struct is unchanged, the populating loop is
unchanged, only the lookup pathway differs.

#### Why this slipped through in v0.8.1.196 measurement

The .196 measurement showed the Sum-CPU drop from 195 % to
142 % — that's real, the WRITE workload was eliminated. But
the READ workload (taxonomy lookups) grew silently in the
background and the user-visible CPU stayed high because reads
are cheap individually but ~1M/min adds up. The fix-then-
measure pattern of the session caught both stages.

---

## v0.8.1.197 (2026-05-07)

### `agent_config_drift`: existence-check + conditional UPDATE

After the v0.8.1.196 CrowdSec batch-upsert fix, the next-largest
Postgres hot-path surfaced: `agent_config_drift` had **186 million
UPDATEs against just 22 live rows** — each row rewritten ~8.5 million
times. `n_tup_ins = 0` for the table (no successful inserts ever),
which means every single one of those 186M operations was an UPDATE
on the same handful of rows. Same anti-pattern as CrowdSec was, just
with different data and amplification ratio.

The agent reports drift ("3327 firewall drift items found") on a
periodic detection cycle. The gateway's `upsertDriftItem` ran:

1. Try `UPDATE` matching by composite key, including
   `detected_at = $latest_timestamp`
2. If `rowsAffected = 0` → fall back to `INSERT`

`detected_at` was rewritten on every report even when the actual
drift content (`expected_value`, `actual_value`) hadn't changed.
Status churn from the bracketing `active → checking → active`
sequence in `handleDriftDetected` added more writes on top.

#### Fix

`cmd/gateway/agent_config_agent_api_handlers.go`: switched
`upsertDriftItem` from "UPDATE-then-fallback-INSERT" to
"existence-check then conditional UPDATE OR INSERT":

1. `SELECT id` to find the existing drift row (cheap index lookup)
2. If found → `UPDATE … WHERE id = $X AND (expected_value IS DISTINCT
   FROM … OR actual_value IS DISTINCT FROM … OR status <> 'active')`.
   Skips the heap-write entirely when content unchanged.
3. If not found → `INSERT`

`detected_at` is intentionally excluded from the diff: the agent
reports a fresh timestamp every cycle, drifting even when the
underlying drift is identical — same kind of derived-field-drift as
CrowdSec's `duration` (fixed in v0.8.1.196).

The disambiguation problem the original code avoided (rowsAffected=0
meaning "doesn't exist" vs. "no-op") is solved by doing the existence
check explicitly. One extra index lookup per drift item, but the
SELECT is cheap and the savings on heap-writes / WAL / autovacuum
pressure are an order of magnitude larger.

#### Measured impact

| Metric                              | Before    | After     | Delta  |
|-------------------------------------|-----------|-----------|--------|
| agent_config_drift updates / sec    | ~540      | ~102      | -81 %  |
| Sum CPU privycs+postgres            | 142 %     | 100 %     | -29 %  |
| Cumulative since this morning's start          | 195 %     | 100 %     | -49 %  |
| dead tuples (drift table)           | 38        | 30        | autovac caught up |

Combined with v0.8.1.196 CrowdSec fix, the gateway's CPU footprint
has been cut roughly in half from the morning's baseline. Multiple
postgres backends that were chronically pinned at 8-18 % CPU each
are now mostly idle; remaining hot work is legitimate (background
autovacuum cleaning the inherited dead-tuple backlog, plus
time-series inserts in network/peer/wireguard metrics tables which
are normal high-volume but not pathological).

#### Why `wireguard_peers` was *not* fixed in this release

The user explicitly asked to defer it. Same anti-pattern (14.5M
UPDATEs on 223 rows = ~65k× per row) but lower priority — the
visible impact is dwarfed by the two fixes above. Will track as a
follow-up candidate for a later release.

---

## v0.8.1.196 (2026-05-07)

### CrowdSec full-sync: batch UPSERT eliminates N+1 round-trips

The gateway's `handleCrowdSecDecisionsFullSync` looped over every
incoming decision and ran a per-row `SELECT existing` followed by
`UPDATE` inside `UpsertDecision`. With ~27,000 decisions per
full-sync × 12 syncs/min × 3 agents = ~32,400 round-trips per
minute, all serialized — the dominant Postgres workload on the
gateway. `crowdsec_decisions` had logged **2 billion UPDATEs**
across a 509k-row table (each row rewritten ~3,930 times) and
multiple Postgres backends were pinned at 8–18 % CPU each
chronically, with autovacuum permanently behind.

#### Root causes

Two compounding issues:

1. **N+1 pattern**: per-decision SELECT + per-decision UPDATE
   in a Go loop. Every full-sync paid ~54k network round-trips,
   each with parse/bind/exec overhead in Postgres.
2. **Unconditional UPDATE**: even when no field actually
   changed, the per-row UPDATE rewrote the heap tuple, updated
   every index, wrote a WAL record, and produced a dead tuple.
   On stable bans (which is most of them — community blocklist
   entries live for hours), this was pure waste.

#### Fix

`cmd/gateway/crowdsec_repository_batch.go` (new):
`UpsertDecisionsBatch(ctx, decisions)` runs a single
`INSERT ... VALUES (…), (…), … ON CONFLICT (agent_id, ip_address)
WHERE is_active=true DO UPDATE … WHERE … IS DISTINCT FROM …`
per chunk of 1500 decisions. The `WHERE` inside `DO UPDATE`
suppresses heap-writes when nothing actually changed — diff is
keyed off `decision_id`, `decision_type`, `origin`, `scenario`,
`scope`, `value`, `expires_at`. **`duration` is intentionally
excluded** because the agent re-derives it (`expires_at − now()`)
every sync, drifting by sub-second amounts that don't reflect
real change. `expires_at` is the authoritative renewal signal.

`origin = 'manual'` is preserved across syncs via `CASE` in the
`DO UPDATE SET` — manual bans never get overwritten by the
agent's CrowdSec-CLI origin.

Chunk size 1500 keeps the parameter count (1500 × 25 cols =
37,500) safely below PostgreSQL's 65,535 hard limit. Taxonomy
classification still happens per-row before the batch
(indexed lookup, cheap).

`cmd/gateway/crowdsec_api_websocket.go`: caller refactored to
parse all decisions into a slice first, then dispatch a single
`UpsertDecisionsBatch` call. Log line gained an `actual writes`
counter that reveals how many rows the conditional UPDATE
actually touched — operators can see at a glance whether their
sync workload is mostly stable bans or genuine churn.

`cmd/gateway/crowdsec_repository.go`: the original
`UpsertDecision` retains its Stage-1 fix (conditional UPDATE
with `WHERE … IS DISTINCT FROM …`) for any external caller, but
is no longer on the hot path.

#### Measured impact (production gateway, 2026-05-07)

| Metric                              | Before    | After     | Delta  |
|-------------------------------------|-----------|-----------|--------|
| Real updates per 30s (diff-test)    | 43,938    | 11,879    | -73 %  |
| Update-rate (n_tup_upd / s)         | ~1,100    | ~246      | -78 %  |
| Sum CPU privycs+postgres            | 195 %     | 142 %     | -27 %  |
| DB round-trips per full-sync        | ~54,000   | ~18       | -99.9% |

Sum CPU drop is the user-visible win: the gateway went from
"barely any headroom" to "~50 % of cores idle" — the system can
now absorb other operations (Suricata bursts, peer-traffic
metrics, dashboard queries) without the previous tail-latency
cliff.

#### Why duration is excluded from the WHERE clause (worth
documenting)

Initial Stage-1 fix included `duration` in the `IS DISTINCT
FROM` comparison. Result: 43,938 → 16,748 rows updated in 30 s
(only 62 % reduction, expected ~99 %). Diagnosis showed all
~27k missed-elimination cases had `dur_same=false`: the
agent's `time.Duration.String()` produces values like
`"18:12:37"` that drift by sub-second amounts even when the
underlying ban hasn't changed. expires_at is the stable
renewal signal; duration is a derivative.

---

## v0.8.1.195 (2026-05-06)

### Activity-state tracking for VPN connections (idle/stale/phantom detection)

The `is_connected` boolean was unable to distinguish a healthy
client doing real work from a phantom — a backgrounded VPN app
on the phone still sending UDP keepalives, or a status-sync
glitch that left a long-gone client marked as still-connected.
Both looked identical in the UI: green "Connected" with no
hint that no actual user-traffic was flowing.

Concrete observation 2026-05-06: a shielded client was
listed as connected via OpenVPN AND IPSec simultaneously.
Server-side investigation showed OpenVPN was a phantom (byte
counters frozen, OpenVPN-server registry didn't have the
client at all anymore — DB just hadn't synced). User had no
way to see this from the UI.

#### Mechanism

DB triggers on the three connection-tracking tables update a
new `last_byte_delta_at` timestamp whenever the actual byte
counters grow. Flat counters → timestamp doesn't move →
frontend computes `stale` after 10 minutes regardless of
what `is_connected` says. Real traffic → timestamp advances
→ frontend shows `active` (< 60 s) or `idle` (< 10 min).

DB triggers fire only on byte-counter growth (strict `>`),
so a status-sync that re-writes identical values does NOT
move the timestamp. Counter resets on agent reconnect (NEW
< OLD) also don't move it — the next genuine growth will.

Four states rendered by the new `ActivityStateBadge`:

- **active** (green): byte delta in the last 60 seconds
- **idle** (yellow): byte delta in the last 10 minutes
- **stale** (orange): connected per status-sync, but no
  byte delta for ≥10 minutes — likely phantom
- **disconnected** (gray): is_connected = false

Tooltip shows formatted age ("Active — last data 2m ago",
"Stale — last data 47m ago. Tunnel may be a phantom (app
keepalives only).") so operators can immediately read the
situation without diving into byte counters.

#### Files

- `migrations/131_idle_connection_tracking.sql` (new):
  adds `last_byte_delta_at timestamptz` to wireguard_peers,
  openvpn_clients, ipsec_connections. Three BEFORE UPDATE
  triggers fire only when byte sums grow. Initial values
  set to NOW() for already-connected entries so the
  migration doesn't immediately mark everyone as stale.
- `cmd/gateway/ipsec_types.go`,
  `cmd/gateway/openvpn_repository_types.go`,
  `cmd/gateway/wireguard_upsert_operations.go`: add
  `LastByteDeltaAt *time.Time` to the response structs.
- `cmd/gateway/ipsec_connections_api.go`:
  `getIPSecConnections` SELECT and IPSecConnectionResponse
  mapper now carry the column. The two other protocols are
  exposed in their JSON schema (`omitempty` field present),
  full SELECT-query wiring follows in v0.8.1.196.
- `frontend/src/components/ui/ActivityStateBadge.vue` (new):
  reusable 4-state badge with theme-token coloring and
  age-aware tooltip.
- `frontend/src/views/vpn/ipsec/IPSecClients.vue`: replaces
  the boolean Connected/Disconnected pill with the new
  badge in the connection-list table.

#### Migration impact

`131_idle_connection_tracking.sql` adds nullable columns,
indexes none, drops nothing. Triggers do a single arithmetic
comparison per UPDATE — sub-microsecond overhead. Safe to
roll back by dropping the triggers and the column; no data
is destroyed.

#### Follow-ups (v0.8.1.196 candidates)

- Wire the same badge into OpenVPN clients list and
  WireGuard peers list (currently only IPSec).
- Background worker that auto-flips `is_connected = false`
  for entries where `last_byte_delta_at` is older than
  (configurable) 30 minutes — covers the case where the
  agent itself is gone and never sends another status-sync.
- Configurable thresholds (per-protocol): currently hard-
  coded 60 s / 600 s in the frontend.

---

## v0.8.1.194 (2026-05-06)

### IPSec: separate Bypass and Excluded networks (LAN-via-VPN regression fix)

Shielded IPSec clients (Android, iOS, macOS) had their LAN
reachability silently broken when "bypass networks" were
configured on the connection. Symptom: `ping <gateway DNS IP>`
from a shielded Android client failed even though the IPSec
tunnel was up and `ping 1.1.1.1` worked. a shielded client
(0 bypass networks) worked. a shielded client (21 bypass
networks) didn't. Live tcpdump confirmed: phone never sent
LAN-targeted packets through the IPSec tunnel.

#### Why two concepts collided in one DB column

The `ipsec_bypass_networks` table holds two semantically
distinct kinds of subnets, distinguished by `network_type`:

- **bypass** *(server-side)*: networks that bypass the overlay
  exit namespace. Traffic flow: Client → IPSec Tunnel → Agent
  → eth0 (LAN interface) instead of Agent → Overlay-Exit-WG.
  Used for local resources or geo-dependent content the user
  wants to reach via the VPN gateway's local LAN.
- **excluded** *(client-side)*: networks that bypass the VPN
  tunnel entirely. Phone routes them via its own local
  network instead of through the VPN. Equivalent to
  WireGuard's "Excluded Networks" or iOS's local-network
  override.

The schema column was correctly designed (default `'bypass'`,
allowed `'excluded'`), and the agent-routing API already
filtered by type. **But four other gateway-side code paths
ignored the discriminator and read all rows as if they were
both kinds simultaneously**:

1. Mobile-profile generators (`getIPSecBypassNetworkStrings`)
   pushed every row into the `.sswan` `split-tunneling` field
   — Android then refused to tunnel them, breaking LAN access.
2. The interface-restart override path (`ipsec_interfaces_api.
   go:2216`) used the same broad query to compute swanctl
   `local_ts` complements — narrowing the IKE traffic
   selectors to exclude bypass-typed rows on the client side.

Net effect: a row added as "server-side bypass" reached the
phone as "client-side exclude" — the exact opposite of what
the operator intended. iOS only worked because its
`.mobileconfig` carries `IncludeAllNetworks=true` which
overrides the SplitTunneling field at the OS level. Android
has no equivalent override and obeyed the (mis-)pushed
exclude list.

#### Fix — backend

- `cmd/gateway/ipsec_overlay_client_routing_api.go`:
  `getIPSecBypassNetworkStrings` now strictly filters
  `network_type='bypass'`. Added `getIPSecExcludedNetworkStrings`
  for the symmetric excluded-only query.
- `cmd/gateway/ipsec_mobile_profiles_api.go`: the four mobile-
  profile handlers (download iOS, macOS, Android, Linux,
  Windows) now load EXCLUDED networks for the SplitTunneling
  field. Bypass networks are never pushed to clients.
- `cmd/gateway/ipsec_interfaces_api.go`: per-connection
  swanctl override (`local_ts` complement) now uses excluded
  networks only — so bypass rows no longer narrow the IKE
  traffic selector.

The `network_type` API parameter on the bypass-networks
endpoint already worked (default `'bypass'`, accepts
`'excluded'`). No new endpoint needed.

#### Fix — frontend

The IPSec connection edit/create modals had no UI for
excluded networks at all — only Bypass-Network-Selector.
WG and OpenVPN modals always had both. Added matching
selectors:

- `frontend/src/components/ipsec/AddSimpleIPSecConnectionModal.vue`:
  ExcludedNetworkSelector below BypassNetworkSelector.
  Submit-flow posts excluded entries with
  `?network_type=excluded`.
- `frontend/src/components/ipsec/AddExtendedIPSecConnectionModal.vue`:
  same pattern, plus `formData.excluded_networks` field
  initialised in formData / resetForm.
- `frontend/src/components/vpn/ipsec/IPSecClientEditModal.vue`:
  was missing BOTH selectors. Added both. On open, fetches
  current entries for both types and renders them as
  comma-separated strings. On save, computes a per-type
  delete/add diff against the server-side state — keeps the
  edit flow idempotent and avoids accumulating stale rows.

#### Migration

None — `network_type` column has been in the schema since
inception with default `'bypass'`. Existing rows keep their
type; new excluded entries land with `network_type='excluded'`
via the same endpoint.

#### Compatibility

iOS `.mobileconfig` behaviour is unchanged: the SplitTunneling
field is still populated (now from excluded-typed rows), and
`IncludeAllNetworks=true` continues to override it at OS
level. Android `.sswan` no longer carries bypass-typed rows
in `split-tunneling`, so Android stops mistakenly excluding
them from the VPN. macOS, Linux, Windows profiles likewise
get only excluded-typed rows for split-tunneling rendering.

---

## v0.8.1.193 (2026-05-06)

### Overlay re-routing storm: detoxify trigger, no-op skip, fix v6 pool

Three intertwined bugs that produced the user-visible "connected
but no internet" symptom for shielded clients (mobile IPSec/WG)
even after the v0.8.1.192 v4/v6-parallel fix.

#### 1. WireGuard endpoint port-changes triggered re-routing

`cmd/agent/infrastructure/wireguard/monitor_metrics.go:399`:
the agent's per-peer state tracker compared the FULL endpoint
`ip:port` string. Mobile carrier NAT rotates source ports
constantly (every 30–90 s) without changing the endpoint IP.
Each port change fired a `peer_connected` event to the gateway,
which re-ran auto-routing, which re-issued
`setup_overlay_client_routing` to the agent — even though the
geo-decision picked the same exit. Each setup call did
`flush + replace` of the per-client routing table; during the
2–10 s rebuild window active TCP sessions saw drops.

Fix: compare endpoint IP only. Auto-routing keys off
`ConnectedIP`, not port; port changes are routing-irrelevant
NAT noise and must not be amplified.

#### 2. Gateway re-issued setup commands when nothing had changed

`cmd/gateway/overlay_routing_state_cache.go` (new): in-memory
cache `globalOverlayAppliedState` keyed by client identity
(`wg:<peer_id>`, `ipsec:<connection_id>`, `ovpn:<client_id>`).
Tracks the last-dispatched `(ExitProtocol, ExitID, VIPv4, VIPv6)`
tuple per client. Before sending a setup command, the auto-
routing handlers check the cache; if the proposed decision
matches the previous one, the command is skipped entirely.

Cache is invalidated on disconnect events
(`ipsec_client_disconnected` after grace-period teardown,
`peer_disconnected`) so the next reconnect always runs a fresh
setup against a known-empty agent state.

Wired into:

- `websocket_peer_connected_handler.go` (WireGuard auto-routing)
- `websocket_ipsec_client_connected_handler.go` (all three
  IPSec setup paths: WG-exit, IPSec-exit, OpenVPN-exit)
- `websocket_openvpn_client_connected_handler.go`
  (OpenVPN cross-protocol routing)

Lifetime: process-local. Gateway restart resets the cache,
so the first connect after restart always re-applies — correct
because agent state may have changed during downtime.

#### 3. IPSec v6 pool used auto-derivation instead of DB column

`cmd/gateway/ipsec_interfaces_api.go` and
`cmd/gateway/unified_vpn_interface_handlers.go`: four code
paths that send the swanctl pool config to the agent always
called `generateIPv6PoolFromIPv4(*existing.VirtualIPPool)` and
ignored `existing.VirtualIPPoolIPv6`. The function hex-encodes
the v4 octets — `<IPSec shielded pool>` becomes `<IPSec shielded ULA>/112`.
That output happens to overlap with OpenVPN's historical pool
range, so:

- Operator configures `virtual_ip_pool_ipv6 = fd63:43:45::/64`
  in the DB (the documented IPSec range).
- Gateway sends `pool_addrs_ipv6 = fd0a:647e:0000::/112`
  (auto-derived) to the agent on start/restart/autostart.
- Agent writes that to `swanctl.conf`.
- strongSwan hands the client `<IPSec shielded ULA>`, NOT a
  `fd63:43:45::*` address.
- Source-based routing rules and ip6tables MASQ entries that
  were configured for `fd63:43:45::/64` never match — IPv6
  goes through the wrong NAT path or leaks.

Fix: prefer `existing.VirtualIPPoolIPv6` when non-empty in
all four paths (assign, restart, autostart, unified handler).
Auto-derivation stays as the fallback for legacy interfaces
that never had the column set.

#### Why these were latent until 2026-05-06

Bug 1 has been there since the agent's WG monitor was written;
mobile carrier port rotation happened to spike during heavy
testing of a shielded client.
Bug 2 became visible because Bug 1 was firing constantly.
Bug 3 was masked because routing happened to work as long as
the auto-derived range and source-rules-for-derived-range stayed
in sync — until the operator started configuring
`virtual_ip_pool_ipv6` explicitly.

#### Combined effect

- WireGuard reroute storm: 6–9 events/min → ~0/min in steady
  state.
- IPSec auto-routing: was firing on every reconnect even when
  the chosen exit was identical → now no-ops in that case.
- IPSec dual-stack: v4 and v6 VIPs come from the same
  configured pool; source rules and NAT entries match the
  documented configuration; no more `fd0a:647e`-vs-`fd63:43:45`
  mismatch.

The `OVERLAY-INVARIANT-DRIFT` tripwire from v0.8.1.192 stays in
place and continues to log if v4 and v6 defaults in any overlay
table ever diverge.

---

## v0.8.1.192 (2026-05-06)

### Health monitor: decouple agent-disconnect from worker queue

The `agent_disconnected` notification used to fire when the
gateway's per-agent worker queue stalled — even though the
WebSocket itself was alive and frames were arriving. On a
high-load morning (heavy `peer_traffic`, slow MetricsBatcher
flushes, a 39k CrowdSec full-sync) the per-agent queue (10k
slots) overflowed, the workers couldn't drain fast enough, and
`UpdateAgentLastSeen` (called from the worker, not the read
loop) stopped advancing. After 180s the health monitor declared
the agent disconnected and fired a critical alert — 12 false-
positive notifications in three hours.

#### Fix

- `cmd/gateway/websocket_connection_handler.go`:
  `UpdateAgentLastSeen` now fires inside the WebSocket read
  loop, on every received frame, before JSON parsing or queue
  enqueue. WS-level liveness is the ground truth for "agent
  connected".
- `cmd/gateway/websocket_message_router.go`: removed the
  redundant `UpdateAgentLastSeen` from the broad message-
  consumed block. `UpdateMetricsLastSeen` stays — drops now
  surface as `vpn_metrics_stopped` (severity warning), the
  semantically correct signal for "data isn't flowing through
  the pipeline".

`agent_disconnected` (critical) now fires only when frames
genuinely stop arriving. Backpressure surfaces as
`vpn_metrics_stopped` (warning), tracking the actual bottleneck
instead of misreporting it as a connectivity problem.

---

### Overlay routing: enforce parallel v4/v6 exit invariant

Shielded VPN clients route their traffic through an exit
namespace (one of the country-specific `ns-*-MV-*` namespaces).
Each client gets a per-client routing table (`overlay_client_<id>`
for WG/IPSec, `xproto_client_<n>` for OpenVPN cross-protocol)
with a v4 default route and a v6 default route, both pointing
to the same exit namespace's veth.

When the agent re-routed a client to a new exit (geo policy,
exit health change, manual override), it could update the v4
default but skip the v6 default — leaving the table with v4
pointing to the new exit and v6 still pointing to the previous
one. The client's v4 traffic left the gateway via one public
IP/AS, v6 via another. Many backends (Cloudflare bot fight,
banking, captcha vendors, Google account security) treat that
as a session-hijack signal and break sessions silently — the
user sees "no internet" with the IPSec/WG tunnel still healthy.

Observed 2026-05-06 with a shielded IPSec client on `agent-
privycs-dev`: v4 default in `overlay_client_307` pointed to
`v0-32904` (ns-an overlay exit), v6 default still on `v0-32927`
(ns-another overlay exit). Apps that enforce v4↔v6 consistency hung;
"resting" the connection long enough for the next reroute pass
to coincidentally re-align v4+v6 made apps recover, masking
the underlying drift.

#### Why it drifted

Three near-duplicate setup functions, three subtly different
v6 conditional patterns:

- `setupOverlayClientRoutingCommand` (WG/OpenVPN client) —
  CORRECT: v6 default unconditional, v6 source rule conditional
  on actual v6 IP.
- `setupIPSecOverlayClientRoutingCommand` — BUG: entire v6
  block (default route, source rule, both MASQ steps) gated on
  `client_virtual_ip_ipv6 != ""`. When the gateway sent the
  command without v6 (DB column empty, or call sites in
  `ipsec_overlay_client_routing_api.go` not passing it), v6
  default stayed stale.
- `setupCrossProtocolRoutingTable` — PARTIAL: flush + add
  inside `if ipv6LL != ""`. Transient kernel link-local lookup
  miss left a stale v6 default behind.

#### Fix

##### Agent — `cmd/agent/ipsec_overlay_client_routing.go`

Lifted v6 default-route install (`setupClientRoutingTableIPv6`)
and v6 namespace MASQUERADE (`ensureNATMasqueradeIPv6`) out of
the `if clientVirtualIPv6 != ""` gate. They now run on every
setup call, matching the WG handler. VIP-specific operations
(source rule, VIP-subnet MASQ) still gated — they need a real
VIP to bind to.

##### Agent — `cmd/agent/websocket_agent_cross_protocol_routing.go`

Moved `ip -6 route flush table N` ahead of the `if ipv6LL != ""`
gate in `setupCrossProtocolRoutingTable`. Stale v6 defaults can
no longer survive a re-route where link-local lookup fails;
the table either has the new v6 default or no v6 default at
all (never the previous exit's).

##### Agent — `cmd/agent/overlay_routing_assert.go` (new)

`assertOverlayDefaultsAligned(tableNum)` runs at the end of
all three setup paths. Reads v4 and v6 defaults from the
table, compares the `dev` field, and logs a CRITICAL warning
on mismatch. No repair attempt — purely a tripwire so future
drift is visible immediately instead of after a user report.

##### Gateway — `cmd/gateway/ipsec_overlay_client_routing_api.go`

`HandleAssignIPSecConnectionRouting` and `HandleRemoveIPSec
ConnectionRouting` now include `client_virtual_ip_ipv6` in
the agent command args when the connection has one. The
remove handler also now SELECTs `virtual_ip_ipv6` so it can
pass the matching pair down — without it, the agent would
delete v4 source rule + VIP-MASQ but leak the v6 ones,
leaving orphaned rules pointing at a freed table number.

##### Gateway — `cmd/gateway/websocket_ipsec_client_connected_handler.go`

`handleIPSecClientConnected` now persists
`client_virtual_ip_ipv6` into `ipsec_connections.virtual_ip_ipv6`
on every connect/reconnect. Previously the column was never
written from the connect path, so downstream readers (the API
handlers above, bypass-network sync) saw NULL even when
strongSwan had assigned a real v6. strongSwan can allocate
from a pool not configured in our interface (observed:
`<IPSec shielded ULA>` from an OpenVPN-pool range) — we now store
whatever it actually assigned, which is what the agent's
xfrm policy is keyed on anyway.

#### Impact

- Renames, reroutes, exit-health flaps no longer leave
  shielded clients with split v4/v6 exits.
- The cross-protocol path also auto-recovers from transient
  link-local generation races on freshly-brought-up exit
  namespaces.
- Future drift in this area becomes a single warning line in
  the agent log (`OVERLAY-INVARIANT-DRIFT: table X v4 → A but
  v6 → B`) instead of a silent user-visible breakage.

---

## v0.8.1.191 (2026-05-06)

### IPSec + OpenVPN: auto cert re-issue on client rename

Renaming an IPSec connection or an OpenVPN client through the
respective update endpoint (`PUT /api/v1/ipsec/connections/{id}`,
`PUT /api/v1/openvpn/clients/{id}`) previously updated only the
DB row's name field and left the underlying X.509 certificate
untouched. The cert kept its old subject CN and SAN list, while
the regenerated `.sswan` / `.ovpn` profile carried the new
identity.

For IPSec the result was hard: the macOS / iOS / strongSwan IKEv2
stack sends IDi from the profile, the strongSwan responder
matches it against the cert subject, the mismatch triggers
`AUTHENTICATION_FAILED` (RFC 7296 code 24), and the client
cannot connect.

For OpenVPN the result was silent and worse: the connection
came up because OpenVPN does not require IDi-CN match, but the
server's CCD lookup (which keys off cert CN) found the OLD
filename. Push directives (split-tunnel, redirect-gateway, DNS)
silently failed to apply — the user saw "connected" status with
broken routing.

#### Fix

Both update handlers now detect a name change and re-issue the
client cert BEFORE writing the new name to the DB. If cert
re-issue fails (agent offline, CA missing, generation timeout),
the rename is aborted with HTTP 500 and the DB stays consistent
with the agent's currently-loaded cert chain.

##### IPSec — `cmd/gateway/ipsec_rename_cert_reissue.go` (new)

`reissueIPSecCertForConnection(ctx, connID, newCN, newSANs)`
mirrors the existing `HandleRegenerateIPSecCertificate` flow
but lets the caller override CN and SANs. It locates the
existing cert via `ipsec_connections.remote_cert_id` (with the
"latest non-revoked client cert by CA" fallback used by the
mobile-profile generator), revokes it with reason "superseded"
(RFC 5280 code 4), allocates a fresh serial from the CA,
generates a new keypair, persists the new cert, repoints all
foreign-key references, and pushes the new cert + key to the
agent's `swanctl/x509` and `swanctl/private` directories.

`deriveIPSecRemoteIDFromConnectionName(connectionName, localID)`
slug-forms the human name into the `<cn>@<localID>` shape that
`autoIssueClientCert` expects. Wired into
`HandleUpdateIPSecConnection` so a UI rename that touches only
`connection_name` also auto-derives a matching `remote_id`.

##### OpenVPN — `cmd/gateway/openvpn_rename_cert_regen.go` (new)

`regenerateOpenVPNClientCertForRename(ctx, clientID, newClientName)`
sends `openvpn_create_client` to the agent (same shape as the
existing `HandleRegenerateOpenVPNClientCert` path) with the new
client name, then persists the returned cert + key via
`UpdateCertificate`. Wired into `HandleUpdateOpenVPNClient`.

The existing async `openvpn_update_client_ccd` post-update
goroutine then writes the new CCD file under the new name.

#### Known follow-ups (not in this release)

- **OpenVPN orphan CCD file**: the old `/etc/openvpn/server/<iface>/ccd/<old_name>`
  file remains until manual cleanup. Harmless because no cert
  with the old CN exists anymore, but accumulates over many
  renames. Will be addressed by a new `openvpn_rename_ccd` agent
  command that does a filesystem rename atomically.
- **OpenVPN old cert not formally revoked**: replaced in the DB
  row but no CRL entry. OpenVPN doesn't strictly check CRL on
  by default, so no security impact, but the audit trail is
  incomplete relative to IPSec. Will be addressed alongside the
  CCD-file cleanup.
- **CCD inflight collision**: a rename that races the periodic
  status-sync push could in theory re-create the old CCD file
  briefly. The async post-update goroutine plus the agent-side
  CCD-write logic should converge, but a clean rename-lock would
  be more defensible.

#### Files modified

- `cmd/gateway/ipsec_rename_cert_reissue.go` (new, +160)
- `cmd/gateway/ipsec_connections_api.go` — name-change detection,
  remote_id auto-derivation, reissue invocation before DB update
- `cmd/gateway/openvpn_rename_cert_regen.go` (new, +130)
- `cmd/gateway/openvpn_clients_api.go` — name-change detection,
  reissue invocation before repo.Update

---

## v0.8.1.190 (2026-05-05)

### WireGuard peer edit modal: editable client-side AllowedIPs

Follow-up to v0.8.1.188. The previous release surfaced
`client_allowed_ips` in API responses and updated read-only display
locations (peer list, connection detail, interface detail), but the
**edit modals** still showed `peer.allowed_ips.join(',')` — the
server-side cryptokey IPs that duplicate the IPv4/IPv6 address
fields.

This release:

1. Replaces the misleading "Allowed IPs" form field in both edit
   modals (PeersView's inline modal, `WireGuardPeerEditModal.vue`)
   with an "Allowed IPs (in client .conf)" field that loads from
   `peer.client_allowed_ips`. The value matches what the
   downloaded `.conf` actually contains.
2. Removes the `tunnel_type === 'split'` gate so the field is
   editable in both full-tunnel and split-tunnel modes. Editing in
   full-tunnel mode implicitly converts the peer to split-tunnel
   (server_networks gets the new value, generator emits split on
   next download).
3. Routes the form input on save to `peer.server_networks` instead
   of appending to the cryptokey `allowed_ips` array. The shared
   helper `ComputeWGClientAllowedIPsBase` confirms `server_networks`
   is the canonical source for the .conf value, so persisting
   there is self-consistent. Cryptokey routing IPs come from the
   `wg_interface_ip` / `wg_interface_ipv6` fields above, untouched.
4. Adds the Generate button + `AllowedIpsGeneratorModal` to
   `WireGuardPeerEditModal.vue` (PeersView already had it). Same
   wizard, both modals.

#### PeersView list-mapping bug

`loadPeers()` map at `frontend/src/views/PeersView.vue:3721` builds
explicit peer objects listing only certain fields. The new
`client_allowed_ips` from the API was being silently dropped on the
way from list-fetch to the edit modal, so `formData.allowed_ips`
fell back to empty string and the input placeholder
`0.0.0.0/0, ::/0` looked like the value. Added
`client_allowed_ips: peer.client_allowed_ips || ''` to the map and
to the `Peer` TypeScript interface. UnifiedView didn't hit this bug
because its data pipeline preserves all fields.

#### Edge case: full-tunnel → split-tunnel auto-conversion

User scenario: edit a full-tunnel peer (server_networks empty),
type a split-tunnel network list into "Allowed IPs (.conf)", save.
Result: server_networks gets the new value, the runtime config
generator on next .conf download produces the split-tunnel
AllowedIPs (plus the v0.8.1.185 ::/0 default-claim). The peer is
implicitly switched to split-tunnel without needing to manually
toggle the radio buttons. UX matches the user's mental model:
"editing the .conf field changes the .conf".

#### Files modified

- `frontend/src/views/PeersView.vue`:
  - Peer type adds optional `client_allowed_ips` field.
  - `loadPeers()` map preserves the field through to UI state.
  - `openEditModal` initialises `formData.allowed_ips` from the
    new field instead of leaving it default-empty.
  - Form template now renders Allowed IPs in both tunnel modes.
  - `savePeer` routes the form value to `server_networks` and
    excludes it from the cryptokey `allowed_ips` array.
- `frontend/src/components/peers/WireGuardPeerEditModal.vue`:
  - Same edit-modal semantics: load from `client_allowed_ips`,
    save to `server_networks`, render in both tunnel modes.
  - Adds `AllowedIpsGeneratorModal` integration with a Generate
    button next to the field label.

---

## v0.8.1.188 (2026-05-05)

### UI shows client-side AllowedIPs matching the .conf

User-reported: viewing an existing WireGuard peer (e.g. Alice Laptop
Acme) under the Unified View / WireGuard Peers UI showed an
"Allowed IPs" value that did NOT match what's in the peer's
downloaded `.conf` file. The DB column `wireguard_peers.allowed_ips`
stores the **server-side cryptokey routing IPs** (the peer's own
host IPs, e.g. `<WG mobile VIP>, <WG mobile ULA>/128`) — those are
what the WireGuard server's `wgX.conf` puts under `[Peer]
AllowedIPs` for cryptokey routing. Users compare with their
client-side `.conf` and see a mismatch because the client-side
value is computed at download time from `server_networks` + role +
the v0.8.1.185 `::/0` default-claim.

The two values are different by design (WireGuard "AllowedIPs" has
two perspectives) but the UI was labelling and displaying the
server-side perspective without that context, leaving every user
confused. Plus the server-side cryptokey IPs duplicate the Address
column already shown elsewhere in the UI.

#### Fix

New helper `ComputeWGClientAllowedIPsBase` in
`cmd/gateway/wireguard_allowed_ips_helper.go` mirrors the runtime
logic from `wireguard_client_config.go`:

- Router peer: server_networks (or interface address fallback).
- Overlay-client peer: server_networks for split-tunnel, otherwise
  full-tunnel `0.0.0.0/0, ::/0`.
- Other client peer: same as overlay-client.
- Always appends `::/0` to non-router peers (fail-closed v6 leak
  prevention from v0.8.1.185).

Excluded networks (peer_bypass_networks) are NOT subtracted by the
helper — this would require an extra per-peer query in the list
endpoint. Users see the close approximation in the UI; downloading
the actual `.conf` gives the precise final value.

#### API surface

A new field `client_allowed_ips` (string) appears in:

- `GET /api/v1/peers` per peer
- `GET /api/v1/peers/{id}` for the single peer
- `GET /api/v1/vpn/connections/{protocol}/{id}` (for `protocol=wireguard`
  only — other protocols leave the field empty)
- All unified VPN connection list endpoints in
  `unified_vpn_repository.go`

Existing `allowed_ips` field is preserved unchanged so existing
edit-modal logic and clone-move flows that depend on the
server-side cryptokey value keep working.

#### Frontend

- `PeersView.vue`: the "Allowed IPs" cell now displays
  `peer.client_allowed_ips` with the existing array as fallback,
  plus a tooltip explaining the difference.
- `UnifiedConnectionDetail.vue`: the "Allowed IPs" detail row is
  now labelled "Allowed IPs (.conf)" and shows
  `connection.client_allowed_ips`.
- `UnifiedInterfaceDetail.vue`: same column now reads
  `conn.client_allowed_ips`.
- The edit-modal field bound to `formData.allowed_ips` was **left
  unchanged** — its conditional help-text claims "client-side
  AllowedIPs" for overlay_clients but the backend handler stores
  the value as server-side cryptokey IPs. This is a separate
  inconsistency that needs a live create-peer test to determine
  the actual current behaviour before a safe fix can be made.
  Documented as a known follow-up; the read-side UX is not
  affected.

#### Verification

API smoke test against live data:

- Alice iPad Acme (server_networks empty) →
  `client_allowed_ips = "0.0.0.0/0, ::/0"` (full tunnel, matches
  what wireguard_client_config.go emits)
- Alice Laptop Acme (server_networks set) →
  `client_allowed_ips = "10.10.10.0/24, ..., 198.51.100.162/32,
  2001:db8:a:1c61::/64, 2001:db8:b:14ee::/64, ::/0"` (split
  tunnel + fail-closed v6 catch-all)

Both match the actual generated `.conf` content (modulo excluded
networks).

#### Files modified

- `cmd/gateway/wireguard_allowed_ips_helper.go` (new, +75)
- `cmd/gateway/wireguard_client_config.go` (refactor to use helper)
- `cmd/gateway/peers_api.go` (add `interface_address` to query,
  emit `client_allowed_ips` in both endpoints)
- `cmd/gateway/unified_vpn_types.go` (new `ClientAllowedIPs` field)
- `cmd/gateway/unified_vpn_repository.go` (populate field in
  `GetConnection` and `GetInterfaceConnections`)
- `frontend/src/views/PeersView.vue`
- `frontend/src/views/vpn/unified/UnifiedConnectionDetail.vue`
- `frontend/src/views/vpn/unified/UnifiedInterfaceDetail.vue`

---

## v0.8.1.187 (2026-05-05)

### Defensive route constraints + DoH provider dead-code finding

Sanity pass after v0.8.1.186. Investigated three remaining `{id}`
route placeholders that were unconstrained but currently working
through registration-order, plus the previously-flagged
`/api/v1/domain-routing/doh-providers/reset` endpoint that returned
404.

#### DoH provider API: confirmed dead code

`RegisterDohProviderRoutes` in `cmd/gateway/doh_providers_api_routes.go`
is never called from any wiring point. The corresponding repository
`doh_providers_repository.go` is only referenced by the unused route
handlers themselves. The frontend service file `domainRoutingApi.js`
exports group/rule/preset/template helpers but no doh-provider
functions; no Vue view imports a DoH-provider helper. The agent's
`websocket_agent_domain_routing.go` mentions doh_providers only in a
comment, not in code. The DB table holds 29 enabled provider rows as
static seed data with no runtime consumer.

Decision: do **not** wire the dead routes — surfacing an unused API
surface that no client uses creates security/audit complexity for no
benefit. The unused files (`doh_providers_api_routes.go`,
`doh_providers_repository.go`, `doh_providers_table.sql` migration)
should be removed in a future cleanup release. Tracked.

#### Defensive route constraints

Three remaining `{id}` placeholders received explicit type
constraints to make them robust against future registration-order
changes:

- `cmd/gateway/doh_providers_api_routes.go` — `{id:[0-9]+}` on
  `/api/v1/domain-routing/doh-providers/{id}` (DB column `id` is
  `integer`).
- `cmd/gateway/service_discovery_routes.go` — `{id:[0-9]+}` on
  `/api/v1/services/{id}` and the two sub-paths
  `/services/{id}/check-now` and `/services/{id}/health-history`
  (handler uses `strconv.Atoi`).
- `cmd/gateway/gateway_core_routes_admin.go` — UUID-style constraint
  `{id:[0-9a-fA-F-]{8,}}` on `/api/v1/oauth/providers/{id}` and
  `/api/v1/oauth/providers/{id}/test` (DB column `id` is `uuid`).

Routes that intentionally accept arbitrary strings (`/users/{id}`
where ID is text, `/backup/{name}`, `/ssl/config/{domain}`,
`/oauth/start/{provider}`, `/oauth/callback/{provider}`) were left
unconstrained — their static siblings depend on registration order,
which is documented in code comments where it matters (e.g.
`user_management_api.go` has the comment "MUST BE BEFORE
/api/v1/users/{id} to avoid routing conflict").

#### Verification

Sanity-pass test of all 14 endpoints returns the correct status:

- 200 for all GETs and POSTs that don't require body parameters
  (peers/openvpn-clients/ipsec-clients geo-graph, services/dashboard,
  commands/stats, users/stats, interfaces/role-mode-combinations,
  openvpn-overlay/exits/history, exit-pools, oauth/providers/config,
  domain-routing/doh-providers, doh-providers/reset)
- 200 for query-parameter endpoints (interfaces/autostart with
  agent_id, vpn/peers/lookup with public_key — handler reached;
  returns 404 with explanation when resource doesn't exist)

No "Invalid peer id" 400s anywhere in the audited surface.

#### Files modified

- `cmd/gateway/doh_providers_api_routes.go` — numeric `{id:[0-9]+}`
  constraint added defensively, even though the routes are not
  currently wired (file slated for removal in a future cleanup).
- `cmd/gateway/service_discovery_routes.go` — numeric `{id:[0-9]+}`
  on services routes including sub-paths.
- `cmd/gateway/gateway_core_routes_admin.go` — UUID-style constraint
  on oauth provider routes.

---

## v0.8.1.186 (2026-05-05)

### Backend route conflicts breaking geo views and other endpoints

User-reported: geo views under `/vpn/unified/connections/overview` and
`/vpn/unified/exits` failed with `HTTP 400: Invalid peer id`. Audit
revealed an entire bug class — dynamic `{var}` routes registered
before static-name siblings in gorilla/mux cause the dynamic to
catch the static path first, then fail in the handler when the
literal name doesn't parse as the expected ID type.

12 endpoints fixed in this release.

#### Routes fixed via numeric constraint `{id:[0-9]+}`

The first-match-wins behaviour of gorilla/mux only matches numeric
IDs against the dynamic route now, so static siblings at the same
path depth are reached as intended:

- `/api/v1/peers/{id}` — was catching `/peers/geo-graph`,
  `/peers/clone-move/preview`, `/peers/clone-move/execute`. Geo
  views (UnifiedConnectionsView, UnifiedExitPointsView) now load
  correctly.
- `/api/v1/interfaces/{id}` — was catching `/interfaces/autostart`,
  `/interfaces/role-mode-combinations`, `/interfaces/detect-mode`,
  `/interfaces/backfill-role-mode`.
- `/api/v1/exit-pools/{id}` and `/api/v1/exit-pools/{id}/members/{memberId}`
  — was catching `/exit-pools/assignments` and the `enable-all` /
  `disable-all` member sub-routes.
- `/api/v1/openvpn-overlay/exits/{id}` — was catching
  `/openvpn-overlay/exits/multi-delete`.
- `/api/v1/overlay/providers/{provider_id}` and `{peer_id}` — was
  catching `/overlay/providers/activate`, `/overlay/providers/import`.
- `/api/v1/commands/{id}` — was catching `/commands/stats`.

#### Routes fixed via UUID constraint `{peer_id:[0-9a-fA-F-]{8,}}`

`/api/v1/vpn/peers/{peer_id}` registered without constraint matched
`/vpn/peers/lookup` and `/vpn/peers/handshake` first, then handler
queried the database with peer_id="lookup" / "handshake" and got
`pq: invalid input syntax for type uuid: "lookup"`. Fixed by
restricting the dynamic to hex-with-hyphens of length 8 or more
(matches UUID format, doesn't match short literals).

#### Handler bug fixed in commands/stats

Separate from the routing class: `getCommandStatistics` SQL used
`AVG(EXTRACT(EPOCH FROM ...))` which returns SQL NULL when no
commands exist in the 24-hour window. The handler scanned NULL
into `float64` (non-nullable), causing the row scan to fail with
500. Wrapped both AVGs in `COALESCE(..., 0)` so empty results
return zero latency / duration instead of NULL.

#### Verification

Empirical test of all 17 audited endpoints (3 geo-graphs + 14
suspected route-conflict candidates) confirms each returns the
correct status code now: 200 for static endpoints with no required
input, 400 for endpoints that require query / body parameters
(handler reached, validation works), 404 for endpoints whose
existence depends on resource state. None return the bug-class
"Invalid peer id" anymore.

#### Files modified

- `cmd/gateway/command_tracking_api.go` — numeric constraint plus
  COALESCE for the AVG NULL handling.
- `cmd/gateway/exit_pool_handler.go` — numeric constraint on
  `{id}` and `{memberId}`.
- `cmd/gateway/gateway_core_routes_admin.go` — numeric constraint
  on `/api/v1/peers/{id}` and `/api/v1/interfaces/{id}`.
- `cmd/gateway/gateway_core_routes_network_access.go` — UUID
  constraint on `/api/v1/vpn/peers/{peer_id}`.
- `cmd/gateway/openvpn_overlay_api_routes.go` — numeric constraint.
- `cmd/gateway/overlay_provider_api_routes.go` — numeric constraint
  on `{provider_id}`.
- `cmd/gateway/overlay_providers_simplified_api.go` — numeric
  constraint on `{peer_id}`.
- `cmd/gateway/vpn_peers_api_routes.go` — UUID constraint on
  `{peer_id}`.

---

## v0.8.1.185 (2026-05-05)

### Fail-closed IPv6 leak prevention for WireGuard clients

Three independent gaps in WireGuard client config generation that
could allow IPv6 traffic to leak via the native interface when the
VPN was up. Closed in this release.

**Gap 1: split-tunnel profiles silently leaked IPv6.** When an admin
configured a Shielded peer with `server_networks` set (e.g.
`10.100.0.0/16`), the generated `[Peer] AllowedIPs` listed only the
specified IPv4 networks — `::/0` was missing. Result: client device
with native global IPv6 (mobile carrier, ISP) routed all v6 traffic
out the native interface, exposing the home address. This affected
all platforms (iOS WG, Android WG, Linux wg-quick, macOS WG,
wireguard-windows) because the leak is at the routing-decision
layer, not platform-specific.

**Gap 2: split-tunnel profiles silently dropped excluded networks.**
The excluded-networks subtraction in
`cmd/gateway/wireguard_client_config.go` was gated on a strict
equality check `if config.AllowedIPs == "0.0.0.0/0, ::/0"`. Any
other configuration — including split-tunnel — had its
`peer_bypass_networks` entries silently ignored. An admin who set
v6 excluded networks on a split-tunnel peer got no effect.

**Gap 3: tunnel-without-v6-source had no fail-closed mechanism.**
If a WireGuard interface had no `server_network_ipv6` configured
(or future interfaces were created without it), client tunnels had
no IPv6 source address. Without `::/0` in AllowedIPs the client
routed v6 to native; with `::/0` the kernel would attempt to use
the tunnel for v6 but had no source — better fail-closed behaviour
than a silent leak.

#### Fix

Three coordinated changes:

- `cmd/gateway/wireguard_client_config.go`: default-claim `::/0` in
  AllowedIPs for any non-router peer that does not already have it.
  When the tunnel has IPv6 → traffic flows normally. When the
  tunnel lacks IPv6 source → kernel returns EADDRNOTAVAIL on
  connect → apps fall back to IPv4 via Happy-Eyeballs. On mobile
  clients (NEPacketTunnelProvider, VpnService) the tunnel-claim is
  honored and v6 is dropped silently if the tunnel can't deliver.
  No leak via native interface in any case.

- `cmd/gateway/wireguard_client_config.go`: replace the strict
  equality gate on excluded-networks subtraction with an
  unconditional call to the new helper that applies subtraction to
  whatever AllowedIPs has been computed — full-tunnel, split-tunnel,
  or any mixed configuration.

- `cmd/gateway/cidr_utils.go`: new helper
  `applyExcludedNetworksToAllowedIPs(currentAllowed, excluded)` that
  parses the existing AllowedIPs into per-family lists, subtracts
  family-matched excluded prefixes from each existing prefix via
  binary CIDR-split, and recombines. Preserves split-tunnel
  semantics correctly. The previous `calculateExcludedAllowedIPs`
  is kept and marked deprecated for any future caller that wants
  full-tunnel-minus-excluded as base.

- `cmd/gateway/cidr_utils_test.go` (new): 8 test cases covering the
  edge cases — no excludes, full-tunnel + v6 exclude, split-tunnel
  + v6 exclude (preserves v4 split), v4-only + v6 exclude (no
  match), mixed-family excludes, exclude outside split scope, empty
  AllowedIPs, and a v6-CIDR-split fragment-count check that
  verifies the excluded prefix never appears in any output
  fragment.

#### User-facing semantics

- A user who explicitly wants a v6 prefix to bypass the tunnel can
  add it as an Excluded Network in the UI — the subtraction below
  honors the choice and removes the prefix from `::/0` via
  CIDR-split, so traffic to that prefix is routed via the native
  interface (admin-chosen leak, opt-in).

- An existing client that already has `0.0.0.0/0, ::/0` keeps
  exactly that AllowedIPs string — no change.

- A split-tunnel client whose AllowedIPs was `10.100.0.0/16` will
  now generate `10.100.0.0/16, ::/0` on next config download. The
  split for IPv4 is preserved; IPv6 is now claimed by the tunnel
  for fail-closed leak prevention. No connectivity loss for IPv4
  destinations; previously-leaked IPv6 traffic now goes through
  the tunnel (or is black-holed if the tunnel has no v6 capacity).

#### Verification

```
=== RUN   TestApplyExcludedNetworksToAllowedIPs
--- PASS: ... (7 sub-tests)
=== RUN   TestApplyExcludedNetworksToAllowedIPs_v6Split
--- PASS: TestApplyExcludedNetworksToAllowedIPs_v6Split
PASS    github.com/hoep/privycs/cmd/gateway   0.008s
```

DB audit run before this release:

- 0 active client / overlay_clients peers on IPv6-enabled
  interfaces missing v6 host IP in their `allowed_ips` (drift
  vector 1, the leak case for `[Interface] Address` derivation)
- 0 v6 excluded networks currently configured in production
  (`peer_bypass_networks.network_type='excluded'`), confirming the
  CIDR-subtraction path was previously untested in live traffic
- 64 upstream-provider peers on `<overlay-providers WG interfaces>2` (v4-only
  interface) with `0.0.0.0/0, ::/0` AllowedIPs — by design for
  encapsulation routing, not a leak vector

#### Files modified

- `cmd/gateway/cidr_utils.go` (+78 / -0): new helper
  `applyExcludedNetworksToAllowedIPs`
- `cmd/gateway/wireguard_client_config.go` (+38 / -25): default
  `::/0` claim plus unconditional excluded-subtraction
- `cmd/gateway/cidr_utils_test.go` (+95, new): 8 test cases

---

## v0.8.1.184 (2026-05-05)

### IPv6 Leak Prevention for OpenVPN — Phase 1 follow-up + Phase 2

This release supersedes v0.8.1.183, whose GitHub release artifacts
were built from the previous commit due to a CI tag-push sequencing
issue and therefore did not contain the Phase 1 code. Use v0.8.1.184
as the first shippable build of the IPv6 leak prevention work.

#### Critical: missing IPv6 return route in cross-protocol exit namespaces

After v0.8.1.183 was deployed, OpenVPN-shielded clients on dual-stack
interfaces lost IPv6 reachability altogether: SYN packets reached the
upstream WG provider, SYN-ACKs arrived back at the exit namespace,
but no reply ever made it back to the client. Discovered via packet
capture on both sides of the namespace veth pair.

Root cause: cross-protocol routing (commit `777930c1`) added the
**source-side** `from <client_v6> lookup xproto_client_<peer>` rule
in Step 2b but never added the **return-side** route inside the exit
namespace. WireGuard and IPSec call into a different routing handler
that already wires the v6 return route; OpenVPN relied on Step 4
(IPv4 only) and skipped IPv6 silently.

Symptom only became visible after the v0.8.1.183 startup re-applied
Step 2b on already-connected clients, locking outbound to the
namespace path while the symmetric return route was still absent.

Fix:

- New helper `ensureNamespaceReturnRouteIPv6(namespace, subnet, peerID)`
  in `cmd/agent/websocket_agent_overlay_client_routing.go` — adds
  `<client_subnet>/64 via <host-veth-link-local> dev v1-<peerID>`
  inside the exit namespace. Idempotent.
- Step 4a in `cmd/agent/websocket_agent_cross_protocol_routing.go`
  resolves the connected client's IPv6, derives the `/64`, and calls
  the new helper symmetric to Step 4 (IPv4).
- `ReconcileOVNIPv6ReturnRoutes()` runs once after agent startup
  completes both overlay startup sequences. Iterates every `v0-N`
  veth on the host, finds its peer namespace via `link-netns`, and
  ensures every OpenVPN tun's `/64` prefix has a return route. This
  is the backstop for already-connected clients whose cross-protocol
  routing command isn't re-emitted by the gateway after a reboot.

This fix applies to both `an overlay-clients OpenVPN interface` (`<OVPN shielded ULA>/64`) and
`a server-role OpenVPN interface` (`<OVPN mobile ULA>/64`), and to any future OpenVPN
interface with a `server_network_ipv6` configured.

#### Phase 2 — IPv6 excluded networks for OpenVPN

OpenVPN does **not** support `net_gateway` as the gateway parameter
of `--route-ipv6` in mainline 2.6 or 2.7 — verified by reading
`init_route_ipv6()` in the OpenVPN source on `release/2.7`, the
`vpn-network-options.rst` man page, and ticket #1161. A patch
proposing the missing piece exists at
`patchwork.openvpn.net/.../20211123083758...fkooman@tuxed.net/`
(state: Changes Requested since 2022, never re-submitted) and
introduces a separate keyword **`net_gateway_ipv6`**.

This release emits `push "route-ipv6 <prefix> net_gateway_ipv6"`
for IPv6 excluded networks. Behaviour by client build:

- Patched build (rare today): routes the prefix via the client's
  local IPv6 default gateway, bypassing the tunnel as the admin
  intended. Home or mobile IPv6 becomes the apparent source for
  destinations in the excluded prefix — that is what "exclude"
  means.
- Mainline OpenVPN 2.6 / 2.7 / OpenVPN3-based clients (incl. iOS &
  Android OpenVPN Connect): unknown keyword, directive is rejected
  with a soft warning and skipped. Traffic to the excluded prefix
  falls back under the catch-all `route-ipv6 ::/0` already pushed
  for shielded profiles, so it goes through the tunnel — the
  safer failure mode.

The stale frontend comment in
`frontend/src/components/peers/ExcludedNetworkSelector.vue` was
updated to describe this honestly.

#### Files modified

- `cmd/agent/websocket_agent_overlay_client_routing.go` (+157)
  — new `ensureNamespaceReturnRouteIPv6`,
  `ReconcileOVNIPv6ReturnRoutes`, and
  `discoverOpenVPNTunIPv6Prefixes` helpers.
- `cmd/agent/websocket_agent_cross_protocol_routing.go` (+23)
  — Step 4a wires up the v6 return route per-client.
- `cmd/agent/websocket_agent.go` (+8) — invokes the reconciliation
  backstop after both overlay startup sequences complete.
- `cmd/agent/websocket_agent_openvpn_client.go` (~22) —
  `net_gateway_ipv6` emission for IPv6 excluded networks; doc-block
  describing the OpenVPN protocol limitation and ticket #1161
  context.
- `frontend/src/components/peers/ExcludedNetworkSelector.vue` (~19)
  — honest comment about Phase 2 OpenVPN behaviour.

#### Operational note for v0.8.1.183

The v0.8.1.183 GitHub release page should be edited to mark its
artifacts as superseded — `gh release edit v0.8.1.183 --notes
"Superseded by v0.8.1.184 — release artifacts of v0.8.1.183 were
built from the wrong commit (a33ffce8) due to a tag-push sequencing
issue, and do not contain the Phase 1 code. Use v0.8.1.184 instead;
its binaries include both Phase 1 and the namespace return route
fix discovered shortly after deployment."` — so external consumers
download the working binaries.

---

## v0.8.1.183 (2026-05-05) -- Superseded by v0.8.1.184

### IPv6 Leak Prevention for OpenVPN — Phase 1

Closes the IPv6 leak observed when an OpenVPN client connected to a
shielded interface but `whatsmyip.com` reported the home ISP IPv6
instead of the VPN exit. Three independent gaps fed the same
symptom; this release closes all three for OpenVPN. WireGuard and
IPSec follow in subsequent releases.

**Gap 1 — DB drift on existing clients.** The agent-side CCD push
already derived a per-client IPv6 from the IPv4 last octet and
wrote `ifconfig-ipv6-push` into the .ovpn / CCD file, but the
gateway DB column `openvpn_clients.assigned_ip_ipv6` stayed NULL
for clients created before that derive logic landed. Anything that
read the DB column (nginx ACL, audit queries, leak diagnostics)
saw a misleading "no IPv6" picture.

`cmd/gateway/openvpn_ipv6_backfill_migration.go` runs on every
gateway startup, derives the same IPv6 the CCD already pushes, and
writes it into the DB column. Idempotent; only touches NULL rows
on IPv6-enabled interfaces. v0.8.1.183 backfilled 6 rows on the
production DB on first run, including the affected client and
a shielded client.

**Gap 2 — backend never auto-derived IPv6 on create.** The four
client-create modals had asymmetric behaviour: AddExtendedClientModal
auto-filled IPv4 but only had a placeholder hint for IPv6;
AddSimpleClientModal / AddSimpleClientTemplateModal /
AddFromTemplateClientModal had no IP fields at all and relied on
the server to assign. Result: every client created via a Simple-
flavour modal landed in the DB with NULL `assigned_ip_ipv6`
regardless of interface IPv6 capability.

`cmd/gateway/openvpn_clients_api.go:HandleCreateOpenVPNClient` now
auto-derives IPv6 server-side whenever the parent interface has
`server_network_ipv6` set and the request didn't include an
explicit IPv6. The derive matches `buildOpenVPNCCDIPv6Fields` so
the DB row, the CCD push, and the .ovpn config all carry the
same IPv6.

**Gap 3 — no client-side IPv6 leak prevention pushed.** The CCD
already emitted `ifconfig-ipv6-push` when the interface had IPv6,
but it never told the client what to do with destinations not
covered by the assigned IPv6 prefix. With redirect-gateway only
emitted for `overlay_clients` role, IPv6 traffic on other roles
fell through to the native interface and leaked the home address.
Clients on interfaces *without* IPv6 had no leak protection at
all.

CCD now carries an explicit IPv6 policy:
- Interface has `server_network_ipv6` set:
  `push "route-ipv6 ::/0"` (force all IPv6 into the tunnel; if the
  agent has no global IPv6 to NAT to, packets die at the agent — no
  leak)
- Interface has no `server_network_ipv6`:
  `push "block-ipv6"` (client installs reject-routes for ::/0
  outside the tunnel — apps fall back to IPv4)

The agent-side renderer in
`cmd/agent/websocket_agent_openvpn_client.go` writes the right
directive based on two new CCD fields the gateway sets.

**Gap 4 (frontend) — IPv6 auto-fill only in placeholder.** The IPv6
input on AddExtendedClientModal showed the suggestion as a
placeholder hint but never wrote it into formData. Now mirrors the
IPv4 path: `suggestedIPv6` is computed alongside `suggestedIP`,
bound to the input's placeholder, AND written into
`formData.static_ip_ipv6` so the create payload carries it.

**Files modified:**

- `cmd/gateway/openvpn_ipv6_backfill_migration.go` (new) — backfill
  ensure-function + `derivePerClientIPv6` helper.
- `cmd/gateway/gateway_core_constructor.go` — wires the backfill
  into the gateway boot sequence.
- `cmd/gateway/openvpn_clients_api.go` — server-side auto-derive
  on create + IPv6 policy in CCD push.
- `cmd/agent/websocket_agent_openvpn_client.go` — emits
  `push "block-ipv6"` or `push "route-ipv6 ::/0"` based on the
  new CCD fields.
- `frontend/src/components/openvpn/AddExtendedClientModal.vue` —
  IPv6 next-free auto-fill mirrored from the IPv4 path.

**What's NOT in this release (Phase 2):**

- WireGuard equivalent (AllowedIPs `::/0` minus excluded; PostUp
  block-rule on no-v6 interfaces).
- IPSec equivalent (traffic selector `::/0` policy + iOS
  `IncludeAllNetworks=true` on mobile profiles).
- Per-agent global-IPv6 capability gate (currently the policy is
  decided at interface level only; agents without global IPv6
  send `route-ipv6 ::/0` and packets die at the agent — no leak,
  but no functional public IPv6 either).

**Verification:**

- Gateway build clean at v0.8.1.183 build #2212, agent at
  v0.8.1.183 build #1272.
- Backfill log on first restart:
  `[openvpn_ipv6_backfill] completed: backfilled 6/6 candidate row(s)`
- DB confirms `the affected client → <OVPN shielded ULA>`,
  `a shielded client → <OVPN shielded ULA>`.
- Re-running the backfill on a clean DB yields 0/0 (idempotent).

---

## v0.8.1.182 (2026-05-04)

### Hotfix: Ship Missing `generatePKCS12BundleWithOptions`

The v0.8.1.181 release commit landed the call site of a new
`generatePKCS12BundleWithOptions(...)` helper in
`ipsec_mobile_profiles_api.go:340` but failed to commit the helper
itself in `ipsec_pki_crypto.go`. Local builds passed because the
function lived in the working tree; CI's GoReleaser checked out the
clean tag and saw `undefined: generatePKCS12BundleWithOptions`,
killing the release pipeline.

This hotfix commits the missing helper. No new feature work — just
the function definition that should have shipped in v0.8.1.181.

**The helper itself** (was already in the working tree):

`generatePKCS12Bundle` becomes a one-line wrapper that calls
`generatePKCS12BundleWithOptions(..., includeCA: true)`. The new
function adds an `includeCA bool` parameter that controls whether
the CA certificate is embedded as a chain certificate inside the
PKCS#12 bundle. The macOS-mobileconfig path now passes
`includeCA: false` so the CA is delivered only via the
`com.apple.security.root` payload — duplicate import on macOS
Sequoia was triggering `CSSMERR_CSP_INVALID_KEYATTR_MASK` and
silently dropping the private key, leaving `scutil --nc list`
empty even though the profile installed successfully.

**Process note**: this kind of half-committed-refactor bug is
detectable with `git status --porcelain` before tag, or with a
`goreleaser build --snapshot --clean` dry run that mirrors what
CI does. Worth wiring into the release script.

---

## v0.8.1.181 (2026-05-04)

### macOS-embedded `.mobileconfig` no longer ships OS-level OnDemand

Privycs Mac Pro v0.9.14.52+ drives Connect-on-Demand from the app itself via `NetworkMonitor` + `Settings.ConnectOnDemand`. The `OnDemandEnabled = 1` / `OnDemandRules` block we inherited from the iOS template (where it makes sense — iOS Privycs has no app-level CoD yet) caused two OnDemand handlers to fight over the same VPN service on macOS, producing flapping connects.

`cmd/gateway/ipsec_mobile_profiles.go`:

- `MobileProfileParams` gains a `SuppressOSOnDemand` flag. When true, `generateIOSMobileConfig` sets `iosTemplateData.HasOnDemandRules = false` and the resulting `.mobileconfig` skips the OnDemand block entirely.

`cmd/gateway/ipsec_mobile_profiles_api.go`:

- `buildSignedMacOSMobileConfig` sets `params.SuppressOSOnDemand = true` before calling `generateIOSMobileConfig`. iOS profile generation (the standalone iOS-endpoint, not the embed) leaves `SuppressOSOnDemand` at its zero default (false), so the iOS-side OnDemand behaviour is unchanged.

Existing macOS users need to remove the previous profile (`sudo profiles remove -p com.privycs.vpn.profile.<uuid>`) and re-import the .sswan to pick up the new variant. Old profile keeps the OnDemand block until removed.

---

## v0.8.1.180 (2026-05-04)

### macOS Sequoia install fix — strip CA chain from the embedded macOS PKCS#12

`v0.8.1.179` shipped a server-signed `.mobileconfig` embedded in the `.sswan` so the Privycs Mac Pro install dialog reads "Verified". Install completed and the profile registered at system scope, but on Sequoia 15.x `scutil --nc list` came back empty afterwards — the VPN payload validated (mdmclient `validation OK = 1: domain com.apple.vpn.managed`) but never materialised as a network service. Diagnostic via `log show --predicate 'subsystem == "com.apple.configurationprofiles"'` showed four `CSSM Exception: -2147415780 CSSMERR_CSP_INVALID_KEYATTR_MASK` errors during keychain ingestion — the symptom of a private-key import silently failing.

Root cause (cross-referenced with strongSwan's Apple-IKEv2 doc and Apple Developer Forums thread 741059): our `.mobileconfig` carried the CA cert twice — once via the standalone `com.apple.security.root` trust-anchor payload AND again as a chain certificate inside the PKCS#12 bag. Sequoia's tightened keychain-import path treats the second copy as a duplicate-attribute conflict and silently drops the entire P12's private-key import — taking the IKEv2 service down with it.

`cmd/gateway/ipsec_pki_crypto.go`:

- New `generatePKCS12BundleWithOptions(... includeCA bool)` extends the existing `generatePKCS12Bundle` with explicit control over CA-chain inclusion in the P12 bag. Default `includeCA=true` keeps the existing behaviour for every consumer that is NOT a macOS-embed (Android — the strongSwan KeyChain install needs the chain — and Windows — `Import-PfxCertificate` happily takes the chain).

`cmd/gateway/ipsec_mobile_profiles_api.go`:

- `generatePKCS12ForConnectionWithOptions` mirror on the Gateway-method side.
- `HandleDownloadIPSecAndroidProfile` generates a SECOND PKCS#12 (no CA chain) specifically for the macOS-embed path, hands it to `buildSignedMacOSMobileConfig` via a copied `params`, then signs and base64-encodes the resulting .mobileconfig before embedding under the `macos_signed_profile` field. The Android-profile P12 the .sswan emits at the top level is unchanged — Android still gets the CA chain inside the P12 because its KeyChain install dialog needs it.

The "supervised flags" hypothesis explored briefly during diagnosis (suspecting `IncludeAllNetworks` / `OnDemandEnabled` triggered MDM-supervision-only restrictions on Sequoia) was reverted: the mdmclient log explicitly logged `validation OK = 1` for the VPN payload, so the supervised flags were NOT the rejection vector.

**Verified on Sequoia 15.x**: profile install at system scope, no `CSSMERR_CSP_INVALID_KEYATTR_MASK` log entries during ingestion, `scutil --nc list` shows the VPN service afterwards. Privycs Mac Pro client's pre-flight Up() check then matches and the IKEv2 tunnel comes up via `scutil --nc start`.

---

## v0.8.1.179 (2026-05-04)

### macOS desktop IPSec — server-signed `.mobileconfig` embedded in `.sswan`

Closes the "Unsigned Profile" warning that the Apple System-Settings install dialog showed for Privycs Mac Pro users importing an `.sswan` and letting the desktop client generate its own `.mobileconfig`. The gateway now signs the macOS-flavored profile with the same Let's Encrypt S/MIME cert the iOS endpoint uses and embeds it inline in the `.sswan` as a base64 `macos_signed_profile` field. Privycs Mac Pro v0.9.14.50+ writes those bytes to disk verbatim and hands them to System Settings, where the dialog now reads "Verified".

**Server side** — `cmd/gateway/ipsec_mobile_profiles.go` and `cmd/gateway/ipsec_mobile_profiles_api.go`:

- `SSWANProfile` and `MobileProfileParams` gain a `MacOSSignedProfileBase64` field. The Android-profile handler builds a complete iOS-style `.mobileconfig` (which the Apple IKE stack honours identically on iOS and macOS) via `generateIOSMobileConfig`, signs it with `signMobileConfig`, base64-encodes, and stamps it onto `params` so `generateAndroidSSWANProfile` carries it through to the wire JSON.
- A new helper `buildSignedMacOSMobileConfig` wraps the generate-then-sign sequence and returns an error when signing actually failed (cert missing, openssl smime broken). Callers treat that as "no embed, fall through to client-side generation" — we never ship an unsigned profile under the `macos_signed_profile` field.
- The Android handler also pre-fills `params.DomainSuffixes` / `params.DoTServerName` so the embedded macOS profile carries the same DoT and SupplementalMatchDomains payloads the iOS one does.

**Client expectations:**

The `macos_signed_profile` field is `omitempty` on the JSON side and unknown to clients older than v0.9.14.50; non-macOS clients ignore it. There's no compatibility risk for existing Android or older-Mac users — the worst case is the new field being downloaded and ignored.

**Verified:**

- Gateway builds clean at v0.8.1.179.
- Smoke test against an existing IPSec connection emits an `.sswan` containing both the standard fields and a non-empty `macos_signed_profile` of ~5–8 KB depending on cert chain length when the signing cert is present.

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

Wires the RFC 8784 PPK material introduced for IPSec interfaces in v0.8.1.173 through to the Privycs Android client via the `.sswan` mobile profile.

**Server side** — `cmd/gateway/ipsec_mobile_profiles_api.go` and `cmd/gateway/ipsec_mobile_profiles.go`:

- `connectionProfileData` gains `PPKID` / `PPKSecret` fields. The `loadConnectionProfileData` SELECT now also reads `ii.pq_safe`, `ii.ppk_id`, `ii.ppk_secret_encrypted`, and `ii.agent_id`.
- When the source interface is flagged `pq_safe = true` and both `ppk_id` and `ppk_secret_encrypted` are populated, the gateway decrypts the secret server-side via `agentKeyManager.DecryptWithAnyAgentKey` and copies the cleartext into the profile data. Decryption failure logs a warning and falls back to omitting the PPK fields rather than aborting the profile download — clients still get a working profile, just without RFC 8784 mixin.
- `MobileProfileParams` and `SSWANLocal` carry the PPK fields through to the JSON renderer. `generateAndroidSSWANProfile` emits `ppk_id` and `ppk_psk` in the `local` block of the `.sswan` (both `omitempty` so legacy profiles stay unchanged).
- `HandleDownloadIPSecAndroidProfile` post-assigns `params.PPKID` / `params.PPKSecret` from the loaded connection data. The iOS `.mobileconfig` and any future Windows profile path are intentionally not touched — neither Apple's NEVPN nor Microsoft's IKEv2 stack implements RFC 8784, so emitting PPK there would be wasted bytes.

**Client side** — already in `privycs-vpn` repo `android/app/src/main/java/com/privycs/vpn/service/IpSecTunnel.kt`:

- `SswanConfig.local` Kotlin model has `ppkId` / `ppkPsk` fields with `@SerialName("ppk_id")` / `@SerialName("ppk_psk")` matching the wire JSON.
- `buildVpnProfile()` checks both fields are non-empty and calls `profile.setPPKId()` / `profile.setPPKPsk()` against the vendored strongSwan patch in `android/vendor/strongswan`. The setters propagate via `SettingsWriter` → JNI → `libcharon`.

**Audit findings addressed in this release:**

- The PQ block in `loadConnectionProfileData` was previously placed between `Scan()` and the `err` check, which was harmless but violated the "errors first" convention. Reordered so the err-check now precedes any consumption of scanned values.
- `agent_id` was over-defensively typed as `sql.NullString` despite being `NOT NULL` in the `ipsec_interfaces` schema. Changed to plain `string`.

**Documentation:**

`web/public/docs/pq-safety.md` matrix updated: Android IPSec PPK moves from "Verify" to "PQ-Safe" with a footnote noting that live `swanctl --list-sas | grep ppk=` confirmation on a real device is the remaining acceptance step. Roadmap entry rewritten accordingly to point at the live test rather than at code work.

**Verified:**

- Gateway builds clean at v0.8.1.176, schema migration runs idempotently on restart (`[ipsec_pq_safe_migration] IPSec PQ-Safe schema migration completed`).
- Smoke test against an existing IPSec connection on a non-pq_safe interface returns HTTP 200 with a valid `.sswan` body and zero `ppk_*` fields (omitempty correctly suppresses empty values).

---

## v0.8.1.175 (2026-05-04)

### IPSec Wizard Agent Display Bug + PQ-Safe in Wizard & Expert Mode

Two related issues with the IPSec interface creation flow surfaced during testing:

**Bug — Wizard Step 1 agent dropdown unselectable.** The `IPSecSetupWizardModal.vue` rendered the Target-Agent dropdown using `agent.agent_id` for the visible label, but `/api/v1/agents` returns each agent as `{id, ...}` without an `agent_id` field. The result: each row in the dropdown showed only the green status dot with no name, so the user could not identify which row to click — looked like 3 unselectable green dots. Fixed by reading both fields with a fallback (`agent.agent_id || agent.id`) on the MenuButton label, the MenuItem labels and the Step-5 review row.

**Gap — PQ-Safe toggle missing from both Wizard and Expert Mode.** The v0.8.1.173 release added the toggle only to the standalone IPSec creation page (`views/vpn/ipsec/AddIPSecInterface.vue`), not to the two modals launched from `UnifiedAddInterfaceModal.vue` (Wizard and Expert Mode). Operators creating an IPSec interface through the unified entry point had no way to enable PQ-Safe.

**Files modified:**
- `frontend/src/components/vpn/ipsec/IPSecSetupWizardModal.vue` — agent display fallback at the MenuButton label, MenuItem labels and Step-5 review; PQ-Safe toggle block added to Step 1 (Basic) right after IKE Version, with `pq_safe: false` default in formData and `pq_safe` included in the payload; Step-5 review badge.
- `frontend/src/components/vpn/ipsec/IPSecExpertModeModal.vue` — PQ-Safe toggle block added to Tab 4 (Security & Options) below the existing MOBIKE / Autostart toggles, same default-off + payload wiring + warning copy as the other surfaces.

**Behavioural verification:**
- Wizard agent dropdown: clicking the dropdown now shows agent names with the green/grey connection-status dot.
- Wizard Step 1: the PQ-Safe toggle appears below IKE Version with the strongSwan-only warning shown when enabled.
- Expert Mode Tab 4: the PQ-Safe toggle appears below MOBIKE/Autostart with the same warning.
- Both surfaces now POST `pq_safe: true|false` in the create-interface payload, which the gateway already handles since v0.8.1.173.

---

## v0.8.1.174 (2026-05-04)

### Unified Exit Point Edit Buttons (Issue #8)

Reported in GitHub issue #8: clicking the edit button on either a WireGuard or OpenVPN exit row in `/vpn/unified/exits` failed silently with `Failed to identify peer` (WG) or `Could not extract exit/provider ID from` (OpenVPN). Both branches assumed `item.id` was a prefixed string (`peer-N` / `wg-N` / `ovpn-N`) or a number, but the unified `/api/v1/vpn/exits` endpoint returns `id` as a **bare numeric string** (`"1452804"`) with no prefix. The regex match failed, the numeric-fallback branch only triggered for `typeof === 'number'`, and the ID extraction silently returned `undefined`.

The OpenVPN branch had a second bug: it required `item.provider_id` to be present on the row, but `/api/v1/vpn/exits` does not expose that field — only `interface_id`. The handler refused to open the modal even when the exit ID extraction succeeded.

**Fix in `UnifiedExitPointsView.vue`:**
- New `extractNumericId(item, prefixRegex)` helper that handles all three input shapes (geo-graph prefixed string, geo-graph numeric `original_id`, unified-list bare numeric string). Round-trips the parsed integer through `String()` to reject ambiguous inputs.
- Both `openWgEditModal` and `openOvpnEditModal` use the helper instead of inline regex+typeof gymnastics.
- The OpenVPN handler now resolves `provider_id` server-side: it calls `getExit(exitId)` to fetch the full exit record (which includes the linkage), then calls `getProvider(provider_id)`. Falls back to scanning all providers if the per-id lookup fails.

**Verified:**
- WG exit row → `id: "1452804"` → `peerId = 1452804` → `GET /api/v1/peers/1452804` → modal opens with the full peer record.
- OpenVPN exit row → `id: "5"` → `exitId = 5` → `GET /api/v1/openvpn-overlay/exits/5` → reads `provider_id`, fetches provider, modal opens with both records.

Closes #8.

---

## v0.8.1.173 (2026-05-04)

### Post-Quantum Safe IPSec via RFC 8784 PPK (opt-in)

Adds an opt-in PQ-Safe toggle on IPSec interface creation. When enabled, the gateway generates a 256-bit Postquantum Preshared Key (PPK) on interface create, encrypts it with the gateway master key, and pushes it to the agent at start time. strongSwan mixes the PPK into the IKE_AUTH key derivation alongside the classical (EC)DH agreement, so the tunnel stays confidential as long as either input remains unbroken — the same defence-in-depth pattern WireGuard uses by default via Noise IKpsk2.

**Why this exists**: Classical IKEv2 key agreement (ECP384 / ECP256 / MODP2048) is broken by Shor's algorithm against a sufficiently large quantum computer. Traffic recorded today could in principle be decrypted later — the Harvest-Now-Decrypt-Later threat. RFC 8784 PPK defends against this without requiring full PQ KEM support in the IKE library.

**Files modified**:
- `migrations/130_ipsec_pq_safe.sql` and `cmd/gateway/ipsec_pq_safe_migration.go` — adds `pq_safe`, `ppk_id`, `ppk_secret_encrypted` columns to `ipsec_interfaces`.
- `cmd/gateway/ipsec_ppk_helpers.go` — `generateIPSecPPK()` (256-bit hex secret + identifier) and `encryptForAgent()` wrapper.
- `cmd/gateway/ipsec_interfaces_api.go` — accepts `pq_safe` on create, persists PPK material, decrypts and pushes it on interface start.
- `cmd/gateway/ipsec_types.go` — extends `IPSecInterfaceStatus` with `PQSafe`/`PPKID`/`PPKSecretEncrypted`; extends `CreateIPSecInterfaceRequest` with `PQSafe`.
- `cmd/agent/ipsec_config_generator.go` — extends `SwanctlAuth` with `PPKID` and `PPKRequired`; `writeAuth` emits `ppk_id` / `ppk_required` lines; `writeSecret` handles `Type: "ppk"` with raw `0x`-prefixed hex (no quotes).
- `cmd/agent/ipsec_commands.go` — extends `IPSecCommandRequest` with `PPKID` / `PPKSecret`; `buildSwanctlConfigFromRequest` emits PPK secret block plus local/remote auth attributes when set.
- `frontend/src/views/vpn/ipsec/AddIPSecInterface.vue` — PQ-Safe toggle on Step 4 (Advanced) with a strongSwan-only compatibility warning, plus a summary line on Step 5.

**Compatibility & operational notes**:
- Compatible with strongSwan ≥ 5.9.6 on both ends. iOS native VPN and Windows IKEv2 do **not** support PPK and would fail to connect to a PQ-Safe interface, hence default-off.
- The PPK identifier is sent in the IKE_AUTH PPK_IDENTITY notify (public). The 256-bit secret is stored AES-256-GCM-encrypted in the database, decrypted server-side only at swanctl push time, and never persisted in cleartext on the agent.
- Existing interfaces are unaffected — they keep `pq_safe = false` and behave exactly as before.
- Backups carry the encrypted secret; restoring on a gateway with a different master key requires recreating the PQ-Safe interface.

### HNDL Status Documented Per Protocol

All three protocol guides now carry an explicit "Post-Quantum Status (Harvest-Now-Decrypt-Later)" section so administrators can match expectations to reality:

- `vpn-wireguard.md` — confirmed PQ-Safe by default since v0.8.1.159 via Noise IKpsk2.
- `vpn-ipsec.md` — PQ-Safe opt-in per interface via RFC 8784 PPK; new dedicated section covering the threat model, the toggle, the compatibility matrix, and PPK rotation.
- `vpn-openvpn.md` — currently classical-only; tls-crypt-v2 and OpenSSL OQS-provider hybrid PQ KEM in TLS are on the roadmap but not in this release.

---

## v0.8.1.172 (2026-05-04)

### Audit Log User Column Overflow

Long emails in the Audit Log table grew past the column header and pushed the layout sideways. Added a hard width cap on the User cell, truncate the visible text, and surface the full address as a `title` attribute so hovering reveals the original. Emails get a smart `head…@domain` abbreviation; non-emails fall back to a length cap with ellipsis.

**Files modified:**
- `frontend/src/views/AuditLogView.vue` — `formatUserDisplay()` helper, `max-w-[14rem]` + `truncate` on the User cell, full identifier on hover.

### Per-Peer GET Endpoint

`GET /api/v1/peers/{id}` now returns a single peer with the same field shape as the list endpoint. The unified exit-point edit flow uses it to skip the full-list scan; saves one O(N) scan per edit click.

**Files modified:**
- `cmd/gateway/peers_api.go` — new `HandleGetPeer` handler.
- `cmd/gateway/gateway_core_routes_admin.go` — registered `GET /api/v1/peers/{id}` (alongside existing PUT/DELETE on the same path).
- `frontend/src/views/vpn/unified/UnifiedExitPointsView.vue` — `openWgEditModal` now calls the per-id endpoint.

### IPSec Edit Wire-Up in Unified View

Clicking edit on an IPSec exit-point row in the unified view used to log a console warning and do nothing. Now navigates to `/vpn/ipsec/clients/exitpoints?highlight=<id>`, scrolls the row into view, and rings it for four seconds so the user can see which connection they're operating on. IPSec connections live behind their own API surface (different field shape, no `dns_only` column on the unified exits view, separate edit dialogs), so a deep link is the right hand-off rather than embedding a degraded copy.

**Files modified:**
- `frontend/src/views/vpn/unified/UnifiedExitPointsView.vue` — `handleExitPointClick` IPSec branch + new `openIPSecEditTarget`.
- `frontend/src/views/vpn/ipsec/IPSecClients.vue` — `applyHighlightFromQuery()`, ring class on the matching row, scroll-into-view on first paint.

### Status Pill + Country Chip in Shared Peer Edit Modal

Restored the quick-glance pill the old minimal unified modal exposed: a single row at the top of the dialog showing `Connected`/`Disconnected` with the matching country flag and code on the right. Renders only when the peer record carries those fields, so editors opened from PeersView (where country isn't always populated) don't show an empty chip.

**Files modified:**
- `frontend/src/components/peers/WireGuardPeerEditModal.vue` — added the pill block, imported `FlagIcon`.
- `frontend/src/views/vpn/unified/UnifiedExitPointsView.vue` — enrich the fetched peer with `country_code` from the matching unified-exits row before opening the modal.

---

## v0.8.1.171 (2026-05-04)

### Unified Exit-Point Edit Dialog — Shared Modal Across Both Views

The exit-point edit dialog under `/vpn/unified/exits` was a stripped-down inline copy of the protocol-specific peer edit dialog. The two surfaces drifted: the unified row showed a `DNS` badge based on `dns_only`, but the unified edit dialog never copied `dns_only` into its form object, so the toggle was always off when the dialog opened. Saving from the unified dialog would then silently flip the flag back to `false` on the next save.

Replaced the inline minimal modal in `frontend/src/views/vpn/unified/UnifiedExitPointsView.vue` with the shared `WireGuardPeerEditModal.vue` component used by `/vpn/wireguard/peers/exitpoints`. The unified view now fetches the full peer record from `GET /api/v1/peers` when the user clicks edit, so the shared modal sees the same field shape PeersView gives it (peer_type, user_id, allowed_ips, peer/server_networks, persistent_keepalive, interface_role, dns_only, etc.).

**DNS Only toggle parity:**
- Added `dns_only` field, populator and toggle UI to `WireGuardPeerEditModal.vue` (just above Persistent Keepalive); included in PUT payload.
- Added the same toggle to the inline edit modal in `PeersView.vue` so the protocol-specific view also exposes the flag, with `peer.dns_only` populated on `openEditModal`.
- Both surfaces now stay in lockstep with the row badge in the unified exit-point list.

**Side effects:**
- `UnifiedExitPointsView` chunk shrunk from 100.28 kB to 96.39 kB (removed inline modal markup + chained imports).
- `UnifiedConnectionsView` chunk shrunk from 297.15 kB to 276.41 kB (collateral tree-shake).
- Opening the unified edit dialog now incurs one extra `GET /api/v1/peers` round-trip; acceptable for current fleet sizes.

**Files modified:**
- `frontend/src/components/peers/WireGuardPeerEditModal.vue` — added `dns_only` field, toggle UI and PUT payload entry.
- `frontend/src/views/vpn/unified/UnifiedExitPointsView.vue` — replaced inline minimal modal with shared component, fetch full peer on edit.
- `frontend/src/views/PeersView.vue` — added DNS Only toggle (edit-mode only), wired `dns_only` through formData/populator/payload.

**Known boundaries:**
- IPSec exits in the unified view still have no edit affordance (separate design question; the `unified_provider_exits` view hardcodes `false AS dns_only` for IPSec rows).
- Add-mode does not expose the toggle; new peers default to `dns_only=false` (DB default).

---

## v0.8.1.170 (2026-05-03)

### Nested Modal Close Cascade — Structural Fix Across All Parent Modals (Issues #5 & #7C)

After v0.8.1.168 fixed the structure in two parent modals, testing revealed the same bug existed in seven additional parents. All used the same copy-pasted pattern: render the generator modal as a sibling of the parent's `<Dialog>` block instead of as a child of the parent's `<DialogPanel>`. HeadlessUI's `panel.contains(target)` outside-click check returned `false` for clicks inside the (sibling) generator, the parent fired `@close`, and both modals unmounted.

Earlier attempts (v0.8.1.161 / 162 / 163 / 165) tried `.stop` modifiers, document-level capture-phase listeners, and Teleport wrappers in the generator child. None worked because the bug was structural in the parents, not behavioural in the child. The structural fix is to move the generator inside its parent's `<DialogPanel>` so the parent's panel DOM-contains the generator's panel.

**Fixed parents (this release v0.8.1.170):**

- `frontend/src/components/vpn/openvpn/OpenVPNClientEditModal.vue` (Edit Connection Push Routes flow — user-reported)
- `frontend/src/views/vpn/openvpn/OpenVPNClients.vue` (Edit modal Push Routes Calculator)
- `frontend/src/components/peers/AddSimplePeerModal.vue`
- `frontend/src/components/peers/AddSimpleTemplateModal.vue`
- `frontend/src/components/openvpn/ClientTemplateModal.vue`

**Already fixed in v0.8.1.168:**

- `frontend/src/components/peers/AddExtendedPeerModal.vue`
- `frontend/src/components/openvpn/AddExtendedClientModal.vue`

`PeersView.vue` and `OpenVPNInterfaces.vue` also embed the generator as a sibling, but the generator's trigger lives on the page itself (no parent Dialog), so no cascade can occur there. Left as-is.

`AllowedIpsGeneratorModal.vue` itself is at byte-identical v0.8.1.150 state — none of the defensive code from v0.8.1.161-165 attempts is present.

### WireGuard Peer Private Key Silent JSON Drop — Data-Loss Fix

Three peer-creation modals sent the generated private key under JSON key `private_key_encrypted`, but the backend's `AddPeerRequest` struct in `cmd/gateway/interfaces_peers_api.go` declares the field as `PrivateKey string \`json:"private_key"\``. Go's `encoding/json` silently drops unknown JSON fields, so `req.PrivateKey` stayed empty, the encryption-and-store branch in `HandleAddPeerToInterface` was skipped, and the DB column `private_key_encrypted` was left at length 0.

Result: every peer created through these modals could not have its config downloaded later — the gateway returned `"private key not available - peer uses client-generated key"` because there was nothing to decrypt. Public key (44 chars) and preshared key (96 chars encrypted) were stored correctly because their JSON keys matched.

Fixed by renaming the JSON property from `private_key_encrypted` to `private_key` in all three modals:

- `frontend/src/components/peers/AddSimplePeerModal.vue`
- `frontend/src/components/peers/AddExtendedPeerModal.vue`
- `frontend/src/components/peers/AddFromTemplatePeerModal.vue`

Existing peers created before this fix still have an empty private key in the database. They must be deleted and recreated through the fixed flow, or have a private key imported via the existing "Import Private Key" UI.

### Gateway CPU Sampling — Cache to Defuse Multi-Caller Race

`SystemMetricsChecker.getCPUUsagePercent` is invoked from the internal 5-second metrics ticker AND from every connected browser client's 2-second ticker. Each call reads `/proc/stat` and overwrites `lastCPUStats` with the new sample. When two callers fire within milliseconds (which is unavoidable when ticker phases align), the second call sees a tiny delta window where a single jiffy of activity inflates the percentage to 90-100%.

Fixed by adding a 1-second minimum sample interval. Calls within that window return the cached `cpuPercent` instead of recomputing. All callers see the same stable value regardless of how many tickers are running. Matches what `top` and `htop` use as their default refresh window.

Note: when the system genuinely is at 90%+ CPU (verified by `top` and direct `/proc/stat` measurement), the dashboard correctly reports 90%+. The cache fix only addresses the race-window inflation, not display normalisation against external views like Proxmox host-side gauges.

---

## v0.8.1.168 (2026-05-03)

### Nested Modal Close Cascade — Initial Structural Fix (Issues #5 & #7C, partial)

Moved `<AllowedIpsGeneratorModal />` from outside `</Dialog>` to inside `</DialogPanel>` in `AddExtendedPeerModal.vue` and `AddExtendedClientModal.vue`. Five other parent modals still had the sibling pattern; v0.8.1.170 covers those.

The `AllowedIpsGeneratorModal.vue` file itself was reverted to its byte-identical v0.8.1.150 content; the defensive `.stop` modifiers and document-level listeners from v0.8.1.161 / 162 / 163 / 165 attempts proved unnecessary once the parent structure was correct.

---

## v0.8.1.165 (2026-05-03)

### Allowed-IPs Generator Modal — Document-Level Capture-Phase Click Isolation (Issues #5 & #7C)

Three previous attempts (v0.8.1.161 `@click.stop`, v0.8.1.162 `@pointerdown.stop @mousedown.stop`, v0.8.1.163 Teleport+DialogOverlay) all failed because they targeted the wrong layer. The architectural truth: HeadlessUI v1.7's nested-Dialog stack only activates when the inner Dialog is rendered as a CHILD in Vue's COMPONENT TREE of the outer Dialog. `AllowedIpsGeneratorModal` is rendered as a SIBLING of the parent template-modal in 9 different parents — `inject(DialogContext)` returns null for the inner, the stack never registers, and the outer's outside-click (a document-level listener) fires on every click that isn't physically inside the outer's panel. Per-element `.stop` modifiers run in bubble phase, AFTER HeadlessUI's document-level listener at capture phase already received the event.

Final fix: the inner modal installs its own `pointerdown / mousedown / click` listeners at `document` level **with `capture: true`** when the modal opens. These fire BEFORE HeadlessUI's listener. If the click target is inside our `DialogPanel` (verified via `panel.contains(e.target)` after drilling into the HeadlessUI panel component's `.$el` or `.el`), call `e.stopImmediatePropagation()` to halt all subsequent listeners in the current phase — including HeadlessUI's outer-Dialog outside-click. Listener installed in a `watch(props.open)` and removed in `onUnmounted` for safety against route-change unmounts. The Teleport+DialogOverlay attempts from v0.8.1.163 are reverted; they didn't help and added complexity.

This isolates the inner modal at the document level instead of relying on per-element propagation modifiers — the right scope for the bug. Same fix automatically benefits all 9 parent components that use `AllowedIpsGeneratorModal`.

---

## v0.8.1.164 (2026-05-03)

### IPSec Delete: Agent Required `child_name`, Gateway Sent `connection_id` (Issues #4 & #6)

`v0.8.1.163` filled in the missing `case "ipsec":` in `HandleDeleteUnifiedConnection` and dispatched `ipsec_remove_connection` to the agent. Backend then returned 500 with `agent error: interface_name and child_name are required`. The agent's handler at `cmd/agent/ipsec_commands.go:901` reads `args["child_name"]` (the swanctl child SA identifier — what the DB stores as `connection_name`); the gateway's `cmdData` was sending `connection_id` + `interface_id` which the agent ignored.

Aligned the cmdData payload to send `interface_name + child_name` (mapping `child_name` from `conn.ConnectionName`). Plus added the missing DB-row delete after agent SA-teardown — the IPSec agent path only tears down the SA; the gateway side is responsible for the `ipsec_connections` table cleanup, which neither single-delete nor bulk-delete was doing previously. Without this, the just-deleted IPSec connection re-appeared on the next list fetch (because the unified view query reads from `ipsec_connections` directly).

Both `HandleDeleteUnifiedConnection` (single) and `HandleBulkDeleteUnifiedConnections` (bulk) had the same wrong cmdData shape — fixed in both.

---

## v0.8.1.163 (2026-05-03)

### IPSec Delete via Unified View — Backend Was Missing the IPSec Case (Issues #4 & #6)

`v0.8.1.162` re-routed the frontend's `executeDelete` to call `unifiedVpnApi.deleteConnection(protocol, id)` → `DELETE /api/v1/vpn/connections/{protocol}/{id}`. The backend handler `HandleDeleteUnifiedConnection` then 400'd with `"unsupported protocol"` because it had `case "wireguard"` and `case "openvpn"` but **no `case "ipsec"`** at all. IPSec fell into the default-error branch.

Historical note: this dispatch hole has existed since the original Unified VPN feature commit `60bf4cd2` (Jan 10, 2026, v0.7.4.1) which explicitly stubbed `case "ipsec": http.Error("not yet implemented")` — and never got filled in even after IPSec edit-modals were added to the unified view in commit `74a5ef71` (Feb 17). Anyone trying to delete an IPSec connection from the unified view in the last 3.5 months hit this — but the previous frontend bug (routing IPSec to the OpenVPN endpoint) masked it as a 404 instead of surfacing the unimplemented backend case.

Added `case "ipsec":` that sends `ipsec_remove_connection` to the agent (matches the agent's WebSocket dispatcher registration and the bulk-delete handler's command name).

### Allowed-IPs Generator Modal — Teleport to Body + DialogOverlay (Issues #5 & #7C)

The v0.8.1.161 (`@click.stop`) and v0.8.1.162 (`@pointerdown.stop @mousedown.stop`) attempts both failed because the architectural problem was deeper: the inner Dialog rendered as `as="div"` inline in the parent Dialog's render context, with a plain `<div class="bg-overlay">` instead of `<DialogOverlay>`. HeadlessUI's outside-click detection on the OUTER Dialog evaluated containment via `outerPanel.contains(clickTarget)` — the inner DialogPanel was a SIBLING of the outer DialogPanel in the DOM tree, so clicks on inner-modal content registered as outside-clicks for the outer modal, regardless of any per-button event-stop modifiers.

Fix: wrap the entire inner Dialog in `<Teleport to="body">` so its DOM tree lives at body level (totally outside the outer Dialog's render context), and use HeadlessUI's `<DialogOverlay>` component for the overlay div so the outside-click logic correctly identifies it as the overlay layer rather than mis-classifying the entire surface.

Historical note: the modal was created in commit `508dab21` with `as="div"` and a plain overlay-div from the start, and the defined-network selector that triggered the click pattern was added in commit `6eb93e12` (March 27) — about 5 weeks of dormant bug before being hit.

---

## v0.8.1.162 (2026-05-03)

### IPSec Delete via Unified View Was Routed to OpenVPN API (Issues #4 & #6)

`UnifiedConnectionsView.executeDelete` had an `if wireguard ... else openvpn` dispatch that routed every non-WireGuard protocol — including IPSec — through the OpenVPN delete endpoint. With an IPSec connection at id=8, the call hit `DELETE /api/v1/openvpn/clients/8` which legitimately returns 404 because no OpenVPN client with that id exists; the user saw "Failed to delete connection: HTTP 404: Client not found" forever and the connection never went away. Re-routed to `unifiedVpnApi.deleteConnection(protocol, id)` which dispatches to `/api/v1/vpn/connections/{protocol}/{id}` — the gateway's unified-delete handler then runs the right protocol-specific command on the agent (`peer-delete` / `openvpn_delete_client` / `ipsec_remove_connection`). Single source of truth for delete-routing.

Plus: 404 responses on delete are now treated as soft-success — the row is dropped from the local cache, list refetched, and a friendly "was already removed" toast shown. Pre-fix the user was stuck in a loop clicking delete on a stale UI entry that no longer existed server-side; the same 404 toast fired every time.

### OpenVPN Add-From-Template "Next Free IP" Looked Up the Wrong Field (Issue #7)

The v0.8.1.161 fix added the `GET /api/v1/openvpn/interfaces/{id}/clients` endpoint so the Add-Extended-Client modal could fetch existing clients for next-free-IP suggestion — but the modal then read `client.static_ip || client.virtual_address` from each row. The endpoint's response (`convertOpenVPNClientToResponse` in `cmd/gateway/openvpn_interfaces_api.go`) emits `assigned_ip` and `virtual_address`, not `static_ip`. Every client's IP came back empty, the used-IPs set stayed at just `.1` (the server), the next-free loop suggested `.2` every time, and the create endpoint then 409-Conflicted if `.2` was already allocated to another client. Field-name precedence updated to `assigned_ip → virtual_address → static_ip` (the third as a historical-alias fallback).

### Allowed-IPs Generator: Defensive Pointer-Event Stop on Defined-Network Buttons (Issues #5 & #7)

The v0.8.1.161 fix added `@click.stop` to the defined-network buttons inside `AllowedIpsGeneratorModal.vue` to prevent click-bubble closing the parent template Dialog. Symptom persisted in production. Root cause: HeadlessUI's outside-click detection for the parent Dialog uses `pointerdown`/`mousedown`, which fire BEFORE Vue can apply the click-modifier — so `.stop` on `@click` was too late, the parent's outside-click had already triggered. Added `@pointerdown.stop` and `@mousedown.stop` at both the container `<div>` and each button level to block every relevant pointer event upstream of the parent Dialog's listener.

---

## v0.8.1.161 (2026-05-03)

### IPSec Client Deletion No Longer Fails on Disconnected Clients (Issue #4)

Deleting an IPSec client whose SA was not currently up returned `HTTP 500: Connection termination failed: failed to terminate: swanctl --terminate failed: exit status 1 - terminate failed: no matching SAs to terminate found`. Two backend bugs combined to produce this:

- The gateway's unified-delete handler dispatched the `ipsec_delete_connection` command to the agent, but the agent's WebSocket dispatcher (`cmd/agent/websocket_agent_connection.go`) only registers `ipsec_remove_connection`. The unknown command fell through to the default error branch and the agent surfaced an error, which the gateway returned as 500. Aligned the gateway's command name to `ipsec_remove_connection`.
- Even with the right command, `terminateConnection` in `cmd/agent/ipsec_commands.go` returned every non-zero exit from `swanctl --terminate` as a fatal error. The "no matching SAs to terminate found" output is harmless — the SA wasn't up, so the terminate goal is already achieved. Now classified as success (substring match on stderr; the message is stable across swanctl versions).

### IPSec Client Delete Confirmation Uses Tailwind Modal (Issue #4)

`frontend/src/views/vpn/ipsec/IPSecClients.vue` previously used the native `window.confirm()` browser dialog for both single-client terminate and bulk-delete. WireGuard and OpenVPN client deletion already used a HeadlessUI Tailwind modal. Replaced both confirm sites with the existing-but-unused `frontend/src/components/ui/ConfirmationModal.vue` component (`isOpen / title / message / confirmText / variant=danger` API + `@confirm/@cancel` events). UX now consistent across all three protocols.

### OpenVPN Add-From-Template "Next Free IP" Suggestion Fixed (Issue #7)

`AddExtendedClientModal` fetched existing clients via `GET /api/v1/openvpn/interfaces/{id}/clients` to compute the next-free IP suggestion. The route was registered for `POST` only (create-client) — `GET` returned 404, the modal silently caught the error, the used-IPs set stayed empty (just the server's `.1`), and `.2` was suggested every time. If `.2` was already taken, the user got an IP collision on submit. Added `HandleGetOpenVPNInterfaceClients` (`cmd/gateway/openvpn_clients_api.go`) and registered the GET route in `cmd/gateway/openvpn_api_routes.go`; reuses the existing `OpenVPNClientListFilters.InterfaceID` filter on the repo. The modal's existing fetch + parse logic (which already handled both `array` and `{clients: []}` response shapes) now sees real data.

### OpenVPN Client Lookup Returns 404 Instead of 500 (Issue #6)

`HandleGetOpenVPNClient` was correctly mapping `sql.ErrNoRows` to HTTP 404, but the underlying `scanClient` in `cmd/gateway/openvpn_clients_repository.go` wrapped `sql.ErrNoRows` into a generic `fmt.Errorf("OpenVPN client not found")`. The handler's `if err == sql.ErrNoRows` check therefore never fired, and every "not found" surfaced as 500. Vue watchers in `UnifiedConnectionsView` re-trigger fetches on every state change, so a single missing client produced a stream of 500s in the console. `scanClient` now returns `sql.ErrNoRows` unwrapped so the handler's existing branch works as intended.

### Allowed-IPs Generator + Push-Routes Calculator: Defined-Network Buttons (Issues #5 and #7)

Clicking a "defined network" button inside the WireGuard AllowedIPs Generator (Issue #5) or the OpenVPN Push Routes Calculator (Issue #7) silently closed BOTH the inner picker AND the parent template-add modal — no allowed_ips/push_routes were generated. Both flows reuse the same `frontend/src/components/peers/AllowedIpsGeneratorModal.vue`. The defined-network buttons (line 224-239) used `@click="toggleDefinedNetwork(net)"` without `.stop`. Adjacent buttons in the same component already had `@click.stop`; the asymmetry pointed to an oversight rather than a deliberate omission. Added the modifier; the fix propagates automatically to all 9 importers of this component.

### Save-Peer Modal No Longer Throws False-Positive Error (Issue #6)

`AddExtendedPeerModal.vue` checked `response.ok` and called `await response.json()` on the result of `apiRequest()`. `apiRequest` returns the parsed body (not a `Response` object), so `.ok` was undefined → fell into the else branch → second `.json()` call threw `TypeError: be.json is not a function`. The peer was actually created server-side (the POST itself succeeded), but the user saw a misleading error toast. The twin component `AddSimplePeerModal.vue` has the correct shape with an explicit `// apiRequest returns parsed JSON directly` comment; aligned `AddExtendedPeerModal` to the same pattern (`if (response && response.success !== false)` with field-level access via `response?.id || response?.peer_id || response?.peer?.id`).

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

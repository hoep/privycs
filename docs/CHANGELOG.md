# Changelog

All notable changes to Privycs are documented here. Versions follow semantic versioning: `major.minor.patch.build`.

---

## v0.8.1.59 (2026-04-11) -- Current Release

### Cleanup
- Removed 283 `console.log` debug statements from 50 frontend source files
- Removed 78 obsolete files (25 MB) from `.obsolete/` directory in git tracking
- Removed dead `InterfacesView.vue.killswitch-backup` file
- Created ESLint configuration (`.eslintrc.cjs`) with vue-eslint-parser
- Installed golangci-lint v1.64.8 for Go static analysis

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

# AmneziaWG Integration — Recherche & Architektur

**Stand:** 2026-05-10
**Scope:** Bewertung von AmneziaWG (AWG) als DPI-Bypass-Erweiterung für Privycs-Server (`/home/privycs/projects/privycs`) und Privycs-VPN-Clients (`/home/privycs/projects/privycs-vpn`).
**Status:** Recherche abgeschlossen, Implementierung nicht freigegeben.

---

## 1. Was ist AmneziaWG?

AmneziaWG ist ein Fork von WireGuard (sowohl Userspace-`wireguard-go` als auch Linux-Kernelmodul), der zusätzliche Obfuskations-Schichten zur Umgehung von Deep Packet Inspection (DPI) implementiert. Die Krypto-Schicht bleibt identisch zu WireGuard (Curve25519, ChaCha20-Poly1305, bidirektionale Key-Rotation). Die Obfuskation operiert ausschließlich auf der Transport-Schicht.

### Kernidee

Mit allen Obfuskations-Parametern auf 0 verhält sich AWG **bit-identisch zu Vanilla-WireGuard**. Das ergibt drei wichtige Eigenschaften:

1. Ein einziger Server-Stack kann gleichzeitig AWG- und WG-Clients bedienen.
2. Ein einziger Client-Stack (z.B. AmneziaWGKit auf iOS) kann beide Modi sprechen.
3. Migration und A/B-Tests sind risikoarm, weil Rollback = "Parameter auf 0 setzen".

### Konfigurationsparameter

| Parameter | Range | Zweck | Recommended |
|-----------|-------|-------|-------------|
| `Jc` | 1–128 | Anzahl Junk-Pakete vor Handshake | 4–12 |
| `Jmin` / `Jmax` | 1–1280 Byte | Größenbereich der Junk-Pakete | 8 / 80 |
| `S1` / `S2` / `S3` | 0–64 Byte | Padding für Init/Response/Cookie | je 16–32 |
| `S4` | 0–32 Byte | Padding für Datenpakete | 8 |
| `H1`–`H4` | 0–4.294.967.295 | Dynamische Magic-Header (statt fixer WG-Bytes) | random |
| `I1`–`I5` | Hex-Blob | Signatur-/Mimicry-Pakete (QUIC/DNS/SIP) | optional |

**Sync-Regel:** Alle Parameter MÜSSEN zwischen Client und Server matchen — **Ausnahme: `Jc`, `Jmin`, `Jmax` dürfen abweichen**. Das vereinfacht Mobile-Roaming (Client kann sein Junk-Profil anpassen, ohne Re-Enrollment).

---

## 2. Projekt-Status der Upstream-Repos

| Repo | Stars | Letzte Aktivität | Lizenz | Zweck |
|------|-------|------------------|--------|-------|
| `amnezia-vpn/amneziawg-go` | 1.6k | aktiv (1070 Commits, 62 Tags) | MIT | Userspace-Implementation, Go |
| `amnezia-vpn/amneziawg-linux-kernel-module` | 395 | aktiv (1344 Commits, 41 Tags) | GPL-2.0 | Kernel-Modul + DKMS |
| `amnezia-vpn/amneziawg-tools` | — | v1.0.20260223 (23. Feb 2026) | GPL-2.0 | `awg(8)` + `awg-quick(8)` CLI |
| `amnezia-vpn/amneziawg-apple` | 62 | 7 Releases | MIT | Swift Package für iOS/macOS |
| `amnezia-vpn/amneziawg-android` | 410 | v2.0.0 (20. März 2026) | Apache-2.0 / MIT | Android-App + `tunnel/` Gradle-Modul |
| `amnezia-vpn/amnezia-client` | — | aktiv | GPL-3.0 | Cross-Platform Reference-Client (Qt) |

**AmneziaWG 2.0** ist seit Anfang 2026 produktionsreif. Highlights ggü. v1.x:
- Dynamische Header-Bereiche statt statischer Werte
- Padding für **alle** WireGuard-Nachrichtentypen (vorher nur Handshake)
- "CPS-Pakete" zur UDP-Protokoll-Mimicry (QUIC/DNS/SIP-Imitation)
- Real-world bestätigt: stabile Verbindungen aus Russland/Iran wo Vanilla-WG seit Mitte 2025 ~12% Erfolgsrate hat

### Performance

| Implementation | Overhead vs. Vanilla-WG |
|----------------|-------------------------|
| `amneziawg-go` (Userspace) | ~65 % |
| Kernel-Modul via DKMS | 3–12 % |

**Konsequenz:** Server muss DKMS-Kernel-Modul verwenden (Userspace ist nicht produktionstauglich für Multi-Tenant). Clients dürfen Userspace verwenden — Battery-Impact auf Mobile ist messbar aber gering.

### Distributions-Pakete

- Ubuntu/Debian: PPA `ppa:amnezia/ppa`
- Fedora/RHEL/CentOS: COPR `amneziavpn/amneziawg`
- Beide Pakete handhaben DKMS-Build automatisch bei Kernel-Updates.

---

## 3. Server-Side Integration (Privycs Gateway + Agent)

### 3.1 Pro-Argumente

- **Drop-in-Werkzeug.** `awg`/`awg-quick` haben dieselbe Syntax wie `wg`/`wg-quick`. Der Privycs-Agent ruft heute schon `wg-quick` über `execCommand()` auf (z.B. in `cmd/agent/wireguard_*.go`). Ein Variant-Switch im Config-Generator und im Service-Manager reicht.
- **Backwards Compatible.** Bestehende Vanilla-WG-Clients können denselben Server weiternutzen, indem AWG-Parameter weggelassen werden.
- **Architektonisch passend zur DNS-Bypass-Härtung** (v0.8.3.0–v0.8.3.3). Gleiche Threat-Modellierung (zensierende/inspizierende Netze), andere Schutzschicht.
- **Mobile-Story komplett.** Apple App Store (ID `6478942365`) und Google Play (`org.amnezia.awg`) v2.0.0 vorhanden.

### 3.2 Contra-Argumente / Risiken

- **DKMS-Fragilität.** Pro Distro-Major-Update muss der Build getestet werden. Userspace-Fallback (`amneziawg-go`) existiert, ist aber wegen 65% Overhead nicht produktionstauglich.
- **Schema-Migration nötig.** Pro Interface mindestens 11 neue Spalten (oder eine JSONB-Spalte): `obfuscation_enabled`, `awg_jc`, `awg_jmin`, `awg_jmax`, `awg_h1..4`, `awg_s1..4`, `awg_i1..5`.
- **Cache-Invalidierung & State-Sync.** AWG-Parameter müssen zum Enrollment-Zeitpunkt auf Server UND Client identisch sein. Parameter-Rotation (sicherheitstechnisch wünschenswert) braucht Re-Enrollment-Pfad — analog zu `globalOverlayAppliedState.InvalidateForAgent` aus v0.8.3.3.
- **Lizenz GPL-2.0** für Tools und Kernel-Modul. Solange Privycs nur via `execCommand` aufruft und nicht statisch linkt, sind die GPL-Pflichten erfüllt.
- **Keine externen Audits** der Obfuskations-Schicht. Branchenüblich für Anti-Censorship-Tools, sollte aber dokumentiert werden.

### 3.3 Server-Side Integrations-Skizze

#### Phase A: Schema + System-Prep

1. **Migration `134_interface_obfuscation.sql`:**
   - Spalte `interface_protocol VARCHAR(32) NOT NULL DEFAULT 'wireguard'` mit CHECK `IN ('wireguard','amneziawg','openvpn','ipsec')`
   - Spalte `obfuscation JSONB NULL` (alternativ: 11 Einzelspalten — JSONB ist günstiger weil sparse)
2. **`scripts/prepare_system.sh`:** PPA-Install (`add-apt-repository ppa:amnezia/ppa && apt install amneziawg-dkms amneziawg-tools`), Fedora-Pendant via COPR.

#### Phase B: Agent — Config-Generator + Service-Switch

3. **`cmd/agent/interface_config_generator.go`:** AWG-Felder in `[Interface]`-Block schreiben wenn `obfuscation_enabled`.
4. **`cmd/agent/wireguard_*.go`:** `wg-quick`/`wg` durch `awg-quick`/`awg` ersetzen wenn Variant=`amneziawg`. Achtung: systemd-Unit ist `awg-quick@<iface>` (nicht `wg-quick@`).
5. **PostUp-Generator:** Bestehende `generateOverlayClientsRolePostUp()` bleibt unverändert — AWG ändert nichts an iptables/Routing-Regeln.

#### Phase C: Gateway — API + UI

6. **`cmd/gateway/agent_obfuscation_api.go`:** GET/PUT `/api/v1/interfaces/{id}/obfuscation` (analog zum DNS-Enforcement-API-Pattern aus v0.8.3.x).
7. **`cmd/gateway/websocket_auth_handler.go::sendSystemConfig`:** Obfuskations-Block in WS-Message für Agent.
8. **Frontend:** Toggle "DPI Bypass Mode" + Advanced-Panel im Interface-Config-View.

#### Phase D: Enrollment-Schema (Client-relevant!)

9. **Erweiterung des Enrollment-Response** unter `/api/v1/connect/enroll/v2`:
   ```json
   {
     "wireguard": {
       "interface": { "PrivateKey": "...", "Address": "...", "DNS": "..." },
       "peer":      { "PublicKey": "...", "Endpoint": "...", "AllowedIPs": "..." },
       "obfuscation": {
         "variant": "amneziawg",
         "jc": 7, "jmin": 16, "jmax": 80,
         "h1": 1234567890, "h2": 2345678901, "h3": 3456789012, "h4": 4012345678,
         "s1": 24, "s2": 32, "s3": 16, "s4": 8,
         "i1": "0xab cd ef ...", "i2": null, "i3": null, "i4": null, "i5": null
       }
     }
   }
   ```
   Wenn `obfuscation` fehlt → Vanilla-WG. Wenn vorhanden → AWG-Pfad.

---

## 4. Client-Side Integration (`/home/privycs/projects/privycs-vpn`)

### 4.1 Aktueller Repo-Zustand

```
privycs-vpn/
├── android/
│   ├── app/                  # Kotlin/Java App
│   ├── vendor/
│   │   ├── ics-openvpn/      # Submodule
│   │   ├── strongswan/       # Submodule
│   │   └── strongswan-patches/
│   └── settings.gradle.kts
├── desktop/                  # Go + Wails
│   ├── protocol.go           # VPNProtocol Interface
│   ├── protocol_wireguard.go # WG via wg-quick (Linux/Win)
│   ├── wg_macos.go           # WG in-process via golang.zx2c4.com/wireguard/{conn,device,tun}
│   └── ...
├── ios/
│   └── Assets.xcassets/      # Nur App-Icon, kein Code
└── shared/
    └── AppKonzept.md
```

> **Insight:** Der Desktop-Client importiert auf macOS bereits `golang.zx2c4.com/wireguard/{conn,device,tun}` direkt in-process (siehe `desktop/wg_macos.go`). Das ist die ideale Architektur für AWG: Ein 1:1 Import-Swap zu `github.com/amnezia-vpn/amneziawg-go/{conn,device,tun}` reicht — der API-Surface ist identisch. iOS ist faktisch leer; AWG kann von Tag 1 mitgedacht werden.

### 4.2 Desktop (Go + Wails)

**Aufwand:** ~4 Personenwochen gesamt (Linux 1, macOS 1, Windows 2)

| Datei | Änderung |
|-------|----------|
| `desktop/protocol.go` | `ProtocolStatus.Variant string` ergänzen ("wireguard"\|"amneziawg") |
| `desktop/protocol_wireguard.go` | `WireGuardProtocol.variant` Feld; `IsAvailable()` zusätzlich nach `awg-quick` suchen; `Up()` wählt Binary nach Variante |
| `desktop/wg_macos.go` | Neuer Import-Pfad `github.com/amnezia-vpn/amneziawg-go/{conn,device,tun}` — entweder via Build-Tag oder Runtime-Branch (API-kompatibel) |
| `desktop/api_client.go` | Enrollment-Response um `obfuscation`-Block parsen, in lokale Config-Struct mappen |
| `desktop/protocol_failover.go` | Failover-Reihenfolge `awg → wg → openvpn → ipsec` für DPI-Regionen (optional) |
| `desktop/frontend/` (Vue/Wails) | Status-Badge "Obfuscation: On" im Connection-View; **kein** User-Toggle (Modus folgt Server-Konfiguration) |

**Plattform-Gotchas:**

- **Linux:** `awg-quick` aus PPA `ppa:amnezia/ppa`. `findWGBinary()` muss den Pfad finden. Trivial.
- **macOS:** In-Process-Import (sauberste Lösung, kein externes Binary nötig).
- **Windows:** **Hier liegt der eigentliche Aufwand.** Die offizielle `wireguard.exe` (Tunnel-Service) versteht AWG-Felder NICHT. Optionen:
  1. `awg.exe` aus dem AWG-Repo paketieren und Service-Pattern manuell nachbauen
  2. `amneziawg-go` als Sidecar-Userspace-Daemon mitliefern und über Named Pipe steuern
  3. Auf Windows kein AWG-Support (Windows-User können WG-Standard nutzen)
  Empfehlung: Option 2 (Userspace-Sidecar), spiegelt das macOS-Pattern.

### 4.3 Android

**Aufwand:** ~2 Personenwochen

**Aktueller WG-Stack:** Vermutlich `com.wireguard.android:tunnel` aus Maven Central (zu verifizieren in `android/app/build.gradle.kts`).

**AWG-Stack:** AWG publiziert NICHT auf Maven Central. Einbindung als Git-Submodule:

| Datei | Änderung |
|-------|----------|
| `.gitmodules` | `[submodule "android/vendor/amneziawg-android"] url = https://github.com/amnezia-vpn/amneziawg-android` |
| `android/settings.gradle.kts` | `include(":vendor:amneziawg-android:tunnel")` |
| `android/app/build.gradle.kts` | `implementation(project(":vendor:amneziawg-android:tunnel"))` |
| `android/app/src/.../TunnelService.kt` | Zwei `Backend`-Instanzen: `com.wireguard.android.backend.GoBackend` + `org.amnezia.awg.backend.GoBackend`. Per Variante zur Laufzeit auswählen. |
| `android/app/src/.../ConfigParser.kt` | AWG-Felder aus Enrollment-Payload nach `org.amnezia.awg.config.Config.Builder` mappen |

> **Wichtig:** AWG-Android-Library erzwingt automatisch Userspace-Tunnel (`GoBackend`), weil der Linux-Kernel-WG-Treiber auf Android-Telefonen die AWG-Felder nicht versteht. Das ist OK — Battery-Impact gering.

### 4.4 iOS

**Aufwand:** ~5 Personenwochen (das `ios/`-Verzeichnis enthält noch keinen Code, also ohnehin Greenfield)

> **Insight:** AmneziaWGKit ist abwärtskompatibel zu Vanilla-WG (alle Obfuskations-Parameter auf 0 = Standard-WG-Verhalten). **Ihr braucht nur EINEN Tunnel-Stack auf iOS, nicht zwei.** Das halbiert die Komplexität gegenüber einer parallelen WireGuardKit + AmneziaWGKit-Integration.

| Komponente | Inhalt |
|------------|--------|
| `ios/PrivycsVPN.xcodeproj` | Xcode-Projekt anlegen |
| Targets | `PrivycsVPN` (App) + `PrivycsTunnel` (NetworkExtension/PacketTunnelProvider) |
| Swift Package Dependencies | **Nur** `AmneziaWGKit` aus `github.com/amnezia-vpn/amneziawg-apple` (MIT). Behandelt beide Modi. |
| `PacketTunnelProvider.swift` | `NEPacketTunnelProvider`-Subklasse die Adapter mit oder ohne `obfuscation`-Parametern startet |
| `EnrollmentService.swift` | Empfängt JSON vom Gateway, mappt `obfuscation`-Block in `TunnelConfiguration` |
| Entitlements | `com.apple.developer.networking.networkextension` (Apple Developer Program nötig) |

**Build-Stolperstein:** `wireguard-go-bridge` darf nur einmal gelinkt werden, sonst Duplicate Symbol Errors. Da AmneziaWGKit es bereits enthält, KEIN paralleles WireGuardKit hinzufügen.

### 4.5 Shared Layer — Enrollment-Schema

Das Schema in Abschnitt 3.3 / Phase D ist **die einzige plattformübergreifende Vertragsänderung**. Alle drei Clients (Desktop/Android/iOS) parsen denselben `obfuscation`-Block. Wenn das Gateway-Schema steht, können die drei Plattform-Implementierungen unabhängig parallelisiert werden.

### 4.6 UI/UX-Konsequenzen

> **Insight:** Wenn DPI-Bypass pro Server/Pool definiert ist (nicht pro Client gewählt), bleibt die Client-UX trivial: kein neuer Toggle nötig, der Modus folgt der Server-Konfiguration. Ein Client in einem zensierten Netz weiß oft nicht, dass DPI ihn blockiert — er sieht nur "Connect failed". Wenn der Server-Admin den Pool als "obfuscated" markiert, kriegen alle Enrollments dort automatisch AWG-Configs.

**Empfehlung:** Read-only Status-Badge "Obfuscation: On" im Connection-View. Keine User-Toggle. Pool-Konfiguration ist die Single Source of Truth.

---

## 5. Aufwands-Übersicht

| Komponente | Personenwochen | Bottleneck |
|------------|----------------|------------|
| Gateway-Schema + API + UI | 1 | Migration + DNS-Enforcement-Pattern wiederverwendbar |
| Agent Config-Generator + Service-Switch | 1 | `wg`→`awg` Substitution |
| `prepare_system.sh` PPA/COPR | 0.5 | DKMS-Test pro Distro |
| Desktop Linux | 1 | `awg-quick` Lookup + Variant-Switch |
| Desktop macOS | 1 | Import-Swap + Tests |
| Desktop Windows | 2 | Eigener Tunnel-Service-Wrapper |
| Android | 2 | Submodule + Backend-Selektion + 3-OEM-Tests |
| iOS | 5 | Greenfield Xcode-Setup + NetworkExtension + Notarization |
| **Gesamt** | **~13.5** | iOS und Windows dominieren |

**Falls iOS ohnehin gebaut wird** (Phase 2 im Desktop-Plan, 8–12 Wochen): AWG-Aufpreis dort nur ~+1 Woche. Effektiver Mehraufwand wenn AWG zum iOS-Build dazu kommt: **~8–9 Personenwochen** für alles.

---

## 6. Empfohlener Roll-out

### Stufe 1 — Server-only Spike (1 Woche)
- Test-VM mit `amneziawg-dkms` aus Ubuntu PPA
- Manuelles `awg-quick`-Setup mit existierender AWG-iOS-App aus dem App Store
- Verifikation gegen simulierten DPI-Block (`iptables -m string --hex-string "0x0100..."`)
- Architektur-Entscheidung: Go-NoGo

### Stufe 2 — Server-Integration (2 Wochen)
- Schema, API, Agent-Generator, UI
- Bestehende Vanilla-WG-Pools laufen unverändert weiter
- Neue Pool-Option "DPI-Resistant Mode" für Admins

### Stufe 3 — Client-Roll-out (parallel, 5 Wochen jeweils)
- Android (kürzester Pfad, vendored Submodule)
- Desktop macOS + Linux (Import-Swap + Binary-Discovery)
- iOS Greenfield (parallel zu allgemeinem iOS-Build)
- Desktop Windows nachgelagert (eigene Tunnel-Service-Hülle)

### Stufe 4 — Härtung (laufend)
- Parameter-Rotation pro Pool (z.B. monatlich)
- Telemetrie: AWG vs. WG Connection-Success-Rate pro Geo-Region
- Optional: Auto-Failover Vanilla-WG → AWG bei wiederholten Connection-Timeouts

---

## 7. Offene Fragen / nicht geklärt

- **Windows ohne offiziellen Tunnel-Service:** Nur Userspace-Sidecar oder Verzicht auf AWG für Windows?
- **Pro-Peer vs. Pro-Interface Obfuskation:** Lohnt sich Per-Peer-Override für `Jc/Jmin/Jmax`? (Mobile-Roaming-Argument)
- **Kernel-Modul-Update-Strategie:** Wer testet AWG-Build nach Ubuntu-LTS-Updates? CI-Job nötig.
- **Telemetrie-Anonymisierung:** Wie messen wir DPI-Bypass-Erfolg, ohne Client-Standort zu speichern?
- **Lizenz-Compliance Audit:** GPL-2.0 für Tools/Kernel-Modul ist via `execCommand`-Boundary OK; aber Android-`tunnel/`-Modul ist Apache-2.0 — verlinkbar in jede Lizenz, OK. iOS AmneziaWGKit ist MIT — OK.

---

## 8. Quellen

- [amnezia-vpn/amneziawg-go (GitHub)](https://github.com/amnezia-vpn/amneziawg-go)
- [amnezia-vpn/amneziawg-linux-kernel-module (GitHub)](https://github.com/amnezia-vpn/amneziawg-linux-kernel-module)
- [amnezia-vpn/amneziawg-tools (GitHub)](https://github.com/amnezia-vpn/amneziawg-tools)
- [amnezia-vpn/amneziawg-apple (GitHub, MIT, Swift Package)](https://github.com/amnezia-vpn/amneziawg-apple)
- [amnezia-vpn/amneziawg-android (GitHub, App + tunnel/ Modul)](https://github.com/amnezia-vpn/amneziawg-android)
- [amnezia-vpn/amnezia-client (GitHub, Reference Cross-Platform Client)](https://github.com/amnezia-vpn/amnezia-client)
- [Windscribe/amneziawg-apple Fork (Production-Reference Integration)](https://github.com/Windscribe/amneziawg-apple)
- [wgtunnel/android — FOSS Reference für tunnel-API Integration](https://github.com/wgtunnel/android)
- [DeepWiki: AmneziaWG Support in wgtunnel/android](https://deepwiki.com/wgtunnel/android/7.6-amneziawg-support)
- [AmneziaWG Protocol Documentation](https://docs.amnezia.org/documentation/amnezia-wg/)
- [AmneziaWG 2.0 — Self-Host an Obfuscated WireGuard VPN (DEV.to deep-dive)](https://dev.to/bivlked/amneziawg-20-self-host-an-obfuscated-wireguard-vpn-that-bypasses-dpi-4692)
- [AmneziaWG 2.0 in 5 Minutes (DEV.to quick-start)](https://dev.to/bivlked/your-wireguard-got-blocked-deploy-amneziawg-20-in-5-minutes-2k7h)
- [AmneziaWG 2.0 Release Announcement (Amnezia Blog)](https://amnezia.org/blog/amneziawg-2-0-available-for-self-hosted)
- [AmneziaWG iOS App (App Store, ID 6478942365)](https://apps.apple.com/us/app/amneziawg/id6478942365)
- [AmneziaWG Android App (Google Play, org.amnezia.awg)](https://play.google.com/store/apps/details?id=org.amnezia.awg)
- [Alternative Clients (Amnezia Docs)](https://docs.amnezia.org/documentation/alternative-clients/)
- [StealthSurf-VPN/awg-server — Reference HTTP API für AWG-Management](https://github.com/StealthSurf-VPN/awg-server)
- [wg-easy AmneziaWG Configuration Reference](https://wg-easy.github.io/wg-easy/v15.2/advanced/config/amnezia/)

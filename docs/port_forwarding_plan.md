# Inbound Port-Forwarding / Ingress — Umsetzungsplan Phase 1 + 2

**Status:** Entwurf zur Umsetzung (NUR Plan; keine Implementierung)
**Datum:** 25. Juli 2026
**Ziel:** Einen Dienst auf einem privaten Host (hinter NAT/CGNAT, keine öffentliche IP) über einen
Privycs-Agenten mit öffentlicher IP aus dem Internet erreichbar machen — das Inbound-Gegenstück zu
Exits/Shields. Vorbild: procustodibus „WireGuard multi-hop port forwarding".

**Oberste Randbedingung:** Es darf NICHTS an den bestehenden iptables-/ip-rule-Automatismen brechen.
Dieser Plan ist auf Basis einer vollständigen Kartierung des Agenten-Fußabdrucks entworfen; jede
reservierte Ressource und jede Kollisions-Vermeidung ist gegen den Ist-Zustand belegt.

---

## 0. Terminologie & Topologie

- **Relay** = Agent mit öffentlicher IP (Entry-Point aus dem Internet). Jeder Agent mit
  erreichbarer öffentlicher Adresse kommt in Frage; welche das in einer konkreten
  Installation sind, steht in der Agentenliste unter `/servers`.
- **Target** = der Host/Peer, auf dem der Dienst läuft (`dest_ip:dest_port`).
- **Hop** = ein WireGuard-Tunnel zwischen zwei Knoten.
- **Phase 1:** Single-Hop (Relay ↔ Target direkt per WG verbunden). MASQUERADE auf dem Relay →
  Return-Pfad trivial, **Client-IP geht verloren**. Target-Seite **null Aufwand**.
- **Phase 2:** Multi-Hop UND/ODER **Client-IP erhalten** (kein MASQUERADE). Return-Pfad über
  **connmark + Policy-Routing** auf Target (und ggf. Zwischen-Hops).

---

## 1. Reservierte, kollisionsfreie Ressourcen (gegen Ist-Zustand belegt)

Der Agent belegt heute folgende Namensräume; die Ingress-Reservierungen weichen allen aus:

| Ressource | Reserviert für Port-Forward | Warum kollisionsfrei (Beleg) |
|---|---|---|
| iptables-Chain (nat) | **`PRIVYCS-PORTFWD`** | Chains in Nutzung: `PRIVYCS-ACCESS`, `PRIVYCS_DNS_ENFORCE`, `PRIVYCS-KILLSWITCH`, `PRIVYCS_DR`. `nat` wird **nirgends geflusht**. |
| iptables-Chain (filter) | **`PRIVYCS-PORTFWD-FWD`** | dito; eigene Chain überlebt den einen gefährlichen Flush (s. H1). |
| iptables-Chain (mangle) | **`PRIVYCS-PORTFWD-MARK`** | mangle-Custom-Chains frei (nur legacy `PRIVYCS_DR`, abgebaut). |
| Kommentar-Tag | **`privycs-portfwd:<id>`** | Kein `nat`-Rule trägt heute ein `-m comment`; wir sind die Ersten → eindeutige Owner-Identität. |
| `ip rule` Priorität | **33000** | Belegt: 50, 100, 500, 750, 999, 1000 + DB-Fenster **1–32765** (`ipRulePriorityMax`). 33000 liegt **oberhalb** und wird von KEINEM Reconciler angefasst. |
| Routing-Table-Basis | **`portForwardTableBase = 60000`** (+ `forwardID`) | Belegt: 50, 100(+peerID), 254, 300(+connID), 453, 500(+groupID), 5000(+cID), 6000, 10100(+cID). 60000 liegt klar über allen wachsenden Bändern. Table-Name `pf-<id>` in `/etc/iproute2/rt_tables`. |
| conntrack-Mark (connmark) | **`0x40000000/0x40000000`** (Bit 30) | **connmark komplett ungenutzt** (0 Vorkommen im Agenten). fwmark-Bits 0–21 (per-Peer) + Bit 31 (Domain-Routing) sind belegt — Bit 30 ist disjunkt. Maskiert setzen/lesen. |
| `rp_filter` | **keine Änderung nötig** | Agent setzt bereits global `all`+`default` = 0 → asymmetrische Return-Pfade sind schon toleriert (der Kern-Schmerz des Artikels ist vorgelöst). |
| Firewall-Owner | **`ownerPortForward`** | in `config_firewall_monitor.go` (`privycsSubsystemChains` + `firewallRuleOwner`) registrieren, sonst Drift-Flut. |

---

## 2. Architektur (systemisch, kein Parallel-Stack)

Wir klonen das **`agent_ip_rules`**-Muster (fast-exakter Analog: deklarativer, per-Agent gepushter
Kernel-State mit add-only-Reconcile). Datenfluss:

```
UI/API ─▶ agent_port_forwards (DB) ─▶ triggerPortForwardResync ─▶ WS "port_forward_sync"
                                                                       │
   on-connect push (websocket_auth_handler) ───────────────────────────┤ (Restart-Überleben)
                                                                       ▼
                            Agent handlePortForwardSync ─▶ reconcile (ADD-ONLY) ─▶ per-item Report
                                                                       │
   Gateway verify+escalate (overlay-routing-Pipeline) ◀────────────────┘ (Fehler = Critical + auto-resolve)
```

Zwei Muster kombiniert:
- **Deklarativer Sync** (wie `ip_rules_sync`) für den Soll-Zustand → überlebt Reconnect, add-only.
- **Verify-and-Escalate** (wie die Overlay-Routing-Pipeline, die gerade gehärtet wurde) → ein
  fehlgeschlagenes Apply erzeugt eine Critical-Notification; auf Erfolg wird sie auto-resolved.

---

## 3. Phase 1 — Single-Hop, exaktes Regel-Set (Relay-Seite)

Für einen Forward `(<proto>, <listen_port>) → <dest_ip>:<dest_port>` über `<wg_iface>`, Public-Iface `<wan>`:

**3a. DNAT — eigene Chain in `nat` (nie geflusht):**
```
iptables -t nat -N PRIVYCS-PORTFWD                       # einmalig, idempotent (|| true)
iptables -t nat -C PREROUTING -j PRIVYCS-PORTFWD \
  || iptables -t nat -A PREROUTING -j PRIVYCS-PORTFWD    # ANHÄNGEN (DNS-DNAT hält Pos 1)
iptables -t nat -A PRIVYCS-PORTFWD -i <wan> -p <proto> --dport <listen_port> \
  -m comment --comment "privycs-portfwd:<id>" -j DNAT --to-destination <dest_ip>:<dest_port>
```

**3b. FORWARD-Accept — eigene filter-Chain, VOR `PRIVYCS-ACCESS` (dessen Default-DROP sonst schattet):**
```
iptables -N PRIVYCS-PORTFWD-FWD
iptables -A PRIVYCS-PORTFWD-FWD -p <proto> -d <dest_ip> --dport <dest_port> \
  -m comment --comment "privycs-portfwd:<id>" -j ACCEPT
iptables -A PRIVYCS-PORTFWD-FWD -p <proto> -s <dest_ip> --sport <dest_port> \
  -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
# Jump muss VOR dem PRIVYCS-ACCESS-Jump stehen:
iptables -C FORWARD -j PRIVYCS-PORTFWD-FWD || iptables -I FORWARD 1 -j PRIVYCS-PORTFWD-FWD
```
> Ordnungs-Vertrag: `PRIVYCS-ACCESS` und `PRIVYCS_DNS_ENFORCE` nutzen ebenfalls `-I FORWARD 1`.
> Wir re-assertieren unseren Jump NACH der Network-Access-Sync-Reihenfolge, sodass er oben steht;
> die Accept-Regeln matchen nur den konkreten Forward-Flow und geben sonst implizit an die
> Folge-Chains zurück (kein RETURN nötig, da nur ACCEPTs). Test H2 verifiziert die Reihenfolge.

**3c. MASQUERADE für den Return (Phase 1 — einfach, verliert Client-IP):**
```
iptables -t nat -A POSTROUTING -o <wg_iface> -p <proto> -d <dest_ip> --dport <dest_port> \
  -m comment --comment "privycs-portfwd:<id>" -j MASQUERADE
```
Damit sieht das Target die **WG-IP des Relays** als Quelle → antwortet über denselben Tunnel
zurück → Return-Pfad automatisch. **Target-Seite: null Konfiguration** (die WG-AllowedIPs des
Targets enthalten die Relay-WG-IP bereits, da sie Peers sind).

**3d. MSS-Clamp:** bestehendes Muster wiederverwenden
(`mangle FORWARD -p tcp --tcp-flags SYN,RST SYN -j TCPMSS --clamp-mss-to-pmtu`, existiert in
`websocket_agent_cross_protocol_routing.go`). Sicherstellen, dass es den Forward-Flow abdeckt.
`ip_forward=1` ist global bereits gesetzt.

**Phase-1-Bilanz:** vier Regeln auf dem Relay, nichts auf dem Target. DNAT liegt in `nat` (flush-immun),
Accept in eigener Chain (re-assert-geschützt), Return via MASQUERADE (trivial).

---

## 4. Phase 2 — Multi-Hop + Client-IP erhalten

Wenn Client-IP erhalten bleiben soll (kein MASQUERADE) und/oder Target 2+ Hops entfernt ist.

**4a. Relay:** DNAT wie 3a, **kein** MASQUERADE (Quelle bleibt Client-IP). Verbindung markieren:
```
iptables -t mangle -N PRIVYCS-PORTFWD-MARK
iptables -t mangle -C PREROUTING -j PRIVYCS-PORTFWD-MARK || iptables -t mangle -A PREROUTING -j PRIVYCS-PORTFWD-MARK
iptables -t mangle -A PRIVYCS-PORTFWD-MARK -i <wan> -p <proto> --dport <listen_port> \
  -m conntrack --ctstate NEW -m comment --comment "privycs-portfwd:<id>" \
  -j CONNMARK --set-xmark 0x40000000/0x40000000
```

**4b. Target (Dienst-Host) — die Kern-Technik (Return-Pfad):**
```
# eingehende neue Conns vom Relay-WG-Iface markieren
iptables -t mangle -A PREROUTING -i <wg> -m conntrack --ctstate NEW \
  -j CONNMARK --set-xmark 0x40000000/0x40000000
# lokal erzeugte Antworten (OUTPUT): connmark → Paket-Mark zurückspielen
iptables -t mangle -A OUTPUT -j CONNMARK --restore-mark --nfmask 0x40000000 --ctmask 0x40000000
# markierte Antworten zurück zum Relay routen (unabhängig von der Default-Route des Targets)
ip rule add fwmark 0x40000000/0x40000000 priority 33000 lookup 60000+<id>
ip route add default via <relay_wg_ip> dev <wg> table 60000+<id>
```
Das ist exakt die „connection marking (private server)"-Technik des Artikels — Antworten des Dienstes
gehen über das Relay zurück, obwohl die Default-Route des Targets woanders zeigt.

**4c. Zwischen-Hops (falls vorhanden):** save-on-ingress + restore-on-return + Policy-Route Richtung
Relay (analog 4b, aber in PREROUTING statt OUTPUT, da geforwardet nicht lokal erzeugt).
> In Privycs' Mesh gibt es oft direkte Relay↔Target-Tunnel; dann reduziert sich Multi-Hop auf die
> Target-Technik (4b). Der Plan unterstützt beides über `hop_agent_ids`.

**4d. `rp_filter`:** unverändert (global 0). Kein per-Interface-Setting nötig.

---

## 5. Kollisions-Vermeidung & Robustheit — Problemkatalog mit Lösungen

Der Kern des Auftrags. Jede identifizierte Gefahr → robuste Lösung:

| # | Gefahr (Beleg) | Robuste Lösung |
|---|---|---|
| **H1** | `config_firewall.replaceIptablesRules` **flusht filter INPUT/FORWARD/OUTPUT** und entfernt unseren `-j PRIVYCS-PORTFWD-FWD`-Jump. | DNAT liegt in `nat` (immun). Accept in eigener Chain + **Jump auf jedem Connect re-assertieren** (wie DNS-Enforce/Killswitch es tun). Owner registrieren (H4). |
| **H2** | `PRIVYCS-ACCESS` Default-**DROP** schattet geforwardeten Verkehr. | Unseren FWD-Jump **vor** dem ACCESS-Jump platzieren; Accepts matchen nur den Forward-Flow. Reihenfolge in Test verifizieren. |
| **H3** | DNS-DNAT belegt `nat PREROUTING` Pos 1 (`--dport 53`). | Unseren Chain-Jump **anhängen**, nicht `-I 1`. Unsere Regeln matchen nur `<listen_port> ≠ 53`. |
| **H4** | Firewall-Drift-Monitor meldet unsere Regeln als `added`-Drift (alle 30 s). | `PRIVYCS-PORTFWD*` + `ownerPortForward` in `config_firewall_monitor.go` (`privycsSubsystemChains` `:78`, `firewallRuleOwner` `:131`) registrieren. |
| **H5** | Reboot verliert `ip rule`/`ip route` + iptables. | (a) **Re-Apply on connect** (Gateway-Push); (b) nach Apply `persistIPTablesRules` aufrufen; (c) Table-Name via `ensureRoutingTableDefined` in `rt_tables`. |
| **H6** | Reconciler löscht „absent"-State → Prod-Incident (Shield-Reconcile). | Port-Forward-Reconcile ist **add-only + replace-by-exact-selector**, NIE delete-by-absent (spiegelt `reconcileIPRules:298-363`). Löschen nur auf **expliziten** Delete-Befehl. **Storm-Guard-Cache nie per Timer invalidieren.** |
| **H7** | connmark-Kollision mit fwmark. | Bit **0x40000000** disjunkt von allen fwmarks (Bits 0–21, Bit 31). Immer **maskiert** `--set-xmark .../0x40000000` und `--restore-mark --nfmask/--ctmask 0x40000000` → clobbert fremde Marks nie. |
| **H8** | `ip_rules_sync`-Reconciler räumt fremde Prioritäten im Fenster 1–32765 weg. | Priorität **33000** liegt oberhalb des Fensters → wird nie angefasst. |
| **H9** | Port-Konflikt auf dem Relay (Dienst/anderer Forward/WG-Port/SSH/Gateway). | Gateway-Validierung: eindeutig pro (Relay, proto, listen_port); **Denylist** (53, WG-ListenPorts, 22, Gateway 8090, IKE 500/4500); Agent-Pre-Check `ss -ltnp` ob Port frei. Konflikt → Apply verweigern + benennen. |
| **H10** | Security: Dienst offen im Internet. | Explizites Opt-in pro Forward. **`source_cidr`-Allowlist ist der effektive Schutz** (validiert, leer→NULL, kann nie in die iptables `-s`-Klausel injizieren). **KORREKTUR (Review):** CrowdSec' INPUT-ipset-DROP greift NICHT automatisch — DNAT'te/geforwardete Flows durchlaufen PREROUTING→FORWARD, **nicht** INPUT. Eine CrowdSec-Integration im FORWARD-Pfad (ipset-`-m set`-Match in `PRIVYCS-PORTFWD-FWD`) ist Folgearbeit. Optionales `-m hashlimit` Rate-Limit. Reines L4-Forward, **kein** TLS/SNI-Terminieren. |
| **H11** | IPv6. | Dual-Stack: alle Regeln mit `ip6tables` + `ip -6 rule` spiegeln. `listen_family` (4/6/both). Fall „Relay nur v4, Dienst v6" dokumentieren (NAT64 out of scope). |
| **H12** | Return-Asymmetrie/Hairpin auf dem Relay. | Phase 1: MASQUERADE → conntrack un-DNATet automatisch. Phase 2: Target-Policy-Route bringt Antwort zurück; conntrack sieht beide Richtungen (global `rp_filter=0` hilft). |
| **H13** | MTU/MSS über WG-Hops. | Bestehenden `TCPMSS --clamp-mss-to-pmtu`-Mechanismus (mangle FORWARD) nutzen; Abdeckung des Forward-Flows testen. |
| **H14** | AmneziaWG-Iface. | L3/L4-agnostisch — funktioniert über jedes Tunnel-Iface (`wg*`/`awg*`). |
| **H15** | Ziel in Overlay-/Exit-Namespace oder OpenVPN/IPSec-Target. | **Scope-Grenze:** Phase 1/2 Target = normaler WG-Peer/-Agent. Namespaced/OVPN/IPSec-Targets = spätere Phase (DNAT muss in die Namespace reichen). |
| **H16** | „DB-only reverted in ~40 s". | Port-Forward-State ist **nicht** aus Agent-Reports abgeleitet → nicht betroffen. Trotzdem: State immer über den Sync-Push setzen, nie DB-only. |

---

## 6. Datenmodell

Neue Tabelle `agent_port_forwards` (Migration `<ts>_create_agent_port_forwards.{up,down}.sql`,
golang-migrate, nach dem Single-Baseline; CHECK-Constraints wie `agent_ip_rules`):

| Spalte | Typ | Zweck |
|---|---|---|
| `id` | serial PK | |
| `agent_id` | text FK → agent_configurations | **Relay** |
| `protocol` | text CHECK (tcp/udp) | |
| `listen_port` | int CHECK 1–65535 | öffentlicher Port am Relay |
| `listen_family` | text CHECK (v4/v6/both) | |
| `source_cidr` | text NULL | optionale Allowlist |
| `target_kind` | text (peer/agent/ip) | |
| `target_ref` | text NULL | peer-/agent-Referenz |
| `dest_ip` | inet | Dienst-IP |
| `dest_port` | int | Dienst-Port |
| `wg_interface` | text | Relay-Egress-Iface zum Target |
| `preserve_source` | bool default false | false=Phase1(MASQ), true=Phase2(connmark) |
| `hop_agent_ids` | text[] NULL | optionaler Multi-Hop-Pfad |
| `enabled` | bool | |
| `description`, `created_by`, `created_at`, `updated_at` | | |

---

## 7. Datei-Rezept (Reihenfolge; klont `agent_ip_rules`)

1. `migrations/<ts>_create_agent_port_forwards.{up,down}.sql` — Tabelle + Constraints (down: drop).
2. `cmd/gateway/agent_port_forwards_repository.go` — Struct + `New…Repository` + List/Get/Create/Update/SetEnabled/Delete + `scan…`. Klon von `agent_ip_rules_repository.go`.
3. `cmd/gateway/message_protocol.go` — `MessageTypePortForwardSync = "port_forward_sync"`.
4. `cmd/gateway/websocket_port_forward_sync.go` — `sendPortForwardSyncToAgent` (nur `enabled`), `triggerPortForwardResync`, `handlePortForwardSyncResponse`. Klon von `websocket_ip_rules_sync.go`.
5. `cmd/gateway/websocket_message_router.go` (~`:99`) — `case MessageTypePortForwardSync:`.
6. `cmd/gateway/agent_port_forwards_api.go` — REST + `triggerPortForwardResyncAsync` nach Mutationen + Validierung (H9/H10). Klon von `agent_ip_rules_api.go`.
7. `cmd/gateway/routing_api_routes.go` (~`:216`) — Routen registrieren.
8. `cmd/gateway/websocket_auth_handler.go` (~`:256`) — `g.syncPortForwardsToAgent(agent.ID)` in die On-Connect-Sequenz (**Restart-Überleben, H5**).
9. `cmd/agent/websocket_agent_connection.go` (~`:379`) — `case "port_forward_sync": w.handlePortForwardSync(msg)`.
10. `cmd/agent/port_forward_sync_handler.go` — Apply-Loop (DNAT→`PRIVYCS-PORTFWD`, Accept→`PRIVYCS-PORTFWD-FWD`, Phase2: mark→`PRIVYCS-PORTFWD-MARK` + `ip rule 33000`/`table 60000+id`) → **add-only Reconcile** → `bypassApplyReport`-artiger per-item Report → Response. Nach Apply `persistIPTablesRules`.
11. `cmd/agent/config_firewall_monitor.go` (`:53`/`:78`/`:131`) — `ownerPortForward` + `PRIVYCS-PORTFWD*` registrieren (**H4**).
12. Gateway-Verify/Escalate: die gerade gehärtete Overlay-Routing-Pipeline (`sendOverlayRoutingCommandSync`/`reportOverlayRoutingFailure`/`resolveOverlayRoutingAlert`) für die Apply-Bestätigung mitnutzen (Fehler = Critical, Erfolg = auto-resolve).
13. Frontend: `/servers/<agent>` neuer Tab „Published Services" + API-Service (Design-System-Tabelle `.tbl`, AppListbox statt native select).

---

## 8. Teststrategie (isoliert, Prod unberührt)

Wiederverwendung des isolierten Setups aus der Lasttest-Infra (Scratch-Gateway + Docker-PG,
`docs/load_test_plan.md`):
- **Topologie:** 2 Agenten (Relay + Target) mit WG-Tunnel; ein Forward anlegen.
- **Funktional:** `curl <relay_public>:<listen_port>` erreicht den Dienst am Target (Phase 1);
  Phase 2 zusätzlich: Dienst sieht die **echte Client-IP**.
- **Nicht-Regression (Kern des Auftrags):** iptables-/ip-rule-Snapshot **vor/nach** dem Apply;
  Diff darf NUR unsere `PRIVYCS-PORTFWD*`-Chains + Priorität 33000 + Table 60000 zeigen — keine
  fremde Regel verändert.
- **Chaos:** (a) `firewall_config`-Push (Flush) → Forward überlebt / re-assertiert (H1);
  (b) Agent-Restart → Re-Apply on connect (H5); (c) Delete → sauberer Teardown, keine Orphans;
  (d) Drift-Monitor flaggt unsere Regeln NICHT (H4).
- **Sicherheit:** geblacklistete Quell-IP (CrowdSec-ipset) wird geblockt (H10); `source_cidr`-Allowlist greift.

---

## 9. Rollout & offene Punkte

- **Phase 1:** WG Single-Hop, MASQUERADE, TCP+UDP, Dual-Stack, hinter explizitem Enable. Klein &
  schnell schiffbar — Privycs kann das Regel-Set heute schon technisch.
- **Phase 2:** `preserve_source` via connmark + Policy-Routing; Multi-Hop-Pfad. WG zuerst.
- **Später:** Namespaced-/OpenVPN-/IPSec-Targets (H15); NAT64 (H11); TLS/SNI-Terminierung (L7-Ingress).
- **Vor GA:** Security-Review (öffentliche Exposition), UDP-conntrack-Timeout-Verhalten,
  Ordnungs-Vertrag FORWARD vs. `PRIVYCS-ACCESS` unter Last verifizieren.

---

## Anhang — belegte Belegstellen (Auszug)

- `nat` nie geflusht; einziger Builtin-Flush = `config_firewall.go:161` (filter INPUT/FORWARD/OUTPUT).
- Reservierte Chains/Owner: `config_firewall_monitor.go:78,131`.
- Freie ip-rule-Prio oberhalb `ipRulePriorityMax=32765` (`ip_rules_sync_handler.go:39`).
- connmark = 0 Vorkommen im Agenten; fwmark-Bit-Layout `websocket_agent_domain_routing.go:42,60-64`.
- rp_filter global 0: `websocket_agent_overlay_client_routing.go:1543-1544`.
- On-Connect-Push: `websocket_auth_handler.go:213-257`.
- „No-auto-delete"-Reconcile-Vorbild: `ip_rules_sync_handler.go:298-363`, `routing_sync_handler.go:339`.
- Command-Klon-Vorbild: `agent_ip_rules_{repository,api}.go`, `websocket_ip_rules_sync.go`, `ip_rules_sync_handler.go`.

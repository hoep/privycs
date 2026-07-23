# Lasttest-Plan — Production-Readiness Tier 3.6

**Status:** Entwurf zur Umsetzung (ultracode-Implementierung)
**Datum:** 23. Juli 2026
**Bezug:** `docs/production_readiness_plan.md` §3.6 (1000+ concurrent — nie getestet)
**Scope:** Whole-Gateway-Lasttest gegen eine **isolierte** Instanz. Keine Ausführung gegen Prod.

---

## 0. Randbedingungen (nicht verhandelbar)

1. **Keine Lasttest-Artefakte in der Prod-DB.** Der Test läuft ausschließlich gegen eine
   **Wegwerf-PostgreSQL** (`privycs_loadtest`) und eine **zweite, manuell gestartete**
   `bin/gateway`-Instanz auf einem anderen Port (8095). Die systemd-Prod-Instanz auf 8090
   bleibt unberührt. Nach dem Lauf: Scratch-DB droppen.
2. **Guard-Hook.** `createdb`/`migrate`/`psql`-Schema-Kommandos sind für den Agenten gesperrt
   (sie würden „die LIVE-DB verändern" auslösen). Diese Schritte führt der **Operator** aus
   (Abschnitt 9). Alles andere (Build, Harness, Läufe, Analyse) macht der Agent.
3. **Kein `make build-all`** für den Lasttest-Build — es triggert ein Agent-Selbstupdate.
   Nur `make gateway`.

---

## 1. Was wir wirklich testen (nicht HTTP-RPS)

Das Gateway ist kein Request/Response-Server, sondern ein **statefuler WebSocket-Hub**.
Die realen Last-Achsen, jede code-verankert:

| Achse | Pfad | Warum kritisch |
|---|---|---|
| **Agent-WS-Fan-in + Dispatcher** | `/ws/agent` → `Gateway.agents` map → pro Agent `messageQueue` (10000) × 4 Worker | Kernpfad jeder Meldung; **Drop-on-full** bei Überlast (`websocket_connection_handler.go:192`) |
| **Metrics-Batcher** | `flushMetrics` → `metricsBatcher` (batch 100 / 1s / Channel 50000) | **Zweiter Drop-Punkt** bei Overflow (`metrics_batcher.go:114`); Fan-out ≈ 5×N Statements/s |
| **DB-Schreibpfad** | `WriteSystemMetrics`/`WriteVPNMetrics`/`peer_traffic_metrics` | Pool **50 open / 10 idle** (`connection_pool_manager.go:26`) — wahrscheinlich erster Engpass |
| **Write-Amplification** | Per-Peer-Insert → korrelierter `UPDATE wireguard_peers` (`database_metrics_writer_system.go:570`) | Verdoppelt Writes auf dem heißesten Pfad; Zeilen-Contention über Agenten hinweg |
| **Aggregation-Worker** | `aggregate_*()` SQL-Funktionen, Timer-getrieben (`aggregation_worker.go`) | Table-Scans der heißen Timeseries **während** wir schreiben → Read/Write-Contention |

Die naive Lesart (1000 HTTP-Clients auf `/api/health`) würde **keine** dieser Achsen treffen.

---

## 2. Bekannte Fragilitäten — die Watchlist

Jede hat einen konkreten Anker; der Lasttest soll genau diese Punkte zum Sprechen bringen.

1. **Drei Drop-Punkte, alle still:**
   - Per-Agent-Inbound-Queue voll → Drop (`websocket_connection_handler.go:192`).
   - Metrics-Batcher-Channel voll → Drop (`metrics_batcher.go:114-118, 141-145`).
   - Agent-Outbound `prioritySendCh`/`bulkSendCh` (Buffer 200) voll → Fehler, Heartbeat-Aushungern
     (`websocket_agent_connection.go:571/599`; Prod-Symptom dokumentiert in
     `websocket_agent_senders.go:68`).
2. **DB-Pool-Erschöpfung:** 50 open (`PRIVYCS_DB_MAX_OPEN_CONNS`-Override); ein Config-Reload
   kann still auf 25 schrumpfen (`config_manager.go:42`). Pool-Wartezeit = Frühindikator.
3. **INT32-Sequence-Erschöpfung:** `dns_metrics.id` ist **int4** (`migrations/000_baseline…:16123`) —
   höchstes Volumen, höchstes Risiko. `openvpn_client_events.id` ebenfalls int4. Die heißen
   Timeseries-Tabellen sind Composite-Key (kein serial) → dort **kein** Risiko.
4. **Deadlock-Klasse:** historisch fror `markAgentPeersDisconnected` bei >30s-Ausfällen ein
   (behoben) — Massen-Disconnect unter Last ist genau das Provokationsszenario.
5. **Goroutine-Leaks:** pro Verbindung Read-Loop + 4 Worker + Sender; Connect/Disconnect-Zyklen
   müssen sauber abbauen. `runtime.NumGoroutine()` als Leak-Detektor.

---

## 3. Testarchitektur

```
┌─────────────────────┐     N × wss://127.0.0.1:8095/ws/agent      ┌──────────────────────┐
│  fake-agent harness │ ─────────────────────────────────────────> │  bin/gateway (:8095) │
│  (cmd/loadgen)      │   auth(JWT) + metrics@2s + heartbeat@30s    │  PRIVYCS_CONFIG=     │
│  N Agenten × M Peers│                                             │   scratch-privycs.json│
└─────────────────────┘                                             └──────────┬───────────┘
        │  (optional) M × Browser-WS /ws/metrics                                │
        │  (optional) HTTP-Last auf DB-schwere Endpunkte                        ▼
        ▼                                                            ┌──────────────────────┐
┌─────────────────────┐        scrape :8095/metrics @1s             │  privycs_loadtest DB │
│  Beobachtung        │ <────────────────────────────────────────   │  (Wegwerf, PG17)     │
│  (curl+jq / Grafana)│   queue_depth · dropped · goroutines · pool  └──────────────────────┘
└─────────────────────┘
```

**Vier Bausteine:**

- **A — Observability** (`writeInternalMetrics` in `prometheus_metrics.go`): die fehlenden Zähler.
- **B — Fake-Agent-Harness** (`cmd/loadgen/`): spricht das echte WS-Protokoll.
- **C — Isolierte Umgebung**: Scratch-DB + zweite Gateway-Instanz.
- **D — Läufe & Analyse**: Rampe → Chaos → Soak → Engpass-Karte.

---

## 4. Baustein A — Observability (Voraussetzung, in Prod nützlich)

Das Gateway nutzt **kein** `client_golang` — `prometheus_metrics.go` schreibt das Text-Format
**von Hand pro Scrape**. Also: kein `MustRegister`, sondern eine neue Writer-Methode, die
Live-Werte formatiert. Fünf Instrumente (vier Live-Gauges + ein persistenter Counter):

| Metrik | Typ | Quelle |
|---|---|---|
| `privycs_dispatcher_queue_depth` | gauge | Σ `len(a.messageQueue)` über `Gateway.agents` |
| `privycs_dispatcher_messages_dropped_total` | counter | atomic, inkrementiert an `websocket_connection_handler.go:192` |
| `privycs_metrics_batcher_dropped_total` | counter | atomic, an den Drop-Sites `metrics_batcher.go:114-118, 141-145` |
| `privycs_goroutines` | gauge | `runtime.NumGoroutine()` |
| `privycs_db_pool_connections_in_use` | gauge | `dbManager.GetDB().Stats().InUse` (+ `WaitCount`, `MaxOpenConnections`) |

**Muster (aus dem Recon, verifizierte Anker):** neue Methode `writeInternalMetrics(b)` nach
`h.writeWebSocketMetrics(&b)` (`prometheus_metrics.go:36`); Werte live unter `agentsMutex.RLock()`
lesen; die zwei Drop-Counter als package-level `atomic.Uint64` an den Drop-Sites hochzählen
(ein Live-Read kann einen kumulativen Count nicht rekonstruieren). Naming: `privycs_`-Präfix,
`_total` + `TYPE counter` für die Zähler. Build: `make gateway`.

> Diese fünf Instrumente sind **unabhängig vom Lasttest** wertvoll (Prod-Backpressure-Sicht) —
> deshalb Schritt 1.

---

## 5. Baustein B — Fake-Agent-Harness (`cmd/loadgen/`)

Ein Go-Programm, das das **echte** Protokoll spricht (untreue k6-JS-Nachbildung vermieden).

**Protokoll-Fakten (Recon):**
- Dial `wss://127.0.0.1:8095/ws/agent`, `InsecureSkipVerify` für Dev-Cert, TLS 1.3.
- Envelope: `GatewayMessage{type, agent_id, timestamp, data map, request_id}` (JSON, TextMessage).
- **Auth zuerst:** `type:"auth"`, `data:{agent_id, token, location, version, build_number, …}`.
  Der Token muss ein **echtes** HS256-JWT sein, signiert mit `agent_credentials.jwt_secret` für
  diese `agent_id`; `agent_id` im Envelope muss dem Token-Claim gleichen (Impersonation-Guard,
  `websocket_auth_handler.go:85`). Antwort `type:"auth"`, `data.authenticated=true` abwarten.
- **Metrics-Stream:** `type:"metrics"`, `data.metric_type:"agent_metrics"` + `system`-Objekt
  (cpu_usage, memory_*, load_average, …), optional `network`/`vpn`. Kadenz **2s** (System- und
  VPN-Ticker separat, 500ms Offset).
- **Heartbeat:** `type:"heartbeat"`, `data:{status:"alive"}`, alle **30s** (jeder Frame refresht
  Liveness; Timeout erst nach 5× Intervall).
- **WG-Peer-Traffic:** `type:"peer_traffic"` bzw. `wireguard_interface_sync` — pro Peer eine
  Zeile in `wireguard_metrics_timeseries` + `peer_traffic_metrics` (→ Write-Amplification-Pfad).
- Rate-Limit 500 msg/s/agent (Throttle, kein Drop).

**Harness-Parameter (CLI-Flags):**
```
--gateway wss://127.0.0.1:8095/ws/agent
--agents N              # Zahl gleichzeitiger Fake-Agenten
--peers-per-agent M     # WG-Peers je Agent (Write-Amplification-Hebel)
--metrics-interval 2s
--heartbeat-interval 30s
--ramp-step 50 --ramp-every 30s   # Rampe: alle 30s +50 Agenten
--jwt-mode {credentials|enroll}   # Auth-Quelle (s.u.)
--scenario {ramp|burst|soak}
--suricata-burst-rate 0           # Alert-Sturm-Injektion (Heartbeat-Aushungern)
--disconnect-fraction 0           # Massen-Disconnect (Deadlock-Provokation)
```

**JWT-Beschaffung (zwei Wege):**
- `credentials` (schnell, Operator seedet): pro Fake-Agent eine Zeile in
  `agent_credentials(agent_id, jwt_secret, is_revoked=false)` in der **Scratch-DB**; Harness mintet
  HS256-JWT mit Claim `agent_id`. Ein Seed-Skript erzeugt N Zeilen + gibt die Secrets aus.
- `enroll` (realitätsnah): Harness konsumiert je einen Enrollment-Token via `enroll_auth` und nutzt
  das zurückgegebene JWT — spiegelt eine echte Frischinstallation.

**Isolation-Schutz:** Der Harness weigert sich zu starten, wenn `--gateway` auf `:8090`/Prod-Host
zeigt oder die Ziel-DB `privycs` heißt (defensiver Guard gegen versehentliche Prod-Last).

---

## 6. Baustein C — Isolierte Umgebung

Ein Override genügt: **`PRIVYCS_CONFIG`** → Scratch-JSON mit abweichendem Port **und** DB.
(`GATEWAY_PORT`/`DATABASE_URL` werden ignoriert, sobald eine Config-Datei lädt — `config.go:80`.)

`scratch-privycs.json` (Kopie von `config/privycs.json`):
```jsonc
{
  "gateway":  { "host": "127.0.0.1", "port": 8095, "tls_enabled": true, … },
  "database": { "host": "127.0.0.1", "port": 5432, "name": "privycs_loadtest",
                "username": "privycs", "password": "<scratch>", "ssl_mode": "disable",
                "max_connections": 100 },
  "security": { "jwt_secret": "<throwaway>" },
  "logging":  { "level": "info" }
}
```
Start (unabhängig vom systemd-Prozess):
```
PRIVYCS_CONFIG=/tmp/scratch-privycs.json \
PRIVYCS_JWT_SECRET=<throwaway> PRIVYCS_MASTER_KEY=<64hex> PRIVYCS_DB_PASSWORD=<scratch> \
PRIVYCS_DB_MAX_OPEN_CONNS=100 \
/home/privycs/projects/privycs/bin/gateway
```
DB-Pool für den Test weiten: `PRIVYCS_DB_MAX_OPEN_CONNS=100` (+ PG `max_connections` entsprechend),
damit Pool-Erschöpfung ein **gemessenes** Ergebnis wird, nicht ein künstlich niedriges Artefakt.

---

## 7. Baustein D — Szenarien, Kriterien, Deliverable

### 7.1 Szenarien
1. **Rampe (Knick suchen):** 50 → 100 → … → 1000+ Agenten, je M=50–200 Peers, Metrics@2s.
   Bei jedem Schritt 60s halten, Metriken sampeln. Gesucht: der **Knick**, wo P95-Latenz,
   `queue_depth`, `db_pool_in_use` oder Speicher kippt.
2. **Chaos/Burst** (je isoliert, auf dem Rampen-Knie-Niveau):
   - **Suricata-Sturm:** `--suricata-burst-rate` hoch → `prioritySendCh`-Sättigung, Heartbeat-Verlust?
   - **Massen-Disconnect:** `--disconnect-fraction 0.5` schlagartig → Deadlock-Klasse, Peer-Status-Reconcile.
   - **Browser-Thundering-Herd:** M Browser-Clients gleichzeitig auf `/ws/metrics`.
3. **Soak:** moderates Niveau (z.B. 300 Agenten) über **Stunden** — Goroutine-/Speicher-Leck,
   `dns_metrics`-Sequenzwachstum, Batcher-Drift.

### 7.2 Erfolgs-/Abbruchkriterien
| Signal | Ziel | Abbruch |
|---|---|---|
| API-P95 (DB-schwere Endpunkte) | < 300 ms (Readiness-Plan) | > 1 s anhaltend |
| `dispatcher_messages_dropped_total` | **0** über den Lauf | > 0 (Backpressure verloren) |
| `metrics_batcher_dropped_total` | **0** | > 0 |
| `db_pool_connections_in_use` | < max, `WaitCount` flach | Dauer-Sättigung + wachsende Wartezeit |
| `goroutines` | stabil nach Rampe | monoton steigend im Soak (Leak) |
| `dns_metrics_id_seq` nextval | linear, weit unter 2.1e9 | Hochrechnung < Ziel-Betriebsdauer |

### 7.3 Deliverable
**Engpass-Karte**, kein grüner Haken: „Knie bei N Agenten; erster sättigender Ressourcentyp =
{Dispatcher-Queue | Batcher | DB-Pool | Speicher}; Chaos-Szenario X bricht so; Fix-Liste."
Das ist der Punkt der Readiness-Liste, dessen Ergebnis wir **nicht** vorhersagen können.

---

## 8. Ultracode-Implementierungsplan (Phasen)

Deterministische Orchestrierung; jede Phase ein Fan-out, dazwischen bleibe ich (Haupt-Loop) im Loop.

- **Phase 1 — Observability (parallel, 1 Agent + Verify):** `writeInternalMetrics` + zwei
  atomic-Drop-Counter an den drei Drop-Sites; `make gateway`; `curl :8095/metrics | grep privycs_`
  bestätigt die fünf neuen Zeilen. Adversariale Verifikation: kompiliert, thread-safe (atomic),
  keine neue Dependency.
- **Phase 2 — Harness (parallel, 2 Agenten):** (a) `cmd/loadgen/` WS-Client + Auth + Metrics/HB-Sender
  + Szenario-Engine; (b) JWT-Seed-Skript + Isolations-Guard. `go build ./cmd/loadgen`.
- **Phase 3 — Umgebung (1 Agent, teils Operator):** Scratch-JSON-Generator, Start-Wrapper,
  Teardown-Skript. Die `createdb`/`migrate`-Zeilen als Operator-Runbook (Abschnitt 9).
- **Phase 4 — Trockenlauf (seriell, im Loop):** 5 Fake-Agenten gegen die isolierte Instanz;
  bestätigen: Auth ok, Zeilen landen in der **Scratch**-DB (nicht Prod), Metriken bewegen sich.
- **Phase 5 — Rampe/Chaos/Soak + Analyse:** Läufe fahren, `/metrics` sampeln, Engpass-Karte
  synthetisieren, Fix-Liste ableiten.

Phasen 1–3 sind unabhängig und können teils parallel starten; 4–5 sind seriell und gate-behaftet.

---

## 9. Operator-Runbook (Guard-Hook-gesperrte Schritte)

Diese Zeilen führt der **Mensch** aus (Agent ist blockiert):
```bash
# 1. Scratch-DB anlegen (als postgres-Rolle)
createdb privycs_loadtest

# 2. Schema aus dem Single-Baseline bauen
export DATABASE_URL='postgres://privycs:<scratch>@127.0.0.1:5432/privycs_loadtest?sslmode=disable'
migrate -path /home/privycs/projects/privycs/migrations -database "$DATABASE_URL" up
# Pflicht-Nachzug: der Baseline pinnt search_path='' → sonst "relation does not exist"
psql "$DATABASE_URL" -c 'ALTER DATABASE privycs_loadtest SET search_path TO "$user", public;'

# 3. (nach dem Test) wegwerfen
dropdb privycs_loadtest
```
CLI-frei (falls `migrate` fehlt): `for f in migrations/*.up.sql (sortiert); do psql "$DATABASE_URL" -f "$f"; done`
— genau das Muster aus `internal/test/containers/postgres.go`.

---

## 10. Risiken & Offene Punkte

- **mTLS:** Ist `EnableMTLS` in der Ziel-Config an, akzeptiert das Gateway nur Client-Cert-CN statt
  JWT (`websocket_connection_handler.go:33`). Für die isolierte Instanz **aus** lassen → JWT-Pfad.
- **Aggregation an/aus:** `data_retention_aggregation_config` prüfen. An = realistischere Last
  (Rollup-Contention), aus = niedrigere Schreiblast, aber Dashboard bleibt blank. Empfehlung: **an**,
  um den echten Prod-Zustand zu messen.
- **Harness ≠ Prod-Netzwerk:** Fake-Agenten haben keine echten VPN-Interfaces; `network`/`vpn`-Objekte
  sind synthetisch. Für Schreiblast-Volumen egal, für Inhaltsvalidierung nicht das Ziel.
- **Ehrlichkeitsgebot:** Wenn ein Lauf abbricht oder ein Drop-Counter steigt, wird das als
  **Ergebnis** berichtet (mit Zahlen), nicht als bestandener Test. Das ist der ganze Zweck.
```

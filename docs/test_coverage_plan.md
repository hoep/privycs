# Test-Coverage-Plan — §1.2 production-readiness

**Datum:** 23. Mai 2026  ·  **Ziel:** 80 % Statement-Coverage, audit-bestehbar  ·  **Hauptplan:** `docs/production_readiness_plan.md` §1.2

---

## 0. Ehrlicher Ist-Stand (gemessen 23. Mai 2026)

```
Go-Quelldateien:           1 155
Test-Dateien:                187  (~16 % File-Coverage by count)
pkg/ Statement-Coverage:    3,5 %  (testlauf bricht in pkg/logger ab)
pkg/security:              88 %    (aber 1 echter Bug → Test fails)
cmd/gateway Quelldateien:    563
  davon DB-koppelnd:         298  (g.dbManager / db.ExecContext / ...)
  davon DB-frei:             265
cmd/gateway Tests:            65
cmd/agent Tests:              25
internal/vpn-service Tests:   45
go.mod hat bereits:        sqlmock v1.5.2, testify v1.11.1
```

**Gröbste Lücken (>500 LOC, kein Test):** `ipsec_interfaces_api.go` (2 512), `ipsec_mobile_profiles.go` (2 480), `interface_migration_service.go` (2 344), `openvpn_overlay_api_handlers.go` (2 075), `unified_routing_engine.go` (1 628), `openvpn_interfaces_api.go` (1 609), `overlay_client_routing.go` (1 525), `overlay_client_routing_api.go` (1 478), `db_maintenance_api.go` (1 436), `database_metrics_writer.go` (1 389), `domain_routing_repository.go` (1 388), `openvpn_clients_api.go` (1 276), `ipsec_pki_api.go` (1 225), `shield_provider_link_api.go` (1 173), `round_robin_rotation_worker.go` (1 169).

## 1. Ziel & Audit-Kriterium

- **80 % Statement-Coverage** (CLAUDE.md-Vorgabe, plan §1.2).
- **Domain-Layer 90 %** (Geschäftslogik in `internal/vpn-service/domain/*`).
- **Repository-Layer 80 %** über sqlmock (alle 298 DB-koppelnden Files).
- **HTTP-Handler 80 %** über `httptest` (alle ~95 Endpoints).
- **Critical-Security-Paths 95 %+**: Auth, Encryption, Agent-Update-Signing, JWT, MFA, CSRF.
- **`go test -race ./...` exit 0** auf Main bei jedem Push.
- **CI hartet `test`-Job** von SOFT (heute) auf HARD, sobald Floor erreicht ist.
- **Coverage-Ratchet:** Per-Package-Floor in `docs/coverage_floor.json`; CI failed wenn ein Package unter seinen Floor fällt.

## 2. Architektur-Entscheidungen (alle vor Code-Arbeit klären)

### 2.1 Mock-Strategie
- **DB:** `go-sqlmock` (schon in go.mod) — keine echte PostgreSQL für Unit-Tests.
- **HTTP-Handler:** `net/http/httptest.NewRecorder` + handler direkt; kein Server-Boot.
- **External-Calls:** `httptest.NewServer` für outbound HTTPS-Aufrufe (Let's Encrypt, OAuth-Providers, LDAP-Stub).
- **WebSocket-Hub:** in-memory Fake der `AgentConnection`-Struktur; keine echte WS-Verbindung pro Test.
- **Subprocess (`exec.Command`):** hinter ein interface (`commandRunner`) extrahieren, Fakes in Tests.
- **Filesystem:** `t.TempDir()` + relativen Pfad, kein `/etc`-Mock.

### 2.2 Integration-Tests
- **`testcontainers-go` mit PostgreSQL 17** für Integration/E2E (matched Live-Version).
- Eigener Build-Tag `integration` — vom Default-Unit-Run ausgeschlossen.
- In CI in separatem Job, langsamer, kann SOFT bleiben.

### 2.3 Repository-Pattern (DB-Entkopplung)
- **Pro Domäne ein Repository-Interface in `cmd/gateway/repos/<domain>.go`**: `AgentRepository`, `IPSecRepository`, `OpenVPNRepository`, `UserRepository`, `WireGuardRepository`, etc.
- Aktuelle DB-Calls aus 298 Files schrittweise hinter die Interfaces ziehen — **keine Geschäftslogik anfassen**, nur DB-Zugriff verschieben.
- Interfaces ermöglichen `sqlmock` *oder* Fake-In-Memory-Implementation in Tests.
- **Risk:** das ist effektiv die Hälfte von §2.2 (Monolith-Schnitt). Plan: Repository-Schnitt VOR dem vollen Monolith-Schnitt → liefert Coverage UND Refactoring-Bahn gleichzeitig.

### 2.4 Test-Layout-Konvention
- `<file>_test.go` neben `<file>.go` für Unit-Tests (heute schon Praxis).
- `_integration_test.go` für `//go:build integration` Tests.
- `testdata/` neben dem Test-File für Fixtures (JSON-Configs, Sample-PEMs, Migrations-Subsets).
- **Keine** globalen Test-Helper-Dateien außerhalb des Packages — keine `testutil`-Magie.
- Naming: `TestXxx_<Scenario>` mit `t.Run("subscenario", ...)` für Tabellen.

### 2.5 Coverage-Reporter
- `go test -race -short -coverprofile=coverage.out -covermode=atomic ./...`
- `go tool cover -func=coverage.out` für Per-Funktion-Übersicht.
- HTML Report nur lokal (`coverage.html`), nicht ins Repo.
- CI veröffentlicht `coverage.txt` (Summary) als Action-Artefakt.

## 3. Phasen mit Aufwandsschätzung

> **Konvention:** Aufwand in Personen-Tagen (PT) bei ~6 h Fokus/Tag. „Inkrementell" heißt: kann über Wochen gestreckt werden.

### Phase A — **Repair** (1–2 PT, Voraussetzung für alles weitere)

Die Testlaufkette muss erstmal grün sein, sonst ist jede Coverage-Zahl Müll.

- [ ] `pkg/logger` flaky concurrent-test stabilisieren (Race in `TestConcurrent...`)
- [ ] `pkg/security` `TestValidateIPAddress/invalid_format` korrigieren (`256.256.256.256` *ist* ungültig → Test hat `wantErr=false`, müsste `true` sein)
- [ ] Inventar aller heute roten Tests via `go test -short ./...`, jeden einzeln triagieren (Bug vs flaky vs falsche Assumption)
- [ ] `make test-unit` so wiederherstellen, dass es lokal 0 ausgibt
- [ ] CI-Job `test` läuft weiter als SOFT, sollte ab Phase-A-Ende aber per-package-stabil sein

**Acceptance:** `go test -race -short ./pkg/... ./internal/...` exit 0.

### Phase B — **Measure** (0,5 PT)

- [ ] Vollständiger Coverage-Lauf erfassen: `go test -race -short -coverprofile=baseline.out -covermode=atomic ./...` (DB-koppelnde Packages werden hier viel Code als „untested" zeigen — genau das wollen wir wissen)
- [ ] Per-Package-Coverage als `docs/coverage_baseline_2026_05_23.txt` ablegen (Audit-Trail)
- [ ] Per-Package-Floor in `docs/coverage_floor.json` setzen: aktueller Wert minus 1 % (Schutz gegen Regression sofort, Anhebung später)
- [ ] CI-Job ergänzen: `scripts/coverage_check.sh` vergleicht Run vs Floor → exit 1 wenn ein Package unter Floor fällt

**Acceptance:** Baseline dokumentiert, Floor-Datei committet, CI prüft Floor (SOFT).

### Phase C — **Test-Infrastruktur** (3–5 PT)

Vor dem Mass-Writing brauchen wir wiederverwendbare Bausteine.

**Erste Lieferung (commit ab Phase B):** `pkg/testutil` neu angelegt. Bewusst nicht im `internal/`-Baum, damit cmd/agent + cmd/gateway + pkg/* importieren können.

- [x] **`testutil.CommandRunner`** — Interface (Run, RunCombined) plus
  `testutil.OSCommandRunner` (Produktiv-Impl, exec.CommandContext) und
  `testutil.FakeCommandRunner` (FIFO-Stub-Queue, History-Recording, FailOpen-
  Modus, threadsicher). Zero call-site migration -- Phase D-F-Tests akzeptieren
  die Interface direkt. Coverage 78.4 % aus eigenen Tests.
- [x] **`testutil.NewSQLMock(t)` / `NewSQLMockExact(t)`** — go-sqlmock-Wrapper
  mit `t.Cleanup`-Hook und `QueryMatcherRegexp` als Default (das einzig
  brauchbare Default für eine Codebase, die SQL dynamisch baut). Plus
  `MustQuoteIdent` für gemischte-Case-Bezeichner.
- [ ] **Repository-Interfaces** für die 6 Top-Domänen anlegen (`AgentRepository`, `IPSecRepository`, `OpenVPNRepository`, `WireGuardRepository`, `UserRepository`, `OverlayRepository`) — leer, nur die Signaturen, plus eine `*sqlImpl`-Struktur, die `*sql.DB` wrappt. Noch keine Migration der Call-Sites.
- [ ] **Domain-spezifische Helpers** im jeweiligen Package:
  - `newFakeAgent(t, opts...) *AgentConnection` — in-memory Agent-Stub
  - `newGatewayForTest(t) *Gateway` — Gateway mit allen Sub-Components als nil/fake
  - `mustEncryptKey(t, km, plain) string` — §0.1-Verschlüsselungspfade
  - `tlsCertPair(t) (certPEM, keyPEM string)` — Ed25519/EC für PKI-Tests
- [ ] **httptest-Pattern dokumentieren** — eine Referenz für Handler-Tests
- [ ] **Migration `cmd/agent/exec_helper.go`** auf `testutil.CommandRunner` — opt-in, keine Bulk-Refactoring-Welle.

**Acceptance:** 1 Referenz-Test pro Pattern (Repository, Handler, Command-Runner) grün; Test-Helpers in mindestens 2 Tests genutzt; Repository-Interfaces compilieren (auch wenn noch nicht genutzt).

### Phase D — **Critical-Security-Paths** (5–8 PT)

Höchster Audit-Wert pro Test-Zeile. Diese Pfade müssen ≥95 % sein.

- [ ] **Encryption** (`AgentKeyManager`, `EncryptedString`, `key_material.go`) — §0.1 hat Round-Trip-Tests, jetzt vollständige Branch-Coverage (master-key vs agent-key Path, Backfill-Logic, tolerantes Decrypt). Aktuelle Coverage ~60 % schätzweise.
- [ ] **Auth** (`auth_service.go`, `auth_endpoints.go`, `auth_middleware.go`) — Login/Refresh/Logout-Pfade, MFA-Verzweigungen, JWT-Validation, Session-Lifecycle, Cookie- vs Bearer-Pfad, CSRF-Check.
- [ ] **Agent-Update-Signing** (`cmd/gateway/agent_signing.go`, `cmd/agent/agent_verify_signing.go`) — Lazy-Init, Persist-Path, Sign-Cache, Enforce-Mode-Reject-Branches.
- [ ] **PKI** (`cmd/gateway/ipsec_pki_*`, `cmd/gateway/openvpn_pki_*`, `cmd/agent/websocket_agent_openvpn_pki.go`) — Cert-Generation, Revocation, CRL-Update, Signing.
- [ ] **VICI-Encoder** (`cmd/agent/ipsec_vici_client.go`) — Round-Trip + Boundary-Tests (Key-Len 255, Value-Len 65535, Packet-Len 2^32, Overflow-Branches).

**Acceptance:** Per-Datei ≥ 90 % für die genannten; `coverage_floor.json` für diese Packages auf den neuen Wert anheben.

### Phase E — **HTTP-Handler-Layer** (10–15 PT, gut parallelisierbar)

~95 Endpoints im Gateway. Pro Handler ein `httptest`-basierter Test mit min. 3 Szenarien (happy / 4xx / 5xx).

- [ ] Liste der Handler aus `cmd/gateway/gateway_core_routes_*.go` extrahieren — Single-Source-of-Truth
- [ ] Pro Handler-Datei ein Test-File anlegen (heute fehlt der Großteil, siehe §0 Top-15-Liste)
- [ ] Auth-Middleware via Test-Context vortäuschen (kein echter JWT — direkt `JWTClaims` in den Context injizieren)
- [ ] Request-Body-Validierung, Response-Shape, Status-Codes pro Endpoint abdecken

**Top-Priorität (große & risikoreiche Files):**
1. `ipsec_interfaces_api.go` (2 512 LOC)
2. `ipsec_mobile_profiles.go` (2 480)
3. `interface_migration_service.go` (2 344) — *Service, kein Handler — andere Pattern*
4. `openvpn_overlay_api_handlers.go` (2 075)
5. `openvpn_interfaces_api.go` (1 609)
6. `openvpn_clients_api.go` (1 276)
7. `ipsec_pki_api.go` (1 225)
8. `shield_provider_link_api.go` (1 173)

**Acceptance:** Mindestens die Top-8-Files auf ≥ 60 % Branch-Coverage; alle 95 Endpoints haben min. 1 happy-path-Test.

### Phase F — **Repository-Layer (DB-Calls)** (8–12 PT)

Die 298 DB-koppelnden Files schrittweise hinter die Interfaces aus Phase C ziehen, dann mit sqlmock testen.

- [ ] Per Domain-Repository: Call-Sites identifizieren (`grep g.dbManager` pro Domäne), Methoden in das Interface heben
- [ ] Konkrete `sqlImpl` mit der bisherigen Query — *byte-identisch* (Funktionserhalt)
- [ ] Test-File pro Repository: für jede Methode (a) happy path mit sqlmock, (b) DB-Error-Pfad, (c) leere/null-Ergebnis
- [ ] Schema-Tests: Migrations als Fixtures laden gegen sqlmock — nicht möglich → für echte Schema-Tests Phase G

**Acceptance:** Repository-Interfaces decken die 298 DB-Files ab; Tests laufen ohne PostgreSQL.

### Phase G — **Integration / E2E** (4–6 PT)

Echtes PostgreSQL via `testcontainers-go`, eigener Build-Tag.

- [ ] `internal/test/containers` — Helper `PostgresContainer(t)` → liefert `*sql.DB` + apply Baseline-Migration aus §3.5
- [ ] **Critical-Flow-Tests:**
  - Enrollment-Flow: connect-client enrollment v2 → DB-Row erscheint → Agent-Update-Mock prüft korrektes Binary
  - Auth-Flow: Login → Cookie gesetzt → API-Call mit Cookie → Logout → Cookie cleared
  - IPSec-Konfig-Push: PSK in DB encrypted → Agent erhält dechiffriert → swanctl-Config geschrieben
  - OpenVPN-Cert-Lifecycle: CA gen → Client-Cert sign → CRL update
- [ ] CI-Job `integration` separat (langsamer), SOFT bis stabil

**Acceptance:** 4 E2E-Tests grün gegen testcontainer; Lauf < 2 min.

### Phase H — **CI-Ratchet aktivieren** (0,5 PT)

- [ ] `scripts/coverage_check.sh` (Phase B) auf HARD setzen — Floor-Underrun blockiert PRs
- [ ] Floor-Anhebung: nach jedem Phase-D/E/F-Increment Floor neu setzen (immer auf gemessenen Wert minus 1 %)
- [ ] ci.yml `test`-Job `continue-on-error: false`

**Acceptance:** CI failed wenn ein Package unter seinen Floor fällt; PRs ohne Tests fürs neue Code werden blockiert.

### Phase I — **Sustaining** (kontinuierlich)

- [ ] Jeder neue Handler/Service kommt MIT Test-File
- [ ] Code-Review-Checkliste: Tests vorhanden? Coverage gemessen? Floor angehoben?
- [ ] Quartalweise `coverage_floor.json` review

## 4. Coverage-Ziel pro Layer (Endzustand §1.2 abgeschlossen)

| Layer | Heute | Ziel | Strategie |
|---|---|---|---|
| `pkg/security`, `pkg/logger` | 88 % / ? | 95 % | Phase A + D |
| `pkg/proto/*` | 0 % | 50 % | Generated code — niedriger Floor genügt |
| `internal/vpn-service/domain` | ~85 % | 90 % | bereits stark; ausweiten |
| `internal/vpn-service/application` | mid | 85 % | Use-Cases + DTOs |
| `internal/vpn-service/infrastructure` | mid | 80 % | mit sqlmock-Pattern |
| `cmd/gateway` (Handlers) | <5 % | 80 % | Phase E |
| `cmd/gateway` (Services/Repos) | <5 % | 80 % | Phase F |
| `cmd/agent` | mid | 75 % | viele Sub-Process-Calls — `commandRunner`-Mock |
| `cmd/privycs-connect` | low | 70 % | Plattform-spezifischer Code — niedrigerer Floor |
| **Aggregate** | **~5 %** | **80 %** | |

## 5. Tooling

- Bereits in `go.mod`: `go-sqlmock`, `testify/require`+`testify/assert`.
- Neu zu addieren:
  - `testcontainers-go` (Phase G)
  - `httpexpect` ist optional — `httptest`+`testify` reicht
- `golangci-lint` Linter `testifylint` aktivieren (Best-Practices erzwingen, wenn man testify nutzt)
- Coverage-Threshold-Tool: eigenes 50-Zeilen-Script (`scripts/coverage_check.sh`) — keine externe Abhängigkeit

## 6. Eigentümer-Entscheidungen

- [ ] **Phase G testcontainers-go als Dependency akzeptieren?** Bringt Docker-Anforderung in CI. Alternative: vorhandener PG-Setup in CI (siehe §3.5 `migrations`-Job) wiederverwenden.
- [ ] **Repository-Interface-Schnitt vor oder parallel zu §2.2 Monolith-Schnitt?** Empfehlung: vorher — gibt §2.2 freien Lauf, weil die Domain-Grenzen schon stehen.
- [ ] **Soll der `test`-Job hart blockieren ab Phase H?** Empfehlung: ja, sonst hat das Gate nur Symbolwert.
- [ ] **Welcher Coverage-Floor für `cmd/privycs-connect` (Plattform-Code)?** Plattform-spezifisches GUI-IPC-Routing ist schwer zu mocken; 70 % realistisch.

## 7. Sequenz & Abhängigkeiten

```
A (Repair, 1-2d)  ──>  B (Measure, 0.5d)  ──>  C (Infra, 3-5d)
                                                    │
                                              ┌─────┼─────┐
                                              ▼     ▼     ▼
                                            D     E     F
                                          (5-8d) (10-15d) (8-12d)
                                              │     │     │
                                              └─────┼─────┘
                                                    ▼
                                              G (Integration, 4-6d)
                                                    │
                                                    ▼
                                              H (Ratchet, 0.5d)
                                                    │
                                                    ▼
                                              I (Sustain — ongoing)
```

**Kritischer Pfad (A → B → C → H):** ~5–8 PT bis CI-Ratchet aktiv. Damit ist die Regression-Schutz gewährleistet, auch wenn die Ziel-80 % noch nicht erreicht sind.

**Realistische Gesamtschätzung A–H:** **30–50 PT** Single-Engineer. Parallelisierbar auf 2 Engineers → ~3–5 Wochen Wallclock.

## 8. Acceptance-Kriterien für §1.2 *abgeschlossen*

1. `go test -race ./...` exit 0, ohne `-short`-Flag.
2. Aggregat-Statement-Coverage ≥ 80 % (gemessen via `go tool cover -func=...`).
3. Per-Layer-Floor (siehe §4) erreicht.
4. `coverage_floor.json` enthält die finalen Werte; CI failed bei Regression.
5. Mindestens die 8 Top-LOC-Files (>1 000 LOC, alle in §0) auf ≥ 60 % branch-coverage.
6. Repository-Pattern umgesetzt — kein `g.dbManager`/`db.ExecContext` mehr direkt in Handler-Files (alle hinter Repository-Interface).
7. 4 E2E-Tests grün, Lauf < 2 min, läuft per `make test-integration` lokal.
8. `make test-unit` (Phase A wiederhergestellt) läuft < 90 s lokal.
9. CI `test`-Job ist HARD.

---

**Hinweis:** Dieser Plan ist explizit *gestreckt*. Er kann inkrementell über Wochen abgearbeitet werden — jede Phase liefert eigenständigen Wert (auch Phase A allein macht den Test-Output trustworthy). Der CI-Ratchet (Phase H) ist der wichtigste *Hebel*: ist er aktiv, wird der Rest organisch durch Reviews getrieben statt durch einen Big-Bang-Coverage-Sprint.

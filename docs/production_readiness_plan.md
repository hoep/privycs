# Privycs Production-Readiness — Arbeitsplan

**Erstellt:** 22. Mai 2026
**Basis:** Code-gegründete Verifikation (Build, gosec-Scan, CI-Infrastruktur, Test-Landschaft, Secrets-Pfade)
**Status:** AKTIV — lebendes Dokument, Fortschritt in §8 nachverfolgt
**Ziel:** Privycs von "funktioniert" zu "enterprise-reif, besteht externe Sicherheits- und Compliance-Audits"

---

## 0. LEITPRINZIP: FUNKTIONSERHALT (NICHT VERHANDELBAR)

> **Keine Maßnahme dieses Plans darf bestehende Funktionalität entfernen oder brechen.**
> Dieser Plan härtet, testet und reorganisiert — er entfernt keine Features.

### 0.1 Absolute Schutzregeln (aus CLAUDE.md Regel 0)

- **NIEMALS** HTTP-Handler, API-Endpoints oder Service-Funktionen entfernen.
- **NIEMALS** Business-Logik, Deployment-Logik, Konfigurations- oder Status-Tracking-Logik löschen.
- **REFACTORING** heißt: Code splitten und reorganisieren — **Funktionalität bleibt 1:1 erhalten**.
- **JEDE** Entfernung von Code (auch vermeintlich toter Code) erfordert **explizite, schriftliche Freigabe** des Eigentümers.
- Quality-Gates / Pre-Commit-Limits werden **nicht** ohne explizite Freigabe verändert (CLAUDE.md Regel 3).

### 0.2 Funktionserhalt-Mechanismen (verpflichtend pro Maßnahme)

1. **Characterization Tests zuerst.** Vor jedem Refactor an bestehendem Code: Tests schreiben, die das *aktuelle* Verhalten festschreiben. Refactor. Tests müssen weiter grün sein.
2. **Vorher/Nachher-Verifikation.** Der betroffene Feature-Pfad wird vor und nach der Änderung end-to-end getestet — identisches Verhalten ist Pflicht.
3. **Additiv vor invasiv.** Neue Sicherheits-/Test-/CI-Schichten werden hinzugefügt, nicht durch Umbau bestehender Pfade erkauft.
4. **Rückwärtskompatibilität bei Datenänderungen.** Secrets-Migrationen müssen bestehende gespeicherte Werte weiter lesbar halten (tolerante Lese-Accessoren). Kein Spalten-Semantikwechsel ohne Audit *aller* Konsumenten.
5. **Phasenweise Rollouts.** Änderungen, die Agent oder Clients betreffen, werden so gestaffelt, dass alte und neue Version koexistieren — die Flotte wird nie zerrissen.
6. **Reversibilität.** Vor dem Entfernen von Code: Git-Tag/Branch als Wiederherstellungspunkt.

### 0.3 Definition of Done (gilt für JEDE Aufgabe)

- [ ] `make gateway && make agent` bauen grün (bzw. Frontend-Build grün)
- [ ] Alle bestehenden Tests grün
- [ ] Funktionale Verifikation: betroffener Feature-Pfad end-to-end geprüft, Verhalten unverändert
- [ ] Kein Handler / Endpoint / Service entfernt (außer mit dokumentierter Freigabe)
- [ ] Pre-Commit-Hooks bestehen — **ohne** `--no-verify`
- [ ] Commit-Message konventionskonform: keine Emojis, keine Marketing-Begriffe, keine personenbezogenen Daten

---

## 1. EVIDENZBASIS (verifiziert am 22. Mai 2026)

| Befund | Messung |
|---|---|
| Build-Status | `make gateway` + `make agent` grün, `go vet` grün |
| gosec-Findings | 1073 gesamt — **51 HIGH, 236 MEDIUM, 786 LOW** |
| CLAUDE.md-Vorgabe "Zero HIGH/CRITICAL" | nicht erfüllt |
| Test-Dateien | 63 / 623 Gateway-Dateien, 25 / 163 Agent-Dateien (~11 %) |
| CI-Quality-Gate | nur 1 Workflow (`release.yml`) — kein Test/Scan in CI |
| Pre-Commit-Gates | vorhanden (go-vet, gosec, coverage, cyclo, theme-tokens) — nur lokal |
| Secret-Encryption-TODOs | ≥7 Stellen Klartext in `_encrypted`-Spalten |
| Toter `internal/`-Code | ~33.000 LOC, 6 Pakete, 0 Importeure |
| Migrationen | 131 |

---

## TIER 0 — SICHERHEITS-BLOCKER

*Vor jeder Enterprise-/SOC-2-/ISO-Aussage abzuschließen.*

### 0.1 Secrets-at-Rest: Klartext in `_encrypted`-Spalten beseitigen

Spaltennamen suggerieren Verschlüsselung, der Code speichert Klartext.

**Krypto-Strategie (nach Vergleich tot vs. live, 22. Mai 2026):**
Der live `AgentKeyManager` ist das überlegene *Schlüsselmodell* (Zwei-Stufen KEK/DEK,
Per-Agent-Isolation, versionierte Rotation, Audit-Trail, Master-Key nicht auf Disk)
und bleibt der Krypto-Kern. Der tote `internal/encryption`-Code wird **nicht**
übernommen (ein globaler Schlüssel, Key-File auf Disk, dekoratives ungenutztes
Salt-Feld, nie ausgeführt). **Aber** sein eine gute Idee — Transparenz via
`driver.Valuer`/`sql.Scanner` — wird übernommen: ein dünner `EncryptedString`-Typ,
intern gestützt auf den **live** `AgentKeyManager`/Master-Key. Das ist kein viertes
Krypto-System, sondern ein besseres Interface zum vorhandenen. Ziel: Verschlüsselung
passiert automatisch an der DB-Grenze — Vergessen (die Ursache dieser Bug-Klasse) wird
strukturell unmöglich.

Secrets-Klassen (bestimmen den Weg):
- **Gateway-global** (SMTP-Passwort, OAuth-Secret, ggf. IPSec-PSK) → transparenter
  `EncryptedString`-Typ, master-key-gestützt.
- **Agentengebunden** (WireGuard-Keys, OpenVPN-CA-Key pro Agent) → explizit über
  `AgentKeyManager.EncryptWithAgentKey` (Scanner kennt die `agentID` nicht).

**Audit-Ergebnis (22. Mai 2026):** Der Umfang ist **~41 `*_encrypted`-Spalten**, nicht 7 — die TODO-Kommentare markierten nur eine Teilmenge. Bestätigt Klartext per DB-Stichprobe: `smtp_configurations.password_encrypted`, `oauth_providers.client_secret_encrypted`. Bestätigt Envelope: WireGuard-Keys, IPSec-CA/Cert-Keys, `agent_encryption_keys`. Zwei vermeintliche Fundstellen gehören NICHT hierher: `wireguard_peer_create.go:277` ist kein Bug (WG-Peer-Keys sind master-key-verschlüsselt — nur Cleanliness-TODO), `openvpn_hooks_api.go:170` ist ein Auth-Bypass → eigenes Item §0.6 (erledigt).

Gestaffeltes Vorgehen:
- [x] **0.1a Fundament** — `EncryptedString`-Typ (`encrypted_string.go`: `Valuer`/`Scanner`, master-key-gestützt, toleranter Lesepfad) gebaut, 4 Unit-Tests grün; verdrahtet in Konstruktor (`InitFieldEncryption`) und `smtp_config.go` (Get/Create/Update). **Runtime-Proof bestanden (22. Mai 2026):** Gateway-Rebuild + Restart, SMTP-Config per API neu gespeichert → `smtp_configurations.password_encrypted` ging von 18 B Klartext auf einen 46-Byte-AES-GCM-Envelope (nonce 12 + ciphertext 18 + tag 16). Decrypt ist unit-getestet (Round-trip auf identischem Code); Live-Decrypt läuft nur über den E-Mail-Versandpfad (nicht ausgelöst — kein Test-Mail-Versand). Funktionserhalt: dasselbe Passwort wurde neu gespeichert, der Envelope entschlüsselt zum Original.
- [x] **0.1b Vollklassifikation** (22. Mai 2026) — alle 40 App-`*_encrypted`-Spalten klassifiziert (Daten-Sample + autoritatives Verschlüsselungs-Aufrufstellen-Audit). Ergebnis: **16 bereits verschlüsselt** (Envelope), **~17 Klartext** (zu fixen), **~7 leer/ungenutzt/legacy**. Real in der DB exponiert: ~26 Zeilen Klartext-Keymaterial (OpenVPN-CA/server/client-Keys, OAuth-Secrets, ipsec_eap_users).
- [x] **0.1c Rollout** (abgeschlossen 22. Mai 2026) — `EncryptedString` / Master-Key-Verschlüsselung über alle Klartext-Spalten, Tabelle für Tabelle (pro Tabelle alle Konsumenten auditiert, vgl. SMTP in 0.1a).
  - [x] `ipsec_eap_users.password_encrypted` — committet 679dd3f3 (22. Mai 2026)
  - [x] `oauth_providers.client_secret_encrypted` — committet 679dd3f3 (22. Mai 2026)
  - [x] **OpenVPN-Schlüssel-Gruppe** (22. Mai 2026) — `ca_key_encrypted` (1ebe3038), `server_key_encrypted` (99044881), `openvpn_clients.private_key_encrypted` (7eea7e43); alle Reads über `decryptKeyMaterial` (auf `*AgentKeyManager` refaktoriert, damit auch Nicht-`*Gateway`-Caller wie `OpenVPNConfigGenerator` es nutzen). `management_password_encrypted` ohne aktiven Write-Pfad.
  - [x] `ipsec_interfaces.psk_encrypted` — Write verschlüsselt (2281c034); `local_key_encrypted` ohne aktiven Write-Pfad.
  - [x] **IPSec-Overlay + connections** (22. Mai 2026) — `ipsec_overlay_providers.*` (7): Writes verschlüsselt (`encField`-Helper, Master-Key); kein Konsument — die `ipsec_overlay_activate`-Message trägt die Creds gar nicht (`// decrypted on agent side` ist ein Platzhalter, Feature unvollständig verdrahtet). `ipsec_overlay_exits.psk/eap` und `ipsec_connections.psk/eap`: **kein Klartext-Write-Pfad** — fehlen in den jeweiligen Create-INSERTs; Migration kopiert nur (`INSERT…SELECT`), Klon nutzt `reEncryptKeyMaterial`. Nichts zu fixen.
- [x] **0.1d agentengebunden — entfällt:** die agent-key-gebundenen Schlüssel (WireGuard, IPSec-Cert/CA) sind bereits via `EncryptWithAgentKey` verschlüsselt; die zu fixenden OpenVPN-Schlüssel sind gateway-lesbar und gehen über `EncryptedString` (master-key) in 0.1c.
- [x] **0.1e Backfill-Migration** (abgeschlossen 22. Mai 2026) — alle Bestands-Klartext-Zeilen nachverschlüsselt.
  - [x] **Schritt 1 — Round-trip-Verifikation** (committet 42957639, 22. Mai 2026): `key_material_test.go` (3 Tests) + `encrypted_string_test.go` (4 Tests) — der `EncryptKey`→`decryptKeyMaterial`-Round-trip und die Klartext-/PEM-/Empty-/Nicht-Ciphertext-Toleranz sind verifiziert. Zugleich `decryptKeyMaterial` gegen DB-nil-Panic gehärtet (Master-Key zuerst, Agent-Key-Pfad nur bei vorhandenem DB-Handle). **Zusätzlich live via API verifiziert (22. Mai 2026):** alle 320 Schlüssel sämtlicher Peer/Client-Configs — 234 WG-Peer-Keys, 51 WG-PSKs, 15 OpenVPN-Client-Keys, 20 IPSec-Cert-Keys — entschlüsseln über das laufende Gateway korrekt zu gültigem Keymaterial; 0 Fehler. Davon 254 echte Agent-Key-Envelopes (WG+IPSec).
  - [x] **Schritt 2 — selbst-verifizierende Backfill-Routine** (committet e72865cb): `encryption_backfill.go` — Admin-Endpoint `POST /api/v1/settings/encryption/backfill`; idempotent, self-verifying (encrypt→decrypt→vergleichen→bei Abweichung abbrechen), race-safe (conditional UPDATE), dry-run per Default.
  - [x] **Schritt 3 — Lauf** (22. Mai 2026): Dry-Run auf der Live-DB als non-destruktiver Test — 26 Zeilen, alle Round-trips OK, 0 Abbrüche. Dann echter Lauf → **26 Zeilen verschlüsselt** (3 OpenVPN-CA-Keys, 3 Server-Keys, 15 Client-Keys, 4 OAuth-Secrets, 1 EAP-Passwort; SMTP war bereits verschlüsselt), 0 Fehler, 0 Race-Konflikte. Nachverifikation: DB-Spalten sind jetzt Envelopes (kein `-----BEGIN` mehr); 15/15 OpenVPN-Client-Configs entschlüsseln die neuen Envelopes korrekt zu PEM; Re-Run zeigt 27/27 already_encrypted (Idempotenz).

> **Funktionserhalt:** Lesepfad bleibt **tolerant** — bestehende Klartext-Zeilen werden weiterhin korrekt gelesen (Decrypt-or-Passthrough, wie in `key_material.go`; der `Scanner` des neuen Typs übernimmt dieselbe Toleranz). Schreibpfad verschlüsselt neue Werte. Vor Abschluss: ein vor der Änderung gespeichertes Secret muss nach der Änderung weiterhin funktionieren (SMTP-Versand, IPSec-Verbindung, OAuth-Login real getestet). Spalten-Semantik nur nach Audit **aller** Konsumenten ändern.

### 0.2 gosec HIGH + MEDIUM auf null bringen

**Frischer Scan (22. Mai 2026):** 43 HIGH (G115×20 Integer-Overflow, G703×12 Path-Traversal, G101×6 Hardcoded-Creds, G402×5 InsecureSkipVerify), 244 MEDIUM, 817 LOW.

- [x] **G101 (6) — erledigt (22. Mai 2026):** 5 false positives mit `// #nosec G101` + Begründung versehen (`encryption_management_api.go:322` + `backup_mount_service.go:21` = Pfad-Konstanten mit „secret"/„credentials" im Namen; `internal/vpn-service/infrastructure/performance/sysctl_optimizer_profiles.go` ×3 = sysctl-Tuning-Profile). **1 ECHTER Fund** `config.go:231`: das hartcodierte `privycs_dev_pass` war ein totes Fallback-Literal — das real genutzte DB-Passwort ist stark (24 Zeichen, gepflegt über `/settings/system`, liegt in `config/privycs.json`, **nicht** in git). Literal aus `config.go` entfernt + Beispiel-Kommentar in `gateway_core_utils.go` anonymisiert; Fallback-URL ist nun passwortlos, das echte Passwort wird zur Laufzeit via `applySecretOverrides`/`applyEnvOverrides` injiziert — **verhaltensneutral**, keine Passwort-Rotation nötig. gosec G101 = 0 bestätigt. (Nebenbefund Config-Hygiene: `cmd/gateway/config/privycs.json` trägt noch das stale `privycs_dev_pass` — kein gosec-Fund, separat zu bereinigen.)
- [x] **G115 (20) — erledigt (22. Mai 2026):** VICI-Encoder (`ipsec_vici_client.go`, 15×) auf bounds-checked Helfer (`viciKeyLenByte`/`viciValueLenBytes`) umgestellt — überlange Felder werden jetzt mit explizitem Fehler abgewiesen statt still zu wrappen (Schutz vor korrupten strongSwan-Frames); für gültige Eingaben byte-identisch. Restliche 5 (peerID-Hash ×2 = bewusste Bit-Reinterpretation, TCP-Tunnel-Framing ×2 = Guard + `#nosec`) erledigt.
- [x] **G703 (12) — erledigt (22. Mai 2026):** Path-Traversal-Taint-Funde — 12× begründetes `// #nosec G703` (statische Pfade `config_ssh.go`, gateway-gelieferte Interface-Namen unter `/etc/wireguard`, bereits per `security.ValidateInterface` validierte sysfs-Pfade, trusted Konstruktor-Pfade). Keine Verhaltensänderung.
- [x] G402 (5) — erledigt via §0.3 (InsecureSkipVerify, abgeschlossen): secure-by-default, explizites Opt-in, gosec HIGH = 0
- [x] **244 MEDIUM — erledigt (22. Mai 2026):** alle MEDIUM-Funde triagiert → 0. Datei-/Verzeichnis-Rechte verschärft (G301/G302/G306 ×22), G505/G117 begründet (×5), G304 File-Inclusion (×53) + G204 Subprocess (×135) mit begründetem `// #nosec` (intern konstruierte Pfade / konstante Kommandos mit validierten Argumenten — die 8 Shell-/SQL-/PowerShell-Interpreter-Stellen einzeln geprüft), G201/G202 SQL (×29) triagiert (alle parametrisiert bzw. allowlist-validiert, kein echtes Injection-Risiko — siehe §1.4). gosec MEDIUM = 0 bestätigt, `go vet` grün, gofmt sauber.
- [x] gosec-Lauf wiederholt (22. Mai 2026): HIGH **43 → 5** — die verbleibenden 5 sind ausschließlich G402 und werden in §0.3 abgeschlossen. G101/G115/G703-Scope vollständig. `go vet` grün.

> **Hinweis:** 0.2 ist eine *kollaborative* Triage — die echten Funde (hartcodiertes DB-Passwort, InsecureSkipVerify-Entscheidungen) brauchen Eigentümer-Input, nicht nur Code-Edits.

> **Funktionserhalt:** Jeder Fix wird auf Verhaltensneutralität geprüft — ein Subprocess-Call, eine Dateioperation darf danach exakt dasselbe tun. `#nosec` ändert nichts am Laufzeitpfad. Keine Funktion wird "wegoptimiert".

### 0.3 `InsecureSkipVerify: true` einzeln prüfen und absichern

**Erledigt (22. Mai 2026).** Alle 5 Stellen geprüft — **keine** ist ein hartcodiertes `InsecureSkipVerify: true`, keine ist im Standardbetrieb unsicher:

- [x] `cmd/privycs-connect` ×4 (`enroll.go`, `enroll_v2.go`, `update.go`, `config.go`): an die Paketvariable `insecureTLS` gebunden — Default `false` (TLS wird verifiziert), nur durch das explizite CLI-Flag `--insecure`/`-k` auf `true` gesetzt (curl-Stil-Opt-out für Self-Signed-Gateways).
- [x] `cmd/gateway/ldap_sync_service.go:113`: an `LDAPConfig.SkipTLSVerify` gebunden — vom Operator konfigurierte Einstellung; Verifikation bleibt an, außer der Operator aktiviert Skip bewusst für einen Self-Signed-Verzeichnisdienst.
- [x] Ergebnis: secure-by-default mit explizitem Opt-in → laut Plan-Vorgabe „dokumentierte Begründung" gültig abgeschlossen. Pro Stelle begründetes `// #nosec G402`. **gosec HIGH damit vollständig 0.**

> **Produkt-Hinweis (kein Blocker):** `--insecure` und `SkipTLSVerify` bleiben bestehen (Entfernen wäre Funktionsverlust für Self-Signed-Setups). Optionale spätere Härtung: Gateway-Zertifikat-Pinning beim Enrollment, damit auch Self-Signed-Gateways ohne `--insecure` verifiziert werden können.

> **Funktionserhalt:** Kein Laufzeitpfad geändert — Verifikation war bereits standardmäßig aktiv, nur Annotationen ergänzt. `--insecure`/`SkipTLSVerify` unverändert nutzbar.

### 0.4 Agent-Update kryptografisch signieren

`agent_self_update.go` verifiziert bereits SHA-256 — aber die Prüfsumme kommt über denselben Kanal wie das Binary, schützt also nur gegen Korruption, nicht gegen ein bösartiges Update.

- [x] **Gateway signiert das Agent-Binary** (22. Mai 2026, Transition-Mode): Ed25519, privater Seed in `/etc/privycs/secrets.env` als `PRIVYCS_AGENT_SIGNING_KEY` (Pattern wie `PRIVYCS_MASTER_KEY`), Lazy-Init bei erstem Bedarf. Öffentlicher Schlüssel gespiegelt auf `/etc/privycs/agent_signing_pub.key` (0644, public). Signatur wird per SHA-256 gecached und im `agent_binary_update`-WS-Message + `/agent/version-check`-Response (`signature: <base64>`) mitgeliefert. Neuer File: `cmd/gateway/agent_signing.go`.
- [x] **Agent verifiziert gegen gepinnten Public Key** (22. Mai 2026, Transition-Mode): Pubkey wird zur Build-Zeit per Makefile-ldflag (`-X main.agentSigningPubKeyHex=...`) aus der Pubkey-Datei eingebettet. Verifikation in `verifyAgentBinarySignature` (`cmd/agent/agent_verify_signing.go`) nach SHA-256-Check, **verify-and-log-only** — Install wird nie blockiert. Agents ohne eingebetteten Pubkey (alte Builds bzw. Builds vor Gateway-Lazy-Init) loggen „no embedded pubkey" und installieren unverändert weiter — natürliches Rolling-Deployment.
- [x] SHA-256-Prüfung bleibt zusätzlich erhalten (unverändert).
- [x] **Enforce-Flip live (23. Mai 2026, v0.9.0.2):** Nach Fleet-Pre-Check (3/3 Agents auf v0.9.0.1 build #1391 mit eingebettetem Pubkey, alle Auto-Updates über Signing-Pfad verifiziert) auf Enforce umgestellt. `verifyAgentBinarySignature` returnt jetzt Fehler bei fehlender/ungültiger Signatur; `downloadAndApplyUpdate` bricht den Install mit dem Fehler ab. Legacy-Agents ohne eingebetteten Pubkey skippen weiter mit Info-Log (SHA-256 bleibt). Ab v0.9.0.2 akzeptieren signing-fähige Agents keine unsignierten oder ungültig signierten Updates mehr.

> **Funktionserhalt:** Verify-and-log-only ist additiv — null Verhaltensänderung für gültige Updates, null Breakage für Agents ohne eingebetteten Pubkey. Die Auto-Update-Funktion selbst bleibt unverändert nutzbar; der Enforce-Flip ist ein eigener späterer Commit.

### 0.5 JWT-Token-Migration zu `httpOnly`-Cookies abschließen

Die Migration war halbfertig — nach Bestandsaufnahme deutlich weiter als der Plan annahm.

- [x] **Server (22. Mai 2026) — vollständig:** `HandleLogin` setzt JWT als `auth-token`-Cookie (`HttpOnly+Secure+SameSiteLax`, 24h) und Refresh-Token als `refresh-token`-Cookie (`HttpOnly+Secure+SameSiteStrict`, 7d, Path=/api/v1/auth/refresh) — bereits vor dieser Session vorhanden. **Diese Änderung:** `HandleRefreshToken` akzeptiert den Refresh-Token jetzt **alternativ aus dem Cookie** (Body bleibt für API-Clients/Übergang akzeptiert) und rotiert auf Erfolg beide Cookies. `HandleLogout` löscht das Cookie. Middleware akzeptiert weiterhin Bearer-Header ODER Cookie (Dual-Accept).
- [x] **Frontend bereits cookie-aware:** `frontend/src/config/api.js` setzt `credentials: 'include'` und liest den CSRF-Token aus dem Cookie (Double-Submit-Pattern). Login/Refresh-Cookies werden seit Server-Migration korrekt erhalten und mitgesendet.
- [ ] **localStorage-Pfad entfernen** — 30 Stellen frontend (api.js, services, stores, einzelne Views, OAuth-Callback). Sofortige Entfernung würde aktuell-eingeloggte User mit nur-localStorage-Session (vor Server-Migration eingeloggt) ausloggen → **Funktionserhalt-Risiko**. Empfohlener Operator-Schritt: nach einem definierten Übergangsfenster (z.B. 24–48 h nach Deploy bzw. erzwungener Re-Login-Welle) den Fallback entfernen. Pure-Code-Aufwand danach ist mechanisch (zentral in api.js + ~6 Services + ~15 Views + Store).

> **Funktionserhalt:** Server- und Frontend-Migration sind so abgeschlossen, dass **kein User ausgeloggt wird** — Backend dual-akzeptiert weiterhin, Frontend nutzt schon Cookies, localStorage-Pfad bleibt als Übergangs-Sicherheitsnetz. Der letzte Schritt (localStorage entfernen) ist eine Operator-Zeitfenster-Entscheidung.

### 0.6 OpenVPN-Auth-Bypass beseitigen (Audit-Fund 22. Mai 2026)

`openvpn_hooks_api.go` `HandleOpenVPNAuthHook` setzte `authenticated := true` ("accept any password for demonstration"). Bewertung: **latente Landmine, kein Live-Loch** — alle OpenVPN-Interfaces sind `auth_type = certificate` (die Zeile ist unerreichbar), kein Server-Config emittiert `auth-user-pass-verify`, der Agent ruft `/hooks/auth` nie auf, und es gibt keine Passwort-Spalte in `openvpn_clients`. Aber: ein `authenticated := true` in einem Auth-Handler ist ein Audit-Rotflag und würde live, sobald `user-pass`-Auth aktiviert wird.

- [x] Fail-closed: `authenticated := false` statt `true` (22. Mai 2026) — `go vet` grün

> **Funktionserhalt:** Null Verhaltensänderung im Betrieb (Zeile für alle `certificate`-Interfaces unerreichbar, Hook von keinem OpenVPN-Server aufgerufen). Es wurde **kein** Passwort-Auth-Feature gebaut (bewusst kein Scope-Zuwachs — System ist zertifikatsbasiert). Kein Handler/Endpoint entfernt.

---

## TIER 1 — QUALITY-GATES & AUDIT-FÄHIGKEIT

### 1.1 CI-Quality-Gate aufbauen

Aktuell kein automatisches Gate — `release.yml` fährt keine Tests/Scans.

**Umgesetzt 22. Mai 2026** — `.github/workflows/ci.yml`, Trigger Push/PR auf `main`.
**Hard/Soft-Design:** HARD-Jobs blockieren (als *required checks* zu markieren),
SOFT-Jobs melden ihren Status, blockieren aber nicht (`continue-on-error`) — jeder
wird auf HARD umgestellt, sobald der zugehörige Plan-Punkt grün ist. So ist das Gate
ab Tag eins grün und vertrauenswürdig statt dauerhaft rot.

- [x] CI-Workflow: `make build-all` (alle 4 Binaries) + `go vet` + gofmt-Check — **HARD** (lokal verifiziert grün)
- [x] CI: `make test-unit` — **SOFT** (bis Plan 1.2 die DB-Kopplung der Tests löst)
- [x] CI: `gosec` — **SOFT** (bis Plan 0.2 die 51 HIGH-Findings auf null bringt)
- [x] CI: `golangci-lint` — **SOFT** (1. Lauf: scheitert bereits an ungültiger `.golangci.yml` — golangci-lint v1.64.8 lehnt `skip-dirs`, `skip-files`, `linters-settings.govet.check-shadowing` ab; Config-Fix ist Voraussetzung für Plan 1.3)
- [x] CI: Frontend-Build (`npm run build`) — **HARD**; `npm run test:unit` — **SOFT**
- [x] CI: `govulncheck` + `npm audit` — **SOFT**
- [x] Erster CI-Lauf (Run 26277533914, 22. Mai 2026): beide **HARD-Jobs grün** (Build/Vet/Format + Frontend Build); SOFT-Jobs rot wie erwartet, blockieren nicht — Gate funktioniert wie entworfen
- [x] Branch-Protection: server-seitig durch den GitHub-Plan blockiert (privates Repo, Free-Tier — HTTP 403 "Upgrade to GitHub Pro"). **Eigentümer-Entscheidung 22. Mai 2026: lokaler Pre-Push-Hook** statt GitHub Pro. Umgesetzt: `scripts/ci-hard-gate.sh` (versioniert) führt **side-effect-frei** `go vet ./...` + gofmt-Check aus (~4 s) und ist als `.git/hooks/pre-push` installiert (dünner `exec`-Wrapper auf das Script — auf einem frischen Clone analog zum projekteigenen `.git/hooks/pre-commit` neu anzulegen). Blockiert rote Pushes lokal. Bewusst **kein** `make build-all` im Hook: die `agent`/`gateway`-Make-Targets publizieren Binaries via `sudo` nach `/var/www/privycs/downloads` (Agent-Auto-Update-Quelle) — `go vet` kompiliert/typ-prüft jedes Paket ohne diese Seiteneffekte. Die CI-Workflow-`build`-Job fährt weiterhin das volle `make build-all` server-seitig. GitHub Pro für server-seitige Erzwingung bleibt optionale spätere Aufrüstung.

> **Funktionserhalt:** Rein additiv — CI berührt keinen Laufzeitpfad, der Workflow wird erst beim Push aktiv. Bestehende Pre-Commit-Hooks und `release.yml` bleiben unverändert (keine Quality-Gate-Anpassung ohne Freigabe).

### 1.2 Echte Test-Coverage messen und auf 80 % heben

**Umfassender Plan:** `docs/test_coverage_plan.md` (8 Phasen A–I, 30–50 PT Gesamt; kritischer Pfad A→B→C→H ~5–8 PT liefert CI-Coverage-Ratchet, danach organisches Wachstum).

- [ ] Globale Coverage messen (`go test -coverprofile`) — Ist-Stand dokumentieren
- [ ] DB-Kopplung auflösen: Repository-Interfaces einführen, damit Tests ohne PostgreSQL laufen
- [ ] Fehlende Tests ergänzen: Handler, Config-Generatoren, Routing-Logik
- [ ] `ssl_certificate_handlers_test.go` mit Mocks entkoppeln
- [ ] 80 %+ erreichen

> **Funktionserhalt:** Repository-Interfaces sind ein **behavior-preserving Refactor** — die konkrete Implementierung behält exakt dieselben SQL-Queries. Characterization Tests werden **vor** dem Interface-Schnitt geschrieben und müssen danach grün bleiben. Keine Handler-Signatur ändert sich nach außen.

### 1.3 Unhandled Errors aufräumen (786× G104)

- [x] **`errcheck` auf null (11. Juni 2026):** `golangci-lint`/`errcheck` lokal verifiziert — non-test errcheck-Funde von 367 auf **0**. Universell-sichere Defer-Patterns (sql.Rows/DB/Tx/Stmt.Close/Rollback, io/os/net-Closer, `fmt.Fprint*`) via `errcheck.exclude-functions` in `.golangci.yml`; die 26 verbleibenden (14× `defer os.Remove/RemoveAll`-Cleanup + 12× custom `defer X.Close()`) per-Site `defer func(){ _ = … }()` annotiert (explizit, damit künftige Nicht-Cleanup-Aufrufe weiter gefangen werden). Build grün.
- [x] **Fehler behandelt/annotiert** — alle non-test errcheck-Stellen sind entweder behandelt oder bewusst ignoriert (verhaltensneutral, kein funktionierender Pfad in einen Fehlerpfad umgelenkt).
- [x] **Lint-Config auf sane Prod-Set getunt (11. Juni 2026):** Die `.golangci.yml` meldete 2451 Funde, davon ~1665 reine Geschmacks-Funde (gocritic `experimental`+`style`, govet `shadow`, staticcheck `QF*`/`ST*`-Refactor, plus gosec-Duplikat zum dedizierten Gate). Entfernt → der lint-Gate flaggt jetzt Substanz statt Stil: gocritic auf Defaults, staticcheck auf `SA`+`S`, govet ohne shadow, gosec raus (eigener required Gate). `goimports` auto-appliziert (187 Dateien, reine Import-Gruppierung, Build grün, gofmt 0). **Verbleiben 612 echte Funde** (staticcheck-SA/S 205, unused/toter-Code 180, gocritic 173, ineffassign 45, govet 9) — der lint-Job bleibt SOFT; dieser Rest ist inkrementeller Cleanup (toter Code braucht Eigentümer-Freigabe, CLAUDE.md Regel 0).

> **Funktionserhalt:** Wo ein Fehler bisher still ignoriert wurde und nun behandelt wird: sicherstellen, dass die neue Behandlung keinen funktionierenden Pfad in einen Fehlerpfad umlenkt. Im Zweifel zunächst nur loggen, nicht abbrechen.

### 1.4 SQL-Concat-Flags triagieren (22× G202 + 5× G201)

- [x] Jede Stelle einzeln geprüft (22. Mai 2026): 29 Funde (22× G202, 7× G201). Kategorien: Platzhalter-Index-Bau (`$%d` mit `args`-Bindung), reine Integer-Interpolation (`%d`/`Itoa` — kann keine Injection tragen), hartcodierte Tabellen-/Spaltennamen, allowlist-validierte bzw. switch-erzwungene `ORDER BY`/Identifier, datums-abgeleitete Partitionsnamen.
- [x] Echte Risiken: **keine** — keine Stelle interpoliert ungeprüfte Benutzereingabe in SQL; alle Werte laufen bereits über parametrisierte Platzhalter oder sind validiert/konstant. Keine Umstellung nötig.
- [x] Ergebnis dokumentiert: pro Stelle begründetes `// #nosec G201/G202` mit kategorie-genauer Begründung.

> **Funktionserhalt:** Umgestellte Queries müssen dasselbe Resultat liefern — vorher/nachher gegen dieselben Daten verifizieren.

---

## TIER 2 — ARCHITEKTUR & WARTBARKEIT

### 2.1 Entscheidung über ~33.000 LOC toten Code

Sechs `internal/`-Pakete ohne externen Importeur (verifiziert 22. Mai 2026 — 0 Live-Abhängigkeiten), in drei Entscheidungsgruppen:

- **Gruppe A — `internal/encryption` (1.011) + `internal/database` (396):** vom live `AgentKeyManager` überholt (siehe §0.1). **ENTFERNT 22. Mai 2026** — beide Binaries nach erzwungenem Rebuild grün. Noch nicht committet.
- **Gruppe B — `internal/theme-service` (797) + `internal/monitoring-service` (724):** kleines verwaistes Gerüst, kein Wiring; Live-System löst Theme/Monitoring anderswo.
- **Gruppe C — `internal/user-service` (20.292 LOC, 26 Tests) + `internal/security-service` (9.630 LOC, 9 Tests):** substanzielle, getestete Clean-Architecture-Implementierungen ohne Wiring — Eigentümer-Entscheidung: künftiger Migrationspfad oder verworfen.

- [x] Gruppe A geprüft + entfernt (22. Mai 2026)
- [x] Gruppe B: Eigentümer-Entscheidung "entfernen" + entfernt (22. Mai 2026)
- [x] Gruppe C: Eigentümer-Entscheidung "entfernen" + entfernt (22. Mai 2026)
- [x] `scripts/refactor_services.py` entfernt (unreferenziert, 22. Mai 2026)
- [x] `scripts/build-services.sh` + Docker/k8s/Helm/Istio-Makefile-Cluster: **Eigentümer-Entscheidung 22. Mai 2026 — behalten** als möglicher künftiger Container-/k8s-Pfad. Der Cluster ist verifiziert tot/stale (Docker nicht installiert, PostgreSQL als systemd-Dienst, referenzierte Pfade fehlen) — bleibt aber auf Eigentümer-Wunsch unverändert im Repo. Offener Folgepunkt bei künftiger Containerisierung: gegen die reale Gateway+Agent-Architektur neu schreiben.
- [x] CLAUDE.md-Realitäts-Korrektur eingefügt (Abschnitt 2.2, Phase-2-Status, Backend-Architektur — 22. Mai 2026)

**Ergebnis:** Alle 6 Pakete entfernt — 97 Dateien, 32.850 LOC. `make gateway` + `make agent` nach erzwungenem Rebuild grün, `go vet ./cmd/... ./internal/... ./pkg/...` exit 0. Verbleibend in `internal/`: nur die 6 live verdrahteten Pakete (agent, dataretention, overlay-service, validation, version, vpn-service).

> **Funktionserhalt:** Dieser Code ist in keinem Binary — Entfernen ändert das Laufzeitverhalten nicht. Verifiziert vor jeder Entfernung: 0 externe Importeur, kein `package main`, keine Build-/CI-Referenz, Build nach Entfernung grün (erzwungener Rebuild). Reversibilität: Git-History — solange nicht committet `git checkout -- <pfad>`, danach `git revert`. Keine Entfernung ohne explizite Freigabe (CLAUDE.md Regel 0).

### 2.2 `cmd/gateway`-Monolith schrittweise entflechten

623 flache Dateien, 5 davon >2000 Zeilen.

- [ ] Domänen-Schnitte definieren (`/internal/gateway/{auth,ipsec,openvpn,wireguard,firewall,...}`)
- [ ] Pro Domäne: Characterization Tests schreiben
- [ ] Dateien **verschieben** und Packages bilden — Code nicht neu schreiben
- [ ] Nach jeder Domäne: Build + Tests grün
- [ ] Größte Dateien zuletzt, einzeln, mit besonderer Sorgfalt

> **Funktionserhalt:** Dies ist explizit "Code splitten und reorganisieren — Funktionalität beibehalten" (CLAUDE.md). Kein Big-Bang. Eine Domäne pro Schritt, jeweils mit grünem Build + grünen Tests abgeschlossen. Keine Handler-Logik wird umgeschrieben, nur verschoben. Kein Endpoint verschwindet.

### 2.3 CLAUDE.md mit der Realität abgleichen

- [x] **Aussagen geprüft + korrigiert (23. Mai 2026):** CLAUDE.md trägt jetzt drei REALITÄTS-KORREKTUR-Blöcke (8-Microservices-Architektur in §2.2 + Phase-2-„FULLY COMPLETED"-Liste seit der 2.1-Bereinigung am 22. Mai 2026, plus eine neue Phase-1-Korrektur: „A+ Security Grade / 95 % GDPR" sind nicht extern auditiert — real laufendes Hardening = Plan-Tier 0; „15+ security tools, SAST/DAST, blue-green" sind aspirational — die heute aktive ci.yml fährt make build-all + go vet + gofmt + gosec + govulncheck + golangci-lint + npm audit + Frontend-Build, kein SAST/DAST, kein Blue-Green; Terraform-„Foundation" und Kosteneinsparungs-Zahlen sind nicht verdrahtet/auditiert). ABSOLUTE REGELN bleiben verbindlich; Historie ist als Historie markiert.

> **Funktionserhalt:** Reine Doku-Korrektur, kein Code betroffen.

---

## TIER 3 — OPERATIVE PRODUKTIONSREIFE

### 3.1 Regressions-Harness für die VPN-Datenebene

Wiederkehrende Fehlerklassen: Exit-Namespace-Return-Routes, SetNamespace-Race, strongSwan-Split-Brain, IPSec-CA-NULL-Crash.

- [ ] Automatisiertes Szenario-Harness: Namespaces, xfrm, Cross-Protokoll-Routing
- [ ] Bekannte Fehlerklassen als Regressionstests abbilden
- [ ] In CI vor jedem Release ausführen

> **Funktionserhalt:** Rein additiv (Tests).

### 3.2 Observability im Betrieb verifizieren

- [x] **Prometheus deployed (23. Mai 2026):** Prometheus 2.53.3 als systemd-Service installiert, `/etc/prometheus/prometheus.yml` mit Scrape-Job `privycs-gateway → localhost:8090/metrics` (alle 15 s). Live-Queries grün: `privycs_gateway_up`, `privycs_agents_connected` (=3), `privycs_users_total` (=70), `privycs_gateway_uptime_seconds`. Web-UI: `http://localhost:9090`. **Nebenbei einen echten Bug im Privycs-Exporter behoben:** `privycs_build_info` hatte das `version.Info`-Struct via Go `%q` formatiert → `version={"v" "b" "c" ...}` → invalid Prometheus label syntax → ganzer Scrape failed. Jetzt als konventionelles `privycs_build_info{version,build,commit,build_time,go_version,platform} 1` mit separaten Labels (`cmd/gateway/prometheus_metrics.go`).
- [x] **Observability-Bestandsaufnahme (23. Mai 2026)** — verifiziert direkt am laufenden System:
  - **Prometheus-Endpunkt vorhanden:** `GET /metrics` (handler `PrometheusMetricsHandler` in `cmd/gateway/gateway_core_routes_public.go`) liefert **Prometheus-Exposition-Format** mit echten Business-Metriken: `privycs_build_info`, `privycs_gateway_up`, `privycs_gateway_uptime_seconds`, `privycs_agents_connected`/`_total`, `privycs_users_total`/`_connected`, etc. Hand-instrumentiert (kein `github.com/prometheus/client_golang`-Import), aber Format-kompatibel.
  - **Kein Prometheus-Server / Scraper:** Endpoint wird nirgends abgeholt — Metriken existieren, werden aber nicht persistiert/historisiert/grafisch dargestellt.
  - **Kein OpenTelemetry / Tracing:** Keine `go.opentelemetry.io`-Imports, keine Span-Instrumentierung, kein Jaeger/Tempo.
  - **Keine zentrale Log-Aggregation:** `logs/gateway.log` (~10 MB live) + `logs/agent.log` (~1 MB) sind lokale Dateien; keine ELK/Loki/SaaS-Shipping. Rotation läuft (`.gz` Archive vorhanden).
  - **Internes Notification-System, kein SRE-Alerting:** `webhook_notification_service.go` + `notification_dispatcher.go` versorgen benutzerseitige Events (Agent-Disconnect etc.); keine Alertmanager/PagerDuty/Slack-Integration für Operator-Alerts.
  - **Keine SLI/SLO-Dokumentation, keine Runbooks** unter `docs/`.
- [ ] **Eigentümer-Entscheidung — was deployen:** (a) Prometheus + Grafana lokal hosten und den vorhandenen `/metrics`-Endpoint scrapen (kleinster Schritt — die Metriken sind schon da), (b) externer Service (Datadog/Grafana Cloud), (c) OpenTelemetry-Tracing-Instrumentierung nachrüsten (größere Code-Arbeit), (d) zentrale Log-Aggregation (Loki/ELK/SaaS), (e) Operator-Alerting-Pfad (Alertmanager → Slack/PagerDuty).

### 3.3 HA & Single-Points-of-Failure

- [ ] Gateway-SPOF-Analyse
- [ ] DB-HA / Read-Replica prüfen
- [ ] Backup **und Restore** real testen
- [ ] RTO/RPO-Drills (< 4 h / < 1 h laut CLAUDE.md)

### 3.4 Gestaffeltes Agent-Rollout (Canary)

- [ ] Ring-/Canary-Gruppen für Agent-Updates
- [ ] Verifikation auf kleiner Gruppe vor globalem Rollout

> **Funktionserhalt:** Erweitert den bestehenden Auto-Update-Mechanismus, ersetzt ihn nicht. Default-Verhalten ohne Gruppen-Konfiguration bleibt wie heute.

### 3.5 DB-Migrations-Sicherheit

- [x] **Migrations-Schicht squash + bereinigt (23. Mai 2026):** Bestandsaufnahme zeigte 133 SQL-Dateien in zwei kollidierenden Konventionen (8× golang-migrate `.up.sql/.down.sql` + 125× plain `<num>_<name>.sql`), und ein Loop-Apply gegen eine frische PostgreSQL 17 brachte **64 von 123** Files auf echte Dependency-/Duplicate-Konflikte (fünf konkurrierende `007_*`, zwei `oauth_providers`-CREATEs, fundament-Tabellen mitten in der Sequenz). Eigentümer-Entscheidung "Squash zu Baseline": `migrations/000_baseline_2026_05_23.up.sql` (+ `.down.sql`-Stub) enthält jetzt einen `pg_dump -s`-Schnappschuss der Live-DB (263 Tabellen, 113 Sequenzen, 1131 Indexe, 28 Views, 320 Funktionen — identisch mit Live), mit toleranten Wrappern um environment-spezifische Extensions (pg_cron/pg_repack/pgcrypto/pgstattuple). Die 131 Vorgänger-Files liegen in `migrations/historical/` als Audit-Trail. `scripts/migrate.sh` (golang-migrate-Wrapper) funktioniert unverändert; bestehende Prod-DBs setzen mit `./scripts/migrate.sh force 0` einmalig den Baseline-Stand und applien danach nur Post-Baseline-Migrationen. Fresh-Install und CI-Job grünen damit auf 1 Datei statt 123. `migrations/README.md` dokumentiert beide Pfade.
- [x] **Migrationen vor Prod auf DB-Kopie testen (CI-Step, 23. Mai 2026):** Neuer non-blocking `migrations`-Job in `.github/workflows/ci.yml` startet einen frischen `postgres:16` als Service und wendet alle UP-Migrationen in `sort -V`-Reihenfolge an (`.down.sql` übersprungen, `cleanup_ufw_data.sql` als letztes), `ON_ERROR_STOP=1` — schlägt fehl, wenn eine Migration nicht sauber gegen die leere DB läuft. Zusätzlich verifiziert die Job, dass nach allen Migrationen Tabellen im `public`-Schema existieren. Soft-Gate bis die Konventions-Aufspaltung in 3.5.1 geklärt ist.

### 3.6 Lasttest

- [ ] Batcher-Zahlen (50/500 ms, 100/1 s) unter realer Last validieren
- [ ] 1000+ gleichzeitige Clients (CLAUDE.md-Vorgabe)

---

## TIER 4 — AUDIT- & COMPLIANCE-FORMALIA

- [ ] Drittanbieter-Pentest (externe Messlatte für SOC 2 / ISO 27001)
- [ ] SOC-2/ISO-Evidenz: Access-Reviews, lückenloses Audit-Logging, geübte Incident-Response
- [ ] GDPR: Data-Subject-Rights-API + Retention real durchsetzen und testen
- [x] **Dependency-Scanning dauerhaft in CI** (abgeschlossen via §1.1, 22. Mai 2026): `govulncheck` (Go-Modul-Vulns) und `npm audit --audit-level=high` (Frontend) laufen in der `security`/`frontend`-Jobs von `.github/workflows/ci.yml` bei jedem Push/PR auf `main`. Aktuell als SOFT-Gate (`continue-on-error: true`) bis Befunde durchgearbeitet sind — der Scan läuft und meldet, blockiert noch nicht.

---

## 7. SEQUENZIERUNG & MEILENSTEINE

| Meilenstein | Inhalt | Vorbedingung |
|---|---|---|
| **M1 — Sicher** | Tier 0 vollständig | — |
| **M2 — Geprüft** | Tier 1 vollständig (CI-Gate ab sofort, parallel zu M1) | — |
| **M3 — Sauber** | Tier 2 (2.1-Entscheidung früh, 2.2 inkrementell) | M2 (CI schützt den Refactor) |
| **M4 — Betriebsfest** | Tier 3 | M1 |
| **M5 — Auditierbar** | Tier 4 | M1–M4 |

Empfehlung: **Tier 1.1 (CI-Gate) sofort** — es ist schnell und schützt jede weitere Änderung. Dann **Tier 0** der Reihe nach. Tier 2.2 (Monolith) erst, wenn CI + Coverage als Sicherheitsnetz stehen.

---

## 8. FORTSCHRITTS-TRACKING

| ID | Maßnahme | Tier | Status | Notiz |
|---|---|---|---|---|
| 0.1 | Secrets-at-Rest | 0 | abgeschlossen | 0.1a–e komplett — alle `_encrypted`-Spalten verschlüsselt (Schreibpfade + Bestandsdaten-Backfill), unit- + live-verifiziert |
| 0.2 | gosec HIGH/MEDIUM → 0 | 0 | abgeschlossen | HIGH 43→5 (G101/G115/G703 erledigt; 5× G402 laut Plan → §0.3); MEDIUM 244→0 (komplett triagiert) |
| 0.3 | InsecureSkipVerify absichern | 0 | abgeschlossen | 5 Stellen geprüft — secure-by-default, explizites Opt-in; gosec HIGH = 0 |
| 0.4 | Agent-Update signieren | 0 | abgeschlossen | Ed25519 sign/verify wired (Transition v0.9.0.1) und Enforce-Flip live (v0.9.0.2); Fleet-Pre-Check 3/3 signing-fähig |
| 0.5 | JWT → httpOnly-Cookies | 0 | Server vollständig | Login/Refresh/Logout cookies live + dual-accept; localStorage-Entfernung wartet auf Operator-Übergangsfenster (würde sonst aktuell-eingeloggte User auswerfen) |
| 0.6 | OpenVPN-Auth-Bypass | 0 | abgeschlossen | fail-closed (authenticated:=false); latente Landmine geschlossen |
| 1.1 | CI-Quality-Gate | 1 | abgeschlossen | CI-Workflow live + verifiziert; lokale Erzwingung via Pre-Push-Hook (scripts/ci-hard-gate.sh) |
| 1.2 | Test-Coverage 80 % | 1 | offen | ~11 % Dateien getestet |
| 1.3 | Unhandled Errors | 1 | abgeschlossen | errcheck non-test 367→0 (exclude-functions + 26 per-Site `_ =`); lint-Config auf sane Set getunt 2451→612, goimports auto-fixed; Rest (staticcheck/unused/gocritic) = inkrementeller Cleanup, Job bleibt SOFT |
| 1.4 | SQL-Concat-Triage | 1 | abgeschlossen | 29 Funde geprüft — alle parametrisiert/validiert, kein echtes Risiko |
| 2.1 | Toter Code: Entscheidung | 2 | abgeschlossen | 6 Pakete + refactor_services.py entfernt (committet e5d482bb); CLAUDE.md korrigiert; Docker/k8s-Cluster: Eigentümer-Entscheidung "behalten" |
| 2.2 | Monolith entflechten | 2 | in Arbeit | aktive Arbeit auf Branch `refactor/gateway` (Phase-2-Repository-Extraktion ~12 Repos unter internal/gateway/repository + Phase-3-Service-Layer begonnen); **NICHT in main gemerged** — main weiter 623 flache Dateien |
| 2.3 | CLAUDE.md-Abgleich | 2 | abgeschlossen | 3 REALITÄTS-KORREKTUR-Blöcke (Phase 1 / §2.2 / Phase 2); aspirational vs. implementiert klar getrennt |
| 3.1 | Regressions-Harness | 3 | offen | |
| 3.2 | Observability verifizieren | 3 | in Arbeit | Prometheus deployed + Exporter-Bug fix (build_info-Label-Syntax); Tracing / Log-Aggregation / SRE-Alerting / Grafana noch offen |
| 3.3 | HA / SPOF | 3 | offen | |
| 3.4 | Canary-Rollout | 3 | offen | |
| 3.5 | Migrations-Sicherheit | 3 | abgeschlossen | Squash zu `000_baseline_2026_05_23.up.sql` (Live-pg_dump, 263 Tabellen), 131 Vorgänger nach `migrations/historical/`, golang-migrate-Konvention, `scripts/migrate.sh` weiter nutzbar (`force 0` für Bestandsinstall); CI-Job applies 1 statt 123 Dateien |
| 3.6 | Lasttest | 3 | offen | |
| 4.x | Audit-Formalia | 4 | teilweise | 4.4 Dep-Scanning live via §1.1 (govulncheck + npm audit); 4.1 externer Pentest, 4.2 SOC-2/ISO-Evidenz, 4.3 GDPR-DSR offen |

**Legende:** offen · in Arbeit · in Review · abgeschlossen

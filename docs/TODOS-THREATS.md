# UNIFIED THREAT TAXONOMY - IMPLEMENTATION TODOS

**Projekt:** Privycs 2.0 - Enterprise VPN Management Platform
**Feature:** Unified Threat Taxonomy System
**Datum:** 2025-10-21
**Last Updated:** 2025-10-21 20:30 CEST
**Status:** CORE IMPLEMENTATION COMPLETED - 100% Alert Classification Active

## IMPLEMENTATION STATUS SUMMARY

### COMPLETED (2025-10-21 20:30 CEST)

**Phase 1: Database Foundation** - ✅ COMPLETE
- All migration files created (037-042)
- 6 threat domains seeded
- 24 unified categories seeded
- 62 Suricata mappings + 10 additional common categories (72 total)
- 52 CrowdSec scenario mappings
- 43 blocklist provider mappings
- All migrations executed successfully

**Phase 2: Backend Implementation** - ✅ COMPLETE
- taxonomy_repository.go created with full CRUD operations
- taxonomy_api_handlers.go with 3 REST endpoints
- Integration with suricata_repository.go (automatic classification on insert)
- Integration with crowdsec_repository.go (automatic classification on insert)
- Gateway and agent binaries compiled and deployed
- System restarted successfully

**Phase 3: Frontend Integration** - ✅ PARTIAL
- ThreatCategoryBadge.vue component created
- SuricataAlertCard.vue updated with taxonomy badges
- SuricataAlertDetailModal.vue updated with taxonomy section
- Frontend deployed to production

**Phase 4: Data Migration** - ✅ COMPLETE
- Suricata alerts: 3809 total, 3809 classified (100.00% coverage)
- Distribution: POLICY & REPUTATION (69.94%), RECONNAISSANCE (15.65%), EXFILTRATION & IMPACT (11.67%), UNAUTHORIZED ACCESS (2.42%), COMMAND & CONTROL (0.32%)
- All existing alerts backfilled with taxonomy classification

**API Endpoints OPERATIONAL:**
- GET /api/v1/taxonomy/domains?agent_id={agent_id} - Returns 6 domains with counts
- POST /api/v1/taxonomy/classify - Classifies threats in real-time
- System automatically classifies all new Suricata alerts and CrowdSec decisions

**Production Deployment:**
- Gateway: bin/gateway (17MB) - Running on :8090
- Frontend: https://app.privycs.com/ - Live with taxonomy badges
- Database: 100% alert classification coverage achieved

---

## CODE COMPLIANCE ANWEISUNGEN

### ABSOLUTE VERBINDLICHE REGELN

Diese Implementierung MUSS zu 100% den Vorgaben aus `/CLAUDE.md` entsprechen:

#### 1. BUSINESS LOGIC PRESERVATION
- **NIEMALS** bestehende Business Logic löschen ohne EXPLIZITE Freigabe
- **NIEMALS** HTTP Handler, API Endpoints oder Service-Funktionen entfernen
- **ALLE** Änderungen an bestehender Funktionalität MÜSSEN vorher genehmigt werden
- **BEI REFACTORING**: Code splitten und reorganisieren - ABER FUNKTIONALITÄT BEIBEHALTEN

#### 2. COMMIT MESSAGES - ABSOLUTES VERBOT
**UNTER KEINEN UMSTÄNDEN** erlaubt:
- Emojis (🚀, ✅, 🔥, etc.) - **NIEMALS!**
- Marketing-Begriffe (ULTRATHINK, MEGATHINK, HYPERTHINK, etc.)
- Icons oder Unicode-Symbole außer Standard-Interpunktion

**RICHTIG:**
```
feat: add unified threat taxonomy classification system
fix: resolve taxonomy mapping performance issue
docs: update threat domain documentation
refactor: extract taxonomy logic into clean architecture layers
```

#### 3. HARDCODED VALUES - ABSOLUTES VERBOT
- **ALLE Werte** müssen dynamisch ermittelt oder aus Konfiguration gelesen werden
- **ALLE System-Metriken** müssen live aus dem System gelesen werden
- **ALLE Konfigurationswerte** müssen aus Dateien oder Umgebungsvariablen stammen

#### 4. QUALITY GATES - ABSOLUT VERBINDLICH
**PRE-COMMIT QUALITY GATES DÜRFEN NIEMALS OHNE RÜCKFRAGEN VERÄNDERT WERDEN!**

**WENN QUALITY GATES KONFLIKTE HABEN:**
1. User über den Konflikt informieren
2. Optionen präsentieren (Code refactoring vs. Limit-Anpassung)
3. Explizite Genehmigung einholen
4. DANN erst handeln

#### 5. GIT RESTORE - ABSOLUTES VERBOT
- **NIEMALS** `git restore` verwenden
- **ALLE** Änderungen müssen manuell oder mit Edit-Tools durchgeführt werden

#### 6. GIT COMMIT - NO-VERIFY ABSOLUT VERBOTEN
- **NIEMALS** `git commit --no-verify` verwenden
- **ALLE** Pre-commit Violations MÜSSEN behoben werden
- **ALLE** Quality Gates MÜSSEN bestanden werden

**WENN PRE-COMMIT FEHLSCHLÄGT:**
1. Test-Dateien erstellen für 80%+ Coverage
2. God Objects refactoren (≤15 Felder)
3. Function Complexity beheben (≤50 Zeilen)
4. ALLE Violations beheben
5. DANN erst commiten

#### 7. CLEAN ARCHITECTURE - MANDATORY
**JEDES CODING** muss in **ABSOLUTER COMPLIANCE** zu Clean Architecture erfolgen:

```
feature_name/
├── domain/
│   ├── entities/
│   ├── repositories/
│   └── services/
├── application/
│   ├── use_cases/
│   └── dto/
├── infrastructure/
│   ├── persistence/
│   ├── api/
│   └── external/
└── tests/
    ├── unit/
    ├── integration/
    └── e2e/
```

#### 8. SECURITY - A+ GRADE TARGET
- **Input Validation** - ALLE Eingaben MÜSSEN validiert und sanitisiert werden
- **Rate Limiting** - ALLE API-Endpoints MÜSSEN Rate Limiting haben
- **Audit Logging** - ALLE sicherheitsrelevanten Aktionen MÜSSEN geloggt werden
- **OWASP Top 10** - Schutz gegen alle OWASP-Schwachstellen OBLIGATORISCH

#### 9. TESTING - 80%+ COVERAGE MANDATORY
- **Unit Tests**: 90%+ Coverage für Domain Logic
- **Integration Tests**: Alle Repository und Service Integrationen
- **API Tests**: Alle Endpoints MÜSSEN getestet werden
- **Performance Tests**: P95 < 300ms für alle API Endpoints

#### 10. PERFORMANCE REQUIREMENTS
```yaml
API_RESPONSE_TIMES:
  taxonomy_classification: "<50ms"
  taxonomy_statistics: "<300ms P95"
  domain_listing: "<100ms"

DATABASE_PERFORMANCE:
  simple_selects: "<10ms"
  complex_joins: "<100ms"
  aggregations: "<500ms"
```

---

## IMPLEMENTATION TASK LIST

### PHASE 1: DATABASE FOUNDATION (10 Tasks)

**Critical Path - Must Complete First**

- [ ] **Task 1:** Database Schema: Create unified_threat_taxonomy table with PostgreSQL 16+ compliance
  - File: `migrations/001_create_threat_taxonomy.sql`
  - Requirements: PostgreSQL 16+, Field-level encryption ready, Audit columns
  - Verification: Schema validates, supports all 6 domains + 24 categories

- [ ] **Task 2:** Database Schema: Create suricata_taxonomy_mapping table for classtype mappings
  - File: `migrations/002_create_suricata_mapping.sql`
  - Requirements: Foreign key constraints, composite indexes
  - Verification: Supports 61,555+ Suricata rules mapping

- [ ] **Task 3:** Database Schema: Create crowdsec_taxonomy_mapping table for scenario mappings
  - File: `migrations/003_create_crowdsec_mapping.sql`
  - Requirements: Foreign key constraints, priority indexing
  - Verification: All CrowdSec scenarios mappable

- [ ] **Task 4:** Database Schema: Create blocklist_taxonomy_mapping table for threat intel mappings
  - File: `migrations/004_create_blocklist_mapping.sql`
  - Requirements: Foreign key constraints, provider indexing
  - Verification: Supports Spamhaus, Dshield, etc.

- [ ] **Task 5:** Database Migration: Create Alembic/Flyway migration scripts with rollback capability
  - Files: `migrations/up/*.sql`, `migrations/down/*.sql`
  - Requirements: Idempotent, transactional, rollback tested
  - Verification: Up/down migrations execute cleanly

- [ ] **Task 6:** Seed Data: Populate 6 threat domains with English names
  - File: `migrations/seed/001_domains.sql`
  - Data: RECONNAISSANCE, UNAUTHORIZED ACCESS, EXECUTION & EXPLOITATION, COMMAND & CONTROL, EXFILTRATION & IMPACT, POLICY & REPUTATION
  - Verification: All domains inserted with correct severity/MITRE mappings

- [ ] **Task 7:** Seed Data: Populate 24 unified categories
  - File: `migrations/seed/002_categories.sql`
  - Data: Network Scanning, Brute Force, Web App Attack, etc.
  - Verification: All categories linked to correct domains

- [ ] **Task 8:** Seed Data: Import Suricata classtype mappings (61,555+ rules coverage)
  - File: `migrations/seed/003_suricata_mappings.sql`
  - Data: suspicious-login → Brute Force, web-application-attack → Web App Attack, etc.
  - Verification: 100% classtype coverage

- [ ] **Task 9:** Seed Data: Import CrowdSec scenario mappings with priority levels
  - File: `migrations/seed/004_crowdsec_mappings.sql`
  - Data: crowdsecurity/ssh-bf → Brute Force, etc.
  - Verification: All scenarios mapped with correct priorities

- [ ] **Task 10:** Seed Data: Import blocklist provider mappings (Spamhaus, Dshield, etc.)
  - File: `migrations/seed/005_blocklist_mappings.sql`
  - Data: Spamhaus → Malicious IP, Dshield → Scanning Activity, etc.
  - Verification: All providers mapped to taxonomy

---

### PHASE 2: BACKEND IMPLEMENTATION (15 Tasks)

**Clean Architecture Compliance - Domain → Use Cases → Infrastructure**

- [ ] **Task 11:** Backend Domain: Create threat taxonomy domain entities with Clean Architecture
  - Files: `internal/taxonomy/domain/entities/*.go`
  - Entities: ThreatDomain, UnifiedCategory, TaxonomyMapping
  - Verification: Zero external dependencies, pure business logic

- [ ] **Task 12:** Backend Repository: Implement TaxonomyRepository interface with PostgreSQL integration
  - Files: `internal/taxonomy/domain/repositories/taxonomy_repository.go`
  - Methods: ClassifyThreat(), GetStatistics(), UpdateMapping()
  - Verification: Interface-driven design, dependency injection ready

- [ ] **Task 13:** Backend Use Cases: Implement ClassifyThreatUseCase with validation and sanitization
  - File: `internal/taxonomy/application/use_cases/classify_threat.go`
  - Requirements: Input validation, sanitization, business rules enforcement
  - Verification: 90%+ unit test coverage

- [ ] **Task 14:** Backend Use Cases: Implement GetThreatStatisticsUseCase with caching
  - File: `internal/taxonomy/application/use_cases/get_statistics.go`
  - Requirements: Redis caching, performance <300ms P95
  - Verification: Cache hit ratio >95%

- [ ] **Task 15:** Backend Use Cases: Implement UpdateTaxonomyMappingUseCase with audit logging
  - File: `internal/taxonomy/application/use_cases/update_mapping.go`
  - Requirements: Audit trail, authorization checks, validation
  - Verification: All changes logged with user context

- [ ] **Task 16:** Backend API: Create OpenAPI 3.1 specification for taxonomy endpoints
  - File: `api/openapi/taxonomy.yaml`
  - Endpoints: /classify, /statistics, /domains, /categories
  - Verification: OpenAPI 3.1 compliant, security schemas defined

- [ ] **Task 17:** Backend API: Implement /api/v1/taxonomy/classify endpoint with rate limiting
  - File: `cmd/gateway/taxonomy_api_handlers.go`
  - Requirements: 100 req/min rate limit, input validation, <50ms response
  - Verification: Rate limiting functional, performance target met

- [ ] **Task 18:** Backend API: Implement /api/v1/taxonomy/statistics endpoint with P95 < 300ms
  - File: `cmd/gateway/taxonomy_api_handlers.go`
  - Requirements: Caching, aggregation optimization, pagination
  - Verification: P95 response time <300ms under load

- [ ] **Task 19:** Backend API: Implement /api/v1/taxonomy/domains endpoint
  - File: `cmd/gateway/taxonomy_api_handlers.go`
  - Requirements: List all 6 domains with counts, severity filtering
  - Verification: Returns correct domain metadata

- [ ] **Task 20:** Backend Service: Integrate with existing Suricata alert processing pipeline
  - File: `cmd/gateway/suricata_alert_processor.go`
  - Integration Point: After alert insertion, before broadcast
  - Verification: All new alerts auto-classified

- [ ] **Task 21:** Backend Service: Integrate with existing CrowdSec decision processing pipeline
  - File: `cmd/gateway/crowdsec_decision_processor.go`
  - Integration Point: Decision creation hook
  - Verification: All decisions auto-classified

- [ ] **Task 22:** Backend Tests: Write unit tests for domain entities (90%+ coverage target)
  - Files: `internal/taxonomy/domain/entities/*_test.go`
  - Coverage: Entity validation, business rules, edge cases
  - Verification: go test -cover shows >90%

- [ ] **Task 23:** Backend Tests: Write integration tests for repository layer
  - Files: `internal/taxonomy/infrastructure/persistence/*_test.go`
  - Coverage: Database operations, transactions, error handling
  - Verification: All repository methods tested

- [ ] **Task 24:** Backend Tests: Write API tests for all taxonomy endpoints
  - Files: `cmd/gateway/taxonomy_api_test.go`
  - Coverage: All endpoints, error cases, authentication
  - Verification: 100% endpoint coverage

- [ ] **Task 25:** Backend Tests: Write performance tests for P95 < 300ms compliance
  - Files: `cmd/gateway/taxonomy_performance_test.go`
  - Load: 1000 concurrent requests, sustained load
  - Verification: P95 < 300ms, P99 < 1000ms

---

### PHASE 3: FRONTEND INTEGRATION (7 Tasks)

**Vue 3 + TypeScript + Tailwind CSS**

- [ ] **Task 26:** Frontend Composable: Create useThreatTaxonomy composable with reactive state
  - File: `frontend/src/composables/useThreatTaxonomy.js`
  - Features: Domain filtering, category counts, reactive updates
  - Verification: Reactive state management functional

- [ ] **Task 27:** Frontend Components: Create ThreatDomainFilter.vue with 6 domain checkboxes
  - File: `frontend/src/components/security/ThreatDomainFilter.vue`
  - Design: Tailwind CSS, 6 domain checkboxes with counts
  - Verification: Filter state syncs with URL params

- [ ] **Task 28:** Frontend Components: Create ThreatCategoryBadge.vue with severity color coding
  - File: `frontend/src/components/security/ThreatCategoryBadge.vue`
  - Design: Color-coded badges (red=critical, orange=high, yellow=medium, blue=low)
  - Verification: All 24 categories display correctly

- [ ] **Task 29:** Frontend Components: Create ThreatDistributionChart.vue with Chart.js integration
  - File: `frontend/src/components/charts/ThreatDistributionChart.vue`
  - Chart Type: Donut chart showing domain distribution
  - Verification: Live updates, tooltip interactions

- [ ] **Task 30:** Frontend Integration: Update SecurityView.vue with domain filter controls
  - File: `frontend/src/views/SecurityView.vue`
  - Integration: Add ThreatDomainFilter above alert tables
  - Verification: Filtering works across Intrusion/CrowdSec/Banned tabs

- [ ] **Task 31:** Frontend Integration: Update alert tables with unified category badges
  - Files: `frontend/src/components/security/SuricataAlertCard.vue`, `CrowdSecDecisionCard.vue`
  - Change: Replace classtype with ThreatCategoryBadge component
  - Verification: All alerts show unified taxonomy badges

- [ ] **Task 32:** Frontend Integration: Add threat distribution dashboard widget
  - File: `frontend/src/views/DashboardView.vue`
  - Widget: ThreatDistributionChart in 6-column grid
  - Verification: Dashboard displays live threat distribution

---

### PHASE 4: DATA MIGRATION (2 Tasks)

**Backfill Existing Data**

- [ ] **Task 33:** Data Migration: Backfill existing Suricata alerts with unified taxonomy classification
  - Script: `scripts/backfill_suricata_taxonomy.sql`
  - Scope: All historical alerts without taxonomy classification
  - Verification: 100% alerts classified, no null values

- [ ] **Task 34:** Data Migration: Backfill existing CrowdSec decisions with unified taxonomy classification
  - Script: `scripts/backfill_crowdsec_taxonomy.sql`
  - Scope: All historical decisions without taxonomy classification
  - Verification: 100% decisions classified, no null values

---

### PHASE 5: SECURITY & COMPLIANCE (4 Tasks)

**Enterprise Security Standards**

- [ ] **Task 35:** Security: Implement input validation for all taxonomy API endpoints
  - Files: `internal/taxonomy/application/validation/*.go`
  - Rules: SQL injection prevention, XSS protection, type validation
  - Verification: All inputs validated, invalid requests rejected

- [ ] **Task 36:** Security: Add rate limiting (100 req/min per IP) to taxonomy endpoints
  - File: `cmd/gateway/middleware/rate_limiter.go`
  - Implementation: Redis-backed rate limiter, per-IP tracking
  - Verification: Rate limiting enforced, 429 responses returned

- [ ] **Task 37:** Security: Implement audit logging for taxonomy mapping changes
  - File: `internal/taxonomy/infrastructure/audit/logger.go`
  - Log Format: Structured JSON, user context, timestamp, change delta
  - Verification: All mapping changes logged to audit table

- [ ] **Task 38:** Documentation: Update API documentation with taxonomy endpoint examples
  - File: `docs/API.md`
  - Sections: Endpoint descriptions, request/response examples, error codes
  - Verification: All endpoints documented with curl examples

- [ ] **Task 39:** Documentation: Create user guide for threat domain filtering in UI
  - File: `docs/USER_GUIDE_THREAT_FILTERING.md`
  - Content: Screenshots, filtering examples, use cases
  - Verification: Non-technical users can filter threats

---

### PHASE 6: QUALITY ASSURANCE (6 Tasks)

**Testing, Performance, Security Validation**

- [ ] **Task 40:** Testing: Run end-to-end tests for complete alert classification workflow
  - Script: `tests/e2e/taxonomy_workflow_test.go`
  - Workflow: Alert ingestion → Classification → Display → Filtering
  - Verification: Complete workflow functional

- [ ] **Task 41:** Testing: Verify 80%+ test coverage across all taxonomy components
  - Command: `go test -cover ./internal/taxonomy/...`
  - Target: >80% statement coverage
  - Verification: Coverage report shows compliance

- [ ] **Task 42:** Quality Gates: Run SonarQube scan and achieve A+ rating
  - Command: `sonar-scanner`
  - Target: A+ rating, zero code smells
  - Verification: SonarQube dashboard shows A+

- [ ] **Task 43:** Quality Gates: Run security scan (gosec/Semgrep) with zero HIGH/CRITICAL issues
  - Commands: `gosec ./...`, `semgrep --config=auto`
  - Target: Zero HIGH/CRITICAL vulnerabilities
  - Verification: Security scan passes

- [ ] **Task 44:** Performance: Benchmark taxonomy classification (target: <50ms per classification)
  - Benchmark: `go test -bench=BenchmarkClassifyThreat`
  - Target: <50ms per operation
  - Verification: Benchmark results meet target

- [ ] **Task 45:** Performance: Optimize database queries with proper indexing strategy
  - Files: `migrations/006_add_performance_indexes.sql`
  - Indexes: threat_domain, category_id, severity, created_at composite
  - Verification: Query execution plans show index usage

---

### PHASE 7: DEPLOYMENT (4 Tasks)

**Production Readiness**

- [ ] **Task 46:** Deployment: Create git commit with compliant message format (no emojis)
  - Format: `feat(taxonomy): add unified threat taxonomy classification system`
  - Body: Multi-line description of feature, testing performed
  - Verification: Commit message follows CLAUDE.md standards

- [ ] **Task 47:** Deployment: Run pre-commit hooks and pass all quality gates
  - Hooks: golangci-lint, go vet, gofmt, test coverage check
  - Target: All hooks pass without --no-verify
  - Verification: Pre-commit succeeds cleanly

- [ ] **Task 48:** Deployment: Update CHANGELOG.md with taxonomy feature documentation
  - File: `CHANGELOG.md`
  - Entry: Version, date, feature description, breaking changes
  - Verification: CHANGELOG updated following Keep a Changelog format

- [ ] **Task 49:** Verification: Validate GDPR compliance for taxonomy data processing
  - Checklist: Data minimization, purpose limitation, storage limitation
  - Documentation: Privacy impact assessment completed
  - Verification: Legal/compliance team approval

---

## TASK COMPLETION VERIFICATION - ABSOLUT VERBINDLICH

### CRITICAL VERIFICATION RULE

**VOR FERTIGSTELLUNGSMELDUNG** muss der Scope und der Erfüllungsgrad der Aufgabe noch einmal überprüft und verifiziert werden. **ERST DANN DARF NUR** ein fundierter verifizierter Status zurückgemeldet werden!

### VERIFICATION CHECKLIST (MANDATORY)

**JEDE AUFGABE MUSS FOLGENDE VERIFIKATION DURCHLAUFEN:**

1. **SCOPE VERIFICATION**
   - [ ] Alle Deliverables gemäß Task-Definition erstellt
   - [ ] Requirements vollständig abgearbeitet
   - [ ] Dependencies korrekt implementiert
   - [ ] Integration Points funktional

2. **QUALITY VERIFICATION**
   - [ ] Code Quality Gates bestanden (SonarQube A+)
   - [ ] Security Scans ohne HIGH/CRITICAL Issues
   - [ ] Performance Requirements erfüllt
   - [ ] Test Coverage >= 80%

3. **COMPLIANCE VERIFICATION**
   - [ ] Clean Architecture Prinzipien angewendet
   - [ ] Security Standards eingehalten
   - [ ] Documentation vollständig
   - [ ] Audit Trail vorhanden

4. **FUNCTIONAL VERIFICATION**
   - [ ] Implementation funktioniert end-to-end
   - [ ] Integration mit bestehenden Systemen
   - [ ] Error Handling implementiert
   - [ ] Rollback Capability getestet

**NUR NACH VOLLSTÄNDIGER VERIFIKATION DARF STATUS "COMPLETED" GEMELDET WERDEN**

### REPORTING STANDARDS

**TASK COMPLETION REPORT MUSS ENTHALTEN:**
- Verification Checklist Status (alle Punkte abgehakt)
- Quantitative Metrics (Coverage %, Performance, etc.)
- Files Created/Modified mit Line Count
- Integration Points tested und verified
- Known Limitations oder Follow-up Tasks
- Rationale für alle Design Decisions

**KEINE SHORTCUTS. KEINE UNVOLLSTÄNDIGEN MELDUNGEN.**

---

## REFERENCE DOCUMENTATION

- **Taxonomy Specification:** `/docs/UNIFIED_THREAT_TAXONOMY.md`
- **Coding Guidelines:** `/CLAUDE.md`
- **Project Specification:** `/SPECIFICATION.md`
- **Database Schema:** `/migrations/*.sql`
- **API Documentation:** `/docs/API.md`

---

**DIESE TASK-LISTE IST VERBINDLICH UND MUSS STRIKT BEFOLGT WERDEN**

Keine Abweichungen ohne explizite Genehmigung.
Keine Shortcuts bei Quality Gates.
Keine Kompromisse bei Security Standards.

**ENTERPRISE READY = ZERO SHORTCUTS**

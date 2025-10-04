# Comprehensive Refactoring Plan: File Size Compliance

## Executive Summary

**Scope:** Complete refactoring of 58 files exceeding size limits  
**Goal:** Achieve 100% compliance with Clean Architecture file size limits  
**Critical Requirement:** Zero functionality loss - all functions must be preserved  

---

## 1. COMPLETE VIOLATION INVENTORY

### 1.1 Main Code Files (Limit: 500 lines)
**Total: 43 files violating limit**

#### Critical Violations (>1000 lines) - 4 files
| File | Current Lines | Excess | Priority |
|------|---------------|---------|----------|
| cmd/gateway/gateway_core.go | 1283 | +783 | CRITICAL |
| cmd/agent/websocket_collector.go | 1253 | +753 | CRITICAL |
| cmd/gateway/oauth_service.go | 1027 | +527 | CRITICAL |
| cmd/gateway/websocket_agent.go | 1022 | +522 | CRITICAL |

#### High Priority Violations (800-999 lines) - 7 files
| File | Current Lines | Excess | Priority |
|------|---------------|---------|----------|
| cmd/gateway/email_api.go | 964 | +464 | HIGH |
| cmd/gateway/database_operations.go | 917 | +417 | HIGH |
| cmd/gateway/user_management_api.go | 909 | +409 | HIGH |
| cmd/gateway/email_service.go | 896 | +396 | HIGH |
| cmd/agent/infrastructure/wireguard/monitor.go | 882 | N/A (750 limit) | HIGH |
| cmd/agent/infrastructure/vpn/metrics_vpn.go | 836 | +86 (750 limit) | HIGH |
| cmd/gateway/passkey_service.go | 825 | +325 | HIGH |

#### Medium Priority Violations (600-799 lines) - 15 files
| File | Current Lines | Excess | Priority |
|------|---------------|---------|----------|
| cmd/agent/infrastructure/vpn/agent_vpn_manager.go | 797 | +47 (750) | MEDIUM |
| cmd/agent/websocket_agent.go | 745 | +245 | MEDIUM |
| internal/vpn-service/infrastructure/openvpn/server_manager.go | 743 | +243 | MEDIUM |
| internal/vpn-service/infrastructure/advanced/kill_switch.go | 703 | +203 | MEDIUM |
| cmd/gateway/security_rotation_api.go | 683 | +183 | MEDIUM |
| cmd/gateway/user_settings_api.go | 677 | +177 | MEDIUM |
| internal/vpn-service/infrastructure/openvpn/certificate_authority.go | 661 | +161 | MEDIUM |
| pkg/certmanager/service.go | 646 | +146 | MEDIUM |
| internal/vpn-service/infrastructure/systemd/service_manager.go | 641 | +141 | MEDIUM |
| internal/vpn-service/infrastructure/performance/sysctl_optimizer.go | 628 | +128 | MEDIUM |

#### Low Priority Violations (500-599 lines) - 17 files
[Remaining 17 files between 500-599 lines]

### 1.2 Test Files (Limit: 800 lines)
**Total: 15 files violating limit**

| File | Current Lines | Excess | Priority |
|------|---------------|---------|----------|
| internal/security-service/domain/entities/acl_test.go | 1727 | +927 | CRITICAL |
| internal/security-service/domain/entities/security_event_test.go | 1650 | +850 | CRITICAL |
| internal/user-service/domain/repositories/role_repository_test.go | 1422 | +622 | CRITICAL |
| internal/user-service/domain/repositories/audit_log_repository_test.go | 1384 | +584 | CRITICAL |
| internal/vpn-service/infrastructure/monitoring/monitoring_system_test.go | 1302 | +502 | HIGH |

---

## 2. FUNCTION INVENTORY FOR CRITICAL FILES

### 2.1 gateway_core.go (1283 lines) - 21 Functions

```
Line | Function Signature
-----|-------------------
90   | func NewGateway(config *GatewayConfig) (*Gateway, error)
187  | func configureTLS(config *GatewayConfig) *tls.Config
205  | func checkOrigin(r *http.Request) bool
211  | func (g *Gateway) RegisterAgent(agent *AgentConnection)
230  | func (g *Gateway) distributeEncryptionKeyToAgent(agent *AgentConnection)
260  | func (g *Gateway) UnregisterAgent(agentID string)
285  | func (g *Gateway) SendCommandToAgent(agentID string, command map[string]interface{}) error
305  | func (g *Gateway) GetConnectedAgents() []map[string]interface{}
327  | func (g *Gateway) GetDashboardStats() map[string]interface{}
348  | func (g *Gateway) GetServerList() []map[string]interface{}
363  | func (g *Gateway) isProductionAgent(agent map[string]interface{}) bool
423  | func (g *Gateway) GetNetworkInterfaces() []map[string]interface{}
429  | func (g *Gateway) flushMetrics(agentID string, metrics []GatewayMessage)
470  | func (g *Gateway) Start() error
779  | func (g *Gateway) Stop() error
809  | func extractDatabaseConfigFromURL(databaseURL string) (*DatabaseConfig, error)
908  | func generateID() string
915  | func (g *Gateway) processOAuthAuthentication(...) (string, *User, error)
1133 | func (g *Gateway) getUserOAuthAccounts(userID string) ([]map[string]interface{}, error)
1204 | func (g *Gateway) unlinkOAuthAccount(userID, accountID string) error
1264 | func (g *Gateway) validateJWTFromRequest(r *http.Request) (*JWTClaims, error)
```

### 2.2 websocket_collector.go (1253 lines) - 31 Functions

```
Line | Function Signature
-----|-------------------
68   | func NewWSMetricsCollector(agentID, location string, wsAgent *WebSocketAgent, vpnManager VPNManagerInterface) *WSMetricsCollector
80   | func (c *WSMetricsCollector) Start()
99   | func (c *WSMetricsCollector) Stop()
108  | func (c *WSMetricsCollector) collectAndSend()
251  | func (c *WSMetricsCollector) calculateAverageLatency(peerLatencies map[string]interface{}) float64
298  | func (c *WSMetricsCollector) calculatePacketLoss(packetLossData map[string]interface{}) float64
332  | func (c *WSMetricsCollector) updateWireGuardCache()
352  | func (c *WSMetricsCollector) parseWireGuardDump(output string) *WireGuardData
417  | func (c *WSMetricsCollector) collectVPNInterfaceMetricsFromCache(ctx context.Context) []*VPNInterfaceMetric
432  | func (c *WSMetricsCollector) createInterfaceMetricFromCache(iface WireGuardInterfaceData) *VPNInterfaceMetric
519  | func (c *WSMetricsCollector) formatHandshakeAgo(handshakeTime time.Time) string
560  | func (c *WSMetricsCollector) collectSystemMetrics(ctx context.Context) *SystemMetrics
607  | func (c *WSMetricsCollector) collectNetworkMetrics(ctx context.Context) []*NetworkMetric
679  | func (c *WSMetricsCollector) SendStatusUpdate()
696  | func (c *WSMetricsCollector) collectWgShowData() map[string]interface{}
711  | func (c *WSMetricsCollector) collectInterfaceTraffic() map[string]interface{}
751  | func (c *WSMetricsCollector) collectPeerLatencies() map[string]interface{}
804  | func (c *WSMetricsCollector) parallelPingWithTimeout(peers []string) map[string]float64
867  | func (c *WSMetricsCollector) parseLatencyFromOutput(output string) float64
884  | func (c *WSMetricsCollector) collectInterfacePacketLoss() map[string]interface{}
931  | func (c *WSMetricsCollector) calculateRealThroughput() string
995  | func (c *WSMetricsCollector) calculateRealPacketLoss() string
1049 | func (c *WSMetricsCollector) getInterfaceTrafficBytes(interfaceName string) (uint64, uint64)
1072 | func (c *WSMetricsCollector) getInterfacePacketLoss(interfaceName string) float64
1104 | func (c *WSMetricsCollector) collectPeerLatency(allowedIPs string) float64
1135 | func (c *WSMetricsCollector) pingIP(ip string) float64
1163 | func (c *WSMetricsCollector) isRecentHandshake(handshakeStr string) bool
1177 | func (c *WSMetricsCollector) parseHandshakeToSeconds(handshakeStr string) int
1220 | func (c *WSMetricsCollector) parseHandshakeTime(line string) time.Time
1231 | func (c *WSMetricsCollector) parseTransferBytes(line string) (uint64, uint64)
1244 | func (c *WSMetricsCollector) parseByteValue(input string) uint64
```

### 2.3 oauth_service.go (1027 lines) - 16 Functions

```
Line | Function Signature
-----|-------------------
110  | func NewOAuthProviderService(connectionPool *ConnectionPoolManager) (*OAuthProviderService, error)
139  | func (s *OAuthProviderService) GetProviders(enabledOnly bool) ([]*OAuthProvider, error)
209  | func (s *OAuthProviderService) GetProvider(providerID string) (*OAuthProvider, error)
269  | func (s *OAuthProviderService) CreateProvider(provider *OAuthProvider, createdByUserID string) error
338  | func (s *OAuthProviderService) UpdateProvider(providerID string, updates *OAuthProvider, updatedByUserID string) error
431  | func (s *OAuthProviderService) DeleteProvider(providerID string) error
465  | func (s *OAuthProviderService) CreateOAuthState(providerID, originalURL, userAgent, ipAddress string) (*OAuthState, error)
527  | func (s *OAuthProviderService) ValidateAndConsumeOAuthState(stateToken, userAgent, ipAddress string) (*OAuthState, error)
583  | func (s *OAuthProviderService) CleanupExpiredStates() (int, error)
604  | func (s *OAuthProviderService) BuildAuthURL(provider *OAuthProvider, state *OAuthState) string
631  | func (s *OAuthProviderService) ExchangeCodeForToken(provider *OAuthProvider, code string, state *OAuthState) (map[string]interface{}, error)
678  | func (s *OAuthProviderService) GetUserInfo(provider *OAuthProvider, accessToken string) (*OAuthUserInfo, error)
746  | func (s *OAuthProviderService) getGitHubUserEmails(accessToken string) ([]map[string]interface{}, error)
781  | func (s *OAuthProviderService) normalizeUserInfo(provider *OAuthProvider, data map[string]interface{}) *OAuthUserInfo
912  | func (s *OAuthProviderService) TestProvider(providerID string) error
947  | func (s *OAuthProviderService) MigrateBrandCompliantProviders() error
```

### 2.4 email_service.go (896 lines) - 14 Functions

```
Line | Function Signature
-----|-------------------
115  | func NewEmailService(connectionPool *ConnectionPoolManager) (*EmailService, error)
131  | func (s *EmailService) GetSMTPConfigurations() ([]*SMTPConfiguration, error)
195  | func (s *EmailService) GetSMTPConfiguration(configID string) (*SMTPConfiguration, error)
258  | func (s *EmailService) CreateSMTPConfiguration(config *SMTPConfiguration, createdByUserID string) error
335  | func (s *EmailService) UpdateSMTPConfiguration(configID string, updates *SMTPConfiguration, updatedByUserID string) error
411  | func (s *EmailService) DeleteSMTPConfiguration(configID string) error
445  | func (s *EmailService) TestSMTPConfiguration(configID string) error
478  | func (s *EmailService) testSMTPConnection(config *SMTPConfiguration) error
539  | func (s *EmailService) SendEmail(email *EmailQueueItem, smtpConfig *SMTPConfiguration) error
562  | func (s *EmailService) buildEmailMessage(email *EmailQueueItem, smtpConfig *SMTPConfiguration) (string, error)
620  | func (s *EmailService) sendSMTPEmail(config *SMTPConfiguration, toEmail, message string) error
729  | func (s *EmailService) GetEmailTemplates(category string) ([]*EmailTemplate, error)
800  | func (s *EmailService) RenderEmailTemplate(templateKey string, variables map[string]interface{}) (*EmailQueueItem, error)
883  | func (s *EmailService) renderTemplate(templateStr string, variables map[string]interface{}) (string, error)
```

---

## 3. REFACTORING STRATEGY

### 3.1 Module Extraction Pattern

Each large file will be decomposed into focused modules following Clean Architecture principles:

```
Original File
├── Core Service (300-400 lines max)
├── Module 1: Specific Responsibility (150-200 lines)
├── Module 2: Specific Responsibility (150-200 lines)
├── Module 3: Specific Responsibility (150-200 lines)
└── Interfaces & Types (50-100 lines)
```

### 3.2 gateway_core.go Decomposition (1283 → ~400 lines)

#### Module 1: Agent Management (agent_manager.go) - ~250 lines
**Functions to Extract:**
- RegisterAgent()
- UnregisterAgent()
- SendCommandToAgent()
- GetConnectedAgents()
- distributeEncryptionKeyToAgent()
- isProductionAgent()

#### Module 2: OAuth Processing (oauth_processor.go) - ~280 lines
**Functions to Extract:**
- processOAuthAuthentication()
- getUserOAuthAccounts()
- unlinkOAuthAccount()
- validateJWTFromRequest()

#### Module 3: Dashboard & Statistics (dashboard_service.go) - ~200 lines
**Functions to Extract:**
- GetDashboardStats()
- GetServerList()
- GetNetworkInterfaces()

#### Module 4: Core Lifecycle (gateway_core.go) - ~350 lines
**Functions to Retain:**
- NewGateway()
- Start()
- Stop()
- configureTLS()
- checkOrigin()
- extractDatabaseConfigFromURL()
- generateID()
- flushMetrics()

### 3.3 websocket_collector.go Decomposition (1253 → ~400 lines)

#### Module 1: WireGuard Cache Manager (wireguard_cache.go) - ~250 lines
**Functions to Extract:**
- updateWireGuardCache()
- parseWireGuardDump()
- collectVPNInterfaceMetricsFromCache()
- createInterfaceMetricFromCache()

#### Module 2: Network Metrics Collector (network_metrics.go) - ~300 lines
**Functions to Extract:**
- collectSystemMetrics()
- collectNetworkMetrics()
- collectInterfaceTraffic()
- getInterfaceTrafficBytes()
- getInterfacePacketLoss()

#### Module 3: Peer Analytics (peer_analytics.go) - ~280 lines
**Functions to Extract:**
- collectPeerLatencies()
- parallelPingWithTimeout()
- collectPeerLatency()
- pingIP()
- parseLatencyFromOutput()

#### Module 4: Calculation Utilities (calc_utils.go) - ~250 lines
**Functions to Extract:**
- calculateAverageLatency()
- calculatePacketLoss()
- calculateRealThroughput()
- calculateRealPacketLoss()
- formatHandshakeAgo()
- parseHandshakeTime()
- parseHandshakeToSeconds()
- parseTransferBytes()
- parseByteValue()

#### Module 5: Core Collector (websocket_collector.go) - ~350 lines
**Functions to Retain:**
- NewWSMetricsCollector()
- Start()
- Stop()
- collectAndSend()
- SendStatusUpdate()
- collectWgShowData()
- isRecentHandshake()
- collectInterfacePacketLoss()

### 3.4 oauth_service.go Decomposition (1027 → ~400 lines)

#### Module 1: Provider Management (provider_manager.go) - ~280 lines
**Functions to Extract:**
- GetProviders()
- GetProvider()
- CreateProvider()
- UpdateProvider()
- DeleteProvider()

#### Module 2: OAuth State Handler (oauth_state.go) - ~250 lines
**Functions to Extract:**
- CreateOAuthState()
- ValidateAndConsumeOAuthState()
- CleanupExpiredStates()

#### Module 3: Token Exchange (token_exchange.go) - ~200 lines
**Functions to Extract:**
- BuildAuthURL()
- ExchangeCodeForToken()
- getGitHubUserEmails()

#### Module 4: User Info Processor (user_info_processor.go) - ~150 lines
**Functions to Extract:**
- GetUserInfo()
- normalizeUserInfo()

#### Module 5: Core Service (oauth_service.go) - ~150 lines
**Functions to Retain:**
- NewOAuthProviderService()
- TestProvider()
- MigrateBrandCompliantProviders()

### 3.5 email_service.go Decomposition (896 → ~350 lines)

#### Module 1: SMTP Configuration Manager (smtp_config.go) - ~300 lines
**Functions to Extract:**
- GetSMTPConfigurations()
- GetSMTPConfiguration()
- CreateSMTPConfiguration()
- UpdateSMTPConfiguration()
- DeleteSMTPConfiguration()
- TestSMTPConfiguration()
- testSMTPConnection()

#### Module 2: Email Sender (email_sender.go) - ~280 lines
**Functions to Extract:**
- SendEmail()
- buildEmailMessage()
- sendSMTPEmail()

#### Module 3: Template Engine (template_engine.go) - ~200 lines
**Functions to Extract:**
- GetEmailTemplates()
- RenderEmailTemplate()
- renderTemplate()

#### Module 4: Core Service (email_service.go) - ~116 lines
**Functions to Retain:**
- NewEmailService()

---

## 4. VERIFICATION CHECKLIST

### 4.1 Function Preservation Matrix

For each refactored file, verify:

| Verification Item | Status | Notes |
|-------------------|--------|-------|
| All functions present | [ ] | Count matches original |
| Function signatures unchanged | [ ] | No parameter/return changes |
| Internal logic intact | [ ] | No simplifications |
| Error handling preserved | [ ] | All error cases handled |
| Goroutine safety maintained | [ ] | Locks/channels preserved |
| Comments transferred | [ ] | Documentation complete |

### 4.2 Integration Testing Requirements

#### Pre-Refactoring Baseline
```bash
# Capture current behavior
go test -v ./cmd/gateway/... > baseline_gateway.txt
go test -v ./cmd/agent/... > baseline_agent.txt
```

#### Post-Refactoring Validation
```bash
# Compare with baseline
go test -v ./cmd/gateway/... > refactored_gateway.txt
diff baseline_gateway.txt refactored_gateway.txt

# Coverage must remain same or improve
go test -cover ./...
```

### 4.3 Function Call Graph Verification

**Critical Path Functions** (must verify call chains):

```
gateway_core.go:
Start() → RegisterAgent() → distributeEncryptionKeyToAgent()
        → flushMetrics()
        → GetDashboardStats()

websocket_collector.go:
collectAndSend() → updateWireGuardCache() → parseWireGuardDump()
                 → collectVPNInterfaceMetricsFromCache()
                 → collectSystemMetrics()
                 → collectPeerLatencies() → parallelPingWithTimeout()

oauth_service.go:
CreateOAuthState() → BuildAuthURL()
                   → ExchangeCodeForToken()
                   → GetUserInfo() → normalizeUserInfo()

email_service.go:
SendEmail() → buildEmailMessage() → sendSMTPEmail()
RenderEmailTemplate() → renderTemplate()
```

---

## 5. IMPLEMENTATION PHASES

### Phase 1: Critical Files (Week 1)
**Day 1-2: gateway_core.go**
- [ ] Create agent_manager.go (6 functions)
- [ ] Create oauth_processor.go (4 functions)
- [ ] Create dashboard_service.go (3 functions)
- [ ] Verify all 21 functions preserved
- [ ] Run integration tests

**Day 3-4: websocket_collector.go**
- [ ] Create wireguard_cache.go (4 functions)
- [ ] Create network_metrics.go (5 functions)
- [ ] Create peer_analytics.go (5 functions)
- [ ] Create calc_utils.go (9 functions)
- [ ] Verify all 31 functions preserved
- [ ] Run integration tests

**Day 5: oauth_service.go**
- [ ] Create provider_manager.go (5 functions)
- [ ] Create oauth_state.go (3 functions)
- [ ] Create token_exchange.go (3 functions)
- [ ] Create user_info_processor.go (2 functions)
- [ ] Verify all 16 functions preserved

### Phase 2: High Priority Files (Week 2)
**Day 1-2: email_service.go + email_api.go**
- [ ] Refactor email_service.go into 4 modules
- [ ] Refactor email_api.go into handler modules
- [ ] Verify all functions preserved

**Day 3-4: Database & User Management**
- [ ] Refactor database_operations.go
- [ ] Refactor user_management_api.go
- [ ] Verify database transactions intact

**Day 5: Security & Settings**
- [ ] Refactor passkey_service.go
- [ ] Refactor security_rotation_api.go
- [ ] Refactor user_settings_api.go

### Phase 3: Test Files (Week 3)
**Day 1-3: Critical Test Refactoring**
- [ ] Split acl_test.go (1727 lines → 3 files)
- [ ] Split security_event_test.go (1650 lines → 3 files)
- [ ] Split role_repository_test.go (1422 lines → 2 files)

**Day 4-5: Validation & Documentation**
- [ ] Run full test suite
- [ ] Verify 77.2%+ coverage maintained
- [ ] Update architecture documentation
- [ ] Create module dependency diagrams

---

## 6. RISK MITIGATION

### 6.1 Rollback Strategy
```bash
# Before each refactoring session
git checkout -b refactor/[module-name]
git tag pre-refactor-[module-name]

# If issues arise
git checkout main
git branch -D refactor/[module-name]
```

### 6.2 Incremental Validation
After each module extraction:
1. Compile check: `go build ./...`
2. Unit test: `go test ./[module]/...`
3. Integration test: Run dependent services
4. Performance check: Benchmark critical paths

### 6.3 Critical Path Preservation
**DO NOT MODIFY:**
- Function signatures (parameters, return types)
- Error handling logic
- Goroutine/channel operations
- Database transaction boundaries
- WebSocket message formats
- Authentication/authorization checks

---

## 7. QUALITY METRICS

### 7.1 Success Criteria
- [ ] All 58 files under size limits
- [ ] Zero functions lost or modified
- [ ] Test coverage ≥ 77.2%
- [ ] All integration tests passing
- [ ] Performance benchmarks within 5% of baseline
- [ ] Zero new security vulnerabilities

### 7.2 File Size Targets
```
Category               | Original | Target | Reduction
-----------------------|----------|--------|----------
gateway_core.go        | 1283     | 350    | 73%
websocket_collector.go | 1253     | 350    | 72%
oauth_service.go       | 1027     | 150    | 85%
email_service.go       | 896      | 116    | 87%
Average Reduction      |          |        | 79%
```

### 7.3 Module Cohesion Metrics
Each extracted module should have:
- Single responsibility (SRP compliance)
- High cohesion (LCOM < 0.5)
- Low coupling (afferent coupling < 5)
- Clear interface boundaries

---

## 8. DOCUMENTATION REQUIREMENTS

### 8.1 Per-Module Documentation
```go
// Package: [module_name]
// Extracted from: [original_file]
// Functions: [count] functions preserved
// Dependencies: [list of imports]
// Verification: All functions match original implementation
```

### 8.2 Function Migration Map
Create migration.md for each refactored file:
```markdown
# Migration Map: [original_file]

## Functions Moved
| Function | Original Line | New File | New Line | Status |
|----------|---------------|----------|----------|--------|
| ...      | ...           | ...      | ...      | ✓      |
```

---

## 9. EXECUTION TIMELINE

```
Week 1: Critical Files (4 files, 4585 lines)
├── Day 1-2: gateway_core.go refactoring
├── Day 3-4: websocket_collector.go refactoring  
├── Day 5: oauth_service.go refactoring
└── Weekend: email_service.go refactoring

Week 2: High Priority Files (7 files, ~6000 lines)
├── Day 1-2: email_api.go, database_operations.go
├── Day 3-4: user_management_api.go, passkey_service.go
├── Day 5: security & settings APIs
└── Weekend: Infrastructure files

Week 3: Medium Priority Files (15 files, ~10000 lines)
├── Day 1-3: Service managers and utilities
├── Day 4-5: Performance and monitoring modules
└── Weekend: Validation and testing

Week 4: Test Files (15 files, ~18000 lines)
├── Day 1-3: Critical test file splitting
├── Day 4-5: Integration test updates
└── Weekend: Final validation

Week 5: Final Validation
├── Day 1-2: Full regression testing
├── Day 3-4: Performance benchmarking
├── Day 5: Documentation completion
└── Weekend: Deployment preparation
```

**Total Effort:** 5 weeks (25 development days)
**Total Lines to Refactor:** ~38,585 lines
**Expected Files After Refactoring:** ~180 files (from 58 large files)

---

## 10. AUTOMATED VERIFICATION SCRIPTS

### 10.1 Function Count Verifier
```bash
#!/bin/bash
# verify_functions.sh

ORIGINAL_FILE=$1
NEW_FILES=$2

original_count=$(grep -c "^func " $ORIGINAL_FILE)
new_count=$(grep -h "^func " $NEW_FILES | wc -l)

if [ $original_count -eq $new_count ]; then
    echo "✓ Function count matches: $original_count"
else
    echo "✗ Function mismatch: Original=$original_count, New=$new_count"
    exit 1
fi
```

### 10.2 Size Compliance Checker
```bash
#!/bin/bash
# check_sizes.sh

find . -name "*.go" -not -path "./vendor/*" -not -name "*_test.go" \
    -exec wc -l {} \; | awk '$1 > 500 {print $2 ": " $1 " lines (VIOLATION)"}'

find . -name "*_test.go" -not -path "./vendor/*" \
    -exec wc -l {} \; | awk '$1 > 800 {print $2 ": " $1 " lines (TEST VIOLATION)"}'
```

---

## CONCLUSION

This comprehensive refactoring plan addresses all 58 files exceeding size limits with:

1. **Complete Function Preservation**: All 82+ critical functions inventoried
2. **Zero Functionality Loss**: Every function tracked and verified
3. **Clean Architecture Compliance**: Proper module separation
4. **Verification Framework**: Automated checking of preservation
5. **Risk Mitigation**: Incremental approach with rollback capability

**Critical Success Factor:** No code simplification, no function removal, no logic changes - only structural reorganization.

**Expected Outcome:** 100% file size compliance while maintaining 100% functionality.
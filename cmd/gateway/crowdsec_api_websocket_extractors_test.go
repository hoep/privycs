package main

// Coverage tests for the pure extractor helpers in
// crowdsec_api_websocket.go (Phase F-182).
//
// Bundle:
//   extractMetricsFields    -- service_running / bouncer_installed / bouncer_mode
//   extractMetricsIntFields -- fans out to 5 sub-extractors
//   extractDecisionCounts   -- total/active_bans/captchas/throttles
//   extractDecisionOrigins  -- crowdsec/manual/capi/list
//   extractAttackTypes      -- ssh/http_scan/http_exploit/other
//   extractIPSetSizes       -- v4/v6
//   extractCounters         -- collections/scenarios
//   extractMetricsLists     -- collections_list/scenarios_list JSONB

import (
	"encoding/json"
	"testing"
)

// ============================================================================
// extractMetricsFields
// ============================================================================

func TestExtractMetricsFields_HappyPath(t *testing.T) {
	t.Parallel()
	var m CrowdSecMetrics
	extractMetricsFields(&m, map[string]interface{}{
		"service_running":   true,
		"bouncer_installed": true,
		"bouncer_mode":      "iptables",
		"total_decisions":   float64(100),
	})
	if !m.ServiceRunning {
		t.Error("ServiceRunning not set")
	}
	if !m.BouncerInstalled {
		t.Error("BouncerInstalled not set")
	}
	if m.BouncerMode == nil || *m.BouncerMode != "iptables" {
		t.Errorf("BouncerMode: got %v", m.BouncerMode)
	}
	if m.TotalDecisions != 100 {
		t.Errorf("delegated extractDecisionCounts not invoked (TotalDecisions=%d)", m.TotalDecisions)
	}
}

// CONTRACT PIN: wrong-type values silently drop. Agent payloads
// may arrive in older schemas; tolerance prevents the whole
// metrics write from failing on a single field rename.
func TestExtractMetricsFields_WrongTypeIgnored(t *testing.T) {
	t.Parallel()
	var m CrowdSecMetrics
	extractMetricsFields(&m, map[string]interface{}{
		"service_running":   "not-bool",
		"bouncer_installed": 42,
		"bouncer_mode":      true,
	})
	if m.ServiceRunning {
		t.Error("wrong-type service_running must NOT flip the flag")
	}
	if m.BouncerInstalled {
		t.Error("wrong-type bouncer_installed must NOT flip the flag")
	}
	if m.BouncerMode != nil {
		t.Error("wrong-type bouncer_mode must NOT be stored")
	}
}

// ============================================================================
// extractDecisionCounts
// ============================================================================

func TestExtractDecisionCounts_AllFour(t *testing.T) {
	t.Parallel()
	var m CrowdSecMetrics
	extractDecisionCounts(&m, map[string]interface{}{
		"total_decisions":  float64(100),
		"active_bans":      float64(50),
		"active_captchas":  float64(10),
		"active_throttles": float64(5),
	})
	if m.TotalDecisions != 100 || m.ActiveBans != 50 ||
		m.ActiveCaptchas != 10 || m.ActiveThrottles != 5 {
		t.Errorf("decision counts wrong: %+v", m)
	}
}

// ============================================================================
// extractDecisionOrigins
// ============================================================================

func TestExtractDecisionOrigins_AllFour(t *testing.T) {
	t.Parallel()
	var m CrowdSecMetrics
	extractDecisionOrigins(&m, map[string]interface{}{
		"crowdsec_decisions": float64(60),
		"manual_decisions":   float64(20),
		"capi_decisions":     float64(15),
		"list_decisions":     float64(5),
	})
	if m.CrowdSecDecisions != 60 || m.ManualDecisions != 20 ||
		m.CapiDecisions != 15 || m.ListDecisions != 5 {
		t.Errorf("decision origins wrong: %+v", m)
	}
}

// ============================================================================
// extractAttackTypes
// ============================================================================

func TestExtractAttackTypes_AllFour(t *testing.T) {
	t.Parallel()
	var m CrowdSecMetrics
	extractAttackTypes(&m, map[string]interface{}{
		"ssh_bruteforce":  float64(10),
		"http_scan":       float64(20),
		"http_exploit":    float64(5),
		"other_scenarios": float64(15),
	})
	if m.SSHBruteforce != 10 || m.HTTPScan != 20 ||
		m.HTTPExploit != 5 || m.OtherScenarios != 15 {
		t.Errorf("attack types wrong: %+v", m)
	}
}

// ============================================================================
// extractIPSetSizes
// ============================================================================

func TestExtractIPSetSizes_BothFamilies(t *testing.T) {
	t.Parallel()
	var m CrowdSecMetrics
	extractIPSetSizes(&m, map[string]interface{}{
		"ipset_size_v4": float64(1000),
		"ipset_size_v6": float64(50),
	})
	if m.IPSetSizeV4 != 1000 || m.IPSetSizeV6 != 50 {
		t.Errorf("ipset sizes wrong: %+v", m)
	}
}

// ============================================================================
// extractCounters
// ============================================================================

func TestExtractCounters_CollectionsAndScenarios(t *testing.T) {
	t.Parallel()
	var m CrowdSecMetrics
	extractCounters(&m, map[string]interface{}{
		"collections_count": float64(7),
		"scenarios_count":   float64(42),
	})
	if m.CollectionsCount != 7 || m.ScenariosCount != 42 {
		t.Errorf("counters wrong: %+v", m)
	}
}

// ============================================================================
// extractMetricsIntFields -- fan-out integration test
// ============================================================================

// CONTRACT PIN: extractMetricsIntFields delegates to all 5
// sub-extractors. Verify a single map sweeps into every group.
func TestExtractMetricsIntFields_FansOutToAllGroups(t *testing.T) {
	t.Parallel()
	var m CrowdSecMetrics
	extractMetricsIntFields(&m, map[string]interface{}{
		"total_decisions":    float64(1),
		"crowdsec_decisions": float64(1),
		"ssh_bruteforce":     float64(1),
		"ipset_size_v4":      float64(1),
		"collections_count":  float64(1),
	})
	if m.TotalDecisions != 1 {
		t.Error("DecisionCounts group not invoked")
	}
	if m.CrowdSecDecisions != 1 {
		t.Error("DecisionOrigins group not invoked")
	}
	if m.SSHBruteforce != 1 {
		t.Error("AttackTypes group not invoked")
	}
	if m.IPSetSizeV4 != 1 {
		t.Error("IPSetSizes group not invoked")
	}
	if m.CollectionsCount != 1 {
		t.Error("Counters group not invoked")
	}
}

// ============================================================================
// extractMetricsLists
// ============================================================================

func TestExtractMetricsLists_HappyPath(t *testing.T) {
	t.Parallel()
	var m CrowdSecMetrics
	extractMetricsLists(&m, map[string]interface{}{
		"collections_list": []interface{}{"crowdsecurity/base-http", "crowdsecurity/sshd"},
		"scenarios_list":   []interface{}{"crowdsecurity/ssh-bf"},
	}, "agent-1")

	if len(m.CollectionsList) == 0 {
		t.Error("CollectionsList not set")
	}
	if len(m.ScenariosList) == 0 {
		t.Error("ScenariosList not set")
	}
	// Round-trip the JSONB to verify it's valid JSON.
	var arr []string
	if err := json.Unmarshal(m.CollectionsList, &arr); err != nil {
		t.Errorf("CollectionsList not valid JSON: %v", err)
	}
	if len(arr) != 2 {
		t.Errorf("collections array length: %d", len(arr))
	}
}

// CONTRACT PIN: nil list values are silently skipped. The agent
// payload may omit lists during partial syncs; absence MUST NOT
// reset the existing DB value to NULL (handled upstream of this
// extractor).
func TestExtractMetricsLists_NilValuesSkipped(t *testing.T) {
	t.Parallel()
	var m CrowdSecMetrics
	extractMetricsLists(&m, map[string]interface{}{
		"collections_list": nil,
		"scenarios_list":   nil,
	}, "agent-1")
	if m.CollectionsList != nil {
		t.Errorf("CollectionsList should be nil, got %v", m.CollectionsList)
	}
	if m.ScenariosList != nil {
		t.Errorf("ScenariosList should be nil, got %v", m.ScenariosList)
	}
}

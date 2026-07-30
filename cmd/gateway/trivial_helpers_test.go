package main

// Coverage tests for several small pure helpers (Phase F-165).
//
// Bundle:
//   formatFileSize        -- backup_restore_api.go (B/KB/MB/GB formatter)
//   ValidateUpdateMessage -- agent_updates_api.go  (type guard)
//   parseTimeRange        -- audit_api_handlers.go (RFC3339 with default 24h)
//   validateIPRule        -- agent_ip_rules_api.go (validation gate)

import (
	"strings"
	"testing"
)

// ============================================================================
// formatFileSize
// ============================================================================

// CONTRACT PIN: each binary-multiple boundary (1024 B = 1.0 KB etc.)
// switches the formatter to the next-bigger unit. The dashboard
// keys human-friendliness off these labels; a regression to SI
// powers of 1000 would silently make every backup look 2-3%
// smaller.
func TestFormatFileSize_AllUnitBoundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		size int64
		want string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{2 * 1024, "2.0 KB"},
		{1024 * 1024, "1.0 MB"},
		{int64(1.5 * 1024 * 1024), "1.5 MB"},
		{1024 * 1024 * 1024, "1.0 GB"},
		{int64(2.5 * 1024 * 1024 * 1024), "2.5 GB"},
	}
	for _, c := range cases {
		got := formatFileSize(c.size)
		if got != c.want {
			t.Errorf("%d B: got %q want %q", c.size, got, c.want)
		}
	}
}

// ============================================================================
// ValidateUpdateMessage
// ============================================================================

func TestValidateUpdateMessage_AcceptsTypedPayload(t *testing.T) {
	t.Parallel()
	if err := ValidateUpdateMessage(map[string]interface{}{"type": "ok"}); err != nil {
		t.Errorf("typed payload should pass: %v", err)
	}
}

func TestValidateUpdateMessage_RejectsMissingType(t *testing.T) {
	t.Parallel()
	if err := ValidateUpdateMessage(map[string]interface{}{}); err == nil {
		t.Error("missing type must fail")
	}
}

func TestValidateUpdateMessage_RejectsWrongTypeValue(t *testing.T) {
	t.Parallel()
	if err := ValidateUpdateMessage(map[string]interface{}{"type": 42}); err == nil {
		t.Error("non-string type must fail")
	}
	if err := ValidateUpdateMessage(map[string]interface{}{"type": ""}); err == nil {
		t.Error("empty type must fail")
	}
}

// ============================================================================
// validateIPRule
// ============================================================================

func TestValidateIPRule_RejectsEmptyName(t *testing.T) {
	t.Parallel()
	from := "10.0.0.0/8"
	r := &AgentIPRule{
		RuleName: "   ",
		Priority: 100,
		Action:   "lookup",
		TableID:  intPtrLocal(10),
		FromCIDR: &from,
	}
	err := validateIPRule(r)
	if err == nil || !strings.Contains(err.Error(), "rule_name is required") {
		t.Errorf("expected 'rule_name is required', got %v", err)
	}
}

func TestValidateIPRule_RejectsTooLongName(t *testing.T) {
	t.Parallel()
	r := &AgentIPRule{
		RuleName: strings.Repeat("x", 101),
		Priority: 100,
		Action:   "blackhole",
	}
	err := validateIPRule(r)
	if err == nil || !strings.Contains(err.Error(), "100 characters or fewer") {
		t.Errorf("expected length error, got %v", err)
	}
}

func TestValidateIPRule_PriorityBounds(t *testing.T) {
	t.Parallel()
	from := "10.0.0.0/8"
	for _, p := range []int{0, -1, 32766, 100000} {
		r := &AgentIPRule{
			RuleName: "ok",
			Priority: p,
			Action:   "blackhole",
			FromCIDR: &from,
		}
		err := validateIPRule(r)
		if err == nil || !strings.Contains(err.Error(), "priority must be between") {
			t.Errorf("priority=%d expected priority error, got %v", p, err)
		}
	}
}

func TestValidateIPRule_RejectsUnknownAction(t *testing.T) {
	t.Parallel()
	from := "10.0.0.0/8"
	r := &AgentIPRule{
		RuleName: "ok",
		Priority: 100,
		Action:   "drop", // not a valid action
		FromCIDR: &from,
	}
	err := validateIPRule(r)
	if err == nil || !strings.Contains(err.Error(), "action must be one of") {
		t.Errorf("expected action error, got %v", err)
	}
}

// CONTRACT PIN: action=lookup REQUIRES table_id; action!=lookup
// must NOT set it. Either drift here would corrupt the kernel
// `ip rule add` semantics.
func TestValidateIPRule_LookupRequiresTableID(t *testing.T) {
	t.Parallel()
	from := "10.0.0.0/8"
	r := &AgentIPRule{
		RuleName: "ok",
		Priority: 100,
		Action:   "lookup",
		TableID:  nil,
		FromCIDR: &from,
	}
	err := validateIPRule(r)
	if err == nil || !strings.Contains(err.Error(), "action=lookup requires table_id") {
		t.Errorf("expected table_id required error, got %v", err)
	}
}

func TestValidateIPRule_NonLookupRejectsTableID(t *testing.T) {
	t.Parallel()
	from := "10.0.0.0/8"
	r := &AgentIPRule{
		RuleName: "ok",
		Priority: 100,
		Action:   "blackhole",
		TableID:  intPtrLocal(5), // not allowed for blackhole
		FromCIDR: &from,
	}
	err := validateIPRule(r)
	if err == nil || !strings.Contains(err.Error(), "must not set table_id") {
		t.Errorf("expected mutual-exclusion error, got %v", err)
	}
}

func TestValidateIPRule_RequiresAtLeastOneSelector(t *testing.T) {
	t.Parallel()
	r := &AgentIPRule{
		RuleName: "ok",
		Priority: 100,
		Action:   "blackhole",
	}
	err := validateIPRule(r)
	if err == nil || !strings.Contains(err.Error(), "at least one selector") {
		t.Errorf("expected selector error, got %v", err)
	}
}

func TestValidateIPRule_HappyMinimal(t *testing.T) {
	t.Parallel()
	from := "10.0.0.0/8"
	r := &AgentIPRule{
		RuleName: "router-traffic",
		Priority: 1000,
		Action:   "lookup",
		TableID:  intPtrLocal(100),
		FromCIDR: &from,
	}
	if err := validateIPRule(r); err != nil {
		t.Errorf("minimal valid rule should pass: %v", err)
	}
}

func intPtrLocal(i int) *int { return &i }

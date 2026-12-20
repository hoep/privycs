package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// AGENT IP RULES SYNC HANDLER (v0.9.0.12)
// ============================================================================
//
// Receives ip_rules_sync messages from the Gateway and reconciles the kernel
// Policy Routing state via `ip rule add` / `ip rule del`. Parallel to
// routing_sync_handler.go but for `ip rule` instead of `ip route`.
//
// Reconciliation strategy: we don't touch the entire rule list -- ip rules
// from other subsystems (domain routing, overlay clients, kernel defaults)
// share the namespace. We claim the priority range
// [ipRulePriorityMin, ipRulePriorityMax] (gateway-side validation enforces
// the same range) and only ever remove rules that carry our owner protocol
// tag (see reconcileIPRules).
//
// Idempotency: every rule we add carries an explicit `pref <N>` so reapplying
// the same desired-state produces no kernel changes.
//
// ============================================================================

// Priority range we claim. Anything outside this window is "owned by someone
// else" (other agent subsystems or the operator) and we leave it untouched.
// Must match the DB CHECK on agent_ip_rules.priority (1..32765).
const (
	ipRulePriorityMin = 1
	ipRulePriorityMax = 32765
)

// ipRuleOwnerProto is the rule protocol (`ip rule add ... protocol N`) every
// rule of this subsystem carries. It marks ownership in the kernel itself,
// like the port-forward comment tag: only rules carrying it are ever removed
// because they left the desired set (deleted, disabled or edited in the UI).
// Rules of other subsystems and of the operator never carry it. 201 is not
// assigned in iproute2's rt_protos.
const ipRuleOwnerProto = "201"

// AgentIPRule mirrors cmd/gateway/agent_ip_rules_repository.go's struct.
// Defined here standalone so the agent doesn't pull the gateway as a dep.
type AgentIPRule struct {
	ID          string `json:"id"`
	AgentID     string `json:"agent_id"`
	RuleName    string `json:"rule_name"`
	Description string `json:"description,omitempty"`
	FromCIDR    string `json:"from_cidr,omitempty"`
	ToCIDR      string `json:"to_cidr,omitempty"`
	Fwmark      *int64 `json:"fwmark,omitempty"`
	Fwmask      *int64 `json:"fwmask,omitempty"`
	Priority    int    `json:"priority"`
	Action      string `json:"action"`
	TableID     *int   `json:"table_id,omitempty"`
	Enabled     bool   `json:"enabled"`
}

// kernelIPRule is the parsed form of one `ip rule list` line. We keep only
// the fields we need for delta calculation and deletion -- the rest of what
// the kernel reports (suppress_prefixlength, etc.) is not relevant here.
type kernelIPRule struct {
	Priority int
	FromCIDR string
	ToCIDR   string
	Fwmark   *int64
	Fwmask   *int64
	Action   string // lookup | blackhole | unreachable | prohibit
	TableID  *int
	Owned    bool   // carries ipRuleOwnerProto
	V6       bool   // listed by `ip -6 rule list`
	Raw      string // original line for logging
}

// ipRuleIsV6 reports the address family of a desired rule: IPv6 when either
// CIDR is an IPv6 prefix. A rule with no CIDR (fwmark only) is IPv4, which is
// what `ip rule add` without -6 creates.
func ipRuleIsV6(r AgentIPRule) bool {
	return strings.Contains(r.FromCIDR, ":") || strings.Contains(r.ToCIDR, ":")
}

// ----------------------------------------------------------------------------
// Message handler
// ----------------------------------------------------------------------------

// handleIPRulesSync is the WebSocket entry point. Dispatched from
// websocket_agent_connection.go on "ip_rules_sync" messages.
func (w *WebSocketAgent) handleIPRulesSync(msg GatewayMessage) {
	logger.Info("Received ip-rules sync from Gateway")

	rulesData, ok := msg.Data["rules"].([]interface{})
	if !ok {
		// Gateway might omit the field entirely when there are zero rules.
		// Treat missing as empty so the agent still flushes stale state.
		rulesData = []interface{}{}
	}

	desired := make([]AgentIPRule, 0, len(rulesData))
	for _, raw := range rulesData {
		jsonBytes, err := json.Marshal(raw)
		if err != nil {
			logger.Warning("Failed to marshal ip-rule entry: %v", err)
			continue
		}
		var rule AgentIPRule
		if err := json.Unmarshal(jsonBytes, &rule); err != nil {
			logger.Warning("Failed to unmarshal ip-rule entry: %v", err)
			continue
		}
		desired = append(desired, rule)
	}
	logger.Info("Parsed %d desired ip rules from Gateway", len(desired))

	current, err := w.listKernelIPRules()
	if err != nil {
		logger.Error("Failed to query kernel ip rules: %v", err)
		w.sendIPRulesSyncResponse(false, 0, 0, fmt.Sprintf("kernel query failed: %v", err))
		return
	}

	applied, removed, errs := w.reconcileIPRules(desired, current)
	if len(errs) > 0 {
		// Partial success is still a success -- but log the issues so the
		// operator can see why their kernel state isn't perfectly aligned.
		for _, e := range errs {
			logger.Warning("ip-rule reconciliation issue: %v", e)
		}
	}

	logger.Info("IP-rules sync done -- applied=%d removed=%d errors=%d", applied, removed, len(errs))
	errMsg := ""
	if len(errs) > 0 {
		errMsg = fmt.Sprintf("%d partial errors (see agent log)", len(errs))
	}
	w.sendIPRulesSyncResponse(len(errs) == 0, applied, removed, errMsg)
}

func (w *WebSocketAgent) sendIPRulesSyncResponse(success bool, applied, removed int, errorMsg string) {
	response := GatewayMessage{
		Type:      "ip_rules_sync",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success":       success,
			"applied_count": applied,
			"removed_count": removed,
			"error":         errorMsg,
			"timestamp":     time.Now().Unix(),
		},
	}
	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send ip-rules sync response: %v", err)
	}
}

// ----------------------------------------------------------------------------
// Kernel state query
// ----------------------------------------------------------------------------

// ipRuleLineRE captures the rough shape of `ip rule list` output:
//
//	"<pref>:\t<selector and action tokens...>"
//
// Example lines (each is one rule):
//
//	1000:	from 10.0.0.0/24 lookup 100
//	1500:	from 10.0.1.5/32 fwmark 0x1/0xffffffff lookup main
//	2000:	to 192.168.5.0/24 blackhole
var ipRuleLineRE = regexp.MustCompile(`^(\d+):\s+(.*)$`)

// listKernelIPRules runs `ip rule list` and parses every line. Lines outside
// the priority window we claim are returned too -- the caller filters; this
// function just reports what the kernel says.
func (w *WebSocketAgent) listKernelIPRules() ([]kernelIPRule, error) {
	// `ip rule list` shows IPv4 only. Reading IPv4 alone made every IPv6 rule
	// look missing: it was added again on each sync (failing with "File
	// exists") and, once removed in the UI, never deleted from the kernel.
	rules, err := listKernelIPRulesFamily("-4", false)
	if err != nil {
		return nil, err
	}
	v6, err := listKernelIPRulesFamily("-6", true)
	if err != nil {
		// A host without IPv6 still reconciles its IPv4 rules.
		logger.Warning("IPv6 ip rules not read: %v", err)
		return rules, nil
	}
	return append(rules, v6...), nil
}

func listKernelIPRulesFamily(family string, v6 bool) ([]kernelIPRule, error) {
	cmd := execCommand("ip", family, "rule", "list") // #nosec G204 -- static args
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ip %s rule list failed: %w (output: %s)", family, err, string(output))
	}

	rules := []kernelIPRule{}
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		m := ipRuleLineRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		prio, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		rule := parseIPRuleTokens(m[2])
		rule.Priority = prio
		rule.V6 = v6
		rule.Raw = line
		rules = append(rules, rule)
	}
	return rules, nil
}

// parseIPRuleTokens walks the token stream after the priority prefix and
// extracts the bits we care about. Anything we don't recognise (iif, tos,
// suppress_*) is silently ignored -- those rules belong to someone else.
func parseIPRuleTokens(s string) kernelIPRule {
	r := kernelIPRule{}
	fields := strings.Fields(s)
	i := 0
	for i < len(fields) {
		switch fields[i] {
		case "from":
			if i+1 < len(fields) {
				r.FromCIDR = normaliseCIDR(fields[i+1])
				i += 2
				continue
			}
		case "to":
			if i+1 < len(fields) {
				r.ToCIDR = normaliseCIDR(fields[i+1])
				i += 2
				continue
			}
		case "fwmark":
			if i+1 < len(fields) {
				mark, mask := parseFwmark(fields[i+1])
				r.Fwmark = &mark
				if mask != 0xFFFFFFFF { // omit the implicit-all mask
					m := mask
					r.Fwmask = &m
				}
				i += 2
				continue
			}
		case "lookup":
			if i+1 < len(fields) {
				r.Action = "lookup"
				if t, ok := resolveTableID(fields[i+1]); ok {
					r.TableID = &t
				}
				i += 2
				continue
			}
		case "blackhole", "unreachable", "prohibit":
			r.Action = fields[i]
			i++
			continue
		case "proto":
			if i+1 < len(fields) {
				r.Owned = fields[i+1] == ipRuleOwnerProto
				i += 2
				continue
			}
		}
		i++
	}
	return r
}

// normaliseCIDR turns bare IPs into /32 so equality compares stay simple.
// "all" is the kernel's wildcard -- we render that as empty string.
func normaliseCIDR(s string) string {
	if s == "all" {
		return ""
	}
	if !strings.Contains(s, "/") {
		// IPv4 vs IPv6 distinction by colon presence
		if strings.Contains(s, ":") {
			return s + "/128"
		}
		return s + "/32"
	}
	return s
}

// parseFwmark accepts "0x1" or "0x1/0xffffffff". Returns (mark, mask) where
// an absent mask defaults to 0xFFFFFFFF (match-all).
func parseFwmark(token string) (int64, int64) {
	var mark, mask int64 = 0, 0xFFFFFFFF
	parts := strings.SplitN(token, "/", 2)
	if v, err := strconv.ParseInt(strings.TrimPrefix(parts[0], "0x"), 16, 64); err == nil {
		mark = v
	}
	if len(parts) == 2 {
		if v, err := strconv.ParseInt(strings.TrimPrefix(parts[1], "0x"), 16, 64); err == nil {
			mask = v
		}
	}
	return mark, mask
}

// resolveTableID maps named tables (main, default, local) back to integers so
// the comparison code is type-uniform. Unknown names are left absent.
func resolveTableID(s string) (int, bool) {
	switch s {
	case "main":
		return 254, true
	case "default":
		return 253, true
	case "local":
		return 255, true
	}
	if v, err := strconv.Atoi(s); err == nil {
		return v, true
	}
	return 0, false
}

// ----------------------------------------------------------------------------
// Reconciliation
// ----------------------------------------------------------------------------

// reconcileIPRules applies desired rules to the kernel.
//
// CRITICAL SAFETY (v0.9.0.13 hotfix): this function DOES NOT auto-delete
// rules. Mirror the design of routing_sync_handler.go, which carries the
// same warning:
//
//	"NOTE: We do NOT automatically remove routes! Routes are only removed
//	 when explicitly deleted via UI. This prevents accidental deletion of
//	 WireGuard routes and other system routes."
//
// The original v0.9.0.12 reconciler deleted "every kernel rule in our
// claimed window not in the desired set". Trouble: the claimed window
// 1..32765 overlaps with every other agent subsystem (domain routing at
// 750, overlay clients at 500, the DNS source-rule at 100, etc.). On the
// first sync with an empty desired-set, the reconciler nuked ALL of them
// and broke the dev box's VPN reachability. v0.9.0.13 narrows the
// behaviour to "add what's new, replace what drifted, never auto-delete".
//
// Removal (v0.9.6.0): every rule this subsystem adds carries the owner
// protocol tag. A tagged rule that no desired rule matches any more was
// deleted, disabled or edited in the UI and is removed; untagged rules are
// never removed for being absent. An untagged rule that exactly matches a
// desired rule (added before the tag existed) is adopted: replaced by the
// tagged form, so later changes to it are removed too.
func (w *WebSocketAgent) reconcileIPRules(desired []AgentIPRule, current []kernelIPRule) (int, int, []error) {
	errs := []error{}
	applied, removed := 0, 0

	inWindow := make([]kernelIPRule, 0, len(current))
	for _, r := range current {
		if r.Priority >= ipRulePriorityMin && r.Priority <= ipRulePriorityMax {
			inWindow = append(inWindow, r)
		}
	}

	// Teardown: our tagged rules that no desired rule matches.
	for _, kr := range inWindow {
		if !kr.Owned || matchesAnyDesired(kr, desired) {
			continue
		}
		if err := w.deleteKernelIPRule(kr); err != nil {
			errs = append(errs, fmt.Errorf("remove pref=%d: %w", kr.Priority, err))
			continue
		}
		logger.Info("Removed ip rule no longer configured: %s", kr.Raw)
		removed++
	}

	for _, dr := range desired {
		owned, legacy := findKernelIPRule(inWindow, dr)
		if owned {
			continue
		}
		if legacy != nil {
			if err := w.deleteKernelIPRule(*legacy); err != nil {
				errs = append(errs, fmt.Errorf("adopt pref=%d: %w", dr.Priority, err))
			}
		}
		if err := w.addKernelIPRule(dr); err != nil {
			errs = append(errs, fmt.Errorf("add pref=%d (%s): %w", dr.Priority, dr.RuleName, err))
			continue
		}
		applied++
	}

	return applied, removed, errs
}

// matchesAnyDesired reports whether a kernel rule is still wanted: same
// priority and same selectors and action as one desired rule.
func matchesAnyDesired(kr kernelIPRule, desired []AgentIPRule) bool {
	for _, dr := range desired {
		if kr.Priority == dr.Priority && ipRuleMatchesDesired(kr, dr) {
			return true
		}
	}
	return false
}

// findKernelIPRule looks for the kernel form of a desired rule: owned is true
// when a tagged copy exists; otherwise legacy is an untagged exact match to
// adopt (nil if there is none).
func findKernelIPRule(kernel []kernelIPRule, dr AgentIPRule) (owned bool, legacy *kernelIPRule) {
	for i := range kernel {
		kr := kernel[i]
		if kr.Priority != dr.Priority || !ipRuleMatchesDesired(kr, dr) {
			continue
		}
		if kr.Owned {
			return true, nil
		}
		if legacy == nil {
			legacy = &kernel[i]
		}
	}
	return false, legacy
}

// ipRuleMatchesDesired tests whether the kernel-observed rule already
// satisfies the desired-state rule. Used to skip no-op reapplies.
func ipRuleMatchesDesired(kr kernelIPRule, dr AgentIPRule) bool {
	if kr.V6 != ipRuleIsV6(dr) {
		return false
	}
	if kr.Action != dr.Action {
		return false
	}
	if kr.FromCIDR != strings.TrimSpace(dr.FromCIDR) {
		return false
	}
	if kr.ToCIDR != strings.TrimSpace(dr.ToCIDR) {
		return false
	}
	if !int64PtrEq(kr.Fwmark, dr.Fwmark) {
		return false
	}
	if !int64PtrEq(kr.Fwmask, dr.Fwmask) {
		return false
	}
	if !intPtrEq(kr.TableID, dr.TableID) {
		return false
	}
	return true
}

func int64PtrEq(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
func intPtrEq(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

// ----------------------------------------------------------------------------
// ip rule add / del
// ----------------------------------------------------------------------------

// addKernelIPRule applies one desired rule. All inputs that end up in the
// argv are validated -- CIDRs via security.ValidateIPOrCIDR, ints via the
// gateway-side CHECKs that enforce safe ranges.
func (w *WebSocketAgent) addKernelIPRule(r AgentIPRule) error {
	args, err := buildIPRuleArgs("add", r)
	if err != nil {
		return err
	}
	args = append(args, "protocol", ipRuleOwnerProto)
	cmd := execCommand("ip", args...) // #nosec G204 -- args validated by buildIPRuleArgs
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ip %s failed: %w (output: %s)", strings.Join(args, " "), err, string(out))
	}
	logger.Debug("Added ip rule: ip %s", strings.Join(args, " "))
	return nil
}

// deleteKernelIPRule removes a kernel-observed rule by reconstructing its
// argv from the parsed selectors. Targeting by priority alone would also
// work (`ip rule del pref <N>`) but reconstructing the full selector avoids
// removing the wrong rule if another subsystem dropped a duplicate-pref.
func (w *WebSocketAgent) deleteKernelIPRule(kr kernelIPRule) error {
	// Build a synthetic AgentIPRule and reuse buildIPRuleArgs("del", ...).
	r := AgentIPRule{
		Priority: kr.Priority,
		FromCIDR: kr.FromCIDR,
		ToCIDR:   kr.ToCIDR,
		Fwmark:   kr.Fwmark,
		Fwmask:   kr.Fwmask,
		Action:   kr.Action,
		TableID:  kr.TableID,
	}
	args, err := buildIPRuleArgs("del", r)
	if err != nil {
		// Best-effort fallback: delete by priority. The kernel will pick the
		// first matching rule which, since we filtered to our window, is ours.
		args = []string{"rule", "del", "pref", strconv.Itoa(kr.Priority)}
	}
	if kr.V6 && args[0] != "-6" {
		// An IPv6 rule without a CIDR (or the pref-only fallback) would
		// otherwise be looked up in the IPv4 rule list.
		args = append([]string{"-6"}, args...)
	}
	if kr.Owned {
		// The kernel then only deletes a rule carrying our tag.
		args = append(args, "protocol", ipRuleOwnerProto)
	}
	cmd := execCommand("ip", args...) // #nosec G204 -- args validated or fallback by pref only
	out, err := cmd.CombinedOutput()
	if err != nil {
		// "No such file or directory" / "RTNETLINK answers: No such file"
		// means the rule is already gone -- treat as success.
		if strings.Contains(string(out), "No such") {
			return nil
		}
		return fmt.Errorf("ip %s failed: %w (output: %s)", strings.Join(args, " "), err, string(out))
	}
	return nil
}

// buildIPRuleArgs assembles the argv for `ip rule add|del`. Centralised so
// add and replace-delete produce *exactly* the same selector tokens.
func buildIPRuleArgs(verb string, r AgentIPRule) ([]string, error) {
	if verb != "add" && verb != "del" {
		return nil, fmt.Errorf("verb must be add or del")
	}
	args := []string{"rule", verb}
	if ipRuleIsV6(r) {
		args = append([]string{"-6"}, args...)
	}

	if r.FromCIDR != "" {
		if _, _, err := security.ValidateIPOrCIDR(r.FromCIDR); err != nil {
			return nil, fmt.Errorf("invalid from_cidr: %w", err)
		}
		args = append(args, "from", r.FromCIDR)
	}
	if r.ToCIDR != "" {
		if _, _, err := security.ValidateIPOrCIDR(r.ToCIDR); err != nil {
			return nil, fmt.Errorf("invalid to_cidr: %w", err)
		}
		args = append(args, "to", r.ToCIDR)
	}
	if r.Fwmark != nil {
		mark := *r.Fwmark
		if mark < 0 || mark > 0xFFFFFFFF {
			return nil, fmt.Errorf("fwmark out of range: %d", mark)
		}
		token := fmt.Sprintf("0x%x", mark)
		if r.Fwmask != nil {
			mask := *r.Fwmask
			if mask < 0 || mask > 0xFFFFFFFF {
				return nil, fmt.Errorf("fwmask out of range: %d", mask)
			}
			token = fmt.Sprintf("0x%x/0x%x", mark, mask)
		}
		args = append(args, "fwmark", token)
	}
	if r.Priority < ipRulePriorityMin || r.Priority > ipRulePriorityMax {
		return nil, fmt.Errorf("priority %d outside claimed window [%d,%d]",
			r.Priority, ipRulePriorityMin, ipRulePriorityMax)
	}
	args = append(args, "pref", strconv.Itoa(r.Priority))

	switch r.Action {
	case "lookup":
		if r.TableID == nil {
			return nil, fmt.Errorf("action=lookup requires table_id")
		}
		if *r.TableID < 0 || *r.TableID > 252 {
			return nil, fmt.Errorf("table_id out of range: %d", *r.TableID)
		}
		args = append(args, "lookup", strconv.Itoa(*r.TableID))
	case "blackhole", "unreachable", "prohibit":
		args = append(args, r.Action)
	case "":
		// Delete path with no parsed action -- caller will retry with pref-only fallback.
		return nil, fmt.Errorf("action missing")
	default:
		return nil, fmt.Errorf("unsupported action: %s", r.Action)
	}

	return args, nil
}

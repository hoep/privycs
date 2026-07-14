package services

import (
	"sort"
	"strconv"
	"strings"
	"time"
)

// ============================================================================
// PER-PEER DIGITAL-TWIN SYNC EVALUATOR (Phase 1)
// ============================================================================
//
// Extracted verbatim from cmd/gateway/peer_sync_evaluator.go into the service
// layer (the apply path in cmd/gateway/peer_sync_service.go now references
// services.BuildPeerSyncPlan / services.PeerSyncShape / services.SyncFieldPlan).
//
// Pure, side-effect-free planner for the per-peer synchronizer. Given a
// BASE peer shape and a TARGET peer shape (plus the target interface's
// address), it produces the per-field plan the apply path will execute.
//
// THE GUARDRAIL (the lesson of the v0.8.4.45-.49 clone-bug work):
//   - Network-definition fields (routed AllowedIPs, peer/server
//     networks, bypass, excluded) are ABSOLUTE -> copied verbatim from
//     base to target.
//   - Address fields (the peer VIP: /32 + /128 host entries,
//     wg_interface_ip[/v6]) are SUBNET-RELATIVE -> NEVER copied
//     verbatim. The target keeps its own interface subnet prefix and
//     adopts the base's HOST identity (last v4 octet / v6 suffix). This
//     is the same host-preserving transform as remapClonedPeerSubnets.
//   - Plain per-peer SETTINGS (routing_policy, country_code, dns_only,
//     expires_at, ...) are absolute -> copied verbatim.
//
// THE PLAN IS THE ONLY DRIFT DETECTOR. The apply path short-circuits to
// "already_twin" on an empty plan, so a syncable column that produces no
// plan row here can never converge on a twin (that is how routing_policy
// was lost in production: BuildPeerSyncPlan did not know the column, so
// the reconciler reported "already_twin" forever). Any column added to
// PeerSyncShape must therefore also be diffed below AND classified by
// PeerSyncPlanNeedsRehome / PeerSyncPlanNeedsRedeploy, or it silently
// joins that bug class.
//
// Nothing here mutates state or touches the DB/agent.

type SyncAction string

const (
	SyncUnchanged SyncAction = "unchanged"
	SyncVerbatim  SyncAction = "verbatim" // absolute value copied base->target
	SyncReHome    SyncAction = "rehome"   // base host identity, target subnet
)

// PeerSyncShape is the syncable projection of a peer plus the per-peer
// network sets that live outside the peer row (bypass / excluded come
// from their own APIs).
//
// Fields the caller must NOT project here, however tempting:
//   - endpoint: continuously reclaimed from the agent's wg-show report,
//     so the two sides of a twin legitimately carry two different live
//     NAT mappings of the same client. Diffing it means a redeploy on
//     every reconcile tick.
//   - is_active: lifecycle state of the rename/delete state machine, not
//     an admin toggle.
//   - network_namespace: agent-local, chosen by the routing engine.
type PeerSyncShape struct {
	AllowedIPs     []string
	WgInterfaceIP  string // v4 host, optional CIDR suffix
	WgInterfaceV6  string // v6 host, optional CIDR suffix
	PeerNetworks   string // CSV, absolute
	ServerNetworks string // CSV, absolute
	Bypass         []string
	Excluded       []string

	// Plain settings columns of wireguard_peers. All absolute (copied
	// verbatim base -> target); the zero value means "column empty/NULL",
	// so a caller that does not project them yet produces no plan rows.
	PeerName             string
	PeerType             string
	UserID               *string // nil == SQL NULL (unassigned)
	ObfuscationOverrides string  // raw jsonb text; "" == SQL NULL
	RoutingPolicy        string
	CountryCode          string
	EncryptionMethod     string
	PersistentKeepalive  int
	OverlayAutostart     bool
	DNSOnly              bool
	ExpiresAt            *time.Time // nil == SQL NULL (never expires)
}

// SyncFieldPlan is one row of the plan, mirrors the Gap-Analyzer diff.
type SyncFieldPlan struct {
	Field    string     `json:"field"`
	Action   SyncAction `json:"action"`
	OldValue string     `json:"old_value"`
	NewValue string     `json:"new_value"`
}

func normList(v []string) []string {
	out := make([]string, 0, len(v))
	for _, s := range v {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func csvList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func setEqualCI(a, b []string) bool {
	na := normSet(a)
	nb := normSet(b)
	if len(na) != len(nb) {
		return false
	}
	for i := range na {
		if na[i] != nb[i] {
			return false
		}
	}
	return true
}

func normSet(v []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range normList(v) {
		l := strings.ToLower(s)
		if _, ok := seen[l]; ok {
			continue
		}
		seen[l] = struct{}{}
		out = append(out, l)
	}
	sort.Strings(out)
	return out
}

func stripCIDR(ip string) string {
	if i := strings.Index(ip, "/"); i != -1 {
		return strings.TrimSpace(ip[:i])
	}
	return strings.TrimSpace(ip)
}

func isHostCIDR(c string) bool {
	c = strings.TrimSpace(c)
	return strings.HasSuffix(c, "/32") || strings.HasSuffix(c, "/128")
}

func firstHostV4(s []string, fallback string) string {
	for _, t := range s {
		h := stripCIDR(t)
		if strings.Contains(h, ".") && !strings.Contains(h, ":") {
			return h
		}
	}
	return stripCIDR(fallback)
}

func firstHostV6(s []string, fallback string) string {
	for _, t := range s {
		h := stripCIDR(t)
		if strings.Contains(h, ":") {
			return h
		}
	}
	return stripCIDR(fallback)
}

// reHomeV4 builds the target's v4 VIP: target interface /24 prefix +
// base host octet. Empty if either side lacks a usable v4.
func reHomeV4(baseV4, targetIfaceV4 string) string {
	prefix := ExtractSubnetPrefix(targetIfaceV4) // "10.101.114."
	parts := strings.Split(baseV4, ".")
	if prefix == "" || len(parts) != 4 {
		return ""
	}
	return prefix + parts[3]
}

// reHomeV6 builds the target's v6 VIP: target interface ::-prefix +
// base host suffix.
func reHomeV6(baseV6, targetIfaceV6 string) string {
	prefix := ExtractIPv6Prefix(targetIfaceV6) // "fd55:43:45::"
	idx := strings.Index(baseV6, "::")
	if prefix == "" || idx < 0 {
		return ""
	}
	return prefix + baseV6[idx+2:]
}

// BuildPeerSyncPlan is the authoritative server-side planner. The
// returned slice contains ONLY fields that change (Action != unchanged
// rows are omitted) so the caller can short-circuit a no-op sync.
func BuildPeerSyncPlan(base, target PeerSyncShape, targetIfaceV4, targetIfaceV6 string) []SyncFieldPlan {
	var plan []SyncFieldPlan

	// --- VIP v4 (re-home: base host octet into target subnet) ---
	baseV4 := firstHostV4(base.AllowedIPs, base.WgInterfaceIP)
	tgtV4 := firstHostV4(target.AllowedIPs, target.WgInterfaceIP)
	if baseV4 != "" && targetIfaceV4 != "" {
		want := reHomeV4(baseV4, targetIfaceV4)
		if want != "" && want != tgtV4 {
			plan = append(plan, SyncFieldPlan{Field: "vip_ipv4", Action: SyncReHome, OldValue: tgtV4, NewValue: want})
		}
	}

	// --- VIP v6 (re-home: base host suffix into target subnet) ---
	baseV6 := firstHostV6(base.AllowedIPs, base.WgInterfaceV6)
	tgtV6 := firstHostV6(target.AllowedIPs, target.WgInterfaceV6)
	if baseV6 != "" && targetIfaceV6 != "" {
		want := reHomeV6(baseV6, targetIfaceV6)
		if want != "" && want != tgtV6 {
			plan = append(plan, SyncFieldPlan{Field: "vip_ipv6", Action: SyncReHome, OldValue: tgtV6, NewValue: want})
		}
	}

	// --- Routed AllowedIPs (verbatim: absolute prefixes only) ---
	baseRouted := []string{}
	for _, a := range normList(base.AllowedIPs) {
		if !isHostCIDR(a) {
			baseRouted = append(baseRouted, a)
		}
	}
	tgtRouted := []string{}
	for _, a := range normList(target.AllowedIPs) {
		if !isHostCIDR(a) {
			tgtRouted = append(tgtRouted, a)
		}
	}
	if !setEqualCI(baseRouted, tgtRouted) {
		plan = append(plan, SyncFieldPlan{Field: "allowed_ips_routed", Action: SyncVerbatim,
			OldValue: strings.Join(tgtRouted, ","), NewValue: strings.Join(baseRouted, ",")})
	}

	// --- Absolute network-definition fields (verbatim) ---
	verbatim := []struct {
		field string
		b, t  []string
	}{
		{"peer_networks", csvList(base.PeerNetworks), csvList(target.PeerNetworks)},
		{"server_networks", csvList(base.ServerNetworks), csvList(target.ServerNetworks)},
		{"bypass_networks", normList(base.Bypass), normList(target.Bypass)},
		{"excluded_networks", normList(base.Excluded), normList(target.Excluded)},
	}
	for _, f := range verbatim {
		if !setEqualCI(f.b, f.t) {
			plan = append(plan, SyncFieldPlan{Field: f.field, Action: SyncVerbatim,
				OldValue: strings.Join(f.t, ","), NewValue: strings.Join(f.b, ",")})
		}
	}

	// --- Plain settings columns (verbatim). Field names are the DB column
	// names: the apply path and the two classifiers below key off them. ---
	settings := []struct {
		field   string
		changed bool
		b, t    string
	}{
		{"peer_name", base.PeerName != target.PeerName, base.PeerName, target.PeerName},
		{"peer_type", base.PeerType != target.PeerType, base.PeerType, target.PeerType},
		{"user_id", !ptrStrEqual(base.UserID, target.UserID), strOrEmpty(base.UserID), strOrEmpty(target.UserID)},
		{"obfuscation_overrides", base.ObfuscationOverrides != target.ObfuscationOverrides,
			base.ObfuscationOverrides, target.ObfuscationOverrides},
		{"routing_policy", base.RoutingPolicy != target.RoutingPolicy, base.RoutingPolicy, target.RoutingPolicy},
		{"country_code", base.CountryCode != target.CountryCode, base.CountryCode, target.CountryCode},
		{"encryption_method", base.EncryptionMethod != target.EncryptionMethod,
			base.EncryptionMethod, target.EncryptionMethod},
		{"persistent_keepalive", base.PersistentKeepalive != target.PersistentKeepalive,
			strconv.Itoa(base.PersistentKeepalive), strconv.Itoa(target.PersistentKeepalive)},
		{"overlay_autostart", base.OverlayAutostart != target.OverlayAutostart,
			strconv.FormatBool(base.OverlayAutostart), strconv.FormatBool(target.OverlayAutostart)},
		{"dns_only", base.DNSOnly != target.DNSOnly,
			strconv.FormatBool(base.DNSOnly), strconv.FormatBool(target.DNSOnly)},
		{"expires_at", !ptrTimeEqual(base.ExpiresAt, target.ExpiresAt),
			fmtTime(base.ExpiresAt), fmtTime(target.ExpiresAt)},
	}
	for _, f := range settings {
		if f.changed {
			plan = append(plan, SyncFieldPlan{Field: f.field, Action: SyncVerbatim,
				OldValue: f.t, NewValue: f.b})
		}
	}

	return plan
}

// ptrStrEqual keeps SQL NULL apart from the empty string: an unassigned
// user_id must not read as equal to an assigned one, or clearing the
// owner on the base would never reach the twin.
func ptrStrEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func strOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// ptrTimeEqual treats NULL (never expires) as a value of its own:
// clearing an expiry on the base MUST clear it on the twin.
func ptrTimeEqual(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

func fmtTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// PeerSyncPlanNeedsRehome reports whether the plan touches the addressing
// transform. Only then must the apply path run the IP re-home machinery
// (prefix parse, used-IP collection, conflict detection); a settings-only
// drift (e.g. routing_policy) must not drag it along.
func PeerSyncPlanNeedsRehome(plan []SyncFieldPlan) bool {
	return planHasField(plan, "vip_ipv4", "vip_ipv6", "allowed_ips_routed")
}

// PeerSyncPlanNeedsRedeploy reports whether the plan touches a field that
// is rendered into the wg/awg conf or into the agent's policy routing.
// The DB-only settings (peer_name, peer_type, user_id, routing_policy,
// country_code, encryption_method, dns_only, expires_at,
// overlay_autostart) must NOT redeploy: the tunnel is keyed by
// public_key, so a pure rename costs zero agent traffic.
func PeerSyncPlanNeedsRedeploy(plan []SyncFieldPlan) bool {
	return planHasField(plan,
		"vip_ipv4", "vip_ipv6", "allowed_ips_routed",
		"peer_networks", "server_networks",
		"bypass_networks", "excluded_networks",
		"persistent_keepalive", "obfuscation_overrides")
}

func planHasField(plan []SyncFieldPlan, fields ...string) bool {
	for _, p := range plan {
		for _, f := range fields {
			if p.Field == f {
				return true
			}
		}
	}
	return false
}

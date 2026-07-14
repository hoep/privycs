package services

import (
	"testing"
	"time"
)

// convergedShape is a peer that differs from its twin ONLY by the subnet its VIP
// sits in -- i.e. a perfect twin. Every settings column is populated so a test
// can flip exactly one of them and assert the plan sees it.
func convergedShape(vip, vip6 string) PeerSyncShape {
	owner := "user-1"
	return PeerSyncShape{
		AllowedIPs:           []string{vip + "/32", vip6 + "/128", "10.10.10.0/24"},
		PeerNetworks:         "192.168.9.0/24",
		ServerNetworks:       "10.20.10.0/24",
		Bypass:               []string{"10.40.10.0/24"},
		Excluded:             []string{"10.30.10.0/24"},
		PeerName:             "Alice Android Shielded",
		PeerType:             "mobile",
		UserID:               &owner,
		ObfuscationOverrides: `{"Jc":4}`,
		RoutingPolicy:        "geo_nearest",
		CountryCode:          "DE",
		EncryptionMethod:     "aes-256-gcm",
		PersistentKeepalive:  25,
		OverlayAutostart:     true,
		DNSOnly:              false,
	}
}

const (
	tgtIfaceV4 = "10.101.114.254/24"
	tgtIfaceV6 = "fd55:43:45::ffff:ffff:ffff:ffff/64"
)

// TestBuildPeerSyncPlan_RoutingPolicyOnlyDrift is THE regression test for the
// production bug: on wgShield2 five clone peers carried an empty routing_policy
// while the source said 'geo_nearest', and nothing ever repaired it. The plan is
// the ONLY drift detector -- the apply path short-circuits to "already_twin" on
// an empty plan -- so a routing_policy difference that produces no plan row can
// never converge.
func TestBuildPeerSyncPlan_RoutingPolicyOnlyDrift(t *testing.T) {
	base := convergedShape("10.100.114.7", "fd45:43:45::7")
	target := convergedShape("10.101.114.7", "fd55:43:45::7")
	target.RoutingPolicy = "" // the live clone state

	plan := BuildPeerSyncPlan(base, target, tgtIfaceV4, tgtIfaceV6)

	f := findField(plan, "routing_policy")
	if f == nil {
		t.Fatalf("routing_policy drift produced no plan row -- the reconciler reports 'already_twin' and the clone never converges; plan=%+v", plan)
	}
	if f.Action != SyncVerbatim {
		t.Errorf("routing_policy action = %q, want verbatim (it is an absolute setting)", f.Action)
	}
	if f.NewValue != "geo_nearest" || f.OldValue != "" {
		t.Errorf("routing_policy plan = %q -> %q, want \"\" -> \"geo_nearest\"", f.OldValue, f.NewValue)
	}
	if len(plan) != 1 {
		t.Errorf("only routing_policy diverged, but the plan has %d rows: %+v", len(plan), plan)
	}

	// A settings-only drift must not drag the IP re-home machinery along, and
	// must not cost any agent traffic: routing_policy is not rendered into the
	// wg conf.
	if PeerSyncPlanNeedsRehome(plan) {
		t.Error("a routing_policy-only plan must not trigger the addressing re-home path")
	}
	if PeerSyncPlanNeedsRedeploy(plan) {
		t.Error("a routing_policy-only plan must not redeploy the interface")
	}
}

// TestBuildPeerSyncPlan_ConvergedWithSettingsIsNoOp: with every settings column
// populated identically on both sides, a pure subnet shift must still be a no-op.
// If this fails, the twin reconciler writes and redeploys on every 40s tick.
func TestBuildPeerSyncPlan_ConvergedWithSettingsIsNoOp(t *testing.T) {
	base := convergedShape("10.100.114.7", "fd45:43:45::7")
	target := convergedShape("10.101.114.7", "fd55:43:45::7")

	plan := BuildPeerSyncPlan(base, target, tgtIfaceV4, tgtIfaceV6)
	if len(plan) != 0 {
		t.Fatalf("converged twin must produce an empty plan, got %+v", plan)
	}
}

// TestBuildPeerSyncPlan_EachSettingIsDiffed walks every settings column the spec
// requires the plan to know about. A column that produces no row here is
// permanently lost on a twin -- that is the whole bug class.
func TestBuildPeerSyncPlan_EachSettingIsDiffed(t *testing.T) {
	other := "user-2"
	expiry := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		field  string
		mutate func(*PeerSyncShape)
	}{
		{"peer_name", func(s *PeerSyncShape) { s.PeerName = "renamed" }},
		{"peer_type", func(s *PeerSyncShape) { s.PeerType = "desktop" }},
		{"user_id", func(s *PeerSyncShape) { s.UserID = &other }},
		{"obfuscation_overrides", func(s *PeerSyncShape) { s.ObfuscationOverrides = `{"Jc":8}` }},
		{"routing_policy", func(s *PeerSyncShape) { s.RoutingPolicy = "manual" }},
		{"country_code", func(s *PeerSyncShape) { s.CountryCode = "US" }},
		{"encryption_method", func(s *PeerSyncShape) { s.EncryptionMethod = "chacha20-poly1305" }},
		{"persistent_keepalive", func(s *PeerSyncShape) { s.PersistentKeepalive = 15 }},
		{"overlay_autostart", func(s *PeerSyncShape) { s.OverlayAutostart = false }},
		{"dns_only", func(s *PeerSyncShape) { s.DNSOnly = true }},
		{"expires_at", func(s *PeerSyncShape) { s.ExpiresAt = &expiry }},
	}

	for _, tc := range cases {
		t.Run(tc.field, func(t *testing.T) {
			base := convergedShape("10.100.114.7", "fd45:43:45::7")
			target := convergedShape("10.101.114.7", "fd55:43:45::7")
			tc.mutate(&base)

			plan := BuildPeerSyncPlan(base, target, tgtIfaceV4, tgtIfaceV6)
			if findField(plan, tc.field) == nil {
				t.Fatalf("%s drift produced no plan row -- it can never converge on a twin; plan=%+v", tc.field, plan)
			}
			if len(plan) != 1 {
				t.Errorf("only %s diverged, but the plan has %d rows: %+v", tc.field, len(plan), plan)
			}
		})
	}
}

// TestBuildPeerSyncPlan_ClearingExpiryReachesTheTwin: expires_at is nullable and
// NULL means "permanent". Clearing an expiry on the source MUST clear it on the
// clone, so NULL vs a value has to read as a difference in BOTH directions.
func TestBuildPeerSyncPlan_ClearingExpiryReachesTheTwin(t *testing.T) {
	expiry := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)

	base := convergedShape("10.100.114.7", "fd45:43:45::7")   // ExpiresAt == nil
	target := convergedShape("10.101.114.7", "fd55:43:45::7") // still has an expiry
	target.ExpiresAt = &expiry

	plan := BuildPeerSyncPlan(base, target, tgtIfaceV4, tgtIfaceV6)
	f := findField(plan, "expires_at")
	if f == nil {
		t.Fatalf("clearing expires_at on the source produced no plan row -- the clone would expire anyway; plan=%+v", plan)
	}
	if f.NewValue != "" {
		t.Errorf("expires_at new value = %q, want the empty string (SQL NULL / permanent)", f.NewValue)
	}
}

// TestBuildPeerSyncPlan_UserIDNullIsNotEmptyString: an unassigned owner (SQL
// NULL) must not read as equal to an assigned one, or un-assigning a peer on the
// source would never reach the twin.
func TestBuildPeerSyncPlan_UserIDNullIsNotEmptyString(t *testing.T) {
	base := convergedShape("10.100.114.7", "fd45:43:45::7")
	base.UserID = nil // owner cleared on the source
	target := convergedShape("10.101.114.7", "fd55:43:45::7")

	plan := BuildPeerSyncPlan(base, target, tgtIfaceV4, tgtIfaceV6)
	f := findField(plan, "user_id")
	if f == nil {
		t.Fatalf("clearing user_id produced no plan row; plan=%+v", plan)
	}
	if f.NewValue != "" || f.OldValue != "user-1" {
		t.Errorf("user_id plan = %q -> %q, want \"user-1\" -> \"\"", f.OldValue, f.NewValue)
	}
}

// TestPeerSyncPlanNeedsRedeploy_ConfRenderedFieldsOnly pins the classifier that
// decides whether a sync costs agent traffic. Fields rendered into the wg/awg
// conf or the agent's policy routing MUST redeploy; the DB-only settings must
// NOT (the tunnel is keyed by public_key, so a rename is free).
func TestPeerSyncPlanNeedsRedeploy_ConfRenderedFieldsOnly(t *testing.T) {
	redeploy := []string{
		"vip_ipv4", "vip_ipv6", "allowed_ips_routed",
		"peer_networks", "server_networks", "bypass_networks", "excluded_networks",
		"persistent_keepalive", "obfuscation_overrides",
	}
	for _, f := range redeploy {
		plan := []SyncFieldPlan{{Field: f, Action: SyncVerbatim}}
		if !PeerSyncPlanNeedsRedeploy(plan) {
			t.Errorf("%s is rendered into the agent config -- it must redeploy", f)
		}
	}

	dbOnly := []string{
		"peer_name", "peer_type", "user_id", "routing_policy",
		"country_code", "encryption_method", "dns_only", "expires_at", "overlay_autostart",
	}
	for _, f := range dbOnly {
		plan := []SyncFieldPlan{{Field: f, Action: SyncVerbatim}}
		if PeerSyncPlanNeedsRedeploy(plan) {
			t.Errorf("%s is DB-only -- redeploying for it turns the reconcile loop into agent traffic", f)
		}
	}
	if PeerSyncPlanNeedsRedeploy(nil) {
		t.Error("an empty plan must never redeploy")
	}
}

// TestPeerSyncPlanNeedsRehome_AddressingFieldsOnly: only the three addressing
// fields may pull in the IP re-home machinery (prefix parse, used-IP collection,
// conflict detection).
func TestPeerSyncPlanNeedsRehome_AddressingFieldsOnly(t *testing.T) {
	for _, f := range []string{"vip_ipv4", "vip_ipv6", "allowed_ips_routed"} {
		if !PeerSyncPlanNeedsRehome([]SyncFieldPlan{{Field: f}}) {
			t.Errorf("%s must take the re-home path", f)
		}
	}
	for _, f := range []string{
		"peer_networks", "server_networks", "bypass_networks", "excluded_networks",
		"peer_name", "routing_policy", "dns_only", "persistent_keepalive",
	} {
		if PeerSyncPlanNeedsRehome([]SyncFieldPlan{{Field: f}}) {
			t.Errorf("%s must take the cheap settings path, not the addressing re-home", f)
		}
	}
	if PeerSyncPlanNeedsRehome(nil) {
		t.Error("an empty plan must never re-home")
	}
}

// TestBuildPeerSyncPlan_ObfuscationOverridesRedeploys: the AmneziaWG overrides
// alter the rendered Jc/Jmin/Jmax, so unlike the other metadata columns they DO
// need the clone re-deployed.
func TestBuildPeerSyncPlan_ObfuscationOverridesRedeploys(t *testing.T) {
	base := convergedShape("10.100.114.7", "fd45:43:45::7")
	target := convergedShape("10.101.114.7", "fd55:43:45::7")
	base.ObfuscationOverrides = `{"Jc":8,"Jmin":40}`

	plan := BuildPeerSyncPlan(base, target, tgtIfaceV4, tgtIfaceV6)
	if !PeerSyncPlanNeedsRedeploy(plan) {
		t.Error("an obfuscation_overrides change alters the rendered conf and must redeploy the clone")
	}
	if PeerSyncPlanNeedsRehome(plan) {
		t.Error("obfuscation_overrides must not drag the addressing re-home along")
	}
}

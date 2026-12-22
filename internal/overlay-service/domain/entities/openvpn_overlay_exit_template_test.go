package entities

import "testing"

func newTestTemplate(t *testing.T) *OpenVPNOverlayExitTemplate {
	t.Helper()
	tpl, err := NewOpenVPNOverlayExitTemplate(1, "NordVPN UDP")
	if err != nil {
		t.Fatalf("new template: %v", err)
	}
	return tpl
}

func TestExitTemplate_ConstructorRejectsBadInput(t *testing.T) {
	for _, c := range []struct {
		id   int
		name string
	}{{0, "x"}, {1, ""}, {1, "bad/name"}} {
		if _, err := NewOpenVPNOverlayExitTemplate(c.id, c.name); err == nil {
			t.Errorf("expected error for %d %q", c.id, c.name)
		}
	}
	if err := newTestTemplate(t).Validate(); err != nil {
		t.Fatalf("defaults must validate: %v", err)
	}
}

func TestExitTemplate_ValidateCatchesEachField(t *testing.T) {
	bad := []func(*OpenVPNOverlayExitTemplate){
		func(x *OpenVPNOverlayExitTemplate) { x.ProviderID = 0 },
		func(x *OpenVPNOverlayExitTemplate) { x.TemplateName = "" },
		func(x *OpenVPNOverlayExitTemplate) { x.TemplateName = "a/b" },
		func(x *OpenVPNOverlayExitTemplate) { x.DefaultPort = 0 },
		func(x *OpenVPNOverlayExitTemplate) { x.DefaultProtocol = "sctp" },
		func(x *OpenVPNOverlayExitTemplate) { x.DefaultWeight = 1001 },
		func(x *OpenVPNOverlayExitTemplate) { x.RoutingMode = "chaos" },
		func(x *OpenVPNOverlayExitTemplate) { x.FailoverThreshold = 0 },
		func(x *OpenVPNOverlayExitTemplate) { x.HealthCheckInterval = 1 },
		func(x *OpenVPNOverlayExitTemplate) { r := "atlantis"; x.PreferredRegion = &r },
		func(x *OpenVPNOverlayExitTemplate) { x.PreferredCountries = []string{"germany"} },
		func(x *OpenVPNOverlayExitTemplate) { x.ExcludedCountries = []string{"1"} },
		func(x *OpenVPNOverlayExitTemplate) { x.MaxAutostarted = -1 },
		func(x *OpenVPNOverlayExitTemplate) { x.MaxConnections = -1 },
	}
	for i, mutate := range bad {
		tpl := newTestTemplate(t)
		mutate(tpl)
		if err := tpl.Validate(); err == nil {
			t.Errorf("case %d: expected a validation error", i)
		}
	}
}

func TestExitTemplate_SettersValidate(t *testing.T) {
	tpl := newTestTemplate(t)
	tpl.SetDescription("desc")
	if tpl.Description == nil || *tpl.Description != "desc" {
		t.Fatal("description not set")
	}
	tpl.SetDescription("")
	if tpl.Description != nil {
		t.Fatal("empty description must clear")
	}
	if tpl.SetConnectionDefaults(0, "udp") == nil || tpl.SetConnectionDefaults(443, "icmp") == nil {
		t.Fatal("bad connection defaults accepted")
	}
	if err := tpl.SetConnectionDefaults(443, "tcp"); err != nil || tpl.DefaultPort != 443 {
		t.Fatalf("connection defaults: %v", err)
	}
	c, a := "AES-256-GCM", "SHA256"
	tpl.SetCipherAuth(&c, &a)
	if tpl.SetPreferredCountries([]string{"xx1"}) == nil || tpl.SetExcludedCountries([]string{"!"}) == nil {
		t.Fatal("bad country codes accepted")
	}
	if tpl.SetPreferredCountries([]string{"DE"}) != nil || tpl.SetExcludedCountries([]string{"RU"}) != nil {
		t.Fatal("good country codes refused")
	}
	if tpl.SetPreferredRegion("atlantis") == nil || tpl.SetPreferredRegion("europe") != nil {
		t.Fatal("region check")
	}
	if tpl.SetRoutingMode("chaos") == nil || tpl.SetRoutingMode("weighted") != nil {
		t.Fatal("routing mode check")
	}
	if tpl.SetWeight(-1) == nil || tpl.SetWeight(10) != nil {
		t.Fatal("weight check")
	}
	if tpl.SetFailoverConfig(true, 0) == nil || tpl.SetFailoverConfig(false, 5) != nil {
		t.Fatal("failover check")
	}
	if tpl.SetHealthCheckInterval(4) == nil || tpl.SetHealthCheckInterval(60) != nil {
		t.Fatal("health interval check")
	}
	tpl.SetNamespaceConfig("ns-", "10.201.0.0")
	tpl.SetNamespaceConfig("", "")
	tpl.SetAutostart(true)
	if tpl.SetMaxAutostarted(-1) == nil || tpl.SetMaxAutostarted(2) != nil {
		t.Fatal("max autostarted check")
	}
	if tpl.SetAutostartRegions([]string{"atlantis"}) == nil || tpl.SetAutostartRegions([]string{"europe"}) != nil {
		t.Fatal("autostart regions check")
	}
	if tpl.SetMaxConnections(-1) == nil || tpl.SetMaxConnections(5) != nil {
		t.Fatal("max connections check")
	}
	if err := tpl.Validate(); err != nil {
		t.Fatalf("template after setters: %v", err)
	}
}

func TestExitTemplate_CountryAndAutostartRules(t *testing.T) {
	tpl := newTestTemplate(t)
	if !tpl.IsCountryPreferred("FR") {
		t.Fatal("no preferences accept every country")
	}
	_ = tpl.SetPreferredCountries([]string{"DE"})
	_ = tpl.SetExcludedCountries([]string{"RU"})
	if !tpl.IsCountryPreferred("DE") || tpl.IsCountryPreferred("FR") {
		t.Fatal("preferred countries")
	}
	if !tpl.IsCountryExcluded("RU") || tpl.IsCountryExcluded("DE") {
		t.Fatal("excluded countries")
	}
	if tpl.ShouldAutostart("DE", "europe", 0) {
		t.Fatal("autostart off must not start")
	}
	tpl.SetAutostart(true)
	_ = tpl.SetMaxAutostarted(1)
	_ = tpl.SetAutostartRegions([]string{"europe"})
	if !tpl.ShouldAutostart("DE", "europe", 0) {
		t.Fatal("matching exit must autostart")
	}
	if tpl.ShouldAutostart("DE", "europe", 1) || tpl.ShouldAutostart("DE", "asia", 0) || tpl.ShouldAutostart("RU", "europe", 0) {
		t.Fatal("limit, region and exclusion must stop autostart")
	}
}

func TestExitTemplate_CloneDisplayAndApply(t *testing.T) {
	tpl := newTestTemplate(t)
	_ = tpl.SetPreferredCountries([]string{"DE"})
	clone := tpl.Clone()
	clone.PreferredCountries[0] = "FR"
	if tpl.PreferredCountries[0] != "DE" {
		t.Fatal("clone shares its slices")
	}
	if tpl.GetDisplayName() != "NordVPN UDP" {
		t.Fatal("display name")
	}
	for _, m := range []string{"round_robin", "lowest_latency", "geo_proximity", "weighted", "manual", "other"} {
		tpl.RoutingMode = m
		if tpl.GetRoutingModeDescription() == "" {
			t.Fatalf("no description for %s", m)
		}
	}
	c := "AES-256-GCM"
	tpl.Cipher = &c
	exit := &OpenVPNOverlayExit{}
	tpl.ApplyToExit(exit)
	if exit.Port != tpl.DefaultPort || exit.Protocol != tpl.DefaultProtocol || exit.Cipher == nil {
		t.Fatalf("template not applied: %+v", exit)
	}
}

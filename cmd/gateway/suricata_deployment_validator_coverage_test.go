package main

import (
	"strings"
	"testing"
)

// Tests for suricata_deployment_validator.go pure functions.
// Prefix: TestSuriDepVal_ / helper prefix: suriDepVal
//
// These functions are deterministic and do not perform any real network,
// exec, or DB I/O: fetchAgentCode is a placeholder that always returns an
// error, and validateSuricataConfig is a pure field validator.

func suriDepValBaseConfig() *SuricataConfig {
	return &SuricataConfig{
		Interface: "eth0",
		HomeNet:   "10.0.0.0/24",
	}
}

func TestSuriDepVal_ValidateConfig_Valid(t *testing.T) {
	t.Parallel()
	if err := validateSuricataConfig(suriDepValBaseConfig()); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
}

func TestSuriDepVal_ValidateConfig_MissingInterface(t *testing.T) {
	t.Parallel()
	cfg := suriDepValBaseConfig()
	cfg.Interface = ""
	err := validateSuricataConfig(cfg)
	if err == nil {
		t.Fatal("expected error for empty interface")
	}
	if !strings.Contains(err.Error(), "interface must be specified") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestSuriDepVal_ValidateConfig_MissingHomeNet(t *testing.T) {
	t.Parallel()
	cfg := suriDepValBaseConfig()
	cfg.HomeNet = ""
	err := validateSuricataConfig(cfg)
	if err == nil {
		t.Fatal("expected error for empty home_net")
	}
	if !strings.Contains(err.Error(), "home_net must be defined") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestSuriDepVal_ValidateConfig_InterfaceTooLong(t *testing.T) {
	t.Parallel()
	cfg := suriDepValBaseConfig()
	// 17 chars -> exceeds the 16-char maximum.
	cfg.Interface = "abcdefghijklmnopq"
	if len(cfg.Interface) <= 16 {
		t.Fatalf("test setup wrong: interface length %d", len(cfg.Interface))
	}
	err := validateSuricataConfig(cfg)
	if err == nil {
		t.Fatal("expected error for over-long interface name")
	}
	if !strings.Contains(err.Error(), "too long") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestSuriDepVal_ValidateConfig_InterfaceExactlyMaxLength(t *testing.T) {
	t.Parallel()
	cfg := suriDepValBaseConfig()
	// Exactly 16 chars -> still valid (boundary check: len > 16 is the failure).
	cfg.Interface = "abcdefghijklmnop"
	if len(cfg.Interface) != 16 {
		t.Fatalf("test setup wrong: interface length %d", len(cfg.Interface))
	}
	if err := validateSuricataConfig(cfg); err != nil {
		t.Fatalf("16-char interface should be valid, got: %v", err)
	}
}

func TestSuriDepVal_ValidateConfig_HomeNetTooShort(t *testing.T) {
	t.Parallel()
	cfg := suriDepValBaseConfig()
	// Below the 7-char minimum ("0.0.0.0").
	cfg.HomeNet = "1.2.3"
	if len(cfg.HomeNet) >= 7 {
		t.Fatalf("test setup wrong: home_net length %d", len(cfg.HomeNet))
	}
	err := validateSuricataConfig(cfg)
	if err == nil {
		t.Fatal("expected error for too-short home_net")
	}
	if !strings.Contains(err.Error(), "home_net format invalid") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestSuriDepVal_ValidateConfig_HomeNetExactlyMinLength(t *testing.T) {
	t.Parallel()
	cfg := suriDepValBaseConfig()
	// Exactly 7 chars -> valid (boundary: len < 7 is the failure).
	cfg.HomeNet = "0.0.0.0"
	if len(cfg.HomeNet) != 7 {
		t.Fatalf("test setup wrong: home_net length %d", len(cfg.HomeNet))
	}
	if err := validateSuricataConfig(cfg); err != nil {
		t.Fatalf("7-char home_net should be valid, got: %v", err)
	}
}

func TestSuriDepVal_FetchAgentCode_AlwaysErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	code, err := g.fetchAgentCode("agent-x", "suricata_handler.go")
	if err == nil {
		t.Fatal("expected fetchAgentCode placeholder to return an error")
	}
	if code != "" {
		t.Fatalf("expected empty code, got %q", code)
	}
	if !strings.Contains(err.Error(), "not yet implemented") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestSuriDepVal_ValidateDeployment_BlockedOnFetchFailure(t *testing.T) {
	t.Parallel()
	// fetchAgentCode always fails, so ValidateSuricataDeployment must surface
	// the fetch error and never reach the config validation step.
	g := &Gateway{}
	err := g.ValidateSuricataDeployment("agent-y", suriDepValBaseConfig())
	if err == nil {
		t.Fatal("expected deployment to be blocked by fetch failure")
	}
	if !strings.Contains(err.Error(), "failed to fetch agent code") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestSuriDepVal_ValidateDeployment_BlockedEvenWithInvalidConfig(t *testing.T) {
	t.Parallel()
	// The fetch step fails first, regardless of config validity.
	g := &Gateway{}
	bad := &SuricataConfig{} // empty interface + home_net
	err := g.ValidateSuricataDeployment("agent-z", bad)
	if err == nil {
		t.Fatal("expected deployment to be blocked")
	}
	if !strings.Contains(err.Error(), "failed to fetch agent code") {
		t.Fatalf("expected fetch failure to take precedence, got: %v", err)
	}
}

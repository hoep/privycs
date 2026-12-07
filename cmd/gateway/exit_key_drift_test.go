package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Fixed test vectors (private key = bytes 0..31, a well-known non-secret).
const (
	kdTestPriv = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="
	kdTestPub  = "j0DFrbaPJWJK5bIU6nZ6bslNgp09e14a0bpvPiE4KF8="
	kdOtherPub = "E75P6uryBMf9M1j8nAByGIHRdCeBKCJ+xnTzf3/pe20="
)

func TestEvaluateExitKeyDrift(t *testing.T) {
	cases := []struct {
		name               string
		expected, live, cf string
		want               exitKeyDriftResult
	}{
		{"all equal", kdTestPub, kdTestPub, kdTestPub, exitKeyDriftResult{}},
		{"nothing reported", kdTestPub, "", "", exitKeyDriftResult{}},
		{"no expected key", "", kdOtherPub, kdOtherPub, exitKeyDriftResult{}},
		{"live differs", kdTestPub, kdOtherPub, kdTestPub, exitKeyDriftResult{LiveDiffers: true}},
		{"config differs", kdTestPub, kdTestPub, kdOtherPub, exitKeyDriftResult{ConfigDiffers: true}},
		{"both differ", kdTestPub, kdOtherPub, kdOtherPub, exitKeyDriftResult{LiveDiffers: true, ConfigDiffers: true}},
		{"only config reported, differs", kdTestPub, "", kdOtherPub, exitKeyDriftResult{ConfigDiffers: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := evaluateExitKeyDrift(c.expected, c.live, c.cf)
			if got != c.want {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
			if got.Drifted() != (c.want.LiveDiffers || c.want.ConfigDiffers) {
				t.Errorf("Drifted() = %v", got.Drifted())
			}
		})
	}
}

func TestExitKeyDriftResultString(t *testing.T) {
	if s := (exitKeyDriftResult{LiveDiffers: true, ConfigDiffers: true}).String(); s != "running interface, config file" {
		t.Errorf("got %q", s)
	}
	if s := (exitKeyDriftResult{ConfigDiffers: true}).String(); s != "config file" {
		t.Errorf("got %q", s)
	}
	if s := (exitKeyDriftResult{}).String(); s != "" {
		t.Errorf("got %q", s)
	}
}

func TestKeyPrefix(t *testing.T) {
	if got := keyPrefix(kdTestPub); got != "j0DFrbaP..." {
		t.Errorf("got %q", got)
	}
	if got := keyPrefix("short"); got != "short" {
		t.Errorf("got %q", got)
	}
}

func TestExpectedPublicKey_CachesPerEncryptedValue(t *testing.T) {
	c := newExitKeyDriftChecker(time.Hour)
	calls := 0
	decrypt := func(string) (string, error) { calls++; return kdTestPriv, nil }

	for i := 0; i < 3; i++ {
		got, err := c.expectedPublicKey("a|EX", "enc-1", decrypt)
		if err != nil || got != kdTestPub {
			t.Fatalf("got (%q, %v), want (%q, nil)", got, err, kdTestPub)
		}
	}
	if calls != 1 {
		t.Errorf("decrypt called %d times for an unchanged value, want 1", calls)
	}
	if _, err := c.expectedPublicKey("a|EX", "enc-2", decrypt); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Errorf("decrypt called %d times after the value changed, want 2", calls)
	}
}

func TestExpectedPublicKey_Errors(t *testing.T) {
	c := newExitKeyDriftChecker(time.Hour)
	if _, err := c.expectedPublicKey("a|EX", "enc", func(string) (string, error) { return "", errors.New("boom") }); err == nil {
		t.Error("decrypt error: expected error")
	}
	if _, err := c.expectedPublicKey("a|EX", "enc", func(string) (string, error) { return "AAAA", nil }); err == nil {
		t.Error("invalid key: expected error")
	}
	if len(c.expected) != 0 {
		t.Error("failed derivations must not be cached")
	}
}

func TestTryStartRepair_InFlightAndCooldown(t *testing.T) {
	c := newExitKeyDriftChecker(time.Hour)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return now }

	if !c.tryStartRepair("a|EX") {
		t.Fatal("first repair refused")
	}
	if c.tryStartRepair("a|EX") {
		t.Error("second repair allowed while the first is in flight")
	}
	c.finishRepair("a|EX")
	if c.tryStartRepair("a|EX") {
		t.Error("repair allowed within the cooldown")
	}
	if !c.tryStartRepair("a|OTHER") {
		t.Error("cooldown must be per exit")
	}
	now = now.Add(time.Hour)
	if !c.tryStartRepair("a|EX") {
		t.Error("repair refused after the cooldown elapsed")
	}
}

func TestCheckExitKeyDrift_SkipsWithoutReportedKeys(t *testing.T) {
	// No keys reported (older agent): must return before touching the
	// (nil) database manager.
	g := &Gateway{}
	g.checkExitKeyDrift(context.Background(), "agent-1", "EX", "", "")
}

func TestCheckExitKeyDrift_SkipsWithoutDatabase(t *testing.T) {
	g := &Gateway{}
	g.checkExitKeyDrift(context.Background(), "agent-1", "EX", kdTestPub, kdTestPub)
}

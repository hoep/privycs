package main

import (
	"sync"
	"testing"
)

// Pure unit tests for the digital-twin autosync logic. No DB, no HTTP,
// no agents, nothing that touches real interfaces — only deterministic
// in-memory behaviour.

func TestMatchTwinEntity(t *testing.T) {
	clones := []twinEntity{
		{id: 1, name: "alpha", pub: "PUBA"},
		{id: 2, name: "", pub: "PUBB"},
		{id: 3, name: "gamma", pub: ""},
	}

	t.Run("name match wins over pubkey", func(t *testing.T) {
		// src.name matches clone 3 by name; pub would match clone 1.
		got := matchTwinEntity(twinEntity{name: "gamma", pub: "PUBA"}, clones)
		if got == nil || got.id != 3 {
			t.Fatalf("expected clone id 3 (name match), got %+v", got)
		}
	})

	t.Run("falls back to pubkey when name empty", func(t *testing.T) {
		got := matchTwinEntity(twinEntity{name: "", pub: "PUBB"}, clones)
		if got == nil || got.id != 2 {
			t.Fatalf("expected clone id 2 (pub match), got %+v", got)
		}
	})

	t.Run("no match returns nil", func(t *testing.T) {
		if got := matchTwinEntity(twinEntity{name: "zzz", pub: "NOPE"}, clones); got != nil {
			t.Fatalf("expected nil, got %+v", got)
		}
	})

	t.Run("empty name and empty pub never matches", func(t *testing.T) {
		// An all-empty src must not accidentally match clone 2 (empty name).
		if got := matchTwinEntity(twinEntity{}, clones); got != nil {
			t.Fatalf("expected nil for empty src, got %+v", got)
		}
	})
}

func TestTwinAutosyncSettingsClamped(t *testing.T) {
	t.Run("below-minimum values are clamped to the DB CHECK minimums", func(t *testing.T) {
		got := TwinAutosyncSettings{
			BackstopIntervalMin: 1,
			EventDebounceS:      0,
			MaxPerTick:          0,
			DeleteConfirmPasses: 0,
		}.clamped()
		if got.BackstopIntervalMin != 5 || got.EventDebounceS != 2 ||
			got.MaxPerTick != 1 || got.DeleteConfirmPasses != 1 {
			t.Fatalf("clamp wrong: %+v", got)
		}
	})

	t.Run("valid values pass through unchanged", func(t *testing.T) {
		in := TwinAutosyncSettings{
			AutosyncEnabled:     true,
			BackstopEnabled:     true,
			BackstopIntervalMin: 30,
			EventDebounceS:      15,
			MaxPerTick:          50,
			DeleteConfirmPasses: 3,
		}
		if got := in.clamped(); got != in {
			t.Fatalf("expected unchanged %+v, got %+v", in, got)
		}
	})
}

func TestDefaultTwinAutosyncSettingsMatchesMigrationSeed(t *testing.T) {
	// Must equal the migration 137 seeded row (1|t|t|15|10|25|2).
	d := defaultTwinAutosyncSettings()
	want := TwinAutosyncSettings{
		AutosyncEnabled:     true,
		BackstopEnabled:     true,
		BackstopIntervalMin: 15,
		EventDebounceS:      10,
		MaxPerTick:          25,
		DeleteConfirmPasses: 2,
	}
	if d != want {
		t.Fatalf("defaults drifted from migration seed: got %+v want %+v", d, want)
	}
	if d != d.clamped() {
		t.Fatalf("defaults must already satisfy clamp invariants: %+v", d)
	}
}

func TestEnvForcedOff(t *testing.T) {
	off := []string{"false", "0", "no", "off", "FALSE", "  Off  ", "No"}
	for _, v := range off {
		t.Setenv("PRIVYCS_TWIN_TEST_FLAG", v)
		if !envForcedOff("PRIVYCS_TWIN_TEST_FLAG") {
			t.Fatalf("value %q should be treated as forced-off", v)
		}
	}
	on := []string{"true", "1", "yes", "on", "", "garbage"}
	for _, v := range on {
		t.Setenv("PRIVYCS_TWIN_TEST_FLAG", v)
		if envForcedOff("PRIVYCS_TWIN_TEST_FLAG") {
			t.Fatalf("value %q must NOT be treated as forced-off", v)
		}
	}
}

func TestApplyTwinEnvOverridesCanOnlyDisable(t *testing.T) {
	base := TwinAutosyncSettings{AutosyncEnabled: true, BackstopEnabled: true}

	t.Run("no env leaves settings untouched", func(t *testing.T) {
		got := applyTwinEnvOverrides(base)
		if !got.AutosyncEnabled || !got.BackstopEnabled {
			t.Fatalf("env-less call must not change state: %+v", got)
		}
	})

	t.Run("autosync env off disables only autosync", func(t *testing.T) {
		t.Setenv("PRIVYCS_TWIN_AUTOSYNC_ENABLED", "false")
		got := applyTwinEnvOverrides(base)
		if got.AutosyncEnabled {
			t.Fatal("autosync should be forced off")
		}
		if !got.BackstopEnabled {
			t.Fatal("backstop must stay on (different env var)")
		}
	})

	t.Run("backstop env off disables only backstop", func(t *testing.T) {
		t.Setenv("PRIVYCS_TWIN_BACKSTOP_ENABLED", "0")
		got := applyTwinEnvOverrides(base)
		if got.BackstopEnabled {
			t.Fatal("backstop should be forced off")
		}
		if !got.AutosyncEnabled {
			t.Fatal("autosync must stay on (different env var)")
		}
	})

	t.Run("env cannot enable a disabled subsystem", func(t *testing.T) {
		t.Setenv("PRIVYCS_TWIN_AUTOSYNC_ENABLED", "true")
		got := applyTwinEnvOverrides(TwinAutosyncSettings{AutosyncEnabled: false})
		if got.AutosyncEnabled {
			t.Fatal("env override must never turn a subsystem ON")
		}
	})
}

func TestTwinConfirmKey(t *testing.T) {
	if got := twinConfirmKey(7, "wireguard", 42); got != "7|wireguard|42" {
		t.Fatalf("unexpected key %q", got)
	}
	// Distinct twins / protocols / entities must not collide.
	a := twinConfirmKey(1, "openvpn", 2)
	b := twinConfirmKey(1, "ipsec", 2)
	c := twinConfirmKey(2, "openvpn", 2)
	if a == b || a == c || b == c {
		t.Fatalf("confirm keys collided: %q %q %q", a, b, c)
	}
}

func TestTwinReconcileGate(t *testing.T) {
	g := &twinReconcileGate{busy: map[int]bool{}}

	t.Run("acquire then double-acquire blocked until released", func(t *testing.T) {
		if !g.tryAcquire(10) {
			t.Fatal("first acquire must succeed")
		}
		if g.tryAcquire(10) {
			t.Fatal("second acquire of a busy twin must fail")
		}
		// A different twin id is independent.
		if !g.tryAcquire(11) {
			t.Fatal("acquire of a different twin must succeed")
		}
		g.release(10)
		if !g.tryAcquire(10) {
			t.Fatal("acquire after release must succeed")
		}
		g.release(10)
		g.release(11)
	})

	t.Run("concurrent acquire grants exactly one holder", func(t *testing.T) {
		const goroutines = 64
		var wins int32
		var mu sync.Mutex
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if g.tryAcquire(99) {
					mu.Lock()
					wins++
					mu.Unlock()
				}
			}()
		}
		close(start)
		wg.Wait()
		if wins != 1 {
			t.Fatalf("exactly one goroutine must win the gate, got %d", wins)
		}
		g.release(99)
	})
}

func TestTwinCloneRefNormalizedProtocol(t *testing.T) {
	if (twinCloneRefRequest{}).normalizedProtocol() != "wireguard" {
		t.Fatal("empty protocol must default to wireguard")
	}
	if (twinCloneRefRequest{Protocol: "ipsec"}).normalizedProtocol() != "ipsec" {
		t.Fatal("explicit protocol must be preserved")
	}
}

package main

import (
	"testing"
	"time"
)

// Saving settings must never block, however often it happens, and leaves at
// most one pending wake-up.
func TestNotifyTwinBackstopReload_NonBlocking(t *testing.T) {
	for len(twinBackstopReload) > 0 {
		<-twinBackstopReload
	}
	done := make(chan struct{})
	go func() {
		for i := 0; i < 5; i++ {
			notifyTwinBackstopReload()
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("notifyTwinBackstopReload blocked")
	}
	if n := len(twinBackstopReload); n != 1 {
		t.Fatalf("pending wake-ups = %d, want 1", n)
	}
	<-twinBackstopReload
}

func TestTwinEnvForcedOff(t *testing.T) {
	t.Setenv("PRIVYCS_TWIN_AUTOSYNC_ENABLED", "false")
	t.Setenv("PRIVYCS_TWIN_BACKSTOP_ENABLED", "")
	got := twinEnvForcedOff()
	if len(got) != 1 || got[0] != "autosync" {
		t.Fatalf("got %v", got)
	}
}

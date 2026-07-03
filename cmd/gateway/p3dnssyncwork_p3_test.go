package main

import (
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

func TestP3DnsSyncWork_NewDNSSyncWorker(t *testing.T) {
	gw := &Gateway{}
	w := NewDNSSyncWorker(gw)

	if w == nil {
		t.Fatal("expected non-nil worker")
	}
	if w.gateway != gw {
		t.Error("expected worker to reference the given gateway")
	}
	if w.interval != dnsSyncWorkerTickInterval {
		t.Errorf("expected interval %v, got %v", dnsSyncWorkerTickInterval, w.interval)
	}
	if w.stopChan == nil {
		t.Error("expected stopChan to be initialized")
	}
}

func TestP3DnsSyncWork_Stop_ClosesChannel(t *testing.T) {
	gw := &Gateway{}
	w := NewDNSSyncWorker(gw)

	w.Stop()

	select {
	case _, ok := <-w.stopChan:
		if ok {
			t.Error("expected stopChan to be closed (received value instead)")
		}
	default:
		t.Error("expected stopChan to be immediately readable after Stop()")
	}
}

func TestP3DnsSyncWork_DnsSyncSourceDue_NeverSynced(t *testing.T) {
	src := repository.DNSSyncSource{
		ID:                  1,
		SyncIntervalSeconds: 900,
		LastSyncAt:          nil,
	}

	if !dnsSyncSourceDue(src, time.Now()) {
		t.Error("expected a never-synced source to always be due")
	}
}

func TestP3DnsSyncWork_DnsSyncSourceDue_NotYetDue(t *testing.T) {
	last := time.Now().Add(-10 * time.Second)
	src := repository.DNSSyncSource{
		ID:                  2,
		SyncIntervalSeconds: 900,
		LastSyncAt:          &last,
	}

	if dnsSyncSourceDue(src, time.Now()) {
		t.Error("expected a recently-synced source with a long interval to not be due")
	}
}

func TestP3DnsSyncWork_DnsSyncSourceDue_Overdue(t *testing.T) {
	last := time.Now().Add(-1 * time.Hour)
	src := repository.DNSSyncSource{
		ID:                  3,
		SyncIntervalSeconds: 60,
		LastSyncAt:          &last,
	}

	if !dnsSyncSourceDue(src, time.Now()) {
		t.Error("expected a source overdue for its interval to be due")
	}
}

func TestP3DnsSyncWork_DnsSyncSourceDue_ZeroIntervalDefaultsTo900s(t *testing.T) {
	last := time.Now().Add(-500 * time.Second)
	src := repository.DNSSyncSource{
		ID:                  4,
		SyncIntervalSeconds: 0,
		LastSyncAt:          &last,
	}

	// 500s elapsed < default 900s fallback interval -> not yet due.
	if dnsSyncSourceDue(src, time.Now()) {
		t.Error("expected zero-interval source to fall back to the 900s default and not be due yet")
	}
}

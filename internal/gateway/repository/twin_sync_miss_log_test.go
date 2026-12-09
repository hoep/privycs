package repository

import "testing"

func TestLogTwinSyncMissOncePerKeyUntilResolved(t *testing.T) {
	key := "test|1|2|provider"
	t.Cleanup(func() { twinSyncMisses.Delete(key) })
	seen := func() bool { _, ok := twinSyncMisses.Load(key); return ok }

	logTwinSyncMiss(key, true, "miss %d", 1)
	if !seen() {
		t.Fatal("first miss not recorded")
	}
	logTwinSyncMiss(key, true, "miss %d", 2) // repeat: no second log, still recorded
	if !seen() {
		t.Fatal("repeat miss dropped the record")
	}
	logTwinSyncMiss(key, false, "")
	if seen() {
		t.Fatal("resolved miss still recorded")
	}
}

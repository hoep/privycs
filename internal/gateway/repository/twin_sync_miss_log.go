package repository

import (
	"sync"

	"github.com/hoep/privycs/pkg/logger"
)

// twinSyncMisses holds the twin-sync binding misses already logged. A miss
// (the clone's agent has no counterpart exit) is usually permanent -- provider
// exits are not twinnable -- and the sync runs every minute, so the same
// warnings repeated ~1,900 times a day and buried every other warning.
var twinSyncMisses sync.Map

// logTwinSyncMiss logs a binding miss once per key while it persists. A key
// that resolves is forgotten, so a later miss is logged again.
func logTwinSyncMiss(key string, miss bool, format string, args ...any) {
	if !miss {
		twinSyncMisses.Delete(key)
		return
	}
	if _, seen := twinSyncMisses.LoadOrStore(key, true); !seen {
		logger.Warning(format+" (logged once while it persists)", args...)
	}
}

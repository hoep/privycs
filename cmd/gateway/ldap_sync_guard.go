package main

import (
	"context"
	"errors"
	"sync/atomic"
	"time"
)

// ldapSyncActive is true while a sync runs in this gateway process. It is the
// only lock: a sync cannot outlive the process, so the sync_running column is
// display state, and a value left behind by an aborted sync must never block
// the next manual or scheduled run.
var ldapSyncActive atomic.Bool

// errLDAPSyncRunning is returned when a sync is started while one runs.
var errLDAPSyncRunning = errors.New("LDAP sync is already running")

// ldapManualSyncTimeout bounds a sync started from the console.
const ldapManualSyncTimeout = 15 * time.Minute

// ldapManualSyncContext detaches a sync from the HTTP request that started it:
// the request context is cancelled as soon as the handler answers.
func ldapManualSyncContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(parent), ldapManualSyncTimeout)
}

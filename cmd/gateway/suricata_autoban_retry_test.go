package main

import (
	"testing"
	"time"
)

// A ban that fails because CrowdSec happens to be reloading is not a rejection:
// the agent reloads CrowdSec whenever whitelist or settings are pushed, and
// CrowdSec closes its database while it does. Before the retry existed, such a
// ban was marked FAILED and only reattempted when the same source produced
// another alert -- for a scanner that hit once, potentially weeks later, with
// the address unblocked throughout.

func TestIsTransientBanError_RetriesReloadWindowFailures(t *testing.T) {
	// The exact error observed in production, agent wrapper and all.
	realWorld := `agent command failed: cscli command failed: exit status 1 - ` +
		`Error: cscli decisions add: API error: machine "8cb924cd": creating alert ` +
		`transaction: ent: starting a transaction: sql: database is closed: unable to insert bulk`
	if !isTransientBanError(realWorld) {
		t.Error("the production database-is-closed failure must be retried, not marked failed")
	}

	for _, msg := range []string{
		"sql: database is closed",
		"database is locked",
		"dial tcp 127.0.0.1:8080: connect: connection refused",
		"read tcp: connection reset by peer",
		"context deadline exceeded",
		"dial tcp: i/o timeout",
		"unexpected EOF",
		"ent: starting a transaction",
		"dial tcp: lookup lapi.internal: no such host",
		"temporary failure in name resolution",
	} {
		if !isTransientBanError(msg) {
			t.Errorf("%q should be treated as transient", msg)
		}
	}
}

func TestIsTransientBanError_RealRejectionsFailFast(t *testing.T) {
	// These mean the ban will never work until a human intervenes. Retrying them
	// only delays the operator seeing the problem.
	for _, msg := range []string{
		"cscli: command not found",
		"crowdsec is not installed on this agent",
		"agent not connected",
		"invalid duration format",
		"permission denied",
		"unknown command crowdsec_block_ip",
		"",
	} {
		if isTransientBanError(msg) {
			t.Errorf("%q must fail immediately so the misconfiguration is visible", msg)
		}
	}
}

func TestIsTransientBanError_IsCaseInsensitive(t *testing.T) {
	if !isTransientBanError("SQL: DATABASE IS CLOSED") {
		t.Error("classification must not depend on the casing the agent happens to report")
	}
}

func TestBanEnforcementRetryDelays_AreBoundedAndIncreasing(t *testing.T) {
	if len(banEnforcementRetryDelays) == 0 {
		t.Fatal("no retries configured -- a reload-window failure would be lost again")
	}
	var total time.Duration
	prev := time.Duration(0)
	for i, d := range banEnforcementRetryDelays {
		if d <= prev {
			t.Errorf("delay %d (%s) does not back off from the previous one (%s)", i, d, prev)
		}
		prev = d
		total += d
	}
	// The enforcement claim for this agent+IP is held for the whole sequence, so
	// it must stay short enough that a genuinely dead agent does not block
	// retries of the same address for minutes on end.
	if total > 2*time.Minute {
		t.Errorf("total retry window %s is too long to hold the enforcement claim", total)
	}
}

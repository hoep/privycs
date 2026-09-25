package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The cleanup worker names its functions as string literals and the database
// defines them in migrations. Nothing connected the two, and the gap was expensive:
// six rollup tiers had no cleanup function at all, four functions existed and were
// never called, and four more failed on every run because they referenced columns
// that do not exist. The database was 91 GB with the disk at 81 percent before this
// was traced.
//
// These tests compare the worker's list against the migrations. That is not as
// strong as running against a live database, but it catches the two mistakes that
// were actually made: naming a function the schema does not define, and defining
// one the worker never calls.

var (
	// Also matches auto_resolve_old_alerts: the worker's list is not limited to
	// names beginning with cleanup_, and a pattern that assumes otherwise silently
	// drops entries -- the mistake that made twenty functions look uncalled when the
	// first version of this audit used [a-z_]+ and missed every _1min name.
	workerFnPattern    = regexp.MustCompile(`"((?:cleanup|auto_resolve)_[a-z0-9_]+)"`)
	migrationFnPattern = regexp.MustCompile(`(?i)CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+(?:public\.)?((?:cleanup|auto_resolve)_[a-z0-9_]+)\s*\(`)
	migrationDropOnly  = regexp.MustCompile(`(?i)DROP\s+FUNCTION[^;]*?((?:cleanup|auto_resolve)_[a-z0-9_]+)`)
)

// workerCleanupFunctions returns the names the worker calls.
//
// The pattern includes digits deliberately. A first attempt at this audit used
// [a-z_]+ and silently missed every _1min and _5min name, which made 20 functions
// look uncalled when they were not -- a reminder that a regexp over identifiers has
// to admit the characters those identifiers use.
func workerCleanupFunctions(t *testing.T) map[string]bool {
	t.Helper()
	src, err := os.ReadFile("cleanup_worker.go")
	if err != nil {
		t.Fatalf("read cleanup_worker.go: %v", err)
	}

	// Only the cleanupFunctions slice counts as "called". Scanning the whole file
	// would also pick up the tableFunctions map, and then removing a name from the
	// call list would still look called -- a first version of this test passed a
	// mutation that did exactly that.
	text := string(src)
	start := strings.Index(text, "cleanupFunctions := []string{")
	if start < 0 {
		t.Fatal("cleanupFunctions slice not found -- has the list moved?")
	}
	end := strings.Index(text[start:], "\n\t}")
	if end < 0 {
		t.Fatal("cleanupFunctions slice has no end")
	}

	out := map[string]bool{}
	for _, m := range workerFnPattern.FindAllStringSubmatch(text[start:start+end], -1) {
		out[m[1]] = true
	}
	if len(out) == 0 {
		t.Fatal("no cleanup function names found in the call list")
	}
	return out
}

// migrationCleanupFunctions returns the names the up-migrations define, minus any
// that a later migration drops.
func migrationCleanupFunctions(t *testing.T) map[string]bool {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", "migrations", "*.up.sql"))
	if err != nil || len(paths) == 0 {
		t.Skipf("migrations not readable from here: %v", err)
	}
	sort.Strings(paths)

	defined := map[string]bool{}
	for _, path := range paths {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		text := string(body)
		for _, m := range migrationFnPattern.FindAllStringSubmatch(text, -1) {
			defined[m[1]] = true
		}
		// A migration that drops a function without recreating it removes it.
		for _, m := range migrationDropOnly.FindAllStringSubmatch(text, -1) {
			if !regexp.MustCompile(`(?i)CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+(?:public\.)?` +
				regexp.QuoteMeta(m[1])).MatchString(text) {
				delete(defined, m[1])
			}
		}
	}
	return defined
}

// TestWorkerCallsOnlyFunctionsThatExist catches a name the schema does not define.
// Such a call logs an error every cycle and deletes nothing -- which is how four
// site_gateway_latency functions went unnoticed.
func TestWorkerCallsOnlyFunctionsThatExist(t *testing.T) {
	called := workerCleanupFunctions(t)
	defined := migrationCleanupFunctions(t)

	var missing []string
	for name := range called {
		if !defined[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("the worker calls %d function(s) no migration defines: %s\n"+
			"Each one logs an error on every cleanup cycle and removes nothing.",
			len(missing), strings.Join(missing, ", "))
	}
}

// TestEveryCleanupFunctionIsCalled catches a function defined and then forgotten.
//
// Its tables then age out only by chance. Four were in that state when this test
// was written, and six rollup tiers had no function at all -- together about
// 2.2 GB of rows past their retention.
func TestEveryCleanupFunctionIsCalled(t *testing.T) {
	called := workerCleanupFunctions(t)
	defined := migrationCleanupFunctions(t)

	var uncalled []string
	for name := range defined {
		if !called[name] {
			uncalled = append(uncalled, name)
		}
	}
	sort.Strings(uncalled)
	if len(uncalled) > 0 {
		t.Errorf("%d cleanup function(s) exist but are never called: %s\n"+
			"Add them to cleanupFunctions in cleanup_worker.go, or drop them in a "+
			"migration if they are obsolete.", len(uncalled), strings.Join(uncalled, ", "))
	}
}

// TestTableReturningFunctionsAreRegistered guards the second list the worker keeps.
// A function returning TABLE(rows_deleted, time_taken) that is absent from
// tableFunctions is scanned as a plain integer and fails at runtime.
func TestTableReturningFunctionsAreRegistered(t *testing.T) {
	src, err := os.ReadFile("cleanup_worker.go")
	if err != nil {
		t.Fatalf("read cleanup_worker.go: %v", err)
	}
	text := string(src)

	start := strings.Index(text, "tableFunctions := map[string]bool{")
	if start < 0 {
		t.Fatal("tableFunctions map not found")
	}
	end := strings.Index(text[start:], "\n\t}")
	if end < 0 {
		t.Fatal("tableFunctions map has no end")
	}
	mapBody := text[start : start+end]

	// Every function added by migration 20260925060000 follows the sibling pattern
	// and returns a table; the four picked up alongside them return an integer.
	for _, name := range []string{
		"cleanup_security_metrics_common_1min",
		"cleanup_security_metrics_common_5min",
		"cleanup_security_metrics_source_specific_1min",
		"cleanup_security_metrics_source_specific_5min",
		"cleanup_server_metrics_1min",
		"cleanup_server_metrics_5min",
	} {
		if !strings.Contains(mapBody, `"`+name+`"`) {
			t.Errorf("%s returns TABLE(rows_deleted, time_taken) but is not in "+
				"tableFunctions; it would be scanned as an integer and fail", name)
		}
	}
	for _, name := range []string{
		"cleanup_notification_event_history",
		"cleanup_old_dns_audit",
		"cleanup_old_dns_metrics",
		"cleanup_resolved_dlq_entries",
	} {
		if strings.Contains(mapBody, `"`+name+`"`) {
			t.Errorf("%s returns a plain integer and must NOT be in tableFunctions", name)
		}
	}
	if !strings.Contains(mapBody, `"cleanup_expired_partitions"`) {
		t.Error("cleanup_expired_partitions returns TABLE(rows_deleted, time_taken) " +
			"but is not in tableFunctions")
	}
}

// TestExpiredPartitionsRunsBeforeEmptyPartitions pins the order of the two
// partition functions.
//
// cleanup_expired_partitions drops whole partitions that lie entirely past
// retention, which costs nothing and returns the space to the filesystem; on
// agent_logs a full month came off in zero seconds and gave back 9.5 GB.
// cleanup_empty_partitions only drops partitions that are ALREADY empty, which is
// the state a month of row-by-row deletion eventually produces. Running the
// expired one first leaves the other less to do. The reverse order is not wrong,
// but it means paying for deletions that a drop would have made unnecessary.
func TestExpiredPartitionsRunsBeforeEmptyPartitions(t *testing.T) {
	src, err := os.ReadFile("cleanup_worker.go")
	if err != nil {
		t.Fatalf("read cleanup_worker.go: %v", err)
	}
	text := string(src)

	start := strings.Index(text, "cleanupFunctions := []string{")
	if start < 0 {
		t.Fatal("cleanupFunctions slice not found")
	}
	end := strings.Index(text[start:], "\n\t}")
	if end < 0 {
		t.Fatal("cleanupFunctions slice has no end")
	}
	list := text[start : start+end]

	expired := strings.Index(list, `"cleanup_expired_partitions"`)
	empty := strings.Index(list, `"cleanup_empty_partitions"`)
	if expired < 0 {
		t.Fatal("cleanup_expired_partitions is not called")
	}
	if empty < 0 {
		t.Fatal("cleanup_empty_partitions is not called")
	}
	if expired > empty {
		t.Error("cleanup_empty_partitions runs before cleanup_expired_partitions; " +
			"the cheap whole-partition drop should come first")
	}
}

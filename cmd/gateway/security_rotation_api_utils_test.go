package main

// Tests for security_rotation_api_utils.go (logPasswordRotationFailure) + the
// one remaining func in network_access_repository_helpers.go
// (stringArrayToIntArray). isValidPostgreSQLIdentifier and its tests moved to
// internal/gateway/services (pg_identifier_service.go).
//
// stringArrayToIntArray is used by ListUserNetworkAccess and similar
// helpers to parse pq.StringArray columns containing integer lists.
// The Sscanf path silently drops un-parseable strings (G104 from the
// 786-cache; safe because we explicitly want best-effort parsing of
// historical column data with mixed types).

import (
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/lib/pq"
)

// isValidPostgreSQLIdentifier tests moved to
// internal/gateway/services/pg_identifier_service_test.go along with the
// function (now services.IsValidPostgreSQLIdentifier).

// ============================================================================
// logPasswordRotationFailure -- struct-receiver smoke
// ============================================================================

// The method only calls logger.Info; no struct fields are read. A
// zero-value SecurityRotationAPI is sufficient. Pin that the method
// returns cleanly (no panic) -- a future refactor could accidentally
// dereference api.db or api.gateway and break observability of
// rotation failures during incidents.
func TestSecurityRotationAPI_logPasswordRotationFailure_NoPanic(t *testing.T) {
	t.Parallel()
	api := &SecurityRotationAPI{}
	api.logPasswordRotationFailure("svc_rotation", errors.New("auth failed"))
	// Reaching here = no panic = pass.
}

// ============================================================================
// stringArrayToIntArray -- best-effort parser
// ============================================================================

// REGRESSION GUARD -- un-parseable entries silently drop. This is the
// design intent for legacy mixed-content arrays; pin so a future
// "stricter" refactor doesn't accidentally error the whole list.
func TestStringArrayToIntArray_HappyMixed(t *testing.T) {
	t.Parallel()
	in := pq.StringArray{"42", "100", "0", "-5", "999999"}
	got := repository.StringArrayToIntArray(in)
	want := []int{42, 100, 0, -5, 999999}
	if !intSliceEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestStringArrayToIntArray_DropsInvalid(t *testing.T) {
	t.Parallel()
	in := pq.StringArray{"42", "abc", "100", "", "  ", "0xFF"}
	got := repository.StringArrayToIntArray(in)
	// "42" + "100" parse; "abc" "  " "0xFF" rejected by %d; "" yields 0 reads
	// (Sscanf returns err on empty input, so dropped).
	// Sscanf("0xFF", "%d", &n) parses "0" and stops at "x", returning n=1,
	// no error -- so 0 gets ADDED. Pin this exact behaviour.
	want := []int{42, 100, 0}
	if !intSliceEqual(got, want) {
		t.Errorf("got %v, want %v -- note 0xFF parses as 0 via Sscanf's prefix-match behaviour", got, want)
	}
}

func TestStringArrayToIntArray_EmptyInput(t *testing.T) {
	t.Parallel()
	got := repository.StringArrayToIntArray(pq.StringArray{})
	if len(got) != 0 {
		t.Errorf("empty input: want []int{}, got %v", got)
	}
}

// ============================================================================
// Local helpers (kept short to not pollute coverage of production code)
// ============================================================================

func intSliceEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

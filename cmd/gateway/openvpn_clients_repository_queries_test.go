package main

// Tests for openvpn_clients_repository_queries.go. 14 funcs were 0%%.
// Reuses the openvpnClientFullRow / openvpnClientCols helpers from
// openvpn_clients_repository_create_test.go (F-40).

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// GetByUserID
// ============================================================================

func TestOpenVPNClientsRepo_GetByUserID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_clients oc.*WHERE oc.user_id = \$1 ORDER BY oc.client_name`).
		WithArgs("user-1").
		WillReturnRows(openvpnClientFullRow(1))
	got, err := r.GetByUserID(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestOpenVPNClientsRepo_GetByUserID_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_clients oc`).WillReturnError(errors.New("boom"))
	if _, err := r.GetByUserID(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetAll -- exercises normalizeClientFilters + buildClientQueryParams +
// countClients + fetchClientsWithPagination in one shot.
// ============================================================================

func TestOpenVPNClientsRepo_GetAll_NoFilters(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	// COUNT query with no WHERE filters (just 1=1)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_clients oc\s+WHERE 1=1$`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	// Main paginated query
	mock.ExpectQuery(`FROM openvpn_clients oc.*WHERE 1=1.*ORDER BY oc.created_at DESC LIMIT \$1 OFFSET \$2`).
		WithArgs(100, 0). // defaults applied by normalizeClientFilters
		WillReturnRows(openvpnClientFullRow(1))
	got, count, err := r.GetAll(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || len(got) != 1 {
		t.Errorf("count=%d len=%d", count, len(got))
	}
}

func TestOpenVPNClientsRepo_GetAll_AllFilters(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	// All 6 filter pointers set -> 6 AND clauses appended (search counts as 1 for
	// SearchQuery filter that uses same $idx twice for name + CN OR).
	ifaceID := 5
	userID := "user-1"
	connected := true
	revoked := false
	clientType := "client"
	search := "alice"
	mock.ExpectQuery(`SELECT COUNT\(\*\).*AND oc.interface_id = \$1.*AND oc.user_id = \$2.*AND oc.is_connected = \$3.*AND oc.certificate_revoked = \$4.*AND oc.client_type = \$5.*AND \(oc.client_name ILIKE \$6 OR oc.certificate_cn ILIKE \$6\)`).
		WithArgs(5, "user-1", true, false, "client", "%alice%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM openvpn_clients oc.*LIMIT \$7 OFFSET \$8`).
		WithArgs(5, "user-1", true, false, "client", "%alice%", 50, 25).
		WillReturnRows(sqlmock.NewRows(openvpnClientCols))
	filters := &OpenVPNClientListFilters{
		InterfaceID: &ifaceID, UserID: &userID, IsConnected: &connected,
		IsRevoked: &revoked, ClientType: &clientType, SearchQuery: &search,
		Limit: 50, Offset: 25,
	}
	_, count, err := r.GetAll(context.Background(), filters)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("count = %d", count)
	}
}

func TestOpenVPNClientsRepo_GetAll_CountError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).WillReturnError(errors.New("count boom"))
	if _, _, err := r.GetAll(context.Background(), nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_GetAll_FetchError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM openvpn_clients oc`).WillReturnError(errors.New("fetch boom"))
	if _, _, err := r.GetAll(context.Background(), nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_GetAll_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM openvpn_clients oc`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, _, err := r.GetAll(context.Background(), nil); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// normalizeClientFilters (pure function)
// ============================================================================

func TestNormalizeClientFilters_NilGetsZeroDefaults(t *testing.T) {
	t.Parallel()
	got := normalizeClientFilters(nil)
	if got == nil {
		t.Fatal("nil returned")
	}
	if got.Limit != 100 || got.Offset != 0 {
		t.Errorf("defaults: limit=%d offset=%d", got.Limit, got.Offset)
	}
}

func TestNormalizeClientFilters_LimitTooLarge(t *testing.T) {
	t.Parallel()
	f := &OpenVPNClientListFilters{Limit: 5000}
	got := normalizeClientFilters(f)
	if got.Limit != 100 {
		t.Errorf("Limit > 1000 should clamp to 100, got %d", got.Limit)
	}
}

func TestNormalizeClientFilters_NegativeOffset(t *testing.T) {
	t.Parallel()
	f := &OpenVPNClientListFilters{Limit: 50, Offset: -10}
	got := normalizeClientFilters(f)
	if got.Offset != 0 {
		t.Errorf("negative Offset should clamp to 0, got %d", got.Offset)
	}
	if got.Limit != 50 {
		t.Errorf("valid Limit should be preserved, got %d", got.Limit)
	}
}

func TestNormalizeClientFilters_PreservesValid(t *testing.T) {
	t.Parallel()
	f := &OpenVPNClientListFilters{Limit: 500, Offset: 100}
	got := normalizeClientFilters(f)
	if got.Limit != 500 || got.Offset != 100 {
		t.Errorf("valid values overwritten: %+v", got)
	}
}

// ============================================================================
// buildClientQueryParams -- pure function, no DB
// ============================================================================

func TestBuildClientQueryParams_Empty(t *testing.T) {
	t.Parallel()
	qp := buildClientQueryParams(&OpenVPNClientListFilters{})
	if qp.whereClause != " WHERE 1=1" {
		t.Errorf("empty whereClause: %q", qp.whereClause)
	}
	if qp.argIdx != 1 {
		t.Errorf("argIdx = %d", qp.argIdx)
	}
	if len(qp.args) != 0 {
		t.Errorf("args: %v", qp.args)
	}
}

func TestBuildClientQueryParams_AllFiltersIncrementArgIdx(t *testing.T) {
	t.Parallel()
	ifaceID := 5
	userID := "u"
	connected := true
	revoked := false
	clientType := "client"
	search := "x"
	qp := buildClientQueryParams(&OpenVPNClientListFilters{
		InterfaceID: &ifaceID, UserID: &userID, IsConnected: &connected,
		IsRevoked: &revoked, ClientType: &clientType, SearchQuery: &search,
	})
	// 6 filters → argIdx ends at 7, args has 6 elements.
	if qp.argIdx != 7 {
		t.Errorf("argIdx = %d want 7", qp.argIdx)
	}
	if len(qp.args) != 6 {
		t.Errorf("args len = %d want 6", len(qp.args))
	}
}

func TestBuildClientQueryParams_EmptyStringPointersIgnored(t *testing.T) {
	t.Parallel()
	emptyStr := ""
	qp := buildClientQueryParams(&OpenVPNClientListFilters{
		UserID:      &emptyStr,
		ClientType:  &emptyStr,
		SearchQuery: &emptyStr,
	})
	// All three are non-nil pointers to empty strings -> production code
	// skips them via the `&& *... != ""` guard. argIdx should still be 1.
	if qp.argIdx != 1 {
		t.Errorf("empty-string pointers should be ignored, argIdx = %d", qp.argIdx)
	}
}

// ============================================================================
// GetByName / GetByCommonName (single-row scan)
// ============================================================================

func TestOpenVPNClientsRepo_GetByName_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_clients oc.*WHERE oc.interface_id = \$1 AND oc.client_name = \$2`).
		WithArgs(1, "alice").
		WillReturnRows(openvpnClientFullRow(1))
	got, err := r.GetByName(context.Background(), 1, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if got.ClientName != "alice" {
		t.Errorf("got = %+v", got)
	}
}

func TestOpenVPNClientsRepo_GetByName_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_clients oc`).
		WillReturnRows(sqlmock.NewRows(openvpnClientCols))
	if _, err := r.GetByName(context.Background(), 1, "missing"); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_GetByCommonName_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_clients oc.*WHERE oc.interface_id = \$1 AND oc.certificate_cn = \$2`).
		WithArgs(1, "alice@vpn").
		WillReturnRows(openvpnClientFullRow(1))
	got, err := r.GetByCommonName(context.Background(), 1, "alice@vpn")
	if err != nil {
		t.Fatal(err)
	}
	if got.CertificateCN == nil || *got.CertificateCN != "alice@vpn" {
		t.Errorf("CertificateCN = %v", got.CertificateCN)
	}
}

func TestOpenVPNClientsRepo_GetByCommonName_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_clients oc`).
		WillReturnRows(sqlmock.NewRows(openvpnClientCols))
	if _, err := r.GetByCommonName(context.Background(), 1, "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetRevokedClients
// ============================================================================

func TestOpenVPNClientsRepo_GetRevokedClients_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`WHERE oc.interface_id = \$1 AND oc.certificate_revoked = TRUE ORDER BY oc.certificate_revoked_at DESC`).
		WithArgs(1).
		WillReturnRows(openvpnClientFullRow(1))
	got, err := r.GetRevokedClients(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestOpenVPNClientsRepo_GetRevokedClients_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`certificate_revoked = TRUE`).WillReturnError(errors.New("boom"))
	if _, err := r.GetRevokedClients(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetExpiringCertificates -- string-cat INTERVAL syntax + numeric param
// ============================================================================

func TestOpenVPNClientsRepo_GetExpiringCertificates_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`certificate_expires_at <= NOW\(\) \+ \(\$1 \|\| ' days'\)::INTERVAL`).
		WithArgs(30).
		WillReturnRows(openvpnClientFullRow(1))
	got, err := r.GetExpiringCertificates(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestOpenVPNClientsRepo_GetExpiringCertificates_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`certificate_expires_at`).WillReturnError(errors.New("boom"))
	if _, err := r.GetExpiringCertificates(context.Background(), 30); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetConnectedClients
// ============================================================================

func TestOpenVPNClientsRepo_GetConnectedClients_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`WHERE oc.interface_id = \$1 AND oc.is_connected = TRUE`).
		WithArgs(1).
		WillReturnRows(openvpnClientFullRow(1))
	got, err := r.GetConnectedClients(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestOpenVPNClientsRepo_GetConnectedClients_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`is_connected = TRUE`).WillReturnError(errors.New("boom"))
	if _, err := r.GetConnectedClients(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetClientsByAgentID -- uses oi.agent_id (joined via INNER JOIN), not oc.
// ============================================================================

func TestOpenVPNClientsRepo_GetClientsByAgentID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`WHERE oi.agent_id = \$1 ORDER BY oc.client_name`).
		WithArgs("agent-1").
		WillReturnRows(openvpnClientFullRow(1))
	got, err := r.GetClientsByAgentID(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestOpenVPNClientsRepo_GetClientsByAgentID_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`WHERE oi.agent_id`).WillReturnError(errors.New("boom"))
	if _, err := r.GetClientsByAgentID(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetClientTrafficStats -- aggregate-only QueryRow with 3 columns
// ============================================================================

func TestOpenVPNClientsRepo_GetClientTrafficStats_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`SUM\(bytes_received\).*SUM\(bytes_sent\).*COUNT\(\*\) FILTER \(WHERE is_connected = TRUE\)`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"total_rx", "total_tx", "active_clients"}).
			AddRow(int64(1024000), int64(2048000), 5))
	rx, tx, active, err := r.GetClientTrafficStats(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if rx != 1024000 || tx != 2048000 || active != 5 {
		t.Errorf("got rx=%d tx=%d active=%d", rx, tx, active)
	}
}

func TestOpenVPNClientsRepo_GetClientTrafficStats_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`SUM\(bytes_received\)`).WillReturnError(errors.New("boom"))
	_, _, _, err := r.GetClientTrafficStats(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// BulkUpdateConnectionStatus -- 2 sequential UPDATEs (DisconnectAllClients +
// the targeted update) OR just the disconnect if CN list is empty
// ============================================================================

func TestOpenVPNClientsRepo_BulkUpdateConnectionStatus_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	// Step 1: DisconnectAllClients fires UPDATE with WHERE interface_id = $1
	mock.ExpectExec(`UPDATE openvpn_clients\s+SET is_connected = FALSE`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 3))
	// Step 2: targeted UPDATE for CNs in list
	mock.ExpectExec(`UPDATE openvpn_clients\s+SET is_connected = TRUE.*WHERE interface_id = \$1 AND certificate_cn = ANY\(\$2\)`).
		WithArgs(1, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 2))
	if err := r.BulkUpdateConnectionStatus(context.Background(), 1, []string{"alice@vpn", "bob@vpn"}); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_BulkUpdateConnectionStatus_EmptyListJustDisconnects(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	// Only the DisconnectAllClients exec fires; no follow-up UPDATE.
	mock.ExpectExec(`UPDATE openvpn_clients\s+SET is_connected = FALSE`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.BulkUpdateConnectionStatus(context.Background(), 1, nil); err != nil {
		t.Fatal(err)
	}
}

func TestOpenVPNClientsRepo_BulkUpdateConnectionStatus_DisconnectError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients`).WillReturnError(errors.New("disconnect boom"))
	if err := r.BulkUpdateConnectionStatus(context.Background(), 1, []string{"a"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_BulkUpdateConnectionStatus_TargetedUpdateError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`SET is_connected = FALSE`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`SET is_connected = TRUE`).WillReturnError(errors.New("update boom"))
	if err := r.BulkUpdateConnectionStatus(context.Background(), 1, []string{"a"}); err == nil {
		t.Fatal("expected error")
	}
}

// Time import kept for future fixture additions; suppress "imported and not
// used" by referencing time.Now via this no-op verification.
var _ = time.Now

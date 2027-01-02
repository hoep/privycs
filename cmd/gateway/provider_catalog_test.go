package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/providercatalog"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// Not parallel: providerCatalog, exitKeyDrift and reapplyExitConfig are
// package-level.

func pcGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	mock.MatchExpectationsInOrder(false)
	t.Cleanup(func() { _ = db.Close() })
	g := kdGateway(t, db) // master-key manager, see exit_key_drift_flow_test.go
	pcStubIdentity(t, nil, errors.New("no agent in tests"))
	return g, mock
}

// pcStubIdentity replaces the agent round trip of the identity check.
func pcStubIdentity(t *testing.T, answers map[string]interface{}, err error) *[]string {
	t.Helper()
	orig := runExitIdentityCheck
	t.Cleanup(func() { runExitIdentityCheck = orig })
	var asked []string
	runExitIdentityCheck = func(_ *Gateway, agentID, url string, exits []string) (map[string]interface{}, error) {
		if url != providercatalog.MullvadIdentityURL {
			t.Errorf("identity url %q", url)
		}
		asked = append(asked, exits...)
		return answers, err
	}
	return &asked
}

func pcStubReapply(t *testing.T) *int32 {
	t.Helper()
	orig := reapplyExitConfig
	t.Cleanup(func() { reapplyExitConfig = orig })
	var n int32
	reapplyExitConfig = func(*Gateway, context.Context, int, int) error { atomic.AddInt32(&n, 1); return nil }
	return &n
}

func pcRelays() []providercatalog.Relay {
	return []providercatalog.Relay{
		{Hostname: "at-vie-wg-101", PublicKey: "SRV-VIE", IPv4: "2.2.2.2", Country: "at", City: "vie", Active: true},
		{Hostname: "fr-bod-wg-001", PublicKey: "SRV-BOD", IPv4: "203.0.113.82", Country: "fr", City: "bod", Active: true},
		{Hostname: "fr-bod-wg-002", PublicKey: "SRV-BOD2", IPv4: "203.0.113.84", Country: "fr", City: "bod", Active: true},
	}
}

func pcExitRows(g *Gateway, t *testing.T) *sqlmock.Rows {
	enc := kdEncrypt(t, g, kdTestPriv)
	return sqlmock.NewRows([]string{"id", "name", "pk", "ep", "active", "enc", "addr"}).
		AddRow(1, "AT-VIE-MV-101", "SRV-VIE", "2.2.2.2:51820", true, enc, "").
		AddRow(2, "FR-BOD-MV-001", "SRV-BOD", "203.0.113.67:51820", true, enc, "").
		AddRow(3, "FR-BOD-MV-009", "SRV-GONE", "9.9.9.9:51820", false, enc, "")
}

func TestProviderCatalogCheckInterface_AutoUpdate(t *testing.T) {
	kdIsolate(t)
	reapplies := pcStubReapply(t)
	g, mock := pcGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers p`).WithArgs(5).WillReturnRows(pcExitRows(g, t))
	mock.ExpectExec(`UPDATE wireguard_peers\s+SET endpoint`).
		WithArgs("203.0.113.82:51820", 2, "203.0.113.67:51820").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET catalog_status`).WithArgs("ok", "", 1).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET catalog_status`).WithArgs("endpoint_updated", sqlmock.AnyArg(), 2).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET catalog_status`).WithArgs("server_gone", "suggested replacement: fr-bod-wg-002", 3).WillReturnResult(sqlmock.NewResult(0, 1))

	w := NewProviderCatalogWorker(g)
	ci := repository.CatalogInterface{ID: 5, AgentID: "agent-1", InterfaceName: "wgVPNProviders1", Catalog: "mullvad",
		AutoUpdateEndpoint: true, MaxConnectionsPerKey: 1}
	sum := w.checkInterface(context.Background(), repository.NewProviderCatalogSQL(g.dbManager.GetDB()), ci, pcRelays())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("db: %v", err)
	}
	if *reapplies != 1 {
		t.Errorf("reapplies = %d, want 1 (only the deployed exit whose server moved)", *reapplies)
	}
	if sum.Updated != 1 || sum.Counts["ok"] != 1 || sum.Counts["endpoint_updated"] != 1 || sum.Counts["server_gone"] != 1 {
		t.Errorf("summary = %+v", sum)
	}
	// Both deployed reachable exits share one key -> 2 > limit 1.
	if len(sum.KeyLoad) != 1 || sum.KeyLoad[0].Active != 2 || !sum.KeyLoad[0].Over {
		t.Errorf("key load = %+v", sum.KeyLoad)
	}
}

func TestProviderCatalogCheckInterface_ReportOnly(t *testing.T) {
	kdIsolate(t)
	reapplies := pcStubReapply(t)
	g, mock := pcGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers p`).WillReturnRows(pcExitRows(g, t))
	mock.ExpectExec(`SET catalog_status`).WithArgs("ok", "", 1).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET catalog_status`).WithArgs("endpoint_changed", "new address 203.0.113.82:51820 (was 203.0.113.67:51820)", 2).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET catalog_status`).WithArgs("server_gone", sqlmock.AnyArg(), 3).WillReturnResult(sqlmock.NewResult(0, 1))

	w := NewProviderCatalogWorker(g)
	ci := repository.CatalogInterface{ID: 5, AgentID: "agent-1", Catalog: "mullvad"}
	sum := w.checkInterface(context.Background(), repository.NewProviderCatalogSQL(g.dbManager.GetDB()), ci, pcRelays())
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("db: %v", err)
	}
	if *reapplies != 0 || sum.Updated != 0 {
		t.Errorf("report-only must not change anything: reapplies=%d updated=%d", *reapplies, sum.Updated)
	}
	if len(sum.KeyLoad) != 1 || sum.KeyLoad[0].Active != 1 || sum.KeyLoad[0].Over {
		t.Errorf("key load = %+v (no limit set, only the current exit counts)", sum.KeyLoad)
	}
}

func TestProviderCatalogCheckInterface_ListError(t *testing.T) {
	g, mock := pcGateway(t)
	mock.ExpectQuery(`FROM wireguard_peers p`).WillReturnError(sql.ErrConnDone)
	w := NewProviderCatalogWorker(g)
	sum := w.checkInterface(context.Background(), repository.NewProviderCatalogSQL(g.dbManager.GetDB()),
		repository.CatalogInterface{ID: 5}, pcRelays())
	if sum.Error == "" {
		t.Error("list error must be reported in the summary")
	}
}

func pcMullvadServer(t *testing.T, body string, status int) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	m := providercatalog.Get("mullvad").(*providercatalog.MullvadCatalog)
	orig, origNotice := m.URL, m.NoticeURL
	m.URL, m.NoticeURL = srv.URL, "" // never reach the real notice list from a test
	t.Cleanup(func() { m.URL, m.NoticeURL = orig, origNotice })
}

func TestProviderCatalogRunOnce(t *testing.T) {
	kdIsolate(t)
	pcStubReapply(t)
	pcMullvadServer(t, `{"locations":{},"wireguard":{"relays":[{"hostname":"at-vie-wg-101","location":"at-vie","active":true,"ipv4_addr_in":"2.2.2.2","public_key":"SRV-VIE"}]}}`, 200)
	g, mock := pcGateway(t)
	mock.ExpectQuery(`provider_catalog <> ''`).WillReturnRows(
		sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "provider_catalog", "auto", "max", "fix"}).
			AddRow(5, "agent-1", "wgVPNProviders1", "mullvad", true, 16, false).
			AddRow(6, "agent-1", "wgOther", "nosuch", false, 0, false))
	mock.ExpectQuery(`FROM wireguard_peers p`).WithArgs(5).WillReturnRows(
		sqlmock.NewRows([]string{"id", "name", "pk", "ep", "active", "enc", "addr"}).AddRow(1, "AT-VIE-MV-101", "SRV-VIE", "2.2.2.2:51820", false, "", ""))
	mock.ExpectExec(`SET catalog_status`).WithArgs("ok", "", 1).WillReturnResult(sqlmock.NewResult(0, 1))

	w := NewProviderCatalogWorker(g)
	w.RunOnce(context.Background())
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if s, ok := w.Summary(5); !ok || s.Error != "" || s.Counts["ok"] != 1 {
		t.Errorf("summary 5 = %+v", s)
	}
	if s, ok := w.Summary(6); !ok || !strings.Contains(s.Error, "unknown catalog") {
		t.Errorf("summary 6 = %+v", s)
	}
}

func TestProviderCatalogRunOnce_FetchError(t *testing.T) {
	pcMullvadServer(t, "", 503)
	g, mock := pcGateway(t)
	mock.ExpectQuery(`provider_catalog <> ''`).WillReturnRows(
		sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "provider_catalog", "auto", "max", "fix"}).
			AddRow(5, "agent-1", "wgVPNProviders1", "mullvad", true, 16, true))
	w := NewProviderCatalogWorker(g)
	w.RunOnce(context.Background())
	if s, _ := w.Summary(5); s.Error == "" {
		t.Error("fetch error must be reported, and no exit status written")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
	(&ProviderCatalogWorker{}).RunOnce(context.Background()) // no gateway: no-op
}

func TestProviderCatalogWorkerLoop(t *testing.T) {
	g, mock := pcGateway(t)
	mock.ExpectQuery(`provider_catalog <> ''`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	w := NewProviderCatalogWorker(g)
	w.delay = time.Hour
	done := make(chan struct{})
	go func() { w.Start(); close(done) }()
	w.Trigger()
	w.Trigger() // coalesced, must not block
	deadline := time.Now().Add(2 * time.Second)
	for mock.ExpectationsWereMet() != nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	w.Stop()
	<-done
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("triggered run did not happen: %v", err)
	}
}

// ---------------------------------------------------------------------------
// API
// ---------------------------------------------------------------------------

func pcAPI(t *testing.T) (*SimplifiedOverlayProviderAPI, sqlmock.Sqlmock) {
	t.Helper()
	g, mock := pcGateway(t)
	return &SimplifiedOverlayProviderAPI{getDB: g.dbManager.GetDB, gateway: g}, mock
}

func pcDo(h http.HandlerFunc, method, id, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "/x", bytes.NewBufferString(body))
	if id != "" {
		r = mux.SetURLVars(r, map[string]string{"id": id})
	}
	rec := httptest.NewRecorder()
	h(rec, r)
	return rec
}

var pcSettingsCols = []string{"id", "agent_id", "interface_name", "provider_catalog", "auto", "max", "fix"}

func TestCatalogSettingsRequestValidate(t *testing.T) {
	ok := catalogSettingsRequest{ProviderCatalog: " Mullvad ", MaxConnectionsPerKey: 16}
	if err := ok.validate(); err != nil || ok.ProviderCatalog != "mullvad" {
		t.Errorf("valid request rejected: %v %+v", err, ok)
	}
	for _, bad := range []catalogSettingsRequest{{ProviderCatalog: "nope"}, {MaxConnectionsPerKey: -1}, {MaxConnectionsPerKey: 1001}} {
		if err := bad.validate(); err == nil {
			t.Errorf("invalid request accepted: %+v", bad)
		}
	}
}

func TestHandleGetProviderCatalog(t *testing.T) {
	api, mock := pcAPI(t)
	mock.ExpectQuery(`WHERE id = \$1 AND interface_role = 'overlay_providers'`).WithArgs(5).
		WillReturnRows(sqlmock.NewRows(pcSettingsCols).AddRow(5, "agent-1", "wgVPNProviders1", "mullvad", true, 16, true))
	rec := pcDo(api.HandleGetProviderCatalog, "GET", "5", "")
	if rec.Code != 200 {
		t.Fatalf("code %d %s", rec.Code, rec.Body)
	}
	var resp catalogSettingsResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.ProviderCatalog != "mullvad" || resp.MaxConnectionsPerKey != 16 || len(resp.AvailableCatalogs) == 0 {
		t.Errorf("resp = %+v", resp)
	}

	mock.ExpectQuery(`interface_role = 'overlay_providers'`).WillReturnError(sql.ErrNoRows)
	if rec := pcDo(api.HandleGetProviderCatalog, "GET", "6", ""); rec.Code != 404 {
		t.Errorf("non-provider interface: code %d", rec.Code)
	}
	if rec := pcDo(api.HandleGetProviderCatalog, "GET", "x", ""); rec.Code != 400 {
		t.Errorf("bad id: code %d", rec.Code)
	}
}

func TestHandleUpdateProviderCatalog(t *testing.T) {
	orig := providerCatalog
	t.Cleanup(func() { providerCatalog = orig })
	api, mock := pcAPI(t)
	providerCatalog = NewProviderCatalogWorker(api.gateway)

	mock.ExpectExec(`UPDATE wireguard_interfaces\s+SET provider_catalog`).WithArgs("mullvad", true, 16, true, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`WHERE id = \$1 AND interface_role = 'overlay_providers'`).WithArgs(5).
		WillReturnRows(sqlmock.NewRows(pcSettingsCols).AddRow(5, "agent-1", "wgVPNProviders1", "mullvad", true, 16, true))
	rec := pcDo(api.HandleUpdateProviderCatalog, "PUT", "5",
		`{"provider_catalog":"mullvad","catalog_auto_update_endpoint":true,"max_connections_per_key":16,"catalog_auto_fix_address":true}`)
	if rec.Code != 200 {
		t.Fatalf("code %d %s", rec.Code, rec.Body)
	}
	select {
	case <-providerCatalog.trigger:
	default:
		t.Error("saving a catalog must trigger a check")
	}

	if rec := pcDo(api.HandleUpdateProviderCatalog, "PUT", "5", `{"provider_catalog":"nope"}`); rec.Code != 400 {
		t.Errorf("unknown catalog: code %d", rec.Code)
	}
	if rec := pcDo(api.HandleUpdateProviderCatalog, "PUT", "5", `{`); rec.Code != 400 {
		t.Errorf("bad body: code %d", rec.Code)
	}
	if rec := pcDo(api.HandleUpdateProviderCatalog, "PUT", "0", `{}`); rec.Code != 400 {
		t.Errorf("bad id: code %d", rec.Code)
	}
	mock.ExpectExec(`UPDATE wireguard_interfaces`).WillReturnResult(sqlmock.NewResult(0, 0))
	if rec := pcDo(api.HandleUpdateProviderCatalog, "PUT", "9", `{}`); rec.Code != 404 {
		t.Errorf("non-provider interface: code %d", rec.Code)
	}
}

func TestHandleListExitCatalogStatus(t *testing.T) {
	api, mock := pcAPI(t)
	mock.ExpectQuery(`p\.catalog_status <> ''`).WillReturnRows(
		sqlmock.NewRows([]string{"id", "name", "iface", "agent", "status", "note", "at"}).
			AddRow(1, "FR-BOD-MV-001", 5, "agent-1", "endpoint_updated", "x", time.Now()).
			AddRow(2, "FR-BOD-MV-009", 5, "agent-1", "server_gone", "y", nil))
	rec := pcDo(api.HandleListExitCatalogStatus, "GET", "", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"total":2`) {
		t.Fatalf("code %d body %s", rec.Code, rec.Body)
	}
	mock.ExpectQuery(`p\.catalog_status <> ''`).WillReturnError(sql.ErrConnDone)
	if rec := pcDo(api.HandleListExitCatalogStatus, "GET", "", ""); rec.Code != 500 {
		t.Errorf("db error: code %d", rec.Code)
	}
}

func pcDoExit(h http.HandlerFunc, id, exitID, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("PUT", "/x", bytes.NewBufferString(body))
	r = mux.SetURLVars(r, map[string]string{"id": id, "exitId": exitID})
	rec := httptest.NewRecorder()
	h(rec, r)
	return rec
}

func TestHandleSetExitCatalogExcluded(t *testing.T) {
	orig := providerCatalog
	t.Cleanup(func() { providerCatalog = orig })
	api, mock := pcAPI(t)
	providerCatalog = NewProviderCatalogWorker(api.gateway)

	mock.ExpectExec(`UPDATE wireguard_peers p\s+SET catalog_excluded`).WithArgs(true, "excluded", 7, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	rec := pcDoExit(api.HandleSetExitCatalogExcluded, "5", "7", `{"excluded":true}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"excluded":true`) {
		t.Fatalf("exclude: code %d %s", rec.Code, rec.Body)
	}
	select {
	case <-providerCatalog.trigger:
		t.Error("excluding must not trigger a check")
	default:
	}

	mock.ExpectExec(`UPDATE wireguard_peers p`).WithArgs(false, "", 7, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	if rec := pcDoExit(api.HandleSetExitCatalogExcluded, "5", "7", `{"excluded":false}`); rec.Code != 200 {
		t.Fatalf("include: code %d", rec.Code)
	}
	select {
	case <-providerCatalog.trigger:
	default:
		t.Error("including must trigger a check")
	}

	mock.ExpectExec(`UPDATE wireguard_peers p`).WillReturnResult(sqlmock.NewResult(0, 0))
	if rec := pcDoExit(api.HandleSetExitCatalogExcluded, "5", "8", `{"excluded":true}`); rec.Code != 404 {
		t.Errorf("foreign exit: code %d", rec.Code)
	}
	mock.ExpectExec(`UPDATE wireguard_peers p`).WillReturnError(sql.ErrConnDone)
	if rec := pcDoExit(api.HandleSetExitCatalogExcluded, "5", "7", `{"excluded":true}`); rec.Code != 500 {
		t.Errorf("db error: code %d", rec.Code)
	}
	if rec := pcDoExit(api.HandleSetExitCatalogExcluded, "5", "x", `{}`); rec.Code != 400 {
		t.Errorf("bad exit id: code %d", rec.Code)
	}
	if rec := pcDoExit(api.HandleSetExitCatalogExcluded, "5", "7", `{`); rec.Code != 400 {
		t.Errorf("bad body: code %d", rec.Code)
	}
}

func TestProviderCatalogCheckInterface_Identity(t *testing.T) {
	kdIsolate(t)
	pcStubReapply(t)
	g, mock := pcGateway(t)
	enc := kdEncrypt(t, g, kdTestPriv)
	mock.ExpectQuery(`FROM wireguard_peers p`).WithArgs(5).WillReturnRows(
		sqlmock.NewRows([]string{"id", "name", "pk", "ep", "active", "enc", "addr"}).
			AddRow(1, "AT-VIE-MV-101", "SRV-VIE", "2.2.2.2:51820", true, enc, "").
			AddRow(2, "FR-BOD-MV-002", "SRV-BOD2", "203.0.113.84:51820", true, enc, "").
			AddRow(3, "FR-BOD-MV-001", "SRV-BOD", "203.0.113.82:51820", true, enc, "").
			AddRow(4, "FR-BOD-MV-003", "SRV-BOD3", "203.0.113.85:51820", false, enc, ""))
	asked := pcStubIdentity(t, map[string]interface{}{
		// leaves via the configured server, but from a blocklisted address
		"AT-VIE-MV-101": map[string]interface{}{"status": float64(200), "body": `{"ip":"2.2.2.2","mullvad_exit_ip":true,"mullvad_exit_ip_hostname":"at-vie-wg-101","blacklisted":{"blacklisted":true}}`},
		// leaves via another server
		"FR-BOD-MV-002": map[string]interface{}{"status": 200, "body": `{"ip":"9.9.9.9","mullvad_exit_ip":true,"mullvad_exit_ip_hostname":"fr-bod-wg-001","blacklisted":{"blacklisted":false}}`},
		// no answer through the tunnel: not judged
		"FR-BOD-MV-001": map[string]interface{}{"error": "tls_failed"},
		"UNKNOWN":       map[string]interface{}{"status": float64(200), "body": `{}`},
	}, nil)
	mock.ExpectExec(`SET catalog_status`).WithArgs("exit_ip_listed", "egress address 2.2.2.2 is on a blocklist", 1).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET catalog_status`).WithArgs("identity_mismatch", "traffic leaves via fr-bod-wg-001 instead of fr-bod-wg-002", 2).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET catalog_status`).WithArgs("ok", "", 3).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET catalog_status`).WithArgs("server_gone", sqlmock.AnyArg(), 4).WillReturnResult(sqlmock.NewResult(0, 1))

	origBlock := identityBlockExit
	t.Cleanup(func() { identityBlockExit = origBlock })
	var blocked []string
	identityBlockExit = func(_ *Gateway, agentID, name string) { blocked = append(blocked, agentID+"/"+name) }

	w := NewProviderCatalogWorker(g)
	ci := repository.CatalogInterface{ID: 5, AgentID: "agent-1", Catalog: "mullvad"}
	relays := append(pcRelays(), providercatalog.Relay{Hostname: "fr-bod-wg-003", PublicKey: "SRV-BOD3-NEW", IPv4: "203.0.113.86", Country: "fr", City: "bod", Active: true})
	sum := w.checkInterface(context.Background(), repository.NewProviderCatalogSQL(g.dbManager.GetDB()), ci, relays)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("db: %v", err)
	}
	got := append([]string(nil), *asked...)
	sort.Strings(got)
	if strings.Join(got, ",") != "AT-VIE-MV-101,FR-BOD-MV-001,FR-BOD-MV-002" {
		t.Errorf("asked %v (only deployed exits with a current server)", *asked)
	}
	if sum.Counts["exit_ip_listed"] != 1 || sum.Counts["identity_mismatch"] != 1 || sum.Counts["ok"] != 1 {
		t.Errorf("counts %+v", sum.Counts)
	}
	if strings.Join(blocked, ",") != "agent-1/FR-BOD-MV-002" {
		t.Errorf("blocked %v: only the exit leaving via another server is taken out of service", blocked)
	}
	// Identity findings still use the key: all three deployed current exits count.
	if len(sum.KeyLoad) != 1 || sum.KeyLoad[0].Active != 3 {
		t.Errorf("key load %+v", sum.KeyLoad)
	}
}

func TestExitIdentities_Skips(t *testing.T) {
	w := NewProviderCatalogWorker(nil)
	f := []providercatalog.Finding{{Exit: providercatalog.Exit{ID: 1, Name: "A"}, Status: providercatalog.StatusOK}}
	active := map[int]repository.CatalogExit{1: {ID: 1, Active: true}}
	if w.exitIdentities(repository.CatalogInterface{Catalog: "mullvad"}, f, active, nil) != nil {
		t.Error("no gateway: skipped")
	}
	g, _ := pcGateway(t)
	w = NewProviderCatalogWorker(g)
	if w.exitIdentities(repository.CatalogInterface{Catalog: "nosuch"}, f, active, nil) != nil {
		t.Error("catalog without identity service: skipped")
	}
	if w.exitIdentities(repository.CatalogInterface{Catalog: "mullvad"}, f, map[int]repository.CatalogExit{}, nil) != nil {
		t.Error("no deployed exit: skipped")
	}
	if w.exitIdentities(repository.CatalogInterface{Catalog: "mullvad"}, f, active, nil) != nil {
		t.Error("agent error: skipped") // pcGateway stubs an error
	}
	pcStubIdentity(t, map[string]interface{}{"A": map[string]interface{}{"status": float64(200), "body": `{`}}, nil)
	if got := w.exitIdentities(repository.CatalogInterface{Catalog: "mullvad"}, f, active, nil); len(got) != 0 {
		t.Errorf("unparsable answer must not judge: %v", got)
	}
	if b, s := identityAnswer("x"); b != "" || s != 0 {
		t.Error("identityAnswer of a non-map")
	}
}

func TestRunExitIdentityCheckSeam(t *testing.T) {
	real := runExitIdentityCheck // captured before pcGateway stubs it
	g, _ := pcGateway(t)
	if _, err := real(g, "agent-not-connected", providercatalog.MullvadIdentityURL, []string{"A"}); err == nil {
		t.Error("no agent connected must fail")
	}
}

func TestIdentityBlockExitSeam(t *testing.T) {
	g, mock := pcGateway(t)
	mock.ExpectQuery(`SELECT COALESCE\(health_status, 'unknown'\)`).WillReturnError(sql.ErrNoRows)
	identityBlockExit(g, "agent-1", "EXIT-A") // not a provider exit: no update, no panic
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

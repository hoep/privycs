package repository

// Addendum to web_access_repository_test.go covering the 8 Resource CRUD
// + Stats + scanResources funcs that the original test file skipped.
//
// Mocking notes:
// - Resource CRUD operations end-call RefreshCache() to invalidate the
//   in-memory cache. RefreshCache runs the full multi-column SELECT
//   against web_access_resources -- we queue an empty-rows expectation
//   to swallow the call.
// - CreateResource takes a *WebAccessResource and assigns back the id via
//   RETURNING; tests confirm that round-trip.
// - scanResources is exercised indirectly through every List/Get*
//   resource path that already uses it.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// resource SELECT column list (in Scan order) used by ListResources /
// GetResource / RefreshCache. Mirrors repository.webResourceSelectColumns:
// 20 base columns + 25 advanced proxy-option columns + base_domain.
var webResourceCols = []string{
	"id", "name", "subdomain", "domain_id", "target_host", "target_port",
	"target_protocol", "target_path", "description", "is_active", "require_mfa",
	"allowed_user_ids", "allowed_group_ids", "health_status", "health_check_path",
	"health_check_interval_seconds",
	"custom_headers", "preserve_host", "created_at", "updated_at",
	// advanced proxy options (migration 045)
	"path_mode", "custom_locations",
	"host_mode", "custom_host", "forwarded_proto",
	"rewrite_redirects", "rewrite_cookies", "rewrite_body", "response_headers",
	"insecure_skip_verify", "target_ca_cert", "tls_servername",
	"websocket_enabled", "stream_responses",
	"connect_timeout_seconds", "read_timeout_seconds", "idle_timeout_seconds",
	"block_common_exploits", "rate_limit_rpm", "basic_auth_user", "basic_auth_password_encrypted",
	"hsts_enabled", "hsts_max_age", "hsts_subdomains", "cache_assets",
	"base_domain",
}

func webResourceRow(id int, name string) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(webResourceCols).AddRow(
		id, name, "sub-"+name, 1, "10.0.0.1", 8080,
		"http", "/", "desc", true, false,
		"{user-1,user-2}", "{10,20}", "healthy", "/healthz", 30,
		[]byte(`{"X-Custom": "value"}`), true, now, now,
		// advanced proxy options
		"rewrite", []byte(`[]`),
		"incoming", "", "auto",
		true, true, false, []byte(`{}`),
		false, "", "",
		true, false,
		10, 60, 90,
		false, 0, "", "",
		false, 31536000, false, false,
		"example.com",
	)
}

// expectRefreshCacheEmpty queues the SELECT that the background RefreshCache
// goroutine fires after Create/Update/Delete Resource. We return an empty
// row set so the cache is cleared and no JSON parsing is exercised here.
func expectRefreshCacheEmpty(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(`FROM web_access_resources res\s+JOIN web_access_domains dom`).
		WillReturnRows(sqlmock.NewRows(webResourceCols))
}

// NOTE: NewWebAccessRepository is NOT directly tested here because the
// constructor fires `go repo.RefreshCache()` which races with sqlmock
// cleanup (registered via t.Cleanup) -- the goroutine tries to query a
// closed mock after the test exits. The constructor is 4 trivial lines
// (struct init + goroutine fire); not worth the race-tolerance dance.
// The struct init pattern is exercised indirectly by newWebAccessRepoForTest.

// ============================================================================
// ListResources
// ============================================================================

func TestWebAccessRepo_ListResources_NoFilters(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`FROM web_access_resources res\s+JOIN web_access_domains dom.*WHERE 1=1.*ORDER BY res.created_at DESC`).
		WillReturnRows(webResourceRow(1, "myapp"))
	got, err := r.ListResources(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].Name != "myapp" || got[0].BaseDomain != "example.com" {
		t.Errorf("got = %+v", got[0])
	}
	// AllowedUserIDs / AllowedGroupIDs pq array unwrap.
	if len(got[0].AllowedUserIDs) != 2 || len(got[0].AllowedGroupIDs) != 2 {
		t.Errorf("array unwrap: users=%v groups=%v", got[0].AllowedUserIDs, got[0].AllowedGroupIDs)
	}
	// CustomHeaders JSON parsed.
	if got[0].CustomHeaders["X-Custom"] != "value" {
		t.Errorf("CustomHeaders not parsed: %v", got[0].CustomHeaders)
	}
}

func TestWebAccessRepo_ListResources_AllFiltersAndStatusBranches(t *testing.T) {
	t.Parallel()
	// Each status string takes a different branch in the switch; test all 4.
	statuses := []string{"active", "inactive", "healthy", "unhealthy"}
	for _, status := range statuses {
		status := status // capture
		t.Run("status="+status, func(t *testing.T) {
			t.Parallel()
			r, mock := newWebAccessRepoForTest(t)
			mock.ExpectQuery(`AND \(res.name ILIKE`).
				WithArgs("%api%").
				WillReturnRows(sqlmock.NewRows(webResourceCols))
			if _, err := r.ListResources(context.Background(), "api", status); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestWebAccessRepo_ListResources_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`FROM web_access_resources`).WillReturnError(errors.New("boom"))
	if _, err := r.ListResources(context.Background(), "", ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestWebAccessRepo_ListResources_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`FROM web_access_resources`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.ListResources(context.Background(), "", ""); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestWebAccessRepo_ListResources_EmptyCustomHeadersInitialised(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	// Empty customHeadersJSON ([]byte{} or 0-length) -> CustomHeaders should
	// be initialised to an empty map (not left nil).
	now := time.Now()
	mock.ExpectQuery(`FROM web_access_resources`).
		WillReturnRows(sqlmock.NewRows(webResourceCols).AddRow(
			1, "x", "x", 1, "h", 80,
			"http", "/", "", true, false,
			"{}", "{}", "unknown", "", 30,
			[]byte{}, false, now, now,
			"rewrite", []byte(`[]`),
			"incoming", "", "auto",
			true, true, false, []byte(`{}`),
			false, "", "",
			true, false,
			10, 60, 90,
			false, 0, "", "",
			false, 31536000, false, false,
			"example.com",
		))
	got, err := r.ListResources(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got[0].CustomHeaders == nil {
		t.Error("CustomHeaders should be initialised to empty map, not nil")
	}
}

// ============================================================================
// GetResource
// ============================================================================

func TestWebAccessRepo_GetResource_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`FROM web_access_resources res\s+JOIN web_access_domains dom.*WHERE res.id = \$1`).
		WithArgs(7).
		WillReturnRows(webResourceRow(7, "api"))
	got, err := r.GetResource(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 7 || got.Name != "api" {
		t.Errorf("got = %+v", got)
	}
}

func TestWebAccessRepo_GetResource_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	// Empty rows -> scanResources returns []; GetResource maps to error.
	mock.ExpectQuery(`FROM web_access_resources`).
		WillReturnRows(sqlmock.NewRows(webResourceCols))
	_, err := r.GetResource(context.Background(), 99)
	if err == nil || err.Error() != "resource not found" {
		t.Errorf("err = %v", err)
	}
}

func TestWebAccessRepo_GetResource_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`FROM web_access_resources`).WillReturnError(errors.New("boom"))
	if _, err := r.GetResource(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestWebAccessRepo_GetResource_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`FROM web_access_resources`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.GetResource(context.Background(), 1); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// CreateResource (INSERT + RefreshCache follow-up)
// ============================================================================

func TestWebAccessRepo_CreateResource_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO web_access_resources.*RETURNING id`).
		WithArgs("myapp", "sub", 1, "10.0.0.1", 8080, "http",
			"/", "desc", true, false,
			sqlmock.AnyArg(), sqlmock.AnyArg(),
			"/healthz", 30, sqlmock.AnyArg(), true,
			// 25 advanced proxy-option args (values not asserted here)
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	expectRefreshCacheEmpty(mock)
	res := &WebAccessResource{
		Name: "myapp", Subdomain: "sub", DomainID: 1, TargetHost: "10.0.0.1",
		TargetPort: 8080, TargetProtocol: "http", TargetPath: "/", Description: "desc",
		IsActive: true, HealthCheckPath: "/healthz", HealthCheckIntervalSeconds: 30,
		CustomHeaders: map[string]string{"X-Foo": "Bar"}, PreserveHost: true,
	}
	id, err := r.CreateResource(context.Background(), res)
	if err != nil {
		t.Fatal(err)
	}
	if id != 42 {
		t.Errorf("id = %d", id)
	}
	// Nil-slice defaults applied so pq.Array doesn't NPE.
	if res.AllowedUserIDs == nil || res.AllowedGroupIDs == nil {
		t.Errorf("nil-slice defaults not applied: users=%v groups=%v",
			res.AllowedUserIDs, res.AllowedGroupIDs)
	}
	// Drain background goroutine.
	time.Sleep(20 * time.Millisecond)
}

func TestWebAccessRepo_CreateResource_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO web_access_resources`).WillReturnError(errors.New("boom"))
	// No RefreshCache follow-up on error path.
	_, err := r.CreateResource(context.Background(), &WebAccessResource{})
	if err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// UpdateResource
// ============================================================================

func TestWebAccessRepo_UpdateResource_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`UPDATE web_access_resources\s+SET name = \$1`).
		WithArgs("newname", "newsub", 1, "10.0.0.2", 9000, "https",
			"/v2", "newdesc", false, true,
			sqlmock.AnyArg(), sqlmock.AnyArg(),
			"/h", 60, sqlmock.AnyArg(), false,
			// 25 advanced proxy-option args (values not asserted here)
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectRefreshCacheEmpty(mock)
	res := &WebAccessResource{
		Name: "newname", Subdomain: "newsub", DomainID: 1, TargetHost: "10.0.0.2",
		TargetPort: 9000, TargetProtocol: "https", TargetPath: "/v2", Description: "newdesc",
		IsActive: false, RequireMFA: true,
		HealthCheckPath: "/h", HealthCheckIntervalSeconds: 60, PreserveHost: false,
	}
	if err := r.UpdateResource(context.Background(), 7, res); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
}

func TestWebAccessRepo_UpdateResource_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`UPDATE web_access_resources`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	// No RefreshCache follow-up on not-found path.
	err := r.UpdateResource(context.Background(), 99, &WebAccessResource{})
	if err == nil || err.Error() != "resource not found" {
		t.Errorf("err = %v", err)
	}
}

func TestWebAccessRepo_UpdateResource_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`UPDATE web_access_resources`).WillReturnError(errors.New("boom"))
	if err := r.UpdateResource(context.Background(), 1, &WebAccessResource{}); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// DeleteResource
// ============================================================================

func TestWebAccessRepo_DeleteResource_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`DELETE FROM web_access_resources WHERE id = \$1`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectRefreshCacheEmpty(mock)
	if err := r.DeleteResource(context.Background(), 7); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
}

func TestWebAccessRepo_DeleteResource_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`DELETE FROM web_access_resources`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	err := r.DeleteResource(context.Background(), 99)
	if err == nil || err.Error() != "resource not found" {
		t.Errorf("err = %v", err)
	}
}

func TestWebAccessRepo_DeleteResource_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`DELETE FROM web_access_resources`).WillReturnError(errors.New("boom"))
	if err := r.DeleteResource(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetStats
// ============================================================================

func TestWebAccessRepo_GetStats_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`COUNT\(\*\) AS total.*COUNT\(\*\) FILTER \(WHERE is_active = true\).*COUNT\(\*\) FILTER \(WHERE health_status = 'healthy'\)`).
		WillReturnRows(sqlmock.NewRows([]string{"total", "active", "healthy", "unhealthy"}).
			AddRow(50, 40, 35, 5))
	stats, err := r.GetStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Total != 50 || stats.Active != 40 || stats.Healthy != 35 || stats.Unhealthy != 5 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestWebAccessRepo_GetStats_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`FROM web_access_resources`).WillReturnError(errors.New("boom"))
	// production returns the error directly from QueryRowContext.Scan.
	_, err := r.GetStats(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

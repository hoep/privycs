package repository

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// newWebAccessRepoForTest constructs a WebAccessRepository WITHOUT triggering
// the background RefreshCache goroutine -- since NewWebAccessRepository fires
// `go repo.RefreshCache()` we initialize the struct manually instead.
func newWebAccessRepoForTest(t *testing.T) (*WebAccessRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return &WebAccessRepository{
		db:    db,
		cache: make(map[string]*WebAccessResource),
	}, mock
}

// ===== Cache accessors =====

func TestWebAccessRepo_GetResourceByHost(t *testing.T) {
	t.Parallel()
	r, _ := newWebAccessRepoForTest(t)
	r.mu.Lock()
	r.cache["app.example.com"] = &WebAccessResource{ID: 1, Name: "app"}
	r.mu.Unlock()

	if got := r.GetResourceByHost("app.example.com"); got == nil || got.ID != 1 {
		t.Errorf("got %+v", got)
	}
	if r.GetResourceByHost("nonexistent") != nil {
		t.Error("missing host should return nil")
	}
}

func TestWebAccessRepo_GetAllCachedResources(t *testing.T) {
	t.Parallel()
	r, _ := newWebAccessRepoForTest(t)
	r.mu.Lock()
	r.cache["a.com"] = &WebAccessResource{ID: 1}
	r.cache["b.com"] = &WebAccessResource{ID: 2}
	r.mu.Unlock()
	got := r.GetAllCachedResources()
	if len(got) != 2 {
		t.Errorf("got %d", len(got))
	}
}

func TestWebAccessRepo_GetAllCachedResources_Empty(t *testing.T) {
	t.Parallel()
	r, _ := newWebAccessRepoForTest(t)
	got := r.GetAllCachedResources()
	if got == nil {
		t.Fatal("should return empty slice, not nil")
	}
	if len(got) != 0 {
		t.Errorf("got %d", len(got))
	}
}

// ===== UpdateHealthStatus =====

func TestWebAccessRepo_UpdateHealthStatus_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	r.mu.Lock()
	r.cache["x"] = &WebAccessResource{ID: 5, HealthStatus: "unknown"}
	r.mu.Unlock()
	mock.ExpectExec(`UPDATE web_access_resources SET health_status`).
		WithArgs("healthy", 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateHealthStatus(context.Background(), 5, "healthy"); err != nil {
		t.Fatal(err)
	}
	// Verify cache updated
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.cache["x"].HealthStatus != "healthy" {
		t.Errorf("cache not updated: %+v", r.cache["x"])
	}
}

func TestWebAccessRepo_UpdateHealthStatus_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`UPDATE web_access_resources`).WillReturnError(errors.New("boom"))
	if err := r.UpdateHealthStatus(context.Background(), 5, "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== ListDomains =====

var domainColumns = []string{
	"id", "base_domain", "wildcard_cert_path", "wildcard_key_path", "cert_expiry",
	"auto_renew", "is_active", "created_at", "updated_at",
}

func TestWebAccessRepo_ListDomains_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM web_access_domains\s+ORDER BY created_at DESC`).
		WillReturnRows(sqlmock.NewRows(domainColumns).
			AddRow(1, "example.com", "/cert/path", "/key/path", now, true, true, now, now).
			AddRow(2, "other.com", nil, nil, nil, false, true, now, now))
	got, err := r.ListDomains(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d", len(got))
	}
	if got[0].WildcardCertPath != "/cert/path" {
		t.Error("nullable cert path not unwrapped")
	}
	if got[1].CertExpiry != nil {
		t.Error("NULL cert_expiry should yield nil pointer")
	}
}

func TestWebAccessRepo_ListDomains_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`FROM web_access_domains`).WillReturnError(errors.New("boom"))
	if _, err := r.ListDomains(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== CreateDomain =====

func TestWebAccessRepo_CreateDomain_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO web_access_domains`).
		WithArgs("example.com", true, true).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	id, err := r.CreateDomain(context.Background(), &WebAccessDomain{
		BaseDomain: "example.com", AutoRenew: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if id != 7 {
		t.Errorf("got %d, want 7", id)
	}
}

func TestWebAccessRepo_CreateDomain_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO web_access_domains`).WillReturnError(errors.New("boom"))
	if _, err := r.CreateDomain(context.Background(), &WebAccessDomain{}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetDomain =====

func TestWebAccessRepo_GetDomain_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM web_access_domains WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows(domainColumns).
			AddRow(7, "example.com", "/cert", "/key", now, true, true, now, now))
	got, err := r.GetDomain(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if got.BaseDomain != "example.com" {
		t.Errorf("got %+v", got)
	}
}

func TestWebAccessRepo_GetDomain_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`FROM web_access_domains`).WillReturnError(errors.New("boom"))
	if _, err := r.GetDomain(context.Background(), 7); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateDomain =====

func TestWebAccessRepo_UpdateDomain_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`UPDATE web_access_domains`).
		WithArgs("new.com", false, true, 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateDomain(context.Background(), 7, &WebAccessDomain{
		BaseDomain: "new.com", AutoRenew: false, IsActive: true,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestWebAccessRepo_UpdateDomain_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`UPDATE web_access_domains`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateDomain(context.Background(), 99, &WebAccessDomain{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestWebAccessRepo_UpdateDomain_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`UPDATE web_access_domains`).WillReturnError(errors.New("boom"))
	if err := r.UpdateDomain(context.Background(), 7, &WebAccessDomain{}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateDomainCert =====

func TestWebAccessRepo_UpdateDomainCert_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	now := time.Now()
	mock.ExpectExec(`UPDATE web_access_domains\s+SET wildcard_cert_path`).
		WithArgs("/cert", "/key", now, 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateDomainCert(context.Background(), 7, "/cert", "/key", now); err != nil {
		t.Fatal(err)
	}
}

func TestWebAccessRepo_UpdateDomainCert_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`UPDATE web_access_domains`).WillReturnError(errors.New("boom"))
	if err := r.UpdateDomainCert(context.Background(), 7, "", "", time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== DeleteDomain =====

func TestWebAccessRepo_DeleteDomain_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`DELETE FROM web_access_domains WHERE id = \$1`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// RefreshCache fires after successful delete -- it queries; we need to expect that query too
	mock.ExpectQuery(`FROM web_access_resources res.*JOIN web_access_domains`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "name", "subdomain", "domain_id", "target_host", "target_port",
			"target_protocol", "target_path", "description", "is_active", "require_mfa",
			"allowed_user_ids", "allowed_group_ids", "health_status", "health_check_path", "health_check_interval_seconds",
			"custom_headers", "preserve_host", "created_at", "updated_at", "base_domain",
		}))
	if err := r.DeleteDomain(context.Background(), 7); err != nil {
		t.Fatal(err)
	}
	// Give the RefreshCache call a moment so the mock has fired
	time.Sleep(20 * time.Millisecond)
}

func TestWebAccessRepo_DeleteDomain_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`DELETE FROM web_access_domains`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteDomain(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestWebAccessRepo_DeleteDomain_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectExec(`DELETE FROM web_access_domains`).WillReturnError(errors.New("boom"))
	if err := r.DeleteDomain(context.Background(), 7); err == nil {
		t.Fatal("expected error")
	}
}

// ===== Concurrent cache access =====

func TestWebAccessRepo_ConcurrentCacheReaders(t *testing.T) {
	t.Parallel()
	r, _ := newWebAccessRepoForTest(t)
	r.mu.Lock()
	r.cache["app.example.com"] = &WebAccessResource{ID: 1}
	r.mu.Unlock()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = r.GetResourceByHost("app.example.com")
			_ = r.GetAllCachedResources()
		}()
	}
	wg.Wait()
}

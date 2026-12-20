package services

import (
	"context"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// fakeWebAccessStore is an in-memory WebAccessResourceStore for service tests.
type fakeWebAccessStore struct {
	created    *repository.WebAccessResource
	createID   int
	createErr  error
	getByID    map[int]*repository.WebAccessResource
	getErr     error
	updateErr  error
	updatedID  int
	updatedRes *repository.WebAccessResource
	deleteErr  error
	deletedID  int
	listErr    error
	listResult []repository.WebAccessResource
	statsErr   error
	statsRes   *repository.WebAccessStats

	domainCreated   *repository.WebAccessDomain
	domainCreateID  int
	domainCreateErr error
	domainByID      map[int]*repository.WebAccessDomain
	domainGetErr    error
	domainUpdateErr error
	domainUpdatedID int
	domainListErr   error
	domainList      []repository.WebAccessDomain
}

func (f *fakeWebAccessStore) ListResources(_ context.Context, _, _ string) ([]repository.WebAccessResource, error) {
	return f.listResult, f.listErr
}

func (f *fakeWebAccessStore) GetResource(_ context.Context, id int) (*repository.WebAccessResource, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if r, ok := f.getByID[id]; ok {
		return r, nil
	}
	return nil, errors.New("not found")
}

func (f *fakeWebAccessStore) CreateResource(_ context.Context, res *repository.WebAccessResource) (int, error) {
	f.created = res
	return f.createID, f.createErr
}

func (f *fakeWebAccessStore) UpdateResource(_ context.Context, id int, res *repository.WebAccessResource) error {
	f.updatedID = id
	f.updatedRes = res
	return f.updateErr
}

func (f *fakeWebAccessStore) DeleteResource(_ context.Context, id int) error {
	f.deletedID = id
	return f.deleteErr
}

func (f *fakeWebAccessStore) GetStats(_ context.Context) (*repository.WebAccessStats, error) {
	return f.statsRes, f.statsErr
}

func (f *fakeWebAccessStore) ListDomains(_ context.Context) ([]repository.WebAccessDomain, error) {
	return f.domainList, f.domainListErr
}

func (f *fakeWebAccessStore) GetDomain(_ context.Context, id int) (*repository.WebAccessDomain, error) {
	if f.domainGetErr != nil {
		return nil, f.domainGetErr
	}
	if d, ok := f.domainByID[id]; ok {
		return d, nil
	}
	return nil, errors.New("not found")
}

func (f *fakeWebAccessStore) CreateDomain(_ context.Context, d *repository.WebAccessDomain) (int, error) {
	f.domainCreated = d
	return f.domainCreateID, f.domainCreateErr
}

func (f *fakeWebAccessStore) UpdateDomain(_ context.Context, id int, _ *repository.WebAccessDomain) error {
	f.domainUpdatedID = id
	return f.domainUpdateErr
}

func validResource() *repository.WebAccessResource {
	return &repository.WebAccessResource{
		Name:       "app",
		Subdomain:  "app",
		TargetHost: "10.0.0.5",
		DomainID:   1,
	}
}

func TestWebAccessService_CreateResource_MissingFields(t *testing.T) {
	svc := NewWebAccessService(&fakeWebAccessStore{})

	cases := map[string]func(*repository.WebAccessResource){
		"no name":      func(r *repository.WebAccessResource) { r.Name = "" },
		"no subdomain": func(r *repository.WebAccessResource) { r.Subdomain = "" },
		"no host":      func(r *repository.WebAccessResource) { r.TargetHost = "" },
		"no domain id": func(r *repository.WebAccessResource) { r.DomainID = 0 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			res := validResource()
			mutate(res)

			_, err := svc.CreateResource(context.Background(), res)

			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("expected *ValidationError, got %v", err)
			}
			if ve.Error() != "name, subdomain, target_host, and domain_id are required" {
				t.Errorf("unexpected message: %q", ve.Error())
			}
		})
	}
}

func TestWebAccessService_CreateResource_AppliesDefaults(t *testing.T) {
	store := &fakeWebAccessStore{
		createID: 7,
		getByID:  map[int]*repository.WebAccessResource{7: {ID: 7, Name: "app"}},
	}
	svc := NewWebAccessService(store)

	got, err := svc.CreateResource(context.Background(), validResource())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || got.ID != 7 {
		t.Fatalf("expected reloaded resource id 7, got %+v", got)
	}
	// Defaults must be applied to the row handed to the store.
	if store.created.TargetPort != 80 {
		t.Errorf("TargetPort default = %d, want 80", store.created.TargetPort)
	}
	if store.created.TargetProtocol != "http" {
		t.Errorf("TargetProtocol default = %q, want http", store.created.TargetProtocol)
	}
	if store.created.HealthCheckPath != "/" {
		t.Errorf("HealthCheckPath default = %q, want /", store.created.HealthCheckPath)
	}
}

func TestWebAccessService_CreateResource_KeepsExplicitValues(t *testing.T) {
	store := &fakeWebAccessStore{createID: 1, getByID: map[int]*repository.WebAccessResource{1: {ID: 1}}}
	svc := NewWebAccessService(store)

	res := validResource()
	res.TargetPort = 8443
	res.TargetProtocol = "https"
	res.HealthCheckPath = "/healthz"

	if _, err := svc.CreateResource(context.Background(), res); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.created.TargetPort != 8443 || store.created.TargetProtocol != "https" || store.created.HealthCheckPath != "/healthz" {
		t.Errorf("explicit values were overwritten: %+v", store.created)
	}
}

func TestWebAccessService_CreateResource_StoreError(t *testing.T) {
	store := &fakeWebAccessStore{createErr: errors.New("db down")}
	svc := NewWebAccessService(store)

	_, err := svc.CreateResource(context.Background(), validResource())
	if err == nil || err.Error() != "db down" {
		t.Fatalf("expected store error to propagate, got %v", err)
	}
	var ve *ValidationError
	if errors.As(err, &ve) {
		t.Error("store error must not be a ValidationError")
	}
}

func TestWebAccessService_CreateResource_IgnoresReadBackError(t *testing.T) {
	// Insert succeeds but the reload fails -> prior handler behaviour returned the
	// (nil) row without surfacing the read error. Preserve that.
	store := &fakeWebAccessStore{createID: 9, getErr: errors.New("read failed")}
	svc := NewWebAccessService(store)

	got, err := svc.CreateResource(context.Background(), validResource())
	if err != nil {
		t.Fatalf("read-back error must be ignored, got %v", err)
	}
	if got != nil {
		t.Errorf("expected nil resource on read-back failure, got %+v", got)
	}
}

func TestWebAccessService_UpdateResource(t *testing.T) {
	store := &fakeWebAccessStore{getByID: map[int]*repository.WebAccessResource{3: {ID: 3, Name: "updated"}}}
	svc := NewWebAccessService(store)

	upd := validResource()
	upd.Name, upd.TargetPort, upd.TargetProtocol = "updated", 8080, "http"
	got, err := svc.UpdateResource(context.Background(), 3, upd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.updatedID != 3 {
		t.Errorf("UpdateResource id = %d, want 3", store.updatedID)
	}
	if got == nil || got.Name != "updated" {
		t.Errorf("expected reloaded row, got %+v", got)
	}
}

func TestWebAccessService_UpdateResource_StoreError(t *testing.T) {
	store := &fakeWebAccessStore{updateErr: errors.New("update failed")}
	svc := NewWebAccessService(store)

	upd := validResource()
	upd.TargetPort, upd.TargetProtocol = 8080, "http"
	if _, err := svc.UpdateResource(context.Background(), 1, upd); err == nil {
		t.Fatal("expected update error to propagate")
	}
}

func TestWebAccessService_DeleteResource(t *testing.T) {
	store := &fakeWebAccessStore{}
	svc := NewWebAccessService(store)

	if err := svc.DeleteResource(context.Background(), 5); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.deletedID != 5 {
		t.Errorf("DeleteResource id = %d, want 5", store.deletedID)
	}
}

func TestWebAccessService_CreateDomain_RequiresBaseDomain(t *testing.T) {
	svc := NewWebAccessService(&fakeWebAccessStore{})

	_, err := svc.CreateDomain(context.Background(), &repository.WebAccessDomain{})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %v", err)
	}
	if ve.Error() != "base_domain is required" {
		t.Errorf("unexpected message: %q", ve.Error())
	}
}

func TestWebAccessService_CreateDomain_Happy(t *testing.T) {
	store := &fakeWebAccessStore{
		domainCreateID: 4,
		domainByID:     map[int]*repository.WebAccessDomain{4: {ID: 4, BaseDomain: "example.com"}},
	}
	svc := NewWebAccessService(store)

	got, err := svc.CreateDomain(context.Background(), &repository.WebAccessDomain{BaseDomain: "example.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || got.ID != 4 {
		t.Fatalf("expected reloaded domain id 4, got %+v", got)
	}
}

func TestWebAccessService_UpdateDomain(t *testing.T) {
	store := &fakeWebAccessStore{domainByID: map[int]*repository.WebAccessDomain{2: {ID: 2}}}
	svc := NewWebAccessService(store)

	if _, err := svc.UpdateDomain(context.Background(), 2, &repository.WebAccessDomain{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.domainUpdatedID != 2 {
		t.Errorf("UpdateDomain id = %d, want 2", store.domainUpdatedID)
	}
}

func TestWebAccessService_ListAndStats_Forward(t *testing.T) {
	store := &fakeWebAccessStore{
		listResult: []repository.WebAccessResource{{ID: 1}, {ID: 2}},
		statsRes:   &repository.WebAccessStats{},
	}
	svc := NewWebAccessService(store)

	list, err := svc.ListResources(context.Background(), "q", "active")
	if err != nil || len(list) != 2 {
		t.Fatalf("ListResources = %v, %v", list, err)
	}
	stats, err := svc.GetStats(context.Background())
	if err != nil || stats == nil {
		t.Fatalf("GetStats = %v, %v", stats, err)
	}
}

// GetResource + ListDomains are thin store passthroughs; verify the service
// delegates (both the happy value and the error) to the store unchanged.
func TestWebAccessService_GetResource_Delegates(t *testing.T) {
	want := &repository.WebAccessResource{ID: 7}
	svc := NewWebAccessService(&fakeWebAccessStore{getByID: map[int]*repository.WebAccessResource{7: want}})
	got, err := svc.GetResource(context.Background(), 7)
	if err != nil || got != want {
		t.Fatalf("GetResource happy = (%v, %v), want (%v, nil)", got, err, want)
	}
	// store error propagates
	svcErr := NewWebAccessService(&fakeWebAccessStore{getErr: errors.New("boom")})
	if _, err := svcErr.GetResource(context.Background(), 1); err == nil {
		t.Errorf("GetResource should propagate the store error")
	}
}

func TestWebAccessService_ListDomains_Delegates(t *testing.T) {
	want := []repository.WebAccessDomain{{ID: 1}, {ID: 2}}
	svc := NewWebAccessService(&fakeWebAccessStore{domainList: want})
	got, err := svc.ListDomains(context.Background())
	if err != nil || len(got) != 2 {
		t.Fatalf("ListDomains happy = (%v, %v), want 2 rows", got, err)
	}
	svcErr := NewWebAccessService(&fakeWebAccessStore{domainListErr: errors.New("boom")})
	if _, err := svcErr.ListDomains(context.Background()); err == nil {
		t.Errorf("ListDomains should propagate the store error")
	}
}

// ============================================================================
// Advanced proxy-option validation + defaulting (migration 045)
// ============================================================================

func TestWebAccessService_CreateResource_ProxyOptionDefaults(t *testing.T) {
	store := &fakeWebAccessStore{createID: 1, getByID: map[int]*repository.WebAccessResource{}}
	svc := NewWebAccessService(store)
	if _, err := svc.CreateResource(context.Background(), validResource()); err != nil {
		t.Fatal(err)
	}
	// Empty enum strings must be defaulted before persistence.
	if store.created.PathMode != "redirect" {
		t.Errorf("PathMode default = %q, want redirect", store.created.PathMode)
	}
	if store.created.HostMode != "incoming" {
		t.Errorf("HostMode default = %q, want incoming", store.created.HostMode)
	}
	if store.created.ForwardedProto != "auto" {
		t.Errorf("ForwardedProto default = %q, want auto", store.created.ForwardedProto)
	}
}

func TestWebAccessService_CreateResource_RejectsBadEnums(t *testing.T) {
	cases := map[string]func(*repository.WebAccessResource){
		"bad path_mode":       func(r *repository.WebAccessResource) { r.PathMode = "bogus" },
		"bad host_mode":       func(r *repository.WebAccessResource) { r.HostMode = "bogus" },
		"bad forwarded_proto": func(r *repository.WebAccessResource) { r.ForwardedProto = "ftp" },
		"negative connect":    func(r *repository.WebAccessResource) { r.ConnectTimeoutSeconds = -1 },
		"negative read":       func(r *repository.WebAccessResource) { r.ReadTimeoutSeconds = -5 },
		"negative idle":       func(r *repository.WebAccessResource) { r.IdleTimeoutSeconds = -1 },
		"negative rate_limit": func(r *repository.WebAccessResource) { r.RateLimitRPM = -10 },
		"negative hsts":       func(r *repository.WebAccessResource) { r.HSTSMaxAge = -1 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			svc := NewWebAccessService(&fakeWebAccessStore{})
			res := validResource()
			mutate(res)
			_, err := svc.CreateResource(context.Background(), res)
			var ve *ValidationError
			if err == nil || !errors.As(err, &ve) {
				t.Fatalf("expected ValidationError, got %v", err)
			}
		})
	}
}

func TestWebAccessService_CreateResource_AcceptsValidEnums(t *testing.T) {
	store := &fakeWebAccessStore{createID: 1, getByID: map[int]*repository.WebAccessResource{}}
	svc := NewWebAccessService(store)
	res := validResource()
	res.PathMode = "none"
	res.HostMode = "target"
	res.ForwardedProto = "https"
	res.RateLimitRPM = 100
	res.ConnectTimeoutSeconds = 5
	if _, err := svc.CreateResource(context.Background(), res); err != nil {
		t.Fatalf("valid enums rejected: %v", err)
	}
}

func TestWebAccessService_UpdateResource_RejectsBadEnums(t *testing.T) {
	svc := NewWebAccessService(&fakeWebAccessStore{})
	res := validResource()
	res.PathMode = "nope"
	_, err := svc.UpdateResource(context.Background(), 1, res)
	var ve *ValidationError
	if err == nil || !errors.As(err, &ve) {
		t.Fatalf("expected ValidationError on update, got %v", err)
	}
}

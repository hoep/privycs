package repository

// Round-trip + behaviour tests for the migration-045 advanced proxy-option
// columns wired through CreateResource / GetResource / UpdateResource and the
// shared scanResourceRow.

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// webResourceRowWithProxyOpts builds a full resource row with non-default proxy
// option values so the scan path is exercised end-to-end.
func webResourceRowWithProxyOpts() *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(webResourceCols).AddRow(
		5, "app", "sub-app", 1, "10.0.0.9", 8443,
		"https", "/base", "desc", true, true,
		"{user-1}", "{10}", "healthy", "/healthz", 30,
		[]byte(`{"X-Req":"1"}`), false, now, now,
		// advanced proxy options (non-defaults)
		"redirect", []byte(`[{"path_prefix":"/api","target_host":"10.0.0.50","target_port":9000,"target_protocol":"http","target_path":"/v1"}]`),
		"custom", "internal.example.com", "https",
		false, false, true, []byte(`{"X-Frame-Options":"DENY"}`),
		true, "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----", "sni.example.com",
		false, true,
		5, 120, 300,
		true, 100, "admin", "ENC:abc123",
		true, 63072000, true, true,
		"example.com",
	)
}

func TestWebAccessRepo_GetResource_ProxyOptionsScanned(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)
	mock.ExpectQuery(`FROM web_access_resources res\s+JOIN web_access_domains dom.*WHERE res.id = \$1`).
		WithArgs(5).
		WillReturnRows(webResourceRowWithProxyOpts())

	got, err := r.GetResource(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}

	checks := []struct {
		name string
		cond bool
	}{
		{"path_mode", got.PathMode == "redirect"},
		{"host_mode", got.HostMode == "custom"},
		{"custom_host", got.CustomHost == "internal.example.com"},
		{"forwarded_proto", got.ForwardedProto == "https"},
		{"rewrite_redirects", got.RewriteRedirects == false},
		{"rewrite_body", got.RewriteBody == true},
		{"insecure_skip_verify", got.InsecureSkipVerify == true},
		{"tls_servername", got.TLSServername == "sni.example.com"},
		{"websocket_enabled", got.WebsocketEnabled == false},
		{"stream_responses", got.StreamResponses == true},
		{"connect_timeout", got.ConnectTimeoutSeconds == 5},
		{"read_timeout", got.ReadTimeoutSeconds == 120},
		{"idle_timeout", got.IdleTimeoutSeconds == 300},
		{"block_common_exploits", got.BlockCommonExploits == true},
		{"rate_limit_rpm", got.RateLimitRPM == 100},
		{"basic_auth_user", got.BasicAuthUser == "admin"},
		{"basic_auth_password_encrypted", got.BasicAuthPasswordEncrypted == "ENC:abc123"},
		{"hsts_enabled", got.HSTSEnabled == true},
		{"hsts_max_age", got.HSTSMaxAge == 63072000},
		{"hsts_subdomains", got.HSTSSubdomains == true},
		{"cache_assets", got.CacheAssets == true},
		{"response_headers", got.ResponseHeaders["X-Frame-Options"] == "DENY"},
		{"custom_locations_len", len(got.CustomLocations) == 1},
	}
	for _, c := range checks {
		if !c.cond {
			t.Errorf("%s not scanned correctly: %+v", c.name, got)
		}
	}
	if len(got.CustomLocations) == 1 {
		loc := got.CustomLocations[0]
		if loc.PathPrefix != "/api" || loc.TargetHost != "10.0.0.50" || loc.TargetPort != 9000 ||
			loc.TargetProtocol != "http" || loc.TargetPath != "/v1" {
			t.Errorf("custom_location parsed wrong: %+v", loc)
		}
	}
}

func TestWebAccessRepo_CreateResource_RoundTripProxyOptions(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)

	mock.ExpectQuery(`INSERT INTO web_access_resources.*RETURNING id`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(11))
	expectRefreshCacheEmpty(mock)

	res := &WebAccessResource{
		Name: "app", Subdomain: "sub", DomainID: 1, TargetHost: "10.0.0.1",
		TargetPort: 8080, TargetProtocol: "http", TargetPath: "/base",
		PathMode: "rewrite", HostMode: "custom", CustomHost: "h.example.com",
		ForwardedProto: "https", RewriteRedirects: true, RewriteCookies: true,
		ResponseHeaders:       map[string]string{"X-A": "B"},
		CustomLocations:       []CustomLocation{{PathPrefix: "/api", TargetHost: "10.0.0.2", TargetPort: 9000, TargetProtocol: "http", TargetPath: "/v1"}},
		ConnectTimeoutSeconds: 5, ReadTimeoutSeconds: 30, IdleTimeoutSeconds: 60,
		BlockCommonExploits: true, RateLimitRPM: 50, BasicAuthUser: "u",
		BasicAuthPasswordEncrypted: "ENC:xyz", HSTSEnabled: true, HSTSMaxAge: 100,
		WebsocketEnabled: true,
	}
	id, err := r.CreateResource(context.Background(), res)
	if err != nil {
		t.Fatal(err)
	}
	if id != 11 {
		t.Errorf("id = %d", id)
	}
	// nil-slice/map defaults applied so json.Marshal + DB write don't NPE.
	if res.CustomLocations == nil || res.ResponseHeaders == nil {
		t.Error("nil-slice/map defaults not applied")
	}
	time.Sleep(20 * time.Millisecond)
}

// UpdateResource must NOT clobber basic_auth_password_encrypted when the
// supplied ciphertext is empty: the SQL uses a CASE expression. We assert the
// CASE is present in the UPDATE statement and that an empty ciphertext is passed
// through (the DB then preserves the stored value).
func TestWebAccessRepo_UpdateResource_PreservesPasswordOnEmpty(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)

	mock.ExpectExec(regexp.QuoteMeta(`basic_auth_password_encrypted = CASE WHEN $37 = '' THEN basic_auth_password_encrypted ELSE $37 END`)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectRefreshCacheEmpty(mock)

	res := &WebAccessResource{
		Name: "app", Subdomain: "sub", DomainID: 1, TargetHost: "h",
		TargetPort: 80, TargetProtocol: "http",
		PathMode: "rewrite", HostMode: "incoming", ForwardedProto: "auto",
		WebsocketEnabled:           true,
		BasicAuthPasswordEncrypted: "", // empty => preserve stored
	}
	if err := r.UpdateResource(context.Background(), 7, res); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
}

func TestWebAccessRepo_UpdateResource_SetsPasswordWhenSupplied(t *testing.T) {
	t.Parallel()
	r, mock := newWebAccessRepoForTest(t)

	// The 37th arg is basic_auth_password_encrypted; assert the ciphertext flows.
	mock.ExpectExec(`UPDATE web_access_resources`).
		WithArgs(
			"app", "sub", 1, "h", 80, "http",
			"", "", false, false,
			sqlmock.AnyArg(), sqlmock.AnyArg(),
			"", 0, sqlmock.AnyArg(), false,
			"rewrite", sqlmock.AnyArg(), "incoming", "", "auto",
			false, false, false, sqlmock.AnyArg(),
			false, "", "",
			true, false,
			0, 0, 0,
			false, 0, "u", "ENC:newpw",
			false, 0, false, false,
			9).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectRefreshCacheEmpty(mock)

	res := &WebAccessResource{
		Name: "app", Subdomain: "sub", DomainID: 1, TargetHost: "h",
		TargetPort: 80, TargetProtocol: "http",
		PathMode: "rewrite", HostMode: "incoming", ForwardedProto: "auto",
		WebsocketEnabled: true, BasicAuthUser: "u",
		BasicAuthPasswordEncrypted: "ENC:newpw",
	}
	if err := r.UpdateResource(context.Background(), 9, res); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
}

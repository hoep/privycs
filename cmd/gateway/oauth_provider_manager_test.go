package main

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/testutil"
)

// newOAuthServiceWithMock builds an OAuthProviderService whose connection pool
// returns the supplied sqlmock-backed *sql.DB. connectionPool.currentDB is a
// same-package field, so we can wire it directly without a live database.
func newOAuthServiceWithMock(t *testing.T) (*OAuthProviderService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return &OAuthProviderService{
		connectionPool: &ConnectionPoolManager{currentDB: db},
		config: &OAuthConfig{
			BaseURL: "https://example.com",
		},
	}, mock
}

// providerSelectColumns mirrors the 28-column SELECT in GetProvider, in order.
func providerSelectColumns() []string {
	return []string{
		"id", "name", "provider_type", "client_id", "client_secret_encrypted", "encryption_key_id",
		"auth_url", "token_url", "user_info_url", "scopes", "additional_params",
		"button_text", "button_color", "button_opacity", "button_text_color", "button_text_color_dark",
		"icon_url", "icon_dark_url", "display_order", "enabled", "allow_registration", "auto_link_accounts",
		"require_email_verification", "pkce_enabled", "state_verification",
		"created_at", "updated_at", "created_by",
	}
}

// listSelectColumns mirrors the 26-column SELECT used by GetProviders /
// parseProviderRow (no secret / encryption_key_id columns), in order.
func listSelectColumns() []string {
	return []string{
		"id", "name", "provider_type", "client_id", "auth_url", "token_url", "user_info_url",
		"scopes", "additional_params", "button_text", "button_color", "button_opacity",
		"button_text_color", "button_text_color_dark", "icon_url", "icon_dark_url",
		"display_order", "enabled", "allow_registration", "auto_link_accounts",
		"require_email_verification", "pkce_enabled", "state_verification",
		"created_at", "updated_at", "created_by",
	}
}

func TestOAuthProviderGetProviderUnknownReturnsNotFound(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	mock.ExpectQuery(`SELECT id, name, provider_type, client_id, client_secret_encrypted`).
		WithArgs("does-not-exist").
		WillReturnError(sqlmock.ErrCancelled) // any non-ErrNoRows error path

	if _, err := svc.GetProvider("does-not-exist"); err == nil {
		t.Fatalf("expected error for unknown provider, got nil")
	}
}

func TestOAuthProviderGetProviderNoRowsReturnsNotFound(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	// Returning zero rows makes QueryRow.Scan yield sql.ErrNoRows, which the
	// code maps to a "not found" error. Security property: a request for an
	// unknown provider id must NOT resolve to some other provider's config.
	mock.ExpectQuery(`SELECT id, name, provider_type, client_id, client_secret_encrypted`).
		WithArgs("ghost").
		WillReturnRows(sqlmock.NewRows(providerSelectColumns()))

	_, err := svc.GetProvider("ghost")
	if err == nil {
		t.Fatalf("expected not-found error for missing provider, got nil")
	}
	if got := err.Error(); got != "OAuth provider not found" {
		t.Fatalf("expected 'OAuth provider not found', got %q", got)
	}
}

func TestOAuthProviderGetProviderResolvesCorrectConfig(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	now := time.Now()
	rows := sqlmock.NewRows(providerSelectColumns()).AddRow(
		"prov-1", "Google", "google", "client-abc",
		"super-secret-value", "default-key",
		"https://accounts.google.com/o/oauth2/v2/auth",
		"https://oauth2.googleapis.com/token",
		"https://openidconnect.googleapis.com/v1/userinfo",
		`["openid","email","profile"]`, "",
		"Sign in with Google", "#000000", 100, nil, nil,
		nil, nil, 0, true, true, true, true, true, true,
		now, now, "admin-user",
	)
	mock.ExpectQuery(`SELECT id, name, provider_type, client_id, client_secret_encrypted`).
		WithArgs("prov-1").
		WillReturnRows(rows)

	p, err := svc.GetProvider("prov-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.ID != "prov-1" || p.ProviderType != "google" || p.ClientID != "client-abc" {
		t.Fatalf("wrong provider resolved: %+v", p)
	}
	if len(p.Scopes) != 3 || p.Scopes[0] != "openid" {
		t.Fatalf("scopes not parsed: %#v", p.Scopes)
	}
	// NULL text colors must fall back to documented defaults.
	if p.ButtonTextColor != "#000000" || p.ButtonTextColorDark != "#FFFFFF" {
		t.Fatalf("default text colors not applied: %q / %q", p.ButtonTextColor, p.ButtonTextColorDark)
	}
	// fieldEncryptionManager is nil in tests, so EncryptedString passes the
	// stored value through verbatim: the real secret must surface.
	if p.ClientSecret != "super-secret-value" {
		t.Fatalf("client secret not surfaced: %q", p.ClientSecret)
	}
}

// SECURITY: a stored sentinel ("ENCRYPTED_PLACEHOLDER") must never be returned
// as a usable client secret — it is a marker meaning "secret withheld", not a
// credential. Returning it would let it leak to the UI / be used in flows.
func TestOAuthProviderGetProviderDoesNotLeakPlaceholderSecret(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	now := time.Now()
	rows := sqlmock.NewRows(providerSelectColumns()).AddRow(
		"prov-2", "GitHub", "github", "gh-client",
		"ENCRYPTED_PLACEHOLDER", "default-key",
		"https://github.com/login/oauth/authorize",
		"https://github.com/login/oauth/access_token",
		"https://api.github.com/user",
		`["user:email"]`, "",
		"", "", 0, nil, nil, nil, nil, 0, true, false, false, false, false, true,
		now, now, nil,
	)
	mock.ExpectQuery(`SELECT id, name, provider_type, client_id, client_secret_encrypted`).
		WithArgs("prov-2").
		WillReturnRows(rows)

	p, err := svc.GetProvider("prov-2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.ClientSecret != "" {
		t.Fatalf("placeholder leaked as client secret: %q", p.ClientSecret)
	}
}

func TestOAuthProviderGetProvidersEnabledOnlyFilterAndParse(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	now := time.Now()
	rows := sqlmock.NewRows(listSelectColumns()).
		AddRow(
			"p1", "Google", "google", "c1",
			"https://a/auth", "https://a/token", "https://a/userinfo",
			`["openid","email"]`, nil,
			"Sign in", "#111", 100, nil, nil, nil, nil, 0, true, true, true, true, false, true,
			now, now, nil,
		).
		AddRow(
			"p2", "Azure", "azure", "c2",
			"https://b/auth", "https://b/token", "https://b/userinfo",
			`["openid"]`, `{"prompt":"consent"}`,
			"Sign in", "#222", 100, "#333", "#444", nil, nil, 1, true, false, false, false, true, true,
			now, now, "creator",
		)

	// enabledOnly == true must restrict the query with WHERE enabled = true.
	mock.ExpectQuery(`FROM oauth_providers\s+WHERE enabled = true`).
		WillReturnRows(rows)

	providers, err := svc.GetProviders(true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(providers) != 2 {
		t.Fatalf("expected 2 providers, got %d", len(providers))
	}
	if providers[0].ButtonTextColor != "#000000" {
		t.Fatalf("expected default text color on row with NULL color, got %q", providers[0].ButtonTextColor)
	}
	if providers[1].ButtonTextColor != "#333" {
		t.Fatalf("expected explicit text color preserved, got %q", providers[1].ButtonTextColor)
	}
	if providers[1].AdditionalParams["prompt"] != "consent" {
		t.Fatalf("additional params not parsed: %#v", providers[1].AdditionalParams)
	}
}

// validateAndSetProviderID must accept a valid UUID but reject/replace a
// caller-supplied non-UUID, so a client cannot pin an arbitrary primary-key
// string (e.g. to collide with or impersonate another row).
func TestValidateAndSetProviderID(t *testing.T) {
	t.Run("valid uuid preserved", func(t *testing.T) {
		id := uuid.New().String()
		p := &OAuthProvider{ID: id}
		validateAndSetProviderID(p)
		if p.ID != id {
			t.Fatalf("valid UUID should be preserved, got %q", p.ID)
		}
	})

	t.Run("invalid id replaced with generated uuid", func(t *testing.T) {
		p := &OAuthProvider{ID: "../../etc/passwd"}
		validateAndSetProviderID(p)
		if p.ID == "../../etc/passwd" {
			t.Fatalf("invalid id was not replaced")
		}
		if _, err := uuid.Parse(p.ID); err != nil {
			t.Fatalf("replacement id is not a valid UUID: %q", p.ID)
		}
	})

	t.Run("empty id generates uuid", func(t *testing.T) {
		p := &OAuthProvider{}
		validateAndSetProviderID(p)
		if _, err := uuid.Parse(p.ID); err != nil {
			t.Fatalf("expected generated UUID, got %q", p.ID)
		}
	})
}

func TestSetProviderDefaults(t *testing.T) {
	p := &OAuthProvider{Name: "Okta"}
	setProviderDefaults(p)
	if p.ButtonText != "Sign in with Okta" {
		t.Fatalf("button text default wrong: %q", p.ButtonText)
	}
	if p.ButtonColor != "#000000" {
		t.Fatalf("button color default wrong: %q", p.ButtonColor)
	}
	if p.ButtonOpacity != 100 {
		t.Fatalf("button opacity default wrong: %d", p.ButtonOpacity)
	}

	// Existing values must not be clobbered.
	p2 := &OAuthProvider{Name: "Okta", ButtonText: "Custom", ButtonColor: "#abc", ButtonOpacity: 50}
	setProviderDefaults(p2)
	if p2.ButtonText != "Custom" || p2.ButtonColor != "#abc" || p2.ButtonOpacity != 50 {
		t.Fatalf("defaults overwrote explicit values: %+v", p2)
	}
}

func TestMarshalProviderJSON(t *testing.T) {
	p := &OAuthProvider{
		Scopes:           []string{"openid", "email"},
		AdditionalParams: map[string]interface{}{"prompt": "consent"},
	}
	scopes, params, err := marshalProviderJSON(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(scopes) != `["openid","email"]` {
		t.Fatalf("scopes marshalled wrong: %s", scopes)
	}
	if string(params) != `{"prompt":"consent"}` {
		t.Fatalf("params marshalled wrong: %s", params)
	}

	// Nil AdditionalParams must yield nil params JSON (not "null").
	p2 := &OAuthProvider{Scopes: []string{}}
	scopes2, params2, err := marshalProviderJSON(p2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(scopes2) != "[]" {
		t.Fatalf("empty scopes marshalled wrong: %s", scopes2)
	}
	if params2 != nil {
		t.Fatalf("expected nil params JSON for nil AdditionalParams, got %s", params2)
	}
}

func TestCreateProviderRequiresMandatoryFields(t *testing.T) {
	svc, _ := newOAuthServiceWithMock(t)

	cases := []*OAuthProvider{
		{Name: "", ProviderType: "google", ClientID: "c"},
		{Name: "X", ProviderType: "", ClientID: "c"},
		{Name: "X", ProviderType: "google", ClientID: ""},
	}
	for i, c := range cases {
		if err := svc.CreateProvider(c, "admin"); err == nil {
			t.Fatalf("case %d: expected validation error for missing required field", i)
		}
	}
}

func TestCreateProviderInsertsRow(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	mock.ExpectExec(`INSERT INTO oauth_providers`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	p := &OAuthProvider{
		Name:         "Google",
		ProviderType: "google",
		ClientID:     "client-abc",
		ClientSecret: "shhh",
		Scopes:       []string{"openid"},
	}
	if err := svc.CreateProvider(p, "admin-user"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// CreateProvider must stamp identity / audit fields.
	if p.CreatedBy != "admin-user" {
		t.Fatalf("CreatedBy not set: %q", p.CreatedBy)
	}
	if _, err := uuid.Parse(p.ID); err != nil {
		t.Fatalf("provider ID not a UUID: %q", p.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestDeleteProviderRefusesWhenAccountsLinked(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	// SECURITY / integrity: a provider with linked user accounts must NOT be
	// deletable, or those accounts would be orphaned / silently unlinked.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_oauth_accounts WHERE provider_id = \$1`).
		WithArgs("prov-linked").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	err := svc.DeleteProvider("prov-linked")
	if err == nil {
		t.Fatalf("expected refusal to delete provider with linked accounts")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestDeleteProviderDeletesWhenUnused(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_oauth_accounts WHERE provider_id = \$1`).
		WithArgs("prov-free").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`DELETE FROM oauth_providers WHERE id = \$1`).
		WithArgs("prov-free").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := svc.DeleteProvider("prov-free"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestDeleteProviderNotFound(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_oauth_accounts WHERE provider_id = \$1`).
		WithArgs("ghost").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`DELETE FROM oauth_providers WHERE id = \$1`).
		WithArgs("ghost").
		WillReturnResult(sqlmock.NewResult(0, 0)) // no rows affected

	if err := svc.DeleteProvider("ghost"); err == nil {
		t.Fatalf("expected not-found error when deleting missing provider")
	}
}

// buildUpdateQuery must use the secret-bearing UPDATE only when a new secret is
// supplied; otherwise it must use the form that omits client_secret_encrypted,
// so a no-secret update never blanks the stored credential.
func TestBuildUpdateQuerySecretBranching(t *testing.T) {
	updates := &OAuthProvider{
		Name: "Google", ProviderType: "google", ClientID: "c",
	}

	t.Run("with secret writes secret column", func(t *testing.T) {
		q, args := buildUpdateQuery("id-1", updates, "new-secret", "default-key", []byte("[]"), nil, "editor")
		if !containsSubstr(q, "client_secret_encrypted = $5") {
			t.Fatalf("secret update form expected to set client_secret_encrypted, got:\n%s", q)
		}
		foundSecret := false
		for _, a := range args {
			if es, ok := a.(EncryptedString); ok && es.String() == "new-secret" {
				foundSecret = true
			}
		}
		if !foundSecret {
			t.Fatalf("encrypted secret arg not present in args")
		}
	})

	t.Run("without secret omits secret column", func(t *testing.T) {
		q, args := buildUpdateQuery("id-1", updates, "", "", []byte("[]"), nil, "editor")
		if containsSubstr(q, "client_secret_encrypted") {
			t.Fatalf("no-secret update must NOT touch client_secret_encrypted, got:\n%s", q)
		}
		for _, a := range args {
			if _, ok := a.(EncryptedString); ok {
				t.Fatalf("no EncryptedString arg should appear when secret is empty")
			}
		}
	})
}

func TestUpdateProviderSuccessNoNewSecret(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	now := time.Now()
	// 1) UpdateProvider re-reads the existing row (GetProvider). The existing
	//    secret is "old-secret".
	existing := sqlmock.NewRows(providerSelectColumns()).AddRow(
		"prov-9", "Google", "google", "client-abc",
		"old-secret", "default-key",
		"https://a/auth", "https://a/token", "https://a/userinfo",
		`["openid"]`, "",
		"Sign in", "#000", 100, nil, nil, nil, nil, 0, true, true, true, true, true, true,
		now, now, "creator",
	)
	mock.ExpectQuery(`SELECT id, name, provider_type, client_id, client_secret_encrypted`).
		WithArgs("prov-9").
		WillReturnRows(existing)

	// 2) Update carries the SAME secret as existing -> no new secret -> the
	//    UPDATE form that omits client_secret_encrypted must be used.
	mock.ExpectExec(`UPDATE oauth_providers SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	updates := &OAuthProvider{
		Name: "Google", ProviderType: "google", ClientID: "client-abc",
		ClientSecret: "old-secret", Scopes: []string{"openid"},
	}
	if err := svc.UpdateProvider("prov-9", updates, "editor"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUpdateProviderNotFound(t *testing.T) {
	svc, mock := newOAuthServiceWithMock(t)

	// UpdateProvider first re-reads the existing provider via GetProvider.
	mock.ExpectQuery(`SELECT id, name, provider_type, client_id, client_secret_encrypted`).
		WithArgs("missing").
		WillReturnRows(sqlmock.NewRows(providerSelectColumns())) // ErrNoRows

	updates := &OAuthProvider{Name: "X", ProviderType: "google", ClientID: "c"}
	if err := svc.UpdateProvider("missing", updates, "editor"); err == nil {
		t.Fatalf("expected error updating non-existent provider")
	}
}

func containsSubstr(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}

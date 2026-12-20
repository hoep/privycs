package main

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeJWTStore records the stored secret instead of writing a file.
type fakeJWTStore struct {
	stored string
	err    error
}

func (f *fakeJWTStore) persist(secret string) error {
	if f.err != nil {
		return f.err
	}
	f.stored = secret
	return nil
}

func useFakeJWTStore(t *testing.T, f *fakeJWTStore) {
	t.Helper()
	testJWTSecretStore = f
	t.Cleanup(func() { testJWTSecretStore = nil })
}

// rotFixture builds a test secret at run time (not a credential).
func rotFixture(prefix string) string {
	return prefix + "-" + strings.Repeat("Qz8-", 10)
}

func newRotationFixture(t *testing.T, secret string) (*SecurityRotationAPI, *AuthManager, *JWTManager) {
	t.Helper()
	am := NewAuthManager(func() *sql.DB { return nil })
	am.setJWTSecret(secret)
	jm := NewJWTManager(secret, 15*time.Minute)
	t.Cleanup(jm.Stop)
	api := &SecurityRotationAPI{
		gateway:           &Gateway{authManager: am},
		jwtManager:        jm,
		securityValidator: NewSecurityValidator(),
	}
	return api, am, jm
}

func TestJWTStore_RefusedUnderTestWithoutFake(t *testing.T) {
	if _, err := jwtStore(); err == nil {
		t.Fatal("jwtStore must refuse under go test without a fake store")
	}
}

func TestApplyJWTSecretRotation_StoreFailureChangesNothing(t *testing.T) {
	oldSecret := rotFixture("Old")
	api, am, jm := newRotationFixture(t, oldSecret)
	useFakeJWTStore(t, &fakeJWTStore{err: errors.New("read-only")})

	if _, err := api.applyJWTSecretRotation(t.Context(), rotFixture("New")); err == nil {
		t.Fatal("expected the store error")
	}
	if got := string(am.authService.signingKey()); got != oldSecret {
		t.Error("login signer changed although storing failed")
	}
	tok, err := jm.GenerateToken("u1", "a@example.invalid", "admin", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewJWTManager(oldSecret, 0).ValidateToken(tok); err != nil {
		t.Error("JWT manager changed although storing failed")
	}
}

func TestApplyJWTSecretRotation_SwitchesBothSignersWithoutOverlap(t *testing.T) {
	oldSecret, newSecret := rotFixture("Old"), rotFixture("New")
	api, am, jm := newRotationFixture(t, oldSecret)
	store := &fakeJWTStore{}
	useFakeJWTStore(t, store)

	user := &User{ID: "u1", Email: "a@example.invalid", Role: "admin"}
	oldLogin, err := am.authService.GenerateIntermediateToken(user, "127.0.0.1", "test")
	if err != nil {
		t.Fatal(err)
	}
	oldOAuth, err := jm.GenerateToken("u1", user.Email, user.Role, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	revoked, err := api.applyJWTSecretRotation(t.Context(), newSecret)
	if err != nil {
		t.Fatalf("rotation failed: %v", err)
	}
	if revoked {
		t.Error("an uninitialized auth manager cannot have revoked sessions")
	}
	if store.stored != newSecret {
		t.Error("new secret was not stored for the next start")
	}
	if got := string(am.authService.signingKey()); got != newSecret {
		t.Error("login signer still uses the old secret")
	}
	if _, err := am.authService.ValidateToken(t.Context(), oldLogin); err == nil {
		t.Error("login token signed with the old secret still validates")
	}
	// The JWT manager is the fallback checker: it must not accept the old
	// secret during an overlap window, or old login tokens would pass there.
	if _, err := jm.ValidateToken(oldLogin); err == nil {
		t.Error("JWT manager accepts an old login token")
	}
	if _, err := jm.ValidateToken(oldOAuth); err == nil {
		t.Error("JWT manager accepts an old OAuth token")
	}
	newLogin, err := am.authService.GenerateIntermediateToken(user, "127.0.0.1", "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := am.authService.ValidateToken(t.Context(), newLogin); err != nil {
		t.Errorf("token signed after the rotation does not validate: %v", err)
	}
}

func TestReplaceSecret_RejectsShortOrEmpty(t *testing.T) {
	jm := NewJWTManager(rotFixture("Old"), time.Minute)
	t.Cleanup(jm.Stop)
	for _, s := range []string{"", "short"} {
		if err := jm.ReplaceSecret(s); err == nil {
			t.Errorf("ReplaceSecret(%q) must fail", s)
		}
	}
}

func TestRotateJWTSecret_GenerateNeverReturnsSecret(t *testing.T) {
	api, am, _ := newRotationFixture(t, rotFixture("Old"))
	store := &fakeJWTStore{}
	useFakeJWTStore(t, store)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/security/rotate/jwt-secret", bytes.NewBufferString(`{"generate":true}`))
	req = req.WithContext(secRotClaimsCtx(req.Context()))
	w := httptest.NewRecorder()
	api.RotateJWTSecret(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if len(store.stored) < 64 {
		t.Fatalf("generated secret too short: %d", len(store.stored))
	}
	if strings.Contains(w.Body.String(), store.stored) {
		t.Error("response contains the generated secret")
	}
	if string(am.authService.signingKey()) != store.stored {
		t.Error("login signer does not use the generated secret")
	}
}

func TestSecretsEnvStore_JWTKeyLeavesOtherLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets.env")
	other := dbPasswordEnv + "=" + rotFixture("Db")
	if err := os.WriteFile(path, []byte("# header\n"+jwtSecretEnv+"="+rotFixture("Old")+"\n"+other+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(jwtSecretEnv, rotFixture("Old"))

	newSecret := rotFixture("New")
	st := secretsEnvJWTStore{secretsEnvPasswordStore{path: path, key: jwtSecretEnv}}
	if err := st.persist(newSecret); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), jwtSecretEnv+"="+newSecret+"\n") {
		t.Error("JWT line not replaced")
	}
	if !strings.Contains(string(data), other) || !strings.HasPrefix(string(data), "# header\n") {
		t.Error("other lines changed")
	}
	if os.Getenv(jwtSecretEnv) != newSecret {
		t.Error("process environment not updated")
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0600 {
		t.Errorf("file mode changed: %v", fi.Mode())
	}
}

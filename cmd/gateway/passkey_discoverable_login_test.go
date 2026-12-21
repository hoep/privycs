package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
)

// discoverableFixture is one registered passkey (P-256) owned by userID, and a
// PasskeyService whose DB returns it.
type discoverableFixture struct {
	ps     *PasskeyService
	mock   sqlmock.Sqlmock
	key    *ecdsa.PrivateKey
	rawID  []byte
	userID string
}

func newDiscoverableFixture(t *testing.T) *discoverableFixture {
	t.Helper()
	ps, mock := p3PassUserService(t)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	return &discoverableFixture{ps: ps, mock: mock, key: key,
		rawID: []byte("credential-raw-id-0001"), userID: "user-passkey-1"}
}

func (f *discoverableFixture) coseKey(t *testing.T) []byte {
	t.Helper()
	pub := f.key.PublicKey
	x, y := make([]byte, 32), make([]byte, 32)
	pub.X.FillBytes(x)
	pub.Y.FillBytes(y)
	b, err := webauthncbor.Marshal(webauthncose.EC2PublicKeyData{
		PublicKeyData: webauthncose.PublicKeyData{KeyType: int64(webauthncose.EllipticKey), Algorithm: int64(webauthncose.AlgES256)},
		Curve:         1, XCoord: x, YCoord: y,
	})
	if err != nil {
		t.Fatalf("cbor: %v", err)
	}
	return b
}

// expectCredentialLookup mocks getUserByCredentialID and CreateWebAuthnUser.
func (f *discoverableFixture) expectCredentialLookup(t *testing.T) {
	stored := base64.URLEncoding.EncodeToString(f.rawID)
	now := time.Now()
	f.mock.ExpectQuery(`FROM user_passkeys up`).WillReturnRows(sqlmock.NewRows([]string{
		"user_id", "credential_id", "public_key", "aaguid", "sign_count", "name",
		"id", "email", "first_name", "last_name", "role", "created_at", "updated_at",
	}).AddRow(f.userID, stored, f.coseKey(t), "00000000-0000-0000-0000-000000000000", 0, "key",
		f.userID, "owner@example.test", "Pass", "Key", "admin", now, now))
	f.mock.ExpectQuery(`FROM user_passkeys`).WithArgs(f.userID).WillReturnRows(
		sqlmock.NewRows([]string{"credential_id", "public_key", "aaguid", "sign_count"}).
			AddRow(stored, f.coseKey(t), "00000000-0000-0000-0000-000000000000", 0))
}

// assertion builds the browser's response to the session's challenge.
// forge=true signs with a different key, as an attacker without the passkey
// would have to.
func (f *discoverableFixture) assertion(t *testing.T, challenge string, forge bool) map[string]interface{} {
	t.Helper()
	b64 := base64.RawURLEncoding.EncodeToString
	clientData, _ := json.Marshal(map[string]string{
		"type": "webauthn.get", "challenge": challenge, "origin": "http://localhost:8080",
	})
	rpHash := sha256.Sum256([]byte("localhost"))
	authData := append(rpHash[:], 0x05) // user present + user verified
	authData = binary.BigEndian.AppendUint32(authData, 1)
	clientHash := sha256.Sum256(clientData)
	signer := f.key
	if forge {
		signer, _ = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	}
	sig, err := ecdsa.SignASN1(rand.Reader, signer, sha256Sum(append(append([]byte{}, authData...), clientHash[:]...)))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return map[string]interface{}{
		"id": b64(f.rawID), "rawId": b64(f.rawID), "type": "public-key",
		"response": map[string]interface{}{
			"clientDataJSON":    b64(clientData),
			"authenticatorData": b64(authData),
			"signature":         b64(sig),
			"userHandle":        b64([]byte(f.userID)),
		},
	}
}

func sha256Sum(b []byte) []byte { h := sha256.Sum256(b); return h[:] }

func TestFinishDiscoverableLogin_ValidSignatureReturnsOwner(t *testing.T) {
	f := newDiscoverableFixture(t)
	opts, sessionID, err := f.ps.BeginDiscoverableLogin()
	if err != nil {
		t.Fatalf("BeginDiscoverableLogin: %v", err)
	}
	f.expectCredentialLookup(t)
	f.mock.ExpectExec(`UPDATE user_passkeys SET sign_count`).WillReturnResult(sqlmock.NewResult(0, 1))
	f.mock.ExpectExec(`UPDATE user_passkeys SET last_used`).WillReturnResult(sqlmock.NewResult(0, 1))

	user, err := f.ps.FinishDiscoverableLogin(context.Background(), sessionID,
		f.assertion(t, opts.Response.Challenge.String(), false))
	if err != nil {
		t.Fatalf("valid assertion rejected: %v", err)
	}
	if user.ID != f.userID {
		t.Fatalf("owner = %q, want %q", user.ID, f.userID)
	}
}

// The bug this guards: the finish step accepted any request that named a
// known credential ID, without checking the signature.
func TestFinishDiscoverableLogin_ForgedSignatureRejected(t *testing.T) {
	f := newDiscoverableFixture(t)
	opts, sessionID, err := f.ps.BeginDiscoverableLogin()
	if err != nil {
		t.Fatalf("BeginDiscoverableLogin: %v", err)
	}
	f.expectCredentialLookup(t)

	user, err := f.ps.FinishDiscoverableLogin(context.Background(), sessionID,
		f.assertion(t, opts.Response.Challenge.String(), true))
	if err == nil || user != nil {
		t.Fatalf("forged assertion accepted: user=%v err=%v", user, err)
	}
}

func TestFinishDiscoverableLogin_CredentialIDAloneRejected(t *testing.T) {
	f := newDiscoverableFixture(t)
	_, sessionID, err := f.ps.BeginDiscoverableLogin()
	if err != nil {
		t.Fatalf("BeginDiscoverableLogin: %v", err)
	}
	user, err := f.ps.FinishDiscoverableLogin(context.Background(), sessionID,
		map[string]interface{}{"id": base64.RawURLEncoding.EncodeToString(f.rawID)})
	if err == nil || user != nil {
		t.Fatalf("credential id without assertion accepted: user=%v err=%v", user, err)
	}
}

func TestFinishDiscoverableLogin_SessionIsSingleUse(t *testing.T) {
	f := newDiscoverableFixture(t)
	opts, sessionID, err := f.ps.BeginDiscoverableLogin()
	if err != nil {
		t.Fatalf("BeginDiscoverableLogin: %v", err)
	}
	f.expectCredentialLookup(t)
	f.mock.ExpectExec(`UPDATE user_passkeys SET sign_count`).WillReturnResult(sqlmock.NewResult(0, 1))
	f.mock.ExpectExec(`UPDATE user_passkeys SET last_used`).WillReturnResult(sqlmock.NewResult(0, 1))
	cred := f.assertion(t, opts.Response.Challenge.String(), false)
	if _, err := f.ps.FinishDiscoverableLogin(context.Background(), sessionID, cred); err != nil {
		t.Fatalf("first use rejected: %v", err)
	}
	if _, err := f.ps.FinishDiscoverableLogin(context.Background(), sessionID, cred); err == nil {
		t.Fatal("replayed assertion accepted")
	}
}

func TestFinishDiscoverableLogin_ExpiredSessionRejected(t *testing.T) {
	f := newDiscoverableFixture(t)
	opts, sessionID, err := f.ps.BeginDiscoverableLogin()
	if err != nil {
		t.Fatalf("BeginDiscoverableLogin: %v", err)
	}
	session, _ := f.ps.getLoginSession(sessionID)
	session.Expires = time.Now().Add(-time.Second)
	if _, err := f.ps.FinishDiscoverableLogin(context.Background(), sessionID,
		f.assertion(t, opts.Response.Challenge.String(), false)); err == nil {
		t.Fatal("expired session accepted")
	}
}

// The handler must answer 401 and issue no token for a forged assertion.
func TestFinishPasskeyLoginHandler_ForgedUsernamelessGetsNoToken(t *testing.T) {
	f := newDiscoverableFixture(t)
	opts, sessionID, err := f.ps.BeginDiscoverableLogin()
	if err != nil {
		t.Fatalf("BeginDiscoverableLogin: %v", err)
	}
	f.expectCredentialLookup(t)
	body, _ := json.Marshal(map[string]interface{}{
		"usernameless": true, "session_id": sessionID,
		"credential": f.assertion(t, opts.Response.Challenge.String(), true),
	})
	api := &PasskeyAPI{passkeyService: f.ps, gateway: f.ps.gateway}
	rec := httptest.NewRecorder()
	api.FinishPasskeyLogin(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/passkey/login/finish", strings.NewReader(string(body))))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "token") {
		t.Fatalf("response carries a token: %s", rec.Body.String())
	}
}

package main

// Coverage tests for ipsec_mobile_profiles_api.go (Phase F-112).
//
// Targets:
//   effectiveServerNetworks                   -- pure helper (precedence rule)
//   HandleDownloadIPSecIOSProfile             -- bad connection id
//   HandleDownloadIPSecAndroidProfile         -- bad connection id
//   HandleDownloadIPSecLinuxProfile           -- bad connection id
//   HandleDownloadIPSecPKCS12                 -- bad connection id
//   HandleDownloadIPSecWindowsProfile         -- bad connection id
//   HandleDownloadIPSecWindowsEAPProfile      -- bad connection id

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/services"
)

// =========================================================================
// effectiveServerNetworks -- precedence rule
// =========================================================================

// REGRESSION GUARD: ServerNetworks takes precedence over PushRoutes.
// Pinned because the iOS / Android profile generators rely on
// "explicit server_networks > fallback push_routes" so an operator
// override always wins. Reordering this would silently push the wrong
// split-tunnel list to mobile clients.
func TestEffectiveServerNetworks_ServerNetworksWinOverPushRoutes(t *testing.T) {
	t.Parallel()
	d := &connectionProfileData{
		ServerNetworks: []string{"10.0.0.0/8"},
		PushRoutes:     []string{"192.168.0.0/16"},
	}
	got := d.effectiveServerNetworks()
	if len(got) != 1 || got[0] != "10.0.0.0/8" {
		t.Errorf("expected [10.0.0.0/8], got %v", got)
	}
}

func TestEffectiveServerNetworks_FallsBackToPushRoutes(t *testing.T) {
	t.Parallel()
	d := &connectionProfileData{
		PushRoutes: []string{"192.168.0.0/16", "172.16.0.0/12"},
	}
	got := d.effectiveServerNetworks()
	if len(got) != 2 {
		t.Errorf("expected 2 push_routes, got %v", got)
	}
}

func TestEffectiveServerNetworks_BothEmptyReturnsEmpty(t *testing.T) {
	t.Parallel()
	d := &connectionProfileData{}
	got := d.effectiveServerNetworks()
	if len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}
}

// =========================================================================
// HandleDownloadIPSec*Profile -- bad connection id
// =========================================================================

func newMobileProfileRouter(method, path string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc(path, handler).Methods(method)
	return r
}

func TestHandleDownloadIPSecIOSProfile_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/mobileconfig/ios",
		gw.HandleDownloadIPSecIOSProfile)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/mobileconfig/ios", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid connection ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleDownloadIPSecAndroidProfile_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/profile/android",
		gw.HandleDownloadIPSecAndroidProfile)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/profile/android", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDownloadIPSecLinuxProfile_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/profile/linux",
		gw.HandleDownloadIPSecLinuxProfile)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/profile/linux", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDownloadIPSecPKCS12_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/pkcs12",
		gw.HandleDownloadIPSecPKCS12)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/pkcs12", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDownloadIPSecWindowsProfile_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/profile/windows",
		gw.HandleDownloadIPSecWindowsProfile)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/profile/windows", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDownloadIPSecWindowsEAPProfile_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/profile/windows-eap",
		gw.HandleDownloadIPSecWindowsEAPProfile)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/profile/windows-eap", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// TestMP_* -- security-critical pure logic + end-to-end profile generation.
//
// These exercise the trust-anchor selection (serverTrustCAPEM), the
// hostname->IP resolution gate (resolveToIP), the null unwrap (nullStr),
// the Windows CIDR de-dup (mergeUniqueCIDRs), the PKCS#12 packaging
// (generatePKCS12ForConnectionWithOptions), and a full iOS .mobileconfig
// build asserting the embedded server address, RemoteIdentifier, CA cert,
// deterministic UUIDs, and -- crucially -- that the standalone iOS profile
// never embeds a raw client PRIVATE KEY in cleartext (it must travel only
// inside the encrypted P12).
// =========================================================================

// --- test fixtures: a real self-signed cert + key + a distinct "CA" cert ---

// mpTestCertKey returns a freshly generated PEM cert + matching RSA private
// key. The private-key PEM carries a sentinel marker we can grep for to prove
// the iOS profile never leaks it in cleartext.
func mpTestCertKey(t *testing.T, cn string) (certPEM, keyPEM string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("CreateCertificate: %v", err)
	}
	certPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	keyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	return certPEM, keyPEM
}

// --- serverTrustCAPEM: trust-anchor selection (SECURITY) ---

func TestMP_ServerTrustCAPEM_SelfSigned_AlwaysPrivycsCA(t *testing.T) {
	t.Parallel()
	d := &connectionProfileData{
		CACertPEM:        "PRIVYCS-CA-PEM",
		PublicCertDomain: "", // self-signed interface
	}
	// Self-signed: BOTH Apple and strongSwan profiles pin the Privycs CA.
	if got := d.serverTrustCAPEM(true); got != "PRIVYCS-CA-PEM" {
		t.Errorf("apple self-signed: expected Privycs CA, got %q", got)
	}
	if got := d.serverTrustCAPEM(false); got != "PRIVYCS-CA-PEM" {
		t.Errorf("strongSwan self-signed: expected Privycs CA, got %q", got)
	}
}

// SECURITY: a public-cert (Let's Encrypt) interface MUST NOT pin the private
// Privycs CA into the Apple profile -- Apple validates via the system store and
// would reject a pinned private CA, breaking trust. Apple must get an empty
// anchor; strongSwan clients must get the LE chain (they do not fall back to
// the OS store).
func TestMP_ServerTrustCAPEM_PublicCert_AppleEmpty_StrongSwanChain(t *testing.T) {
	t.Parallel()
	d := &connectionProfileData{
		CACertPEM:          "PRIVYCS-CA-PEM",
		PublicCertDomain:   "ips.example.com",
		PublicCertChainPEM: "LE-CHAIN-PEM",
	}
	if got := d.serverTrustCAPEM(true); got != "" {
		t.Errorf("SECURITY: apple public-cert must pin NO CA (system store), got %q", got)
	}
	if got := d.serverTrustCAPEM(false); got != "LE-CHAIN-PEM" {
		t.Errorf("strongSwan public-cert must embed LE chain, got %q", got)
	}
}

// --- nullStr ---

func TestMP_NullStr(t *testing.T) {
	t.Parallel()
	if got := nullStr(sql.NullString{String: "hello", Valid: true}); got != "hello" {
		t.Errorf("valid: got %q", got)
	}
	if got := nullStr(sql.NullString{String: "ignored", Valid: false}); got != "" {
		t.Errorf("invalid: expected empty, got %q", got)
	}
}

// --- resolveToIP: the hostname->IP gate for iOS profiles ---

func TestMP_ResolveToIP_AlreadyIPv4_ReturnedVerbatim(t *testing.T) {
	t.Parallel()
	if got := resolveToIP("203.0.113.7"); got != "203.0.113.7" {
		t.Errorf("ipv4 passthrough: got %q", got)
	}
}

func TestMP_ResolveToIP_AlreadyIPv6_ReturnedVerbatim(t *testing.T) {
	t.Parallel()
	if got := resolveToIP("2001:db8::1"); got != "2001:db8::1" {
		t.Errorf("ipv6 passthrough: got %q", got)
	}
}

func TestMP_ResolveToIP_Empty(t *testing.T) {
	t.Parallel()
	if got := resolveToIP(""); got != "" {
		t.Errorf("empty: got %q", got)
	}
}

func TestMP_ResolveToIP_Localhost(t *testing.T) {
	t.Parallel()
	// "localhost" resolves on every platform via the hosts file (no network).
	got := resolveToIP("localhost")
	if got == "" {
		t.Skip("localhost did not resolve in this sandbox; skipping")
	}
	if net.ParseIP(got) == nil {
		t.Errorf("resolveToIP(localhost) returned non-IP %q", got)
	}
}

func TestMP_ResolveToIP_UnresolvableReturnsEmpty(t *testing.T) {
	t.Parallel()
	// A syntactically-valid but non-resolvable name must yield "" (NOT the
	// hostname) so the caller falls back to the FQDN rather than shipping a
	// bogus RemoteAddress.
	got := resolveToIP("this-host-does-not-exist.invalid")
	if got != "" {
		t.Errorf("unresolvable name should return empty, got %q", got)
	}
}

// --- mergeUniqueCIDRs (Windows exclude-list folding) ---

func TestMP_MergeUniqueCIDRs_DedupAndOrder(t *testing.T) {
	t.Parallel()
	got := mergeUniqueCIDRs(
		[]string{"10.0.0.0/8", " 192.168.0.0/16 ", ""},
		[]string{"192.168.0.0/16", "172.16.0.0/12", "  "},
	)
	want := []string{"10.0.0.0/8", "192.168.0.0/16", "172.16.0.0/12"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("index %d: got %q want %q", i, got[i], want[i])
		}
	}
}

func TestMP_MergeUniqueCIDRs_AllEmpty(t *testing.T) {
	t.Parallel()
	if got := mergeUniqueCIDRs(nil, []string{"", "  "}); len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}
}

// --- generatePKCS12ForConnectionWithOptions (packaging) ---

func TestMP_GeneratePKCS12_MissingDataRejected(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// Missing key.
	if _, _, err := g.generatePKCS12ForConnectionWithOptions(
		&connectionProfileData{CertPEM: "x", CACertPEM: "y"}, PKCS12LegacyDES, true); err == nil {
		t.Error("expected error for missing key")
	}
	// Missing cert.
	if _, _, err := g.generatePKCS12ForConnectionWithOptions(
		&connectionProfileData{KeyPEM: "x", CACertPEM: "y"}, PKCS12LegacyDES, true); err == nil {
		t.Error("expected error for missing cert")
	}
	// Missing CA.
	if _, _, err := g.generatePKCS12ForConnectionWithOptions(
		&connectionProfileData{CertPEM: "x", KeyPEM: "y"}, PKCS12LegacyDES, true); err == nil {
		t.Error("expected error for missing CA")
	}
}

func TestMP_GeneratePKCS12_HappyRandomPassword(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	cert, key := mpTestCertKey(t, "client-1")
	caCert, _ := mpTestCertKey(t, "Privycs CA")
	data := &connectionProfileData{CertPEM: cert, KeyPEM: key, CACertPEM: caCert}

	p12a, pwA, err := g.generatePKCS12ForConnectionWithOptions(data, PKCS12LegacyDES, true)
	if err != nil {
		t.Fatalf("generate p12: %v", err)
	}
	if len(p12a) == 0 || pwA == "" {
		t.Fatal("empty p12 or password")
	}
	// SECURITY: the password is random per bundle -- a second call must NOT
	// reuse it, or one scraped .sswan would decrypt every other user's bundle.
	_, pwB, err := g.generatePKCS12ForConnectionWithOptions(data, PKCS12LegacyDES, true)
	if err != nil {
		t.Fatalf("generate p12 (2nd): %v", err)
	}
	if pwA == pwB {
		t.Error("SECURITY: PKCS#12 password is not randomized per bundle")
	}
}

// --- end-to-end iOS .mobileconfig generation (SECURITY-critical assertions) ---

// TestMP_IOSProfile_EndToEnd builds a real iOS .mobileconfig the same way the
// handler does (PKCS#12 -> buildMobileProfileParams -> GenerateIOSMobileConfig)
// and asserts the security-load-bearing facts:
//   - RemoteAddress (server the client dials) is the resolved address we passed
//   - RemoteIdentifier == the server's IKE identity (cert-SAN match for trust)
//   - the Privycs CA DER is embedded as the trust-root payload
//   - deterministic UUIDs are stable across re-generation (reinstall replaces)
//   - the client PRIVATE KEY is NOT present in cleartext PEM in the profile
func TestMP_IOSProfile_EndToEnd(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	clientCert, clientKey := mpTestCertKey(t, "alice")
	caCertPEM, _ := mpTestCertKey(t, "Privycs Root CA")

	data := &connectionProfileData{
		ConnectionName: "alice-laptop",
		CertPEM:        clientCert,
		KeyPEM:         clientKey,
		CACertPEM:      caCertPEM,
		CACName:        "Privycs Root CA",
		CAKeyType:      "rsa",
	}

	p12, pw, err := g.generatePKCS12ForConnection(data, PKCS12LegacyDES)
	if err != nil {
		t.Fatalf("pkcs12: %v", err)
	}

	const serverAddr = "198.51.100.10" // already-IP -> resolveToIP returns verbatim
	const remoteID = "ips.example.com" // server IKE identity (cert SAN)

	build := func() []byte {
		params := buildMobileProfileParams(
			data.ConnectionName, serverAddr, remoteID, "alice@example.com",
			"", "", p12, pw, nil, "Privycs", data.serverTrustCAPEM(true),
			data.CAKeyType, nil, nil, nil,
		)
		params.DoTServerName = remoteID
		out, gErr := services.GenerateIOSMobileConfig(params, data.CACName)
		if gErr != nil {
			t.Fatalf("GenerateIOSMobileConfig: %v", gErr)
		}
		return out
	}

	profile := build()
	s := string(profile)

	// 1. server address the client dials
	if !strings.Contains(s, "<key>RemoteAddress</key>") ||
		!strings.Contains(s, "<string>"+serverAddr+"</string>") {
		t.Errorf("profile missing RemoteAddress=%s", serverAddr)
	}
	// 2. RemoteIdentifier == server IKE identity (must match cert SAN for trust)
	if !strings.Contains(s, "<key>RemoteIdentifier</key>") ||
		!strings.Contains(s, "<string>"+remoteID+"</string>") {
		t.Errorf("SECURITY: profile RemoteIdentifier must equal server IKE id %q", remoteID)
	}
	// 3. Privycs CA DER embedded as trust root.
	block, _ := pem.Decode([]byte(caCertPEM))
	if block == nil {
		t.Fatal("could not decode test CA PEM")
	}
	caDERB64 := base64.StdEncoding.EncodeToString(block.Bytes)
	if !strings.Contains(s, caDERB64) {
		t.Error("profile does not embed the Privycs CA trust root (DER base64)")
	}
	// 4. P12 embedded as base64.
	if !strings.Contains(s, base64.StdEncoding.EncodeToString(p12)) {
		t.Error("profile does not embed the client PKCS#12 bundle")
	}

	// 5. SECURITY: the raw client private key must NEVER appear in cleartext.
	// It must travel only inside the encrypted P12, never as a PEM block.
	for _, marker := range []string{
		"-----BEGIN RSA PRIVATE KEY-----",
		"-----BEGIN PRIVATE KEY-----",
		"-----BEGIN EC PRIVATE KEY-----",
	} {
		if strings.Contains(s, marker) {
			t.Errorf("SECURITY: iOS profile leaks a cleartext private key (%q)", marker)
		}
	}
	// And the base64 of the raw key PEM must not be embedded either.
	if strings.Contains(s, base64.StdEncoding.EncodeToString([]byte(clientKey))) {
		t.Error("SECURITY: iOS profile embeds the raw client key PEM in base64")
	}

	// 6. deterministic UUIDs: same connection name -> byte-identical profile,
	// so a reinstall REPLACES the old profile instead of stacking duplicates.
	if again := build(); string(again) != s {
		t.Error("iOS profile is not deterministic for the same connection name (reinstall would duplicate)")
	}
}

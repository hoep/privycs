package main

import (
	"context"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// These tests exercise the pure / early-return branches of
// site_to_site_wizard_deploy.go that do NOT require a live agent WebSocket
// connection, a real goroutine/timer loop, or a database. Every identifier is
// prefixed with UcS2sDeploy for collision-free merge.

// UcS2sDeployHandler returns a handler with a nil gateway. The branches under
// test here return before ever dereferencing h.gateway.
func UcS2sDeployHandler() *SiteToSiteWizardHandler {
	return &SiteToSiteWizardHandler{}
}

// TestUcS2sDeployResolveMixedSideExternalIngest covers the external-device
// branch of resolveMixedSide when the device's public key is supplied (ingest):
// no keypair is generated, the profile/endpoint/device address are carried
// through, and the transit /32 is derived from a CIDR device address.
func TestUcS2sDeployResolveMixedSideExternalIngest(t *testing.T) {
	h := UcS2sDeployHandler()
	side := quickLinkSide{
		EndpointType:  extProfileStandard,
		PublicKey:     "abc123PublicKeyBase64==",
		Endpoint:      "device.example.com:51820",
		DeviceAddress: "10.100.60.1/24",
		LANNetworks:   []string{"192.168.1.0/24"},
	}
	// letter "b", serverSide "a" -> this side is the CLIENT (not server).
	ms, err := h.resolveMixedSide(side, "b", true, "a")
	if err != nil {
		t.Fatalf("resolveMixedSide ingest returned error: %v", err)
	}
	if !ms.external {
		t.Errorf("expected external=true")
	}
	if ms.generated {
		t.Errorf("expected generated=false for ingest (device keeps its own key)")
	}
	if ms.privKey != "" {
		t.Errorf("expected empty privKey for ingest, got %q", ms.privKey)
	}
	if ms.pubKey != side.PublicKey {
		t.Errorf("pubKey = %q, want %q", ms.pubKey, side.PublicKey)
	}
	if ms.profile != extProfileStandard {
		t.Errorf("profile = %q, want %q", ms.profile, extProfileStandard)
	}
	if ms.transitIP != "10.100.60.1/32" {
		t.Errorf("transitIP = %q, want 10.100.60.1/32", ms.transitIP)
	}
	if ms.isServer {
		t.Errorf("expected isServer=false when serverSide != letter")
	}
	// Client side: listenPort is not derived from the endpoint.
	if ms.listenPort != 0 {
		t.Errorf("listenPort = %d, want 0 for a client side", ms.listenPort)
	}
}

// TestUcS2sDeployResolveMixedSideExternalServerPortParse covers the branch where
// an external device LISTENS (isServer) and its listen port is parsed from the
// user-supplied endpoint host:port.
func TestUcS2sDeployResolveMixedSideExternalServerPortParse(t *testing.T) {
	h := UcS2sDeployHandler()
	side := quickLinkSide{
		EndpointType:  extProfileFritzbox,
		PublicKey:     "somePubKey==",
		Endpoint:      "myid.myfritz.net:52000",
		DeviceAddress: "10.100.70.5", // bare IP form
	}
	// letter "a", serverSide "a" -> this side is the SERVER (listens).
	ms, err := h.resolveMixedSide(side, "a", true, "a")
	if err != nil {
		t.Fatalf("resolveMixedSide server returned error: %v", err)
	}
	if !ms.isServer {
		t.Errorf("expected isServer=true when serverSide == letter")
	}
	if ms.listenPort != 52000 {
		t.Errorf("listenPort = %d, want 52000 parsed from endpoint", ms.listenPort)
	}
	// Bare-IP device address should still yield a /32 transit route.
	if ms.transitIP != "10.100.70.5/32" {
		t.Errorf("transitIP = %q, want 10.100.70.5/32", ms.transitIP)
	}
	if ms.profile != extProfileFritzbox {
		t.Errorf("profile = %q, want %q", ms.profile, extProfileFritzbox)
	}
}

// TestUcS2sDeployResolveMixedSideExternalServerBadEndpoint covers the branch
// where the device listens but the endpoint is not a valid host:port: the
// listen port stays 0 (not derived) and no error is returned.
func TestUcS2sDeployResolveMixedSideExternalServerBadEndpoint(t *testing.T) {
	h := UcS2sDeployHandler()
	side := quickLinkSide{
		EndpointType: extProfileStandard,
		PublicKey:    "pub==",
		Endpoint:     "no-port-here", // SplitHostPort fails
	}
	ms, err := h.resolveMixedSide(side, "a", true, "a")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ms.listenPort != 0 {
		t.Errorf("listenPort = %d, want 0 when endpoint has no port", ms.listenPort)
	}
}

// TestUcS2sDeployResolveMixedSideExternalGenerate covers the external-device
// branch where NO public key is supplied: a fresh keypair is minted and marked
// generated so a downloadable .conf can be rendered.
func TestUcS2sDeployResolveMixedSideExternalGenerate(t *testing.T) {
	h := UcS2sDeployHandler()
	side := quickLinkSide{
		EndpointType:  extProfileStandard,
		DeviceAddress: "10.100.80.2/24",
	}
	ms, err := h.resolveMixedSide(side, "b", true, "a")
	if err != nil {
		t.Fatalf("resolveMixedSide generate returned error: %v", err)
	}
	if !ms.generated {
		t.Errorf("expected generated=true when no public key supplied")
	}
	if ms.privKey == "" || ms.pubKey == "" {
		t.Errorf("expected a minted keypair, got priv=%q pub=%q", ms.privKey, ms.pubKey)
	}
	if ms.transitIP != "10.100.80.2/32" {
		t.Errorf("transitIP = %q, want 10.100.80.2/32", ms.transitIP)
	}
}

// TestUcS2sDeployLinkSideEmptyAllowedIPs covers the guard in deployLinkSide that
// refuses to deploy a peer with empty AllowedIPs (no transit /32 and no LAN
// networks). This branch returns before any agent/gateway access.
func TestUcS2sDeployLinkSideEmptyAllowedIPs(t *testing.T) {
	h := UcS2sDeployHandler()
	id, err := h.deployLinkSide(context.Background(), linkSideParams{
		ifaceName:       "s2stest0",
		peerTransitIP:   "   ", // whitespace only -> filtered out
		peerLANNetworks: []string{"", "  "},
	})
	if err == nil {
		t.Fatalf("expected error for empty AllowedIPs, got nil (id=%d)", id)
	}
	if id != 0 {
		t.Errorf("expected id 0 on error, got %d", id)
	}
}

// TestUcS2sDeployPeerHandshakeRecentEarlyReturns covers the guard clauses in
// peerHandshakeRecent: a zero interface id or an empty public key both return
// false before any DB access (so a nil repository is safe).
func TestUcS2sDeployPeerHandshakeRecentEarlyReturns(t *testing.T) {
	h := UcS2sDeployHandler()
	var s2s *repository.SiteToSiteSQL // nil: must not be dereferenced
	window := 3 * time.Minute

	if h.peerHandshakeRecent(context.Background(), s2s, 0, "somePubKey", window) {
		t.Errorf("expected false for interfaceID == 0")
	}
	if h.peerHandshakeRecent(context.Background(), s2s, 42, "", window) {
		t.Errorf("expected false for empty pubKey")
	}
}

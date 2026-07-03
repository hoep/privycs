package main

// Coverage tests for cmd/gateway/geolocation_lookup_api.go (Phase P2 batch).
// Prefix: P2GeolLookApi
//
// PURE only (per task scope): lookupIP, isGeolocationDBAvailable. Both are
// filesystem-backed (os.Stat / geoip2.Open), no DB or network involved.
// This dev box has no GeoLite2 databases installed under
// data/geolocation/, so lookupIP deterministically fails to open the DB.

import (
	"strings"
	"testing"
)

func TestP2GeolLookApi_LookupIP_InvalidIPAddressErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	_, err := g.lookupIP("not-an-ip-address")
	if err == nil {
		t.Fatal("expected an error for an invalid IP address")
	}
	if !strings.Contains(err.Error(), "invalid IP address") {
		t.Errorf("unexpected error wording: %v", err)
	}
}

func TestP2GeolLookApi_LookupIP_EmptyStringErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	_, err := g.lookupIP("")
	if err == nil {
		t.Fatal("expected an error for an empty IP string")
	}
}

func TestP2GeolLookApi_LookupIP_ValidIPButNoDBInstalledErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	result, err := g.lookupIP("8.8.8.8")
	if err == nil {
		t.Fatal("expected an error: no GeoLite2 database is installed in this environment")
	}
	if result != (GeolocationLookup{}) {
		t.Errorf("expected zero-value result on error, got %+v", result)
	}
	if !strings.Contains(err.Error(), "failed to open geolocation database") {
		t.Errorf("unexpected error wording: %v", err)
	}
}

func TestP2GeolLookApi_LookupIP_ValidIPv6ButNoDBInstalledErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	_, err := g.lookupIP("2001:4860:4860::8888")
	if err == nil {
		t.Fatal("expected an error: no GeoLite2 database is installed in this environment")
	}
}

func TestP2GeolLookApi_IsGeolocationDBAvailable_DeterministicAcrossCalls(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	first := g.isGeolocationDBAvailable()
	second := g.isGeolocationDBAvailable()
	if first != second {
		t.Errorf("expected isGeolocationDBAvailable to be deterministic (pure filesystem check), got %v then %v", first, second)
	}
}

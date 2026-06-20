package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// sswan_parser.go parses uploaded strongSwan ".sswan" VPN client profiles.
//
// A .sswan file is a JSON document consumed by the strongSwan Android / Linux
// client. The Privycs gateway GENERATES these files (see
// internal/gateway/services/ipsec_android_profile_service.go,
// services.GenerateAndroidSSWANProfile and the SSWANProfile struct it
// marshals) but historically had no PARSER. This parser lets an operator
// upload a .sswan and extract the fields needed to create an IPSec overlay
// exit point — principally the server hostname (remote.addr) and the IKE
// identity (remote.id).
//
// SCHEMA NOTE — the JSON keys below were verified against the Privycs emitter
// (services.SSWANProfile / SSWANRemote / SSWANLocal). Privycs emits:
//
//	uuid, name, type ("ikev2-cert"),
//	remote { addr, id, cert, cert_chain },
//	local  { id, p12, p12-password, ppk_id, ppk_psk },
//	mtu, split-tunneling, dns-servers, macos_signed_profile
//
// The official strongSwan Android client schema differs in a few places, most
// notably "ike-proposal" / "esp-proposal" / "remote-id" / "includes" /
// "excludes" and local.eap_id / local.eap_password (used for EAP profiles).
// Privycs does NOT emit those (it is cert-only and lets proposals be
// server-negotiated), but a .sswan uploaded by an operator may originate from
// the stock strongSwan app or a third-party generator, so this parser also
// accepts the standard keys as a fallback. Unknown / missing keys are
// tolerated: encoding/json simply leaves absent fields at their zero value.

// SswanProfile mirrors a strongSwan ".sswan" JSON profile. It is a superset of
// the keys Privycs emits and the standard strongSwan client keys; any field
// absent from a given file is left at its zero value.
type SswanProfile struct {
	UUID   string      `json:"uuid"`
	Name   string      `json:"name"`
	Type   string      `json:"type"`
	Remote SswanRemote `json:"remote"`
	Local  SswanLocal  `json:"local"`

	// Standard strongSwan top-level keys. Privycs does not emit these, but
	// third-party / stock-app .sswan files do.
	IKEProposal string `json:"ike-proposal,omitempty"`
	ESPProposal string `json:"esp-proposal,omitempty"`
	// RemoteIDTop is the standard strongSwan top-level "remote-id" key (note:
	// distinct from remote.id, which Privycs uses). RemoteID() prefers the
	// nested remote.id and falls back to this.
	RemoteIDTop string   `json:"remote-id,omitempty"`
	Includes    []string `json:"includes,omitempty"`
	Excludes    []string `json:"excludes,omitempty"`

	// Privycs-specific / strongSwan-Android top-level keys.
	MTU            int      `json:"mtu,omitempty"`
	SplitTunneling []string `json:"split-tunneling,omitempty"`
	DNSServers     []string `json:"dns-servers,omitempty"`

	// MacOSSignedProfile is a base64 S/MIME-signed Apple .mobileconfig that
	// the Privycs macOS client prefers over local generation.
	MacOSSignedProfile string `json:"macos_signed_profile,omitempty"`
}

// SswanRemote holds the remote (server) configuration.
type SswanRemote struct {
	Addr string `json:"addr"`
	ID   string `json:"id,omitempty"`
	// Cert is the base64 server trust anchor (standard strongSwan "remote.cert").
	Cert string `json:"cert,omitempty"`
	// CACert is the standard strongSwan "remote.ca_cert" key (some generators
	// use this name instead of "cert"). Accepted as a fallback trust anchor.
	CACert string `json:"ca_cert,omitempty"`
	// CertChain is the Privycs-specific full PEM chain that the Android client
	// imports into strongSwan's own trust store.
	CertChain string `json:"cert_chain,omitempty"`
}

// SswanLocal holds the local (client) configuration.
type SswanLocal struct {
	ID string `json:"id,omitempty"`
	// P12 is the base64 PKCS#12 client identity bundle.
	P12 string `json:"p12,omitempty"`
	// P12Password is the Privycs key for the embedded P12 password.
	P12Password string `json:"p12-password,omitempty"`

	// Standard strongSwan EAP keys (used by ikev2-eap profiles).
	EAPID       string `json:"eap_id,omitempty"`
	EAPPassword string `json:"eap_password,omitempty"`
	RSAPSS      bool   `json:"rsa_pss,omitempty"`

	// RFC 8784 PPK material (Privycs pq_safe interfaces).
	PPKID  string `json:"ppk_id,omitempty"`
	PPKPSK string `json:"ppk_psk,omitempty"`
}

// parseSswanProfile parses the bytes of a ".sswan" file into a SswanProfile.
//
// It returns an error when the input is not valid JSON, or when the mandatory
// remote address (remote.addr) is absent — without a server hostname the
// profile cannot be used to create an IPSec exit point.
func parseSswanProfile(data []byte) (*SswanProfile, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("sswan: empty profile data")
	}

	var p SswanProfile
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("sswan: invalid JSON: %w", err)
	}

	if strings.TrimSpace(p.Remote.Addr) == "" {
		return nil, fmt.Errorf("sswan: mandatory field remote.addr is missing or empty")
	}

	return &p, nil
}

// ServerHostname returns the remote server address (remote.addr) — the field
// the IPSec exit needs to know where to connect.
func (p *SswanProfile) ServerHostname() string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(p.Remote.Addr)
}

// RemoteID returns the server's IKE identity. It prefers the nested remote.id
// (the key Privycs emits), then the standard top-level "remote-id", and
// finally falls back to remote.addr when neither identity field is present —
// strongSwan itself defaults the remote identity to the address.
func (p *SswanProfile) RemoteID() string {
	if p == nil {
		return ""
	}
	if id := strings.TrimSpace(p.Remote.ID); id != "" {
		return id
	}
	if id := strings.TrimSpace(p.RemoteIDTop); id != "" {
		return id
	}
	return strings.TrimSpace(p.Remote.Addr)
}

// DisplayName returns the human-readable profile name (the "name" field).
func (p *SswanProfile) DisplayName() string {
	if p == nil {
		return ""
	}
	return p.Name
}

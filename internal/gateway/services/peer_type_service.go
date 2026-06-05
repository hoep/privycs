package services

// WireGuard peer-type domain knowledge extracted from cmd/gateway's
// HandleUpdatePeer. Pure; the canonical set lives in one place so the several
// peer handlers can validate/normalize consistently.

// validWGPeerTypes is the canonical set of WireGuard peer types accepted by the
// peer-update endpoint. NOTE: distinct from the IPSec connection peer-type set
// (ipsec_connections_api.go), which omits "connect_client" -- they are NOT
// interchangeable, so this set is WireGuard-specific.
var validWGPeerTypes = map[string]bool{
	"mobile":         true,
	"laptop":         true,
	"desktop":        true,
	"server":         true,
	"router":         true,
	"iot":            true,
	"vpn_exit":       true,
	"connect_client": true,
	"other":          true,
}

// IsValidWGPeerType reports whether t is a known WireGuard peer type.
func IsValidWGPeerType(t string) bool {
	return validWGPeerTypes[t]
}

// NormalizeWGPeerType maps an unknown non-empty peer type to "other", leaving a
// valid type or an empty string ("not provided") unchanged. Byte-identical to
// the original HandleUpdatePeer rule:
//
//	if t != "" && !validTypes[t] { t = "other" }
func NormalizeWGPeerType(t string) string {
	if t != "" && !validWGPeerTypes[t] {
		return "other"
	}
	return t
}

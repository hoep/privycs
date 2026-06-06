package services

import "strings"

// Field-level resolution helpers extracted from cmd/gateway's HandleUpdatePeer.
// All pure: primitives in, primitives out. The DB load, the dns_only fast-path,
// the metadata UPDATE, and the agent re-deploy stay in the handler. Behaviour is
// byte-identical to the original inline logic, including the allowed-IPs
// ordering quirks (IPv4 prepended, IPv6 inserted directly after a freshly
// prepended IPv4).

// PeerUpdateChangeSet captures which mutable peer fields a partial update carries.
// It is the typed input for IsDNSOnlyUpdate -- replacing a 7-condition inline
// predicate so the dns_only-only fast-path detection is testable in isolation.
type PeerUpdateChangeSet struct {
	DNSOnlySet    bool // dns_only present in the request body
	PeerName      string
	PeerType      string
	Endpoint      string
	AllowedIPsLen int
	ExpiresAtSet  bool // expires_at present in the request body
	ClearExpiry   bool
}

// IsDNSOnlyUpdate reports whether a peer update changed ONLY dns_only (no other
// mutable field set), so the handler can take the lightweight SetPeerDNSOnly
// fast-path instead of the full metadata UPDATE. Byte-identical to the original
// inline predicate: dns_only present AND name/type/endpoint empty AND no
// allowed_ips AND no expires_at AND not clear-expiry.
func IsDNSOnlyUpdate(c PeerUpdateChangeSet) bool {
	return c.DNSOnlySet &&
		c.PeerName == "" && c.PeerType == "" &&
		c.Endpoint == "" && c.AllowedIPsLen == 0 &&
		!c.ExpiresAtSet && !c.ClearExpiry
}

// IsObfuscationOverrideClear reports whether a raw obfuscation_overrides payload
// means "clear the override" (drop the column to SQL NULL so the peer re-inherits
// the interface defaults) rather than "persist this override". A payload is a
// clear when, after trimming surrounding whitespace, it is the JSON null literal,
// the empty string, or the empty object. Byte-identical to the original inline
// classification in HandleUpdatePeer; pins the three accepted "empty" spellings.
func IsObfuscationOverrideClear(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	return trimmed == "null" || trimmed == "" || trimmed == "{}"
}

// ShouldBlockVPNExitRename reports whether a peer update must be rejected because
// it attempts to rename a vpn_exit peer. vpn_exit peers require a full
// namespace/config-file rename via the agent (PUT /api/v1/peers/{id}/rename), so
// a database-only rename through the general update endpoint is blocked to avoid
// an inconsistent filesystem state. Matches the original predicate exactly:
// current type is vpn_exit AND a non-empty new name AND the new name differs.
func ShouldBlockVPNExitRename(currentPeerType, newPeerName, currentPeerName string) bool {
	return currentPeerType == "vpn_exit" && newPeerName != "" && newPeerName != currentPeerName
}

// ResolveEffectivePeerType returns the peer type to apply: the new type when the
// request supplied a non-empty one, otherwise the existing type is kept.
func ResolveEffectivePeerType(newPeerType, currentPeerType string) string {
	if newPeerType != "" {
		return newPeerType
	}
	return currentPeerType
}

// ResolveVPNExitInterfaceIP decides the wg_interface_ip to persist based on the
// effective peer type:
//   - vpn_exit peers PRESERVE their existing wg_interface_ip (critical for the
//     VPN tunnel address) -- returned only when the existing value is valid and
//     non-empty.
//   - all other peers get nil (their IPs live in allowed_ips only).
//
// existingValid/existingValue model the sql.NullString the handler scanned.
func ResolveVPNExitInterfaceIP(effectivePeerType string, existingValid bool, existingValue string) *string {
	if effectivePeerType == "vpn_exit" {
		if existingValid && existingValue != "" {
			v := existingValue
			return &v
		}
		return nil
	}
	return nil
}

// MergeWGInterfaceIPsIntoAllowedIPs folds the optional wg_interface_ip (v4) and
// wg_interface_ipv6 into the supplied allowed_ips list. The IPv4 address, when
// present and not already listed, is PREPENDED. The IPv6 address, when present
// and not already listed, is inserted directly AFTER the IPv4 when that IPv4 is
// the current first element (i.e. it was just prepended); otherwise it is
// appended at the end. Empty/nil pointers are ignored. The ordering and dedup
// are byte-identical to the original handler logic.
func MergeWGInterfaceIPsIntoAllowedIPs(allowedIPs []string, wgInterfaceIP, wgInterfaceIPv6 *string) []string {
	updatedAllowedIPs := allowedIPs
	if wgInterfaceIP != nil && *wgInterfaceIP != "" {
		// Add IPv4 to allowed IPs if not already there
		hasIPv4 := false
		for _, ip := range updatedAllowedIPs {
			if ip == *wgInterfaceIP {
				hasIPv4 = true
				break
			}
		}
		if !hasIPv4 {
			updatedAllowedIPs = append([]string{*wgInterfaceIP}, updatedAllowedIPs...)
		}
	}
	if wgInterfaceIPv6 != nil && *wgInterfaceIPv6 != "" {
		// Add IPv6 to allowed IPs if not already there
		hasIPv6 := false
		for _, ip := range updatedAllowedIPs {
			if ip == *wgInterfaceIPv6 {
				hasIPv6 = true
				break
			}
		}
		if !hasIPv6 {
			if len(updatedAllowedIPs) > 0 && wgInterfaceIP != nil && updatedAllowedIPs[0] == *wgInterfaceIP {
				// Insert IPv6 after IPv4
				updatedAllowedIPs = append(updatedAllowedIPs[:1], append([]string{*wgInterfaceIPv6}, updatedAllowedIPs[1:]...)...)
			} else {
				updatedAllowedIPs = append(updatedAllowedIPs, *wgInterfaceIPv6)
			}
		}
	}
	return updatedAllowedIPs
}

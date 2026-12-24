package services

import "strings"

// BuildIPSecClientCertSANs builds the Subject Alternative Names for an IPSec
// client certificate from the common name, local ID and remote ID:
//   - "<cn>.<localID>" when both cn and localID are non-empty
//   - the remoteID itself. The client signs in with it, and the site accepts
//     only an identity the certificate names: with "laptop" as remote ID and
//     only "laptop.<localID>" in the certificate it could never connect. A
//     distinguished name is the certificate's subject and "%any" is no identity.
//
// Extracted from cmd/gateway's ipsec_connections_api.go. Pure (strings only).
func BuildIPSecClientCertSANs(cn, localID, remoteID string) []string {
	var sans []string
	if localID != "" && cn != "" {
		sans = append(sans, cn+"."+localID)
	}
	if remoteID != "" && !strings.ContainsAny(remoteID, "=%") && (len(sans) == 0 || remoteID != sans[0]) {
		sans = append(sans, remoteID)
	}
	return sans
}

// ExtractCNFromDN returns the Common Name (CN) value from an X.509
// Distinguished Name string, e.g. "C=US, O=Privycs, CN=bob.vpn" -> "bob.vpn".
// It splits on ',', trims each component, and returns the value after the first
// "CN="/"cn=" prefix (case-insensitive on the CN key only), itself trimmed. The
// FIRST matching component wins; "" when there is no CN. Extracted verbatim from
// cmd/gateway's websocket_ipsec_client_connected_handler.go. Pure (strings only).
func ExtractCNFromDN(dn string) string {
	for _, part := range strings.Split(dn, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "CN=") || strings.HasPrefix(part, "cn=") {
			return strings.TrimSpace(part[3:])
		}
	}
	return ""
}

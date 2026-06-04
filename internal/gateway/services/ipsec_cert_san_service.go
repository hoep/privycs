package services

import "strings"

// BuildIPSecClientCertSANs builds the Subject Alternative Names for an IPSec
// client certificate from the common name, local ID and remote ID:
//   - "<cn>.<localID>" when both cn and localID are non-empty
//   - the remoteID itself when it looks like an email/user FQDN (contains '@')
//
// Extracted from cmd/gateway's ipsec_connections_api.go. Pure (strings only).
func BuildIPSecClientCertSANs(cn, localID, remoteID string) []string {
	var sans []string
	if localID != "" && cn != "" {
		sans = append(sans, cn+"."+localID)
	}
	if strings.Contains(remoteID, "@") {
		sans = append(sans, remoteID)
	}
	return sans
}

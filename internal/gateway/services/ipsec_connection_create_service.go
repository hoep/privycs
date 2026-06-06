package services

// IPSec connection create validation + traffic-selector resolution extracted
// from cmd/gateway's HandleCreateIPSecConnection. Pure; the agent command, DB
// write, and auto-issue-client-cert side effects stay in the handler.

// ValidateIPSecConnectionCreate enforces the single required field
// connection_name. Returns a *ValidationError (handler maps -> 400) or nil.
func ValidateIPSecConnectionCreate(connectionName string) *ValidationError {
	if connectionName == "" {
		return &ValidationError{Msg: "connection_name is required"}
	}
	return nil
}

// ResolveConnectionRemoteTS determines the remote traffic selectors for an IPSec
// connection. An explicit remote_ts takes precedence; otherwise the peer
// networks (networks behind the remote peer) are used; otherwise nil. Used for
// site-to-site routing. Byte-identical to the original cmd/gateway helper (which
// did not use its *Gateway receiver).
func ResolveConnectionRemoteTS(remoteTS, peerNetworks []string) []string {
	if len(remoteTS) > 0 {
		return remoteTS
	}
	if len(peerNetworks) > 0 {
		return peerNetworks
	}
	return nil
}

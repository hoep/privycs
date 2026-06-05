package services

import "strings"

// WireGuard interface partial-update merge extracted from cmd/gateway's
// HandleUpdateInterface. A partial PUT omits config-affecting fields; the gateway
// treats a zero/empty/nil value as "keep the existing DB value" rather than
// "set to zero", so the config generator does not collapse the interface to
// Go-zero values (which would drop ListenPort, Address, role/mode, hook lines,
// overlay provider link). This is pure; the DB read, the private-key decrypt,
// the role/mode re-validation, the agent push, and the persist stay in the
// handler.

// WGInterfaceUpdateFields holds the request-side values that participate in the
// keep-existing merge (the subset of InterfaceCreateRequest that
// HandleUpdateInterface back-fills from the DB). AgentID and InterfaceName are
// intentionally absent: they are merged earlier in the handler, before the
// private-key decrypt, and stay inline to avoid reordering across that
// system-coupled step.
type WGInterfaceUpdateFields struct {
	ListenPort                 int
	MTU                        int
	Address                    []string
	DNS                        []string
	InterfaceRole              string
	InterfaceMode              string
	PreUp                      string
	PostUp                     string
	PreDown                    string
	PostDown                   string
	OverlayRoutingPolicy       string
	OverlayProviderInterfaceID *int
}

// WGInterfaceExistingValues holds the existing DB values, as scanned by
// HandleUpdateInterface. Address/DNS are the DB's comma-joined strings;
// OverlayProviderID models the scanned sql.NullInt64.
type WGInterfaceExistingValues struct {
	ListenPort             int
	MTU                    int
	Address                string // DB CSV
	DNS                    string // DB CSV
	InterfaceRole          string
	InterfaceMode          string
	PreUp                  string
	PostUp                 string
	PreDown                string
	PostDown               string
	OverlayRoutingPolicy   string
	OverlayProviderIDValid bool
	OverlayProviderID      int
}

// MergeWGInterfaceUpdate fills each request field that is at its zero value with
// the existing DB value, returning the merged request fields. Behaviour is
// byte-identical to the original inline merge, including:
//   - ints merge on == 0; strings on == ""; the provider pointer on == nil
//   - Address/DNS merge only when the request slice is empty AND the DB CSV is
//     non-empty, and split-then-trim WITHOUT dropping empty elements (so
//     "a,,b" -> ["a","","b"]) -- this is why the existing services.SplitAndTrim
//     (which drops empties) is deliberately NOT reused here.
func MergeWGInterfaceUpdate(in WGInterfaceUpdateFields, ex WGInterfaceExistingValues) WGInterfaceUpdateFields {
	if in.ListenPort == 0 {
		in.ListenPort = ex.ListenPort
	}
	if in.MTU == 0 {
		in.MTU = ex.MTU
	}
	if len(in.Address) == 0 && ex.Address != "" {
		in.Address = splitTrimKeepEmpty(ex.Address)
	}
	if len(in.DNS) == 0 && ex.DNS != "" {
		in.DNS = splitTrimKeepEmpty(ex.DNS)
	}
	if in.InterfaceRole == "" {
		in.InterfaceRole = ex.InterfaceRole
	}
	if in.InterfaceMode == "" {
		in.InterfaceMode = ex.InterfaceMode
	}
	if in.PreUp == "" {
		in.PreUp = ex.PreUp
	}
	if in.PostUp == "" {
		in.PostUp = ex.PostUp
	}
	if in.PreDown == "" {
		in.PreDown = ex.PreDown
	}
	if in.PostDown == "" {
		in.PostDown = ex.PostDown
	}
	if in.OverlayRoutingPolicy == "" {
		in.OverlayRoutingPolicy = ex.OverlayRoutingPolicy
	}
	if in.OverlayProviderInterfaceID == nil && ex.OverlayProviderIDValid {
		id := ex.OverlayProviderID
		in.OverlayProviderInterfaceID = &id
	}
	return in
}

// splitTrimKeepEmpty splits a comma-separated string and trims each element,
// PRESERVING empty elements (unlike services.SplitAndTrim). Mirrors the original
// strings.Split + per-element TrimSpace loop exactly.
func splitTrimKeepEmpty(s string) []string {
	parts := strings.Split(s, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

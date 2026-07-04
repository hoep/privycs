package main

import (
	_ "embed"
	"net/http"
)

// updateConnectScript is the standalone privycs-connect updater shell script,
// embedded verbatim from cmd/gateway/update-connect.sh (the single source of
// truth; scripts/update-connect.sh is a symlink to it). Unlike the installer,
// the updater needs no gateway-URL interpolation -- it reads the gateway URL
// from the client's own enrollment state (or a --gateway flag) -- so it is
// served byte-for-byte as embedded.
//
//go:embed update-connect.sh
var updateConnectScript string

// HandleConnectUpdateScript serves the distro-agnostic privycs-connect updater.
// GET /update-connect.sh (NO AUTH). Usage on a client:
//
//	curl -fsSL https://<gateway>/update-connect.sh | sudo bash
func (g *Gateway) HandleConnectUpdateScript(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "inline; filename=update-connect.sh")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(updateConnectScript))
}

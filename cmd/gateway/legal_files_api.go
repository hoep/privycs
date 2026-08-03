package main

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/hoep/privycs/pkg/logger"
)

// legalFileNames are the only files serveLegalFile will ever read. Keeping this
// a fixed set (rather than a path parameter) is what makes the os.ReadFile below
// safe: no part of the path is attacker-controlled.
var legalFileNames = []string{"LICENSE", "NOTICE"}

// HandleLegalFile serves the license texts over HTTP.
//
// The Elastic License 2.0 requires that "anyone who gets a copy of any part of
// the software from you also gets a copy of these terms". The privycs-connect
// installer downloads its binary from the gateway (not from the website), so
// the gateway is the only place its installer can fetch the terms from.
//
// The files are read from the install root resolved by privycsBasePath(), which
// is where install.sh and update.sh place them -- and, in a dev checkout, the
// repository root, so this works without a deploy step during development.
func (g *Gateway) HandleLegalFile(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		path := filepath.Join(privycsBasePath(), name)
		// #nosec G304 -- name comes from legalFileNames, a compile-time constant
		// set wired at route registration; no request data reaches this path.
		data, err := os.ReadFile(path)
		if err != nil {
			// Not fatal for the installer, but it does mean this installation
			// cannot satisfy the notice obligation on its own -- worth a log
			// line rather than a silent 404.
			logger.Warning("legal file %s not readable at %s: %v", name, path, err)
			http.Error(w,
				name+" is not available on this installation. "+
					"The canonical text is at https://github.com/hoep/privycs/blob/main/"+name,
				http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Disposition", "inline; filename="+name)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

const swanctlDir = "/etc/swanctl"

// ipsecCredName is what the gateway's SanitizeCertName produces.
var ipsecCredName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ipsecRemoveCredsCommand removes the files of a deleted certificate authority
// and of its certificates, private keys included. They used to stay: strongSwan
// kept trusting the CA and the server's private key outlived its interface.
// Args: ca_names, cert_names (file names without extension).
func (w *WebSocketAgent) ipsecRemoveCredsCommand(args map[string]interface{}) *CommandResult {
	var paths []string
	for _, name := range getStringSliceArg(args, "ca_names", nil) {
		if !ipsecCredName.MatchString(name) {
			return &CommandResult{Success: false, Error: fmt.Sprintf("invalid certificate authority name %q", name)}
		}
		paths = append(paths, filepath.Join(swanctlDir, "x509ca", name+".pem"))
	}
	for _, name := range getStringSliceArg(args, "cert_names", nil) {
		if !ipsecCredName.MatchString(name) {
			return &CommandResult{Success: false, Error: fmt.Sprintf("invalid certificate name %q", name)}
		}
		paths = append(paths, filepath.Join(swanctlDir, "x509", name+".pem"), filepath.Join(swanctlDir, "private", name+".pem"))
	}
	if len(paths) == 0 {
		return &CommandResult{Success: false, Error: "ca_names or cert_names is required"}
	}
	if err := removeFilesWithSudo(paths...); err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}
	// Without --clear strongSwan keeps the certificates it has already loaded.
	if output, err := execCommand("swanctl", "--load-creds", "--clear").CombinedOutput(); err != nil { // #nosec G204 -- fixed arguments
		return &CommandResult{Success: false, Error: fmt.Sprintf("files removed, but strongSwan did not reload: %v - %s", err, strings.TrimSpace(string(output)))}
	}
	logger.Info("IPSec: removed %d credential file(s) of a deleted certificate authority", len(paths))
	return &CommandResult{Success: true, Result: map[string]interface{}{"removed": len(paths)}}
}

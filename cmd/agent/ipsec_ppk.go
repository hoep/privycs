package main

import (
	"regexp"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ppkIDPattern is the identifier format the gateway generates
// (services.GenerateIPSecPPK): "ppk-" plus 96 bits of hex. The id is written
// into swanctl.conf as a section name and as a value, so anything else is
// refused rather than escaped.
var ppkIDPattern = regexp.MustCompile(`^ppk-[0-9a-f]{24}$`)

// ppkSecretPattern is a 256-bit key in hex.
var ppkSecretPattern = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// normalizePPK validates one client PPK and returns the secret in the
// 0x-prefixed form swanctl reads as binary. ok is false for malformed input.
func normalizePPK(p IPSecPPK) (secret string, ok bool) {
	hex := strings.TrimPrefix(strings.TrimPrefix(p.Secret, "0x"), "0X")
	if !ppkIDPattern.MatchString(p.ID) || !ppkSecretPattern.MatchString(hex) {
		return "", false
	}
	return "0x" + strings.ToLower(hex), true
}

// addClientPPKs writes one `ppk` secret per client and sets ppk_required on
// the connection when the interface requires a PPK.
//
// The secret block is named after the PPK id. All conf.d files are merged
// into one swanctl tree, so index-based names ("ppk-0") from two interfaces
// would overwrite each other.
//
// As responder, strongSwan announces USE_PPK as soon as any PPK is loaded and
// then looks the key up by the PPK_IDENTITY the client sends. No ppk_id is set
// on the connection, so every client's own PPK is accepted.
func addClientPPKs(config *SwanctlConfig, conn *SwanctlConnection, req *IPSecCommandRequest) {
	loaded := 0
	for _, p := range req.PPKs {
		secret, ok := normalizePPK(p)
		if !ok {
			logger.Warning("IPSec %s: skipping malformed PPK (id=%q)", req.InterfaceName, p.ID)
			continue
		}
		config.Secrets = append(config.Secrets, &SwanctlSecret{
			Name:   p.ID,
			Type:   "ppk",
			ID:     p.ID,
			Secret: secret,
		})
		loaded++
	}
	if req.PPKRequired && conn != nil {
		conn.PPKRequired = "yes"
	}
	if loaded > 0 || req.PPKRequired {
		logger.Info("IPSec %s: %d client PPK(s) loaded, ppk_required=%v", req.InterfaceName, loaded, req.PPKRequired)
	}
}

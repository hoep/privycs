package main

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Ending the sessions of ONE IPSec client.
//
// The clients of an interface share the interface's connection: strongSwan
// names the IKE SA "<interface>" and its child "<interface>-child", never after
// the client. Devices that use EAP are on "<interface>-eap", and a client with
// bypass networks is on its own "<interface>-bypass-<identity>". Terminating by the client's name therefore ended nothing (and
// "no matching SAs" counts as success), and terminating by the interface name
// ended every client. The only thing that tells the clients apart is the
// identity they authenticated with, so the sessions are looked up by it and
// ended one by one with their IKE unique ID.

// ikeSession is one IKE SA as listed by `swanctl --list-sas`.
type ikeSession struct {
	Connection string
	UniqueID   string
	RemoteID   string
	VirtualIPs []string
}

// ipsecClientMatch says which sessions belong to a client.
type ipsecClientMatch struct {
	// Identities the client may authenticate with (its remote ID, SANs).
	Identities []string
	// CommonName of its certificate, for clients that send the certificate's
	// subject as identity (Windows).
	CommonName string
	// VirtualIPs it held last; only used when no session carries its identity.
	VirtualIPs []string
}

func (m ipsecClientMatch) empty() bool {
	return len(m.Identities) == 0 && m.CommonName == "" && len(m.VirtualIPs) == 0
}

func ipsecClientMatchFromArgs(args map[string]interface{}) ipsecClientMatch {
	return ipsecClientMatch{
		Identities: nonEmptyStrings(getStringSliceArg(args, "identities", nil)),
		CommonName: getStringArg(args, "common_name", ""),
		VirtualIPs: nonEmptyStrings(getStringSliceArg(args, "virtual_ips", nil)),
	}
}

func nonEmptyStrings(in []string) []string {
	var out []string
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

var ikeSessionHeader = regexp.MustCompile(`^(\S+): #(\d+),`)

// parseIKESessions lists every IKE SA in the output of `swanctl --list-sas`,
// in any state. Unlike parseSAStates it keeps several SAs of one identity
// apart: all of them have to go.
func parseIKESessions(output string) []ikeSession {
	var sessions []ikeSession
	for _, line := range strings.Split(output, "\n") {
		if m := ikeSessionHeader.FindStringSubmatch(line); m != nil {
			sessions = append(sessions, ikeSession{Connection: m[1], UniqueID: m[2]})
			continue
		}
		// The IKE SA's own "remote" line has two spaces, a child's has four.
		if len(sessions) == 0 || !strings.HasPrefix(line, "  remote ") {
			continue
		}
		cur := &sessions[len(sessions)-1]
		if first := strings.Index(line, "'"); first >= 0 {
			if last := strings.LastIndex(line, "' @"); last > first {
				cur.RemoteID = line[first+1 : last]
			}
		}
		v4, v6 := extractVIPsFromBrackets(line)
		cur.VirtualIPs = nonEmptyStrings([]string{v4, v6})
	}
	return sessions
}

// commonNameOfDN returns the CN of a distinguished name ("O=x, CN=y"), "" when
// id is not one.
func commonNameOfDN(id string) string {
	for _, part := range strings.Split(id, ",") {
		if key, value, ok := strings.Cut(strings.TrimSpace(part), "="); ok && strings.EqualFold(key, "CN") {
			return value
		}
	}
	return ""
}

// isConnectionOfInterface: the interface's own connection or one of those the
// site runs beside it.
func isConnectionOfInterface(connection, interfaceName string) bool {
	return connection == interfaceName || connection == interfaceName+"-eap" ||
		strings.HasPrefix(connection, interfaceName+"-bypass-")
}

// endCompanionSessions ends the sessions beside the interface's own connection
// (EAP devices, clients with bypass networks), which "--ike <interface>" does
// not reach: they went on after the interface was stopped or deleted.
func endCompanionSessions(interfaceName string) {
	output, err := execCommand("swanctl", "--list-sas").CombinedOutput() // #nosec G204 -- fixed arguments
	if err != nil {
		logger.Warning("IPSec: sessions beside %s not ended: %v - %s", interfaceName, err, strings.TrimSpace(string(output)))
		return
	}
	for _, s := range parseIKESessions(string(output)) {
		if s.Connection == interfaceName || !isConnectionOfInterface(s.Connection, interfaceName) {
			continue
		}
		// Another interface may be called "<interface>-eap" itself.
		if _, err := readFileWithSudo(filepath.Join(SwanctlConfigDir, s.Connection+".conf")); err == nil {
			continue
		}
		if err := terminateIKESAByUniqueID(s.UniqueID); err != nil {
			logger.Warning("IPSec: session #%s on %s not ended: %v", s.UniqueID, s.Connection, err)
		}
	}
}

// sessionsOfClient picks the sessions on interfaceName that belong to the
// client. The virtual IP only decides when no session carries its identity.
func sessionsOfClient(sessions []ikeSession, interfaceName string, client ipsecClientMatch) []ikeSession {
	var byIdentity, byAddress []ikeSession
	for _, s := range sessions {
		if !isConnectionOfInterface(s.Connection, interfaceName) {
			continue
		}
		matched := client.CommonName != "" && strings.EqualFold(commonNameOfDN(s.RemoteID), client.CommonName)
		for _, id := range client.Identities {
			matched = matched || strings.EqualFold(s.RemoteID, id)
		}
		if matched {
			byIdentity = append(byIdentity, s)
			continue
		}
		for _, ip := range client.VirtualIPs {
			for _, have := range s.VirtualIPs {
				if ip == have {
					byAddress = append(byAddress, s)
				}
			}
		}
	}
	if len(byIdentity) > 0 {
		return byIdentity
	}
	return byAddress
}

// terminateIPSecClientSessions ends every session of the client on
// interfaceName and returns how many there were. No session is success: the
// client is not connected.
func (w *WebSocketAgent) terminateIPSecClientSessions(interfaceName string, client ipsecClientMatch) (int, error) {
	output, err := execCommand("swanctl", "--list-sas").CombinedOutput() // #nosec G204 -- fixed arguments
	if err != nil {
		return 0, fmt.Errorf("swanctl --list-sas failed: %w - %s", err, strings.TrimSpace(string(output)))
	}
	ended := 0
	for _, s := range sessionsOfClient(parseIKESessions(string(output)), interfaceName, client) {
		if err := terminateIKESAByUniqueID(s.UniqueID); err != nil {
			return ended, err
		}
		logger.Info("IPSec: ended session #%s of %s on %s", s.UniqueID, s.RemoteID, interfaceName)
		w.reportIPSecSessionEnded(s)
		ended++
	}
	return ended, nil
}

// reportIPSecSessionEnded reports a session that was ended on purpose at once.
// The monitor would wait a few polls for it to come back and, if the client
// does, treat the new session as the old one: the gateway would never learn
// that the client is connected again.
func (w *WebSocketAgent) reportIPSecSessionEnded(s ikeSession) {
	w.ipsecSAMonMutex.Lock()
	m := w.ipsecSAMon
	w.ipsecSAMonMutex.Unlock()
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	is := func(sa *ipsecSAState) bool {
		return sa.ConnectionName == s.Connection && sa.RemoteID == s.RemoteID
	}
	for key, sa := range m.known {
		if is(sa) {
			delete(m.known, key)
			m.sendDisconnectedEvent(sa)
		}
	}
	for key, pd := range m.pendingDisconnects {
		if is(pd.SA) {
			delete(m.pendingDisconnects, key)
			m.sendDisconnectedEvent(pd.SA)
		}
	}
}

// ipsecCRLDir is where strongSwan reads certificate revocation lists from.
const ipsecCRLDir = "/etc/swanctl/x509crl"

// ipsecCRLRenewBefore: a CRL that runs out sooner than this is replaced even
// when it lists the same certificates.
const ipsecCRLRenewBefore = 30 * 24 * time.Hour

var ipsecCRLName = regexp.MustCompile(`^[a-z0-9-]{1,80}$`)

// ipsecLoadCRLCommand installs a CA's certificate revocation list and loads it
// into strongSwan, which then refuses the listed client certificates.
//
// Args: name (file name without extension), crl_pem.
func (w *WebSocketAgent) ipsecLoadCRLCommand(args map[string]interface{}) *CommandResult {
	name := getStringArg(args, "name", "")
	crlPEM := getStringArg(args, "crl_pem", "")
	if !ipsecCRLName.MatchString(name) {
		return &CommandResult{Success: false, Error: "name is required (a-z, 0-9 and - only)"}
	}
	next, err := parseCRLPEM([]byte(crlPEM))
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("crl_pem is not a revocation list: %v", err)}
	}

	target := filepath.Join(ipsecCRLDir, name+".pem")
	var current *x509.RevocationList
	if have, readErr := readFileWithSudo(target); readErr == nil {
		current, _ = parseCRLPEM(have)
	}
	if !crlNeedsUpdate(current, next, time.Now()) {
		return &CommandResult{Success: true, Result: map[string]interface{}{"status": "unchanged", "file": target}}
	}

	if err := mkdirWithSudo(ipsecCRLDir, 0755); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to create %s: %v", ipsecCRLDir, err)}
	}
	if err := writeFileWithSudo(target, []byte(crlPEM), 0644); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to write %s: %v", target, err)}
	}
	output, err := execCommand("swanctl", "--load-creds").CombinedOutput() // #nosec G204 -- fixed arguments
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to load the revocation list: %v - %s", err, strings.TrimSpace(string(output)))}
	}
	// strongSwan keeps checking against lists it has used before, so a client
	// that dropped off the list would stay refused.
	if output, err := execCommand("swanctl", "--flush-certs", "--type", "x509_crl").CombinedOutput(); err != nil { // #nosec G204 -- fixed arguments
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to drop the previous revocation list: %v - %s", err, strings.TrimSpace(string(output)))}
	}
	logger.Info("IPSec: revocation list %s loaded (%d certificate(s) refused)", target, len(next.RevokedCertificateEntries))
	return &CommandResult{Success: true, Result: map[string]interface{}{
		"status": "loaded", "file": target, "revoked": len(next.RevokedCertificateEntries),
	}}
}

func parseCRLPEM(data []byte) (*x509.RevocationList, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("no PEM block")
	}
	return x509.ParseRevocationList(block.Bytes)
}

// crlNeedsUpdate reports whether next has to replace current: another set of
// certificates, or the current list runs out soon. Without a current list an
// empty one changes nothing.
func crlNeedsUpdate(current, next *x509.RevocationList, now time.Time) bool {
	if current == nil {
		return len(next.RevokedCertificateEntries) > 0
	}
	return crlFingerprint(current) != crlFingerprint(next) || current.NextUpdate.Before(now.Add(ipsecCRLRenewBefore))
}

// crlFingerprint identifies the set of certificates a list revokes, and its
// issuer, independent of order and number.
func crlFingerprint(list *x509.RevocationList) string {
	seen := map[string]bool{}
	for _, e := range list.RevokedCertificateEntries {
		seen[e.SerialNumber.String()] = true
	}
	serials := make([]string, 0, len(seen))
	for s := range seen {
		serials = append(serials, s)
	}
	sort.Strings(serials)
	sum := sha256.Sum256([]byte(string(list.RawIssuer) + "|" + strings.Join(serials, ",")))
	return hex.EncodeToString(sum[:])
}

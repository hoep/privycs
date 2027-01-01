package main

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

const openvpnServerCertRenewBefore = 30 * 24 * time.Hour

// renewOpenVPNServerCertCommand replaces the certificate of an OpenVPN server when
// it ends within renew_before_days. Clients trust the CA and the name, and both
// stay the same. OpenVPN reads the certificate when it starts, so a running server
// is restarted and its clients connect again.
//
// The answer names the end of the certificate that was found (expires_at) and
// whether it was replaced (renewed). renew_error says why a due one was not; it is
// no failed command, as the gateway needs the date to judge it.
func (w *WebSocketAgent) renewOpenVPNServerCertCommand(args map[string]interface{}) *CommandResult {
	name, _ := args["interface_name"].(string)
	if !isValidInterfaceName(name) {
		return &CommandResult{Success: false, Error: "invalid interface name"}
	}
	before := openvpnServerCertRenewBefore
	if days, ok := args["renew_before_days"].(float64); ok && days > 0 {
		before = time.Duration(days * 24 * float64(time.Hour))
	}

	paths := GetPKIPaths(name)
	used := map[string]interface{}{"interface_name": name}
	preservePKIFromExistingConfig(filepath.Join(openVPNServerConfigDir, name+".conf"), used)
	certPath, _ := used["server_cert_path"].(string)
	keyPath, _ := used["server_key_path"].(string)
	if certPath == "" {
		certPath = paths.ServerCertPath
	}
	certPEM, err := readFileWithSudo(certPath)
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("the server certificate could not be read: %v", err)}
	}
	block, _ := pem.Decode(certPEM)
	if block == nil {
		return &CommandResult{Success: false, Error: "the server certificate is not in PEM format"}
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("the server certificate could not be read: %v", err)}
	}

	result := map[string]interface{}{"expires_at": cert.NotAfter.UTC().Format(time.RFC3339), "renewed": false}
	if time.Until(cert.NotAfter) > before {
		return &CommandResult{Success: true, Result: result}
	}
	if certPath != paths.ServerCertPath || (keyPath != "" && keyPath != paths.ServerKeyPath) {
		err = errors.New("the server uses certificate files that Privycs does not manage")
	} else {
		err = renewOpenVPNServerCert(name, paths, cert, result)
	}
	if err != nil {
		logger.Error("OpenVPN server certificate of %s not renewed: %v", name, err)
		result["renew_error"] = err.Error()
	}
	return &CommandResult{Success: true, Result: result}
}

// renewOpenVPNServerCert issues and installs the new certificate and puts it into
// result. When the server does not start with it, the former one comes back.
func renewOpenVPNServerCert(name string, paths PKIPaths, former *x509.Certificate, result map[string]interface{}) error {
	caCert, caKey, err := loadCA(paths)
	if err != nil {
		return err
	}
	if !caCert.NotAfter.After(former.NotAfter.Add(24 * time.Hour)) {
		return errors.New("its certificate authority expires soon as well")
	}
	// The CA on the site must be the one the clients know.
	if err := former.CheckSignatureFrom(caCert); err != nil {
		return fmt.Errorf("the certificate authority on the site is not the one of the server: %w", err)
	}
	formerCert, err := readFileWithSudo(paths.ServerCertPath)
	if err != nil {
		return err
	}
	formerKey, err := readFileWithSudo(paths.ServerKeyPath)
	if err != nil {
		return fmt.Errorf("the key of the server could not be read: %w", err)
	}
	certPEM, keyPEM, err := issueServerCert(caCert, caKey, former.Subject, former.DNSNames)
	if err != nil {
		return err
	}

	install := func(cert, key []byte) error {
		if err := writeFileWithSudo(paths.ServerKeyPath, key, 0600); err != nil {
			return err
		}
		return writeFileWithSudo(paths.ServerCertPath, cert, 0600)
	}
	running := isOpenVPNServiceRunning(name)
	err = install(certPEM, keyPEM)
	if err == nil && running {
		err = restartOpenVPNService(name)
	}
	if err != nil {
		if back := install(formerCert, formerKey); back != nil {
			return fmt.Errorf("%w; the former certificate could not be put back: %w", err, back)
		}
		if running {
			if back := restartOpenVPNService(name); back != nil {
				return fmt.Errorf("%w; the server does not start with the former certificate either: %w", err, back)
			}
		}
		return fmt.Errorf("the former certificate is in use again: %w", err)
	}
	result["renewed"] = true
	result["restarted"] = running
	result["server_cert"] = string(certPEM)
	result["server_key"] = string(keyPEM)
	logger.Info("OpenVPN server certificate of %s renewed (the former one ends %s)", name, former.NotAfter.Format("2006-01-02"))
	return nil
}

func restartOpenVPNService(name string) error {
	out, err := execCommand("systemctl", "restart", "openvpn-server@"+name).CombinedOutput()
	if err != nil {
		return fmt.Errorf("the server did not start: %w (%s)", err, bytes.TrimSpace(out))
	}
	time.Sleep(openvpnRestartCheckDelay)
	if !isOpenVPNServiceRunning(name) {
		return errors.New("the server stopped again after its start")
	}
	return nil
}

// openvpnRestartCheckDelay is how long a server gets to fail (shorter in tests).
var openvpnRestartCheckDelay = 2 * time.Second

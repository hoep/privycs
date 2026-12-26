package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// enrollTimeout: the gateway sets the device up on its site before it answers,
// with a certificate for every protocol, and undoes everything when the device
// does not wait.
const enrollTimeout = 3 * time.Minute

// errEnrollV2Unknown: the gateway is too old for this kind of enrollment. Any
// other refusal is final; retrying it the old way would hide the reason.
var errEnrollV2Unknown = errors.New("the gateway does not know multi-protocol enrollment")

// RunEnrollV2 performs multi-protocol enrollment with the v2 API
func RunEnrollV2(gatewayURL, token string, log *Logger) error {
	hostname, _ := os.Hostname()

	reqBody := map[string]interface{}{
		"token":    token,
		"hostname": hostname,
		"os":       getOSName(),
		"arch":     getArchName(),
		"version":  getConnectVersion(),
	}

	bodyJSON, _ := json.Marshal(reqBody)

	url := strings.TrimRight(gatewayURL, "/") + "/api/v1/connect/enroll/v2"
	log.Info("Enrolling via v2 API: %s", url)

	client := &http.Client{
		Timeout: enrollTimeout,
		Transport: &http.Transport{
			// #nosec G402 -- insecureTLS is false by default; verification is skipped only when the user passes the explicit --insecure/-k flag (curl-style opt-out for self-signed gateways)
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureTLS},
		},
	}

	resp, err := client.Post(url, "application/json", bytes.NewReader(bodyJSON))
	if err != nil {
		return fmt.Errorf("failed to contact gateway: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed {
		return errEnrollV2Unknown
	}
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		var answer struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &answer) == nil && answer.Error != "" {
			return fmt.Errorf("enrollment failed: %s", answer.Error)
		}
		return fmt.Errorf("enrollment failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var enrollResp struct {
		Success            bool     `json:"success"`
		PeerID             int      `json:"peer_id"`
		AgentID            string   `json:"agent_id"`
		AvailableProtocols []string `json:"available_protocols"`
		DefaultProtocol    string   `json:"default_protocol"`
		WireGuard          *struct {
			Interface struct {
				PrivateKey string `json:"private_key"`
				Address    string `json:"address"`
				DNS        string `json:"dns"`
				MTU        int    `json:"mtu,omitempty"`
			} `json:"interface"`
			Peer struct {
				PublicKey           string `json:"public_key"`
				PresharedKey        string `json:"preshared_key"`
				Endpoint            string `json:"endpoint"`
				AllowedIPs          string `json:"allowed_ips"`
				PersistentKeepalive int    `json:"persistent_keepalive"`
			} `json:"peer"`
		} `json:"wireguard"`
		OpenVPN *struct {
			ClientID   int    `json:"client_id"`
			ConfigFile string `json:"config_file"`
			Protocol   string `json:"protocol"`
			Port       int    `json:"port"`
			Endpoint   string `json:"endpoint"`
		} `json:"openvpn"`
		IPSec *struct {
			ConnectionID  int    `json:"connection_id"`
			RemoteAddress string `json:"remote_address"`
			RemoteID      string `json:"remote_id"`
			LocalID       string `json:"local_id"`
			IKEProposals  string `json:"ike_proposals"`
			ESPProposals  string `json:"esp_proposals"`
			RemoteTS      string `json:"remote_ts"`
			CACertPEM     string `json:"ca_cert_pem"`
			ClientCertPEM string `json:"client_cert_pem"`
			ClientKeyPEM  string `json:"client_key_pem"`
			LinuxConfig   string `json:"linux_config"`
		} `json:"ipsec"`
		NATTraversal *NATTraversalInfo `json:"nat_traversal"`
		JWTToken     string            `json:"connect_token"`
		Router       *RouterConfig     `json:"router"`
		Error        string            `json:"error"`
	}

	if err := json.Unmarshal(body, &enrollResp); err != nil {
		return fmt.Errorf("failed to parse enrollment response: %w", err)
	}

	if !enrollResp.Success {
		return fmt.Errorf("enrollment rejected: %s", enrollResp.Error)
	}

	log.Info("Enrollment successful: peer_id=%d protocols=%v", enrollResp.PeerID, enrollResp.AvailableProtocols)

	// Save enrollment state
	state := &ConnectState{
		GatewayURL: gatewayURL,
		AgentID:    enrollResp.AgentID,
		PeerID:     enrollResp.PeerID,
		JWTToken:   enrollResp.JWTToken,
		InterfName: "privycs0",
		EnrolledAt: time.Now(),
	}
	if err := SaveState(state); err != nil {
		return fmt.Errorf("failed to save enrollment state: %w", err)
	}

	// Save WireGuard config
	if enrollResp.WireGuard != nil {
		cfg := &EnrolledConfig{
			NATTraversal: enrollResp.NATTraversal,
			Router:       enrollResp.Router,
		}
		if cfg.Router != nil && cfg.Router.Enabled {
			log.Info("Router mode: advertising %s (NAT=%v)", cfg.Router.AdvertisedRoutes, cfg.Router.NAT)
		}
		cfg.Interface.PrivateKey = enrollResp.WireGuard.Interface.PrivateKey
		cfg.Interface.Address = enrollResp.WireGuard.Interface.Address
		cfg.Interface.DNS = enrollResp.WireGuard.Interface.DNS
		cfg.Interface.MTU = enrollResp.WireGuard.Interface.MTU
		cfg.Peer.PublicKey = enrollResp.WireGuard.Peer.PublicKey
		cfg.Peer.PresharedKey = enrollResp.WireGuard.Peer.PresharedKey
		cfg.Peer.Endpoint = enrollResp.WireGuard.Peer.Endpoint
		cfg.Peer.AllowedIPs = enrollResp.WireGuard.Peer.AllowedIPs
		cfg.Peer.PersistentKeepalive = enrollResp.WireGuard.Peer.PersistentKeepalive

		if err := SaveEnrolledConfig(cfg); err != nil {
			log.Warning("Failed to save WireGuard config: %v", err)
		}

		// Write .conf file
		confPath := statePath("privycs0.conf")
		if err := WriteWireGuardConf(cfg, confPath); err != nil {
			log.Warning("Failed to write WireGuard conf: %v", err)
		}
		log.Info("WireGuard config saved")
	}

	// Save OpenVPN config if available
	if enrollResp.OpenVPN != nil && enrollResp.OpenVPN.ConfigFile != "" {
		ovpnPath := statePath("privycs0.ovpn")
		if err := os.WriteFile(ovpnPath, []byte(enrollResp.OpenVPN.ConfigFile), 0600); err != nil {
			log.Warning("Failed to write OpenVPN config: %v", err)
		} else {
			log.Info("OpenVPN config saved (%s:%d %s)", enrollResp.OpenVPN.Endpoint, enrollResp.OpenVPN.Port, enrollResp.OpenVPN.Protocol)
		}
	}

	// Save IPSec config if available
	if enrollResp.IPSec != nil {
		ipsecCfg, _ := json.MarshalIndent(enrollResp.IPSec, "", "  ")
		ipsecPath := statePath("ipsec-config.json")
		if err := os.WriteFile(ipsecPath, ipsecCfg, 0600); err != nil {
			log.Warning("Failed to write IPSec config: %v", err)
		} else {
			log.Info("IPSec config saved (remote: %s)", enrollResp.IPSec.RemoteAddress)
		}
	}

	// Save available protocols
	if len(enrollResp.AvailableProtocols) > 0 {
		protocolsJSON, _ := json.Marshal(enrollResp.AvailableProtocols)
		_ = os.WriteFile(statePath("protocols.json"), protocolsJSON, 0600)
	}

	// Set default protocol
	defaultProto := enrollResp.DefaultProtocol
	if defaultProto == "" {
		defaultProto = "wireguard"
	}
	saveActiveProtocol(defaultProto)

	log.Info("Enrollment complete. Available protocols: %v (default: %s)", enrollResp.AvailableProtocols, defaultProto)
	log.Info("Run 'privycs-connect up' to connect, or 'privycs-connect daemon' for GUI mode")

	return nil
}

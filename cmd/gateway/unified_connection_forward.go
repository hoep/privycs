package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// The unified connection API creates and changes clients through the handlers
// the console uses (forwardCreate). It used to send its own commands to the
// site: a new client existed only in the running configuration or was refused,
// and changing a WireGuard client always failed, because no site knows the
// command peer.update.

// decodeConnectionConfig fills target from protocol_config. A field the target
// does not know is an error: ignoring it would report a setting as stored that
// is not.
func decodeConnectionConfig(cfg map[string]interface{}, target interface{}) error {
	if len(cfg) == 0 {
		return nil
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("invalid protocol_config")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("invalid protocol_config: %s", strings.TrimPrefix(err.Error(), "json: "))
	}
	return nil
}

// errRoutingNotHere refuses routing fields, which no client handler stores.
func errRoutingNotHere(providerPeerID *int, policy *string) error {
	if providerPeerID != nil || policy != nil {
		return fmt.Errorf("routing_provider_peer_id and routing_policy cannot be set here; assign the exit to the client instead")
	}
	return nil
}

// wireGuardPeerFromUnified maps a unified request onto the console's request.
// allowed_ips holds the client's own addresses and the networks behind it.
func wireGuardPeerFromUnified(req CreateUnifiedConnectionRequest, role string) (AddPeerRequest, error) {
	var peer AddPeerRequest
	if err := decodeConnectionConfig(req.ProtocolConfig, &peer); err != nil {
		return peer, err
	}
	if req.RoutingPolicy != nil && role == "overlay_clients" {
		peer.RoutingPolicy = *req.RoutingPolicy
		req.RoutingPolicy = nil
	}
	if err := errRoutingNotHere(req.RoutingProviderPeerID, req.RoutingPolicy); err != nil {
		return peer, err
	}
	peer.PeerName = req.ConnectionName
	peer.PublicKey = *req.PublicKey
	if req.Endpoint != nil {
		peer.Endpoint = *req.Endpoint
	}
	if req.PersistentKeepalive != nil {
		peer.PersistentKeepalive = *req.PersistentKeepalive
	}
	if role == "overlay_providers" {
		return peer, nil
	}
	if req.AllowedIPs != nil {
		hosts, networks := splitWGEntries(splitCommaList(*req.AllowedIPs))
		var v4, v6 []string
		for _, h := range hosts {
			if strings.Contains(h, ":") {
				v6 = append(v6, h)
			} else {
				v4 = append(v4, h)
			}
		}
		if peer.WgInterfaceIP == "" {
			peer.WgInterfaceIP = strings.Join(v4, ",")
		}
		if peer.WgInterfaceIPv6 == "" {
			peer.WgInterfaceIPv6 = strings.Join(v6, ",")
		}
		if peer.PeerNetworks == "" {
			peer.PeerNetworks = strings.Join(networks, ",")
		}
	}
	if peer.TunnelType == "" {
		peer.TunnelType = "full"
		if peer.ServerNetworks != "" {
			peer.TunnelType = "split"
		}
	}
	return peer, nil
}

// createWireGuardConnectionUnified creates a WireGuard client or exit.
func (g *Gateway) createWireGuardConnectionUnified(w http.ResponseWriter, r *http.Request, iface *UnifiedVPNInterface, req CreateUnifiedConnectionRequest) {
	if req.PublicKey == nil || *req.PublicKey == "" {
		respondWithError(w, http.StatusBadRequest, "public_key is required for WireGuard peers", nil)
		return
	}
	peer, err := wireGuardPeerFromUnified(req, iface.InterfaceRole)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	g.forwardCreate(w, r, peer, g.HandleAddPeerToInterface)
}

// createOpenVPNConnectionUnified creates an OpenVPN client with its certificate.
func (g *Gateway) createOpenVPNConnectionUnified(w http.ResponseWriter, r *http.Request, req CreateUnifiedConnectionRequest) {
	var client OpenVPNClientCreateRequest
	err := errRoutingNotHere(req.RoutingProviderPeerID, req.RoutingPolicy)
	if err == nil {
		err = decodeConnectionConfig(req.ProtocolConfig, &client)
	}
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	client.ClientName = req.ConnectionName
	g.forwardCreate(w, r, client, g.HandleCreateOpenVPNClient)
}

// wireGuardUpdateFromUnified returns the console's update request. It carries
// only the fields that were sent, because an absent one keeps its value.
func wireGuardUpdateFromUnified(req UpdateUnifiedConnectionRequest, role string) (map[string]interface{}, error) {
	if err := errRoutingNotHere(req.RoutingProviderPeerID, req.RoutingPolicy); err != nil {
		return nil, err
	}
	body := map[string]interface{}{}
	if req.AllowedIPs != nil && role != "overlay_providers" {
		hosts, networks := splitWGEntries(splitCommaList(*req.AllowedIPs))
		if len(hosts) == 0 {
			return nil, fmt.Errorf("allowed_ips must contain the client's own address")
		}
		body["allowed_ips"] = hosts
		body["peer_networks"] = strings.Join(networks, ",")
	}
	for k, v := range req.ProtocolConfig {
		body[k] = v
	}
	if req.ConnectionName != nil {
		body["peer_name"] = *req.ConnectionName
	}
	if req.Endpoint != nil {
		body["endpoint"] = *req.Endpoint
	}
	if req.PersistentKeepalive != nil {
		body["persistent_keepalive"] = *req.PersistentKeepalive
	}
	return body, nil
}

// updateConnectionUnified changes the settings of a WireGuard or OpenVPN client.
func (g *Gateway) updateConnectionUnified(w http.ResponseWriter, r *http.Request, conn *UnifiedVPNConnection, req UpdateUnifiedConnectionRequest) {
	if conn.Protocol == "wireguard" {
		body, err := wireGuardUpdateFromUnified(req, conn.InterfaceRole)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}
		g.forwardCreate(w, r, body, g.HandleUpdatePeer)
		return
	}
	var client OpenVPNClientUpdateRequest
	err := errRoutingNotHere(req.RoutingProviderPeerID, req.RoutingPolicy)
	if err == nil && (req.AllowedIPs != nil || req.Endpoint != nil || req.PersistentKeepalive != nil) {
		err = fmt.Errorf("allowed_ips, endpoint and persistent_keepalive apply to WireGuard only")
	}
	if err == nil {
		err = decodeConnectionConfig(req.ProtocolConfig, &client)
	}
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if req.ConnectionName != nil {
		client.ClientName = req.ConnectionName
	}
	g.forwardCreate(w, r, client, g.HandleUpdateOpenVPNClient)
}

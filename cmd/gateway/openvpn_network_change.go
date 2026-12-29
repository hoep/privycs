package main

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// A new network of an OpenVPN server used to reach only the server itself. Its
// clients kept their fixed addresses of the former network, in the database and
// in the files the server hands them out from, so they connected and had no
// traffic; and the site's DNS kept listening on the former server address only.

// moveOpenVPNClientAddress maps a client's address into the new network with
// the same host number. An address that is already in it, or that was not in the
// former network, stays.
func moveOpenVPNClientAddress(addr, oldCIDR, newCIDR string) string {
	ip := net.ParseIP(addr)
	_, oldNet, oldErr := net.ParseCIDR(oldCIDR)
	_, newNet, newErr := net.ParseCIDR(newCIDR)
	if ip == nil || oldErr != nil || newErr != nil || newNet.Contains(ip) || !oldNet.Contains(ip) {
		return addr
	}
	v6 := oldNet.IP.To4() == nil
	if (newNet.IP.To4() == nil) != v6 {
		return addr
	}
	host := new(big.Int).Sub(ipToInt(ip), ipToInt(oldNet.IP))
	if moved := intToIP(host.Add(host, ipToInt(newNet.IP)), v6); moved != nil {
		return moved.String()
	}
	return addr
}

// planOpenVPNClientMoves returns the clients whose fixed address changes with
// the server's network. It fails when one has no valid address there, before
// anything was changed.
func planOpenVPNClientMoves(clients []repository.OpenVPNClientAddress, oldV4, newV4, oldV6, newV6 string) ([]repository.OpenVPNClientAddress, error) {
	var moves []repository.OpenVPNClientAddress
	usedBy := map[string]string{}
	place := func(name, addr, oldCIDR, newCIDR string) (string, error) {
		if addr == "" || newCIDR == "" || newCIDR == oldCIDR {
			return addr, nil
		}
		moved := moveOpenVPNClientAddress(addr, oldCIDR, newCIDR)
		_, newNet, err := net.ParseCIDR(newCIDR)
		if err != nil || (moved == addr && !newNet.Contains(net.ParseIP(addr))) {
			return addr, nil // was outside the former network already
		}
		if err := validateOpenVPNClientAddress(moved, newCIDR); err != nil {
			return "", fmt.Errorf("the fixed address of client %q does not fit the new network (%w)", name, err)
		}
		if other, taken := usedBy[moved]; taken {
			return "", fmt.Errorf("clients %q and %q would get the same address %s in the new network", other, name, moved)
		}
		usedBy[moved] = name
		return moved, nil
	}
	for _, c := range clients {
		v4, err := place(c.Name, c.IPv4, oldV4, newV4)
		if err != nil {
			return nil, err
		}
		v6, err := place(c.Name, c.IPv6, oldV6, newV6)
		if err != nil {
			return nil, err
		}
		if v4 != c.IPv4 || v6 != c.IPv6 {
			moves = append(moves, repository.OpenVPNClientAddress{ID: c.ID, Name: c.Name, IPv4: v4, IPv6: v6})
		}
	}
	return moves, nil
}

// openvpnClientMovesFor plans the moves for an interface update. On error the
// status says whose fault it is.
func (g *Gateway) openvpnClientMovesFor(ctx context.Context, existing *OpenVPNInterface, newV4, newV6 string) ([]repository.OpenVPNClientAddress, int, error) {
	clients, err := repository.NewOpenVPNSQL(g.dbManager.GetDB()).ListClientAddresses(ctx, existing.ID)
	if err != nil {
		logger.Error("OpenVPN %s: %v", existing.InterfaceName, err)
		return nil, http.StatusInternalServerError, errors.New("failed to read the clients of this interface")
	}
	oldV4, oldV6 := openvpnServerCIDRs(existing)
	moves, err := planOpenVPNClientMoves(clients, oldV4, newV4, oldV6, newV6)
	if err != nil {
		return nil, http.StatusConflict, err
	}
	return moves, http.StatusOK, nil
}

// followOpenVPNNetworkChange brings along what depends on the server's network
// once the site runs with the new one and the row is stored: the clients' fixed
// addresses, their files on the site, and the site's DNS. A client that
// reconnected in between holds its former address, so a running server is
// restarted once more after the files are written.
func (g *Gateway) followOpenVPNNetworkChange(ctx context.Context, existing *OpenVPNInterface, moves []repository.OpenVPNClientAddress, running bool) error {
	db := repository.NewOpenVPNSQL(g.dbManager.GetDB())
	if err := db.MoveClientAddresses(ctx, moves); err != nil {
		return fmt.Errorf("the fixed addresses of the clients were not moved: %w", err)
	}
	clients, err := db.ListClientAddresses(ctx, existing.ID)
	if err != nil {
		return err
	}
	var failed error
	for _, c := range clients {
		// Every file names the server's address, also without a fixed one.
		if err := g.triggerExcludedNetworkCCDUpdate(ctx, c.ID); err != nil && failed == nil {
			failed = fmt.Errorf("settings of client %q not applied on the site: %w", c.Name, err)
		}
	}
	if running && len(clients) > 0 {
		if _, err := g.SendCommandAndWait(existing.AgentID, "openvpn_restart", map[string]interface{}{
			"interface_name": existing.InterfaceName,
		}, 30*time.Second); err != nil && failed == nil {
			failed = fmt.Errorf("server not restarted: %w", err)
		}
	}
	if err := g.PushDNSConfigToAgent(existing.AgentID); err != nil {
		logger.Error("OpenVPN %s: DNS of site %s not updated after the network change: %v", existing.InterfaceName, existing.AgentID, err)
	}
	logger.Info("OpenVPN %s: network changed, %d of %d client addresses moved", existing.InterfaceName, len(moves), len(clients))
	return failed
}

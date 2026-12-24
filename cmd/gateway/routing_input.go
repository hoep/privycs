package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"

	"github.com/lib/pq"

	"github.com/hoep/privycs/pkg/logger"
)

// routingInputError is a problem with what the operator entered.
type routingInputError struct{ error }

func routingInputErrorf(format string, args ...interface{}) error {
	return routingInputError{fmt.Errorf(format, args...)}
}

// respondRoutingFailure answers with the status and the reason that fit err.
// what names the failed action ("save the network").
func respondRoutingFailure(w http.ResponseWriter, what string, err error) {
	var input routingInputError
	if errors.As(err, &input) {
		respondWithError(w, http.StatusBadRequest, input.Error(), nil)
		return
	}
	if errors.Is(err, errRoutingNotFound) {
		respondWithError(w, http.StatusNotFound, "Could not "+what+": it no longer exists", nil)
		return
	}
	logger.Error("[RoutingAPI] Could not %s: %v", what, err)
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case "23505":
			respondWithError(w, http.StatusConflict, "Could not "+what+": the name is already in use", nil)
			return
		case "23503":
			respondWithError(w, http.StatusBadRequest, "Could not "+what+": something it refers to no longer exists", nil)
			return
		case "23514", "22P02", "22001", "22003":
			respondWithError(w, http.StatusBadRequest, "Could not "+what+": a value is not valid", err)
			return
		}
	}
	respondWithError(w, http.StatusInternalServerError, "Could not "+what, err)
}

func normalizeRoutingName(name *string, what string) error {
	*name = strings.TrimSpace(*name)
	if *name == "" {
		return routingInputErrorf("Enter a name for the %s", what)
	}
	if len([]rune(*name)) > 100 {
		return routingInputErrorf("The name of the %s can have 100 characters at most", what)
	}
	return nil
}

// normalizeRoutingCIDR accepts a network, or a single address as a /32 or /128.
func normalizeRoutingCIDR(cidr *string) error {
	p, err := parseWGPrefix(strings.TrimSpace(*cidr))
	if err != nil {
		return routingInputErrorf("%q is not a network in CIDR notation, for example 192.168.1.0/24", *cidr)
	}
	if p != p.Masked() {
		return routingInputErrorf("%s is an address inside a network; the network is %s", p, p.Masked())
	}
	*cidr = p.String()
	return nil
}

// networkTypes are the types the networks table accepts.
var networkTypes = map[string]bool{
	"datacenter": true, "office": true, "remote_office": true, "cloud_vpc": true, "vpn_subnet": true,
	"management": true, "dmz": true, "customer_network": true, "partner_network": true, "other": true,
}

func normalizeNetworkInput(n *Network) error {
	if err := normalizeRoutingName(&n.NetworkName, "network"); err != nil {
		return err
	}
	if err := normalizeRoutingCIDR(&n.NetworkCIDR); err != nil {
		return err
	}
	if !networkTypes[n.NetworkType] {
		return routingInputErrorf("Select a network type")
	}
	normalizeNetworkVlan(n)
	if n.VlanID != nil && (*n.VlanID < 1 || *n.VlanID > 4094) {
		return routingInputErrorf("The VLAN ID must be between 1 and 4094")
	}
	return nil
}

// normalizeOptionalText turns an empty string into nil.
func normalizeOptionalText(s **string) {
	if *s == nil {
		return
	}
	if t := strings.TrimSpace(**s); t == "" {
		*s = nil
	} else {
		*s = &t
	}
}

// normalizeRouteHop checks next hop, interface, metric and table of a template
// or of the overrides of an assignment.
func normalizeRouteHop(gateway, iface **string, metric int, table *int) error {
	normalizeOptionalText(gateway)
	normalizeOptionalText(iface)
	if *gateway != nil {
		p, err := parseWGPrefix(**gateway)
		if err != nil || !p.IsSingleIP() {
			return routingInputErrorf("%q is not a valid gateway address", **gateway)
		}
		a := p.Addr().String()
		*gateway = &a
	}
	if *iface != nil && (len(**iface) > 15 || strings.HasPrefix(**iface, "-") || strings.ContainsAny(**iface, " \t/")) {
		return routingInputErrorf("%q is not a valid interface name", **iface)
	}
	if metric < 0 || int64(metric) > 4294967295 {
		return routingInputErrorf("The metric must be between 0 and 4294967295")
	}
	if table != nil {
		if *table == 254 { // the main table, which is stored as 0
			*table = 0
		}
		if *table < 0 || *table > 252 {
			return routingInputErrorf("The routing table must be between 1 and 252, or 0 for the main table")
		}
	}
	return nil
}

func normalizeRouteTemplateInput(t *RouteTemplate) error {
	if err := normalizeRoutingName(&t.TemplateName, "template"); err != nil {
		return err
	}
	normalizeOptionalText(&t.DestinationCIDR)
	switch {
	case len(t.NetworkIDs) > 0: // the network list wins over both older fields
		t.DestinationNetworkID, t.DestinationCIDR = nil, nil
	case t.DestinationNetworkID != nil:
		t.DestinationCIDR = nil
	case t.DestinationCIDR == nil:
		return routingInputErrorf("Select at least one network or enter a destination")
	default:
		if err := normalizeRoutingCIDR(t.DestinationCIDR); err != nil {
			return err
		}
	}
	if err := normalizeRouteHop(&t.Gateway, &t.InterfaceName, t.Metric, &t.RoutingTableID); err != nil {
		return err
	}
	if t.Gateway == nil && t.InterfaceName == nil {
		return routingInputErrorf("Enter a gateway or an interface")
	}
	if t.Gateway != nil && t.DestinationCIDR != nil && !sameIPVersion(*t.Gateway, *t.DestinationCIDR) {
		return routingInputErrorf("The gateway %s and the destination %s are not the same IP version", *t.Gateway, *t.DestinationCIDR)
	}
	return nil
}

func sameIPVersion(gateway, cidr string) bool {
	g, gErr := netip.ParseAddr(gateway)
	d, dErr := netip.ParsePrefix(cidr)
	return gErr != nil || dErr != nil || g.Is4() == d.Addr().Is4()
}

func normalizeRouteAssignmentInput(a *RouteAssignment) error {
	if err := validateRouteAssignmentInput(a); err != nil {
		return routingInputError{err}
	}
	if a.TargetType == "agent" {
		a.AgentGroupID = nil
	} else {
		a.AgentID = nil
	}
	metric := 0
	if a.OverrideMetric != nil {
		metric = *a.OverrideMetric
	}
	return normalizeRouteHop(&a.OverrideGateway, &a.OverrideInterface, metric, a.OverrideRoutingTableID)
}

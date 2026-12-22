//go:build integration

package main

import (
	"database/sql"
	"testing"
)

// get_client_routing_assignment() read wp.veth_host / wp.veth_namespace,
// columns wireguard_peers does not have, so every call failed -- even for a
// client without a routing rule, because PL/pgSQL resolves the columns when
// it plans the query. GET /ipsec/connections/{id}/routing answered 500.
func TestGetClientRoutingAssignmentFunction_RunsOnRealDatabase(t *testing.T) {
	_, db := newIntegrationGateway(t)
	for _, protocol := range []string{"ipsec", "wireguard", "openvpn"} {
		var exitID sql.NullInt64
		err := db.QueryRow(`SELECT exit_id FROM get_client_routing_assignment($1, $2)`, 1, protocol).Scan(&exitID)
		if err != nil && err != sql.ErrNoRows {
			t.Fatalf("%s: %v", protocol, err)
		}
	}
}

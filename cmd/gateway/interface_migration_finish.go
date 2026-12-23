package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Final step of an interface move: remove the source without losing anything
// that hangs on it.

// moveTeardownTimeout bounds the removal on the source site.
const moveTeardownTimeout = 30 * time.Second

// moveProtocol holds what differs between the protocols.
type moveProtocol struct {
	deleteCommand string // stops the interface as well, for all protocols
	nameQuery     string
	existsQuery   string
	carryOver     []string // $1 = target interface, $2 = source interface
	deleteQuery   string
}

var moveProtocols = map[string]moveProtocol{
	"wireguard": {
		deleteCommand: "delete_wireguard_interface",
		nameQuery:     `SELECT interface_name FROM wireguard_interfaces WHERE id = $1`,
		existsQuery:   `SELECT EXISTS (SELECT 1 FROM wireguard_interfaces WHERE id = $1)`,
		carryOver: []string{
			`UPDATE peer_templates SET interface_id = $1 WHERE interface_id = $2`,
			// Interfaces and clients that use the moved provider interface.
			`UPDATE wireguard_interfaces SET overlay_provider_interface_id = $1 WHERE overlay_provider_interface_id = $2`,
			`UPDATE openvpn_interfaces SET overlay_provider_interface_id = $1 WHERE overlay_provider_interface_id = $2`,
			`UPDATE ipsec_interfaces SET overlay_provider_interface_id = $1 WHERE overlay_provider_interface_id = $2`,
			`UPDATE peer_routing_rules r SET routing_provider_peer_id = n.id
			   FROM wireguard_peers o
			   JOIN wireguard_peers n ON n.public_key = o.public_key AND n.interface_id = $1
			  WHERE o.interface_id = $2 AND r.routing_provider_peer_id = o.id`,
			`UPDATE peer_routing_rules SET server_interface_id = $1 WHERE server_interface_id = $2`,
			`UPDATE exit_pool_members m SET exit_id = n.id
			   FROM wireguard_peers o
			   JOIN wireguard_peers n ON n.public_key = o.public_key AND n.interface_id = $1
			  WHERE o.interface_id = $2 AND m.exit_vpn_type = 'wireguard' AND m.exit_id = o.id`,
			`UPDATE exit_pool_members SET provider_interface_id = $1
			  WHERE provider_interface_id = $2 AND provider_interface_type = 'wireguard'`,
			`UPDATE overlay_provider_interface_exits SET interface_id = $1
			  WHERE interface_id = $2 AND interface_vpn_type = 'wireguard'`,
		},
		deleteQuery: `DELETE FROM wireguard_interfaces WHERE id = $1`,
	},
	"openvpn": {
		deleteCommand: "openvpn_delete_interface",
		nameQuery:     `SELECT interface_name FROM openvpn_interfaces WHERE id = $1`,
		existsQuery:   `SELECT EXISTS (SELECT 1 FROM openvpn_interfaces WHERE id = $1)`,
		carryOver: []string{
			`UPDATE openvpn_overlay_exits SET interface_id = $1 WHERE interface_id = $2`,
			`UPDATE exit_pool_members SET provider_interface_id = $1
			  WHERE provider_interface_id = $2 AND provider_interface_type = 'openvpn'`,
			`UPDATE overlay_provider_interface_exits SET interface_id = $1
			  WHERE interface_id = $2 AND interface_vpn_type = 'openvpn'`,
		},
		deleteQuery: `DELETE FROM openvpn_interfaces WHERE id = $1`,
	},
	"ipsec": {
		deleteCommand: "ipsec_delete_interface",
		nameQuery:     `SELECT interface_name FROM ipsec_interfaces WHERE id = $1`,
		existsQuery:   `SELECT EXISTS (SELECT 1 FROM ipsec_interfaces WHERE id = $1)`,
		carryOver: []string{
			`UPDATE ipsec_connection_templates SET interface_id = $1 WHERE interface_id = $2`,
		},
		deleteQuery: `DELETE FROM ipsec_interfaces WHERE id = $1`,
	},
}

// checkMovable refuses to move an interface that something else is bound to on
// its site. Deleting the source would silently cut a site-to-site link off its
// interface or drop a TCP tunnel.
func checkMovable(ctx context.Context, db *sql.DB, req MigrationRequest) error {
	if req.Mode != "move" {
		return nil
	}
	if req.Protocol != "wireguard" {
		return checkRulesFindProvider(ctx, db, req)
	}
	var links, tunnels int
	if err := db.QueryRowContext(ctx, `
		SELECT (SELECT COUNT(*) FROM site_to_site_links WHERE site_a_interface_id = $1 OR site_b_interface_id = $1),
		       (SELECT COUNT(*) FROM tcp_tunnels WHERE interface_id = $1)`, req.InterfaceID).Scan(&links, &tunnels); err != nil {
		return fmt.Errorf("check what uses the interface: %w", err)
	}
	if links > 0 {
		return fmt.Errorf("the interface belongs to a site-to-site link and cannot be moved: delete the link and create it at the target site")
	}
	if tunnels > 0 {
		return fmt.Errorf("a TCP tunnel uses the interface: delete the tunnel first and create it again at the target site")
	}
	return nil
}

// checkRulesFindProvider refuses a move that would drop the exit rules of
// OpenVPN or IPSec clients.
func checkRulesFindProvider(ctx context.Context, db *sql.DB, req MigrationRequest) error {
	rules, err := lostExitRules(ctx, db, req)
	if err != nil {
		return err
	}
	if rules > 0 {
		return fmt.Errorf("the target site has no overlay provider interface, so the exit rules of %d client(s) would be lost: create one there first", rules)
	}
	return nil
}

// lostExitRules counts the exit rules of OpenVPN or IPSec clients that cannot
// exist on the target site: such a rule belongs to the overlay provider
// interface of the client's site. WireGuard rules belong to the client's own
// interface and are never lost.
func lostExitRules(ctx context.Context, db *sql.DB, req MigrationRequest) (int, error) {
	var query string
	switch req.Protocol {
	case "openvpn":
		query = `SELECT COUNT(*) FROM peer_routing_rules r JOIN openvpn_clients c ON c.id = r.openvpn_client_id
			WHERE c.interface_id = $1 AND r.enabled = true`
	case "ipsec":
		query = `SELECT COUNT(*) FROM peer_routing_rules r JOIN ipsec_connections c ON c.id = r.ipsec_connection_id
			WHERE c.interface_id = $1 AND r.enabled = true`
	default:
		return 0, nil
	}
	var rules, providers int
	if err := db.QueryRowContext(ctx, query, req.InterfaceID).Scan(&rules); err != nil {
		return 0, fmt.Errorf("check exit rules: %w", err)
	}
	if rules == 0 {
		return 0, nil
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_interfaces
		WHERE agent_id = $1 AND interface_role = 'overlay_providers'`, req.TargetAgentID).Scan(&providers); err != nil {
		return 0, fmt.Errorf("check overlay providers of the target site: %w", err)
	}
	if providers > 0 {
		return 0, nil
	}
	return rules, nil
}

// exitWarnings tells what the copy lacks for its exits because of the overlay
// providers of the target site. The operator sees it before starting, when a
// twin is created, and on the finished job.
func (ms *MigrationService) exitWarnings(ctx context.Context, db *sql.DB, req MigrationRequest) ([]string, error) {
	rules, err := lostExitRules(ctx, db, req)
	if err != nil {
		return nil, err
	}
	_, decision := ms.resolveTwinOverlayProvider(ctx, db, req.Protocol+"_interfaces", req.InterfaceID, req.TargetAgentID, req.TargetOverlayProviderID)
	switch {
	case decision == "query-error":
		return nil, fmt.Errorf("the overlay provider of the interface could not be read")
	case rules > 0:
		return []string{fmt.Sprintf("The target site has no overlay provider interface: the copy has no exits and the exit rules of %d client(s) are not copied. Create one there first.", rules)}, nil
	case decision == "no-match":
		return []string{"The target site has no overlay provider interface: the copy has no exits. Create one there first."}, nil
	case decision == "ambiguous":
		return []string{"The target site has several overlay provider interfaces: select one, otherwise the copy has no exits."}, nil
	}
	return nil, nil
}

// removeProviderExits removes the exits of an overlay provider interface from
// a site. Every exit runs in its own network namespace; the interface itself
// does not exist on the site, so deleting it leaves them running.
func (ms *MigrationService) removeProviderExits(ctx context.Context, db *sql.DB, agentID string, interfaceID int) error {
	type exit struct {
		id        int
		name      string
		namespace string
	}
	var exits []exit
	rows, err := db.QueryContext(ctx, `
		SELECT p.id, p.peer_name, COALESCE(NULLIF(p.network_namespace, ''), 'ns-' || p.peer_name)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE i.id = $1 AND i.interface_role = 'overlay_providers' AND COALESCE(p.peer_name, '') <> ''
		ORDER BY p.id`, interfaceID)
	if err := readRows(rows, err, func() error {
		var e exit
		if err := rows.Scan(&e.id, &e.name, &e.namespace); err != nil {
			return err
		}
		exits = append(exits, e)
		return nil
	}); err != nil {
		return fmt.Errorf("read exits: %w", err)
	}
	for _, e := range exits {
		if _, err := ms.gateway.SendCommandAndWait(agentID, "delete_overlay_namespace", map[string]interface{}{
			"peer_id":   e.id,
			"peer_name": e.name,
			"namespace": e.namespace,
		}, moveTeardownTimeout); err != nil {
			return fmt.Errorf("remove exit %s: %w", e.name, err)
		}
	}
	return nil
}

func migrationInterfaceExists(ctx context.Context, db *sql.DB, protocol string, interfaceID int) (bool, error) {
	p, ok := moveProtocols[protocol]
	if !ok {
		return false, fmt.Errorf("unsupported protocol: %s", protocol)
	}
	var exists bool
	err := db.QueryRowContext(ctx, p.existsQuery, interfaceID).Scan(&exists)
	return exists, err
}

// finishMove removes the source interface. The site has to confirm first;
// then everything that refers to the source is carried over and the source is
// deleted in one transaction. On any error the source and its data stay.
func (ms *MigrationService) finishMove(ctx context.Context, db *sql.DB, jobID string, req MigrationRequest) error {
	p, ok := moveProtocols[req.Protocol]
	if !ok {
		return fmt.Errorf("unsupported protocol: %s", req.Protocol)
	}
	var name string
	if err := db.QueryRowContext(ctx, p.nameQuery, req.InterfaceID).Scan(&name); err != nil {
		return fmt.Errorf("read source interface: %w", err)
	}
	var targetID int
	if err := db.QueryRowContext(ctx, `SELECT target_interface_id FROM interface_migration_jobs WHERE id = $1`, jobID).Scan(&targetID); err != nil {
		return fmt.Errorf("read target interface: %w", err)
	}

	if req.Protocol == "wireguard" {
		if err := ms.removeProviderExits(ctx, db, req.SourceAgentID, req.InterfaceID); err != nil {
			return fmt.Errorf("the source site did not confirm the removal: %w", err)
		}
	}
	if _, err := ms.gateway.SendCommandAndWait(req.SourceAgentID, p.deleteCommand, map[string]interface{}{
		"interface":      name,
		"interface_name": name,
	}, moveTeardownTimeout); err != nil {
		return fmt.Errorf("the source site did not confirm the removal: %w", err)
	}
	return carryOverAndDeleteSource(ctx, db, p, req, targetID)
}

func carryOverAndDeleteSource(ctx context.Context, db *sql.DB, p moveProtocol, req MigrationRequest, targetID int) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	statements := append([]string{}, p.carryOver...)
	if req.Protocol == "wireguard" && req.IncludeConnectClients {
		statements = append(statements, keepEnrolledPeers...)
	}
	if req.Protocol == "wireguard" && req.IncludeEnrollmentTokens {
		statements = append(statements, `UPDATE connect_enrollment_tokens SET interface_id = $1 WHERE interface_id = $2`)
	}
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement, targetID, req.InterfaceID); err != nil {
			return fmt.Errorf("carry over: %w", err)
		}
	}

	// These two have no foreign key. The assignments were copied, the twin
	// link now belongs to the target.
	if _, err := tx.ExecContext(ctx, `
		UPDATE interface_twins
		   SET source_interface_id = CASE WHEN source_interface_id = $2 THEN $1 ELSE source_interface_id END,
		       clone_interface_id  = CASE WHEN clone_interface_id = $2 THEN $1 ELSE clone_interface_id END
		 WHERE protocol = $3 AND $2 IN (source_interface_id, clone_interface_id)`,
		targetID, req.InterfaceID, req.Protocol); err != nil {
		return fmt.Errorf("carry over twin link: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM interface_pool_assignments WHERE interface_id = $1 AND interface_vpn_type = $2`,
		req.InterfaceID, req.Protocol); err != nil {
		return fmt.Errorf("remove pool assignments: %w", err)
	}
	if _, err := tx.ExecContext(ctx, p.deleteQuery, req.InterfaceID); err != nil {
		return fmt.Errorf("delete source interface: %w", err)
	}
	return tx.Commit()
}

// keepEnrolledPeers puts the peers of enrolled connect clients in the place of
// their copies. The token on the device names the peer id, so a client whose
// peer got a new id would have to enroll again. What the copy got for the
// target site (keys sealed for it, routing rules) goes to the kept peer.
var keepEnrolledPeers = []string{
	`UPDATE wireguard_peers o
	    SET private_key_encrypted = n.private_key_encrypted,
	        preshared_key_encrypted = n.preshared_key_encrypted,
	        encryption_method = n.encryption_method,
	        routing_provider_peer_id = n.routing_provider_peer_id
	   FROM wireguard_peers n, connect_client_credentials c
	  WHERE c.peer_id = o.id AND o.interface_id = $2
	    AND n.interface_id = $1 AND n.public_key = o.public_key`,
	`DELETE FROM peer_routing_rules r
	  USING wireguard_peers o, wireguard_peers n, connect_client_credentials c
	  WHERE r.peer_id = o.id AND c.peer_id = o.id AND o.interface_id = $2
	    AND n.interface_id = $1 AND n.public_key = o.public_key`,
	`UPDATE peer_routing_rules r SET peer_id = o.id
	   FROM wireguard_peers o, wireguard_peers n, connect_client_credentials c
	  WHERE r.peer_id = n.id AND c.peer_id = o.id AND o.interface_id = $2
	    AND n.interface_id = $1 AND n.public_key = o.public_key`,
	`DELETE FROM wireguard_peers n
	  USING wireguard_peers o, connect_client_credentials c
	  WHERE c.peer_id = o.id AND o.interface_id = $2
	    AND n.interface_id = $1 AND n.public_key = o.public_key`,
	`UPDATE wireguard_peers o SET interface_id = $1
	   FROM connect_client_credentials c
	  WHERE c.peer_id = o.id AND o.interface_id = $2`,
}

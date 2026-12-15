package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Interface names are unique across all sites and protocols: a name
// identifies exactly one interface. Duplicates confused the console (a twin
// listed as "wg0 -> wg0", site-to-site ends grouped by name, logs and alerts
// naming an interface without saying which). Every create and rename through
// the console or the API is checked; interfaces a site reports from its host
// already exist and are not rejected.

// interfaceNameOwner describes the interface that already uses a name.
type interfaceNameOwner struct {
	Protocol string
	ID       int
	AgentID  string
	Name     string
}

// errInterfaceNameTaken is returned when a name is used by another interface.
var errInterfaceNameTaken = errors.New("interface name already in use")

// interfaceNameOwnerOf returns the interface using name (compared without
// regard to case), ignoring the interface identified by selfProtocol/selfID
// (pass "" and 0 when creating). It returns nil when the name is free.
func interfaceNameOwnerOf(ctx context.Context, db *sql.DB, name, selfProtocol string, selfID int) (*interfaceNameOwner, error) {
	name = strings.TrimSpace(name)
	if db == nil || name == "" {
		return nil, nil
	}
	rows, err := db.QueryContext(ctx, `
		SELECT 'wireguard', id, agent_id, interface_name FROM wireguard_interfaces WHERE lower(interface_name) = lower($1)
		UNION ALL
		SELECT 'openvpn', id, agent_id, interface_name FROM openvpn_interfaces WHERE lower(interface_name) = lower($1)
		UNION ALL
		SELECT 'ipsec', id, agent_id, interface_name FROM ipsec_interfaces WHERE lower(interface_name) = lower($1)`, name)
	if err != nil {
		return nil, fmt.Errorf("check interface name: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var o interfaceNameOwner
		var agent sql.NullString
		if err := rows.Scan(&o.Protocol, &o.ID, &agent, &o.Name); err != nil {
			return nil, fmt.Errorf("check interface name: %w", err)
		}
		o.AgentID = agent.String
		if o.Protocol == selfProtocol && o.ID == selfID {
			continue
		}
		return &o, nil
	}
	return nil, rows.Err()
}

// interfaceNameTakenGlobally reports whether any interface uses name. A
// database error counts as taken, so a generator never hands out a name it
// could not check.
func interfaceNameTakenGlobally(ctx context.Context, db *sql.DB, name string) bool {
	owner, err := interfaceNameOwnerOf(ctx, db, name, "", 0)
	return err != nil || owner != nil
}

// rejectTakenInterfaceName answers 409 when name is already used and reports
// whether it did. A database error answers 500.
func rejectTakenInterfaceName(w http.ResponseWriter, r *http.Request, db *sql.DB, name, selfProtocol string, selfID int) bool {
	owner, err := interfaceNameOwnerOf(r.Context(), db, name, selfProtocol, selfID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to check the interface name", err)
		return true
	}
	if owner == nil {
		return false
	}
	respondWithError(w, http.StatusConflict, interfaceNameTakenMessage(name, owner), errInterfaceNameTaken)
	return true
}

func interfaceNameTakenMessage(name string, owner *interfaceNameOwner) string {
	site := owner.AgentID
	if site == "" {
		site = "another site"
	}
	return fmt.Sprintf("The interface name %q is already used by a %s interface on %s. Interface names must be unique.", name, owner.Protocol, site)
}

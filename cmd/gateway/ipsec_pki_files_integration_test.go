//go:build integration

package main

import (
	"context"
	"reflect"
	"testing"
)

// Deleting a CA removes its files, but none that another CA of the site or one
// of its certificates uses under the same name.
func TestIPSecCredFilesOfCA(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()
	const agentID = "ipsec-files-agent"
	if _, err := db.ExecContext(ctx, `INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, 'files-host')`, agentID); err != nil {
		t.Fatalf("seed site: %v", err)
	}
	newCA := func(name string, certs ...string) int {
		var id int
		if err := db.QueryRowContext(ctx, `INSERT INTO ipsec_certificate_authorities
			(agent_id, name, common_name) VALUES ($1, $2, $2) RETURNING id`, agentID, name).Scan(&id); err != nil {
			t.Fatalf("CA %s: %v", name, err)
		}
		for _, cn := range certs {
			if _, err := db.ExecContext(ctx, `INSERT INTO ipsec_certificates
				(ca_id, certificate_type, common_name) VALUES ($1, 'server', $2)`, id, cn); err != nil {
				t.Fatalf("certificate %s: %v", cn, err)
			}
		}
		return id
	}
	doomed := newCA("Old CA", "old server", "shared")
	newCA("New CA", "shared")

	files, err := g.ipsecCredFilesOfCA(ctx, agentID, doomed)
	if err != nil {
		t.Fatal(err)
	}
	want := ipsecCredFiles{caNames: []string{"Old_CA"}, certNames: []string{"old_server"}}
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("files = %+v, want %+v", files, want)
	}
}

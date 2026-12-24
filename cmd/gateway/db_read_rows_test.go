package main

import (
	"context"
	"database/sql/driver"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

var errConnLost = errors.New("connection lost")

// cutOff returns a result that breaks off after the given first row, as when
// the database connection is lost while reading.
func cutOff(columns []string, first ...interface{}) *sqlmock.Rows {
	values := make([]driver.Value, len(first))
	for i, v := range first {
		values[i] = v
	}
	return sqlmock.NewRows(columns).AddRow(values...).AddRow(values...).RowError(1, errConnLost)
}

// Every one of these lists decides what a site is told or what is deleted. A
// result that breaks off must be an error, never a shorter list.
func TestIncompleteReadIsAnError(t *testing.T) {
	ctx := context.Background()
	entry := []string{"network", "enabled", "network_type"}
	cases := map[string]struct {
		expect func(sqlmock.Sqlmock)
		run    func(*Gateway) error
	}{
		"bypass networks of a WireGuard client": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`FROM networks`).WillReturnRows(sqlmock.NewRows([]string{"c", "n"}))
				m.ExpectQuery(`FROM peer_bypass_networks`).WillReturnRows(cutOff(entry, "10.1.0.0/24", true, "bypass"))
			},
			func(g *Gateway) error {
				_, err := NewOverlayClientRoutingManager(g).GetPeerBypassNetworks(ctx, ClientTypeWireGuard, 1)
				return err
			},
		},
		"excluded networks of an IPSec client": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`FROM networks`).WillReturnRows(sqlmock.NewRows([]string{"c", "n"}))
				m.ExpectQuery(`FROM ipsec_bypass_networks`).WillReturnRows(cutOff(entry, "10.1.0.0/24", true, "excluded"))
			},
			func(g *Gateway) error {
				_, err := NewOverlayClientRoutingManager(g).GetPeerBypassNetworks(ctx, ClientTypeIPSec, 1, "excluded")
				return err
			},
		},
		"bypass networks of an interface": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`SELECT interface_id`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(5))
				m.ExpectQuery(`FROM overlay_bypass_networks`).WillReturnRows(
					cutOff([]string{"id", "network", "description", "enabled", "priority"}, 1, "10.1.0.0/24", nil, true, 1))
			},
			func(g *Gateway) error {
				_, err := NewOverlayClientRoutingManager(g).GetAllBypassNetworksForPeer(ctx, 1)
				return err
			},
		},
		"bypass networks of an OpenVPN client on connect": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`push_routes`).WillReturnRows(sqlmock.NewRows([]string{"r"}).AddRow("{}"))
				m.ExpectQuery(`FROM peer_bypass_networks`).WillReturnRows(cutOff([]string{"network"}, "10.1.0.0/24"))
			},
			func(g *Gateway) error { _, err := g.getOpenVPNClientBypassNetworks(ctx, 1); return err },
		},
		"push routes of a shield interface": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`push_routes`).WillReturnRows(cutOff([]string{"push_routes"}, []byte("{10.1.0.0/24}")))
			},
			func(g *Gateway) error {
				_, err := NewShieldProviderLinkManager(g.dbManager.GetDB, g).getBypassNetworks(ctx, 1, "openvpn")
				return err
			},
		},
		"peers of a WireGuard interface": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`FROM wireguard_peers`).WillReturnRows(
					cutOff([]string{"k", "a", "e", "p", "ka"}, "key", "10.1.0.2/32", "", "", 25))
			},
			func(g *Gateway) error { _, err := g.buildPeerConfigsForInterface(ctx, "1", "agent-1"); return err },
		},
		"networks compared by the twin sync": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`FROM peer_bypass_networks`).WillReturnRows(cutOff([]string{"n", "t"}, "10.1.0.0/24", "bypass"))
			},
			func(g *Gateway) error {
				_, _, err := g.loadPeerBypassExcluded(ctx, g.dbManager.GetDB(), 1)
				return err
			},
		},
		"excluded networks in a client configuration": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`network_type = 'excluded'`).WillReturnRows(cutOff([]string{"network"}, "10.1.0.0/24"))
			},
			func(g *Gateway) error {
				_, err := g.computeWGAllowedIPsWithExclusions(ctx, "1", "", "0.0.0.0/0")
				return err
			},
		},
		"addresses in use on an interface": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`SELECT allowed_ips`).WillReturnRows(cutOff([]string{"a"}, "10.1.0.2/32"))
			},
			func(g *Gateway) error { _, _, err := g.collectUsedIPs(ctx, g.dbManager.GetDB(), 1); return err },
		},
		"IPSec clients with their own networks": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`FROM ipsec_connections`).WillReturnRows(cutOff([]string{"id", "r", "c"}, 1, "a@b", nil))
			},
			func(g *Gateway) error { _, err := g.buildIPSecConnectionTSOverrides(ctx, 1); return err },
		},
		"EAP users": {
			func(m sqlmock.Sqlmock) {
				now := time.Now()
				m.ExpectQuery(`FROM ipsec_eap_users`).WillReturnRows(
					cutOff([]string{"id", "i", "u", "p", "e", "c", "up"}, 1, 1, "user", "x", true, now, now))
			},
			func(g *Gateway) error { _, err := g.getIPSecEAPUsers(ctx, 1); return err },
		},
		"web access DNS records": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`FROM web_access_resources`).WillReturnRows(cutOff([]string{"s", "b", "i"}, "app", "example.org", "10.1.0.1"))
			},
			func(g *Gateway) error { _, err := g.getWebAccessDNSRecordsForSync(ctx); return err },
		},
		"live clients for the routing cleanup": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`FROM wireguard_peers`).WillReturnRows(cutOff([]string{"id"}, 1))
			},
			func(g *Gateway) error {
				_, err := (&OverlayCleanupWorker{gateway: g}).loadExpectedState(ctx, "agent-1")
				return err
			},
		},
		"client keys of a moved OpenVPN interface": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`server_key_encrypted`).WillReturnRows(sqlmock.NewRows([]string{"k"}).AddRow(""))
				m.ExpectQuery(`tls_crypt_v2_server_key`).WillReturnRows(sqlmock.NewRows([]string{"k"}).AddRow(""))
				m.ExpectQuery(`FROM openvpn_clients`).WillReturnRows(cutOff([]string{"id", "k"}, 1, ""))
			},
			func(g *Gateway) error {
				g.agentKeyManager = &AgentKeyManager{}
				return (&MigrationService{gateway: g}).reEncryptOpenVPNKeysForTargetAgent(ctx, g.dbManager.GetDB(), "a", "b", 1)
			},
		},
		"peer keys of a moved WireGuard interface": {
			func(m sqlmock.Sqlmock) {
				m.ExpectQuery(`FROM wireguard_interfaces`).WillReturnRows(sqlmock.NewRows([]string{"k"}).AddRow(""))
				m.ExpectQuery(`FROM wireguard_peers`).WillReturnRows(cutOff([]string{"id", "k", "p"}, 1, "", ""))
			},
			func(g *Gateway) error {
				return (&MigrationService{gateway: g}).reEncryptKeysForTargetAgent(ctx, g.dbManager.GetDB(), "a", "b", 1)
			},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			g, mock := gwWithMockDB(t)
			c.expect(mock)
			if err := c.run(g); !errors.Is(err, errConnLost) {
				t.Fatalf("got %v, want the read error", err)
			}
		})
	}
}

// Unreadable policies must not make a site compliant: the report would be
// stored as compliant and the block in place lifted.
func TestPostureReport_UnreadablePoliciesKeepEnforcement(t *testing.T) {
	g, mock := gwWithMockDB(t)
	g.connectionPool = &ConnectionPoolManager{currentDB: g.dbManager.GetDB()}
	h := NewPostureReportHandler(g)

	mock.ExpectQuery(`FROM posture_reports`).WillReturnRows(
		sqlmock.NewRows([]string{"s", "n", "at", "a"}).AddRow("non_compliant", 3, time.Now(), "block"))
	mock.ExpectQuery(`FROM posture_policies`).WillReturnRows(
		cutOff([]string{"id", "n", "a", "t", "o", "v"}, 1, "p", "block", "firewall_enabled", "equals", "true"))
	stored := mock.ExpectExec(`posture_reports`).WillReturnResult(sqlmock.NewResult(0, 1))
	h.HandlePostureReport(&AgentConnection{ID: "agent-1"}, GatewayMessage{Data: map[string]interface{}{"firewall": "x"}})
	if err := mock.ExpectationsWereMet(); err == nil || !strings.Contains(err.Error(), stored.String()) {
		t.Fatalf("the report was evaluated without its policies: %v", err)
	}

	// Known rules stay in force while they cannot be refreshed.
	g2, mock2 := gwWithMockDB(t)
	g2.connectionPool = &ConnectionPoolManager{currentDB: g2.dbManager.GetDB()}
	h = NewPostureReportHandler(g2)
	h.cachedRules = []postureRuleEntry{{PolicyID: 7}}
	mock2.ExpectQuery(`FROM posture_policies`).WillReturnError(errConnLost)
	rules, err := h.getActiveRules()
	if err != nil || len(rules) != 1 || rules[0].PolicyID != 7 {
		t.Fatalf("got %v %v, want the last known rule", rules, err)
	}
}

// A WireGuard shield interface has no interface-wide bypass networks. Its
// clients' server_networks are usually 0.0.0.0/0; sent as bypass networks they
// would lead all traffic past the exit.
func TestShieldBypassNetworks_WireGuardHasNone(t *testing.T) {
	g, _ := gwWithMockDB(t)
	got, err := NewShieldProviderLinkManager(g.dbManager.GetDB, g).getBypassNetworks(context.Background(), 1, "wireguard")
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v %v, want none and no query", got, err)
	}
}

// maxUncheckedRowLoops is the number of "for rows.Next()" loops in this package
// whose function never looks at rows.Err(): such a loop takes a broken-off
// result for the whole list. It may only go down. New code uses readRows.
const maxUncheckedRowLoops = 221

func TestNoNewUncheckedRowLoops(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, f := range files {
		name := f.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			checked := map[string]bool{}
			var loops []string
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Err" {
						checked[types.ExprString(sel.X)] = true
					}
				}
				if loop, ok := n.(*ast.ForStmt); ok {
					if call, ok := loop.Cond.(*ast.CallExpr); ok {
						if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Next" {
							loops = append(loops, types.ExprString(sel.X))
						}
					}
				}
				return true
			})
			for _, rows := range loops {
				if !checked[rows] {
					count++
				}
			}
		}
	}
	if count > maxUncheckedRowLoops {
		t.Fatalf("%d row loops never check rows.Err(), %d are allowed: use readRows for the new one", count, maxUncheckedRowLoops)
	}
	if count < maxUncheckedRowLoops {
		t.Fatalf("%d row loops never check rows.Err(): lower maxUncheckedRowLoops from %d", count, maxUncheckedRowLoops)
	}
}

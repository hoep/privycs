package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// errBoom is a generic database error used to drive the error branches.
var errBoom = errors.New("boom")

// newOpenVPNUC builds a use case backed by a go-sqlmock *sql.DB.
func newOpenVPNUC(t *testing.T) (*OpenVPNClientTemplateOperationsUseCase, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewOpenVPNClientTemplateOperationsUseCase(db), mock
}

// newPeerUC builds a peer-template use case backed by a go-sqlmock *sql.DB.
func newPeerUC(t *testing.T) (*PeerTemplateOperationsUseCase, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewPeerTemplateOperationsUseCase(db), mock
}

// openvpnGetColumns mirrors the SELECT column order used by GetTemplate/List.
var openvpnGetColumns = []string{
	"id", "template_name", "interface_id", "interface_name", "interface_role",
	"tunnel_type", "redirect_gateway", "push_routes", "iroute", "bypass_networks", "excluded_networks",
	"push_dns", "push_options", "client_type", "keepalive_ping", "keepalive_timeout",
	"push_reset", "description", "created_by", "default_username", "default_password",
	"created_at", "updated_at",
}

func openvpnGetRow(id int, name string) *sqlmock.Rows {
	now := time.Now()
	return sqlmock.NewRows(openvpnGetColumns).AddRow(
		id, name, 1, "ovpn0", "server",
		string(entities.TunnelTypeFull), true, "{}", "{}", "{}", "{192.168.7.0/24}",
		"{}", "{}", string(entities.ClientTypeStandard), 10, 120,
		false, "desc", "tester", "user", "pass",
		now, now,
	)
}

// ---------------------------------------------------------------------------
// OpenVPN client template use case
// ---------------------------------------------------------------------------

func TestOpenVPNUC_CreateTemplate(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		now := time.Now()
		mock.ExpectQuery(`INSERT INTO openvpn_client_templates`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
				AddRow(7, now, now))

		got, err := uc.CreateTemplate(context.Background(), &CreateOpenVPNClientTemplateRequest{
			TemplateName: "ovpn-full",
			InterfaceID:  1,
			TunnelType:   string(entities.TunnelTypeFull),
			ClientType:   string(entities.ClientTypeStandard),
			PushDNS:      []string{"1.1.1.1"},
			PushOptions:  []string{"comp-lzo no"},
			CreatedBy:    "tester",
			Description:  "  full tunnel  ",
		})
		if err != nil {
			t.Fatalf("CreateTemplate: unexpected error %v", err)
		}
		if got.ID != 7 {
			t.Errorf("ID = %d, want 7", got.ID)
		}
		if got.Description != "full tunnel" {
			t.Errorf("Description = %q, want trimmed", got.Description)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
	})

	t.Run("split tunnel with routes and keepalive", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		now := time.Now()
		mock.ExpectQuery(`INSERT INTO openvpn_client_templates`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
				AddRow(8, now, now))

		got, err := uc.CreateTemplate(context.Background(), &CreateOpenVPNClientTemplateRequest{
			TemplateName:     "ovpn-split",
			InterfaceID:      2,
			TunnelType:       string(entities.TunnelTypeSplit),
			ClientType:       "", // defaults to standard
			PushRoutes:       []string{"10.0.0.0/8"},
			IRoute:           []string{"192.168.5.0/24"},
			BypassNetworks:   []string{"172.16.0.0/12"},
			KeepalivePing:    15,
			KeepaliveTimeout: 90,
		})
		if err != nil {
			t.Fatalf("CreateTemplate: unexpected error %v", err)
		}
		if got.ID != 8 {
			t.Errorf("ID = %d, want 8", got.ID)
		}
		if got.ClientType != entities.ClientTypeStandard {
			t.Errorf("ClientType = %q, want standard default", got.ClientType)
		}
		if got.KeepalivePing != 15 || got.KeepaliveTimeout != 90 {
			t.Errorf("keepalive = %d/%d, want 15/90", got.KeepalivePing, got.KeepaliveTimeout)
		}
	})

	t.Run("keepalive defaults applied when one side zero", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		now := time.Now()
		mock.ExpectQuery(`INSERT INTO openvpn_client_templates`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
				AddRow(9, now, now))

		got, err := uc.CreateTemplate(context.Background(), &CreateOpenVPNClientTemplateRequest{
			TemplateName:  "ovpn-keepalive",
			InterfaceID:   1,
			TunnelType:    string(entities.TunnelTypeFull),
			KeepalivePing: 5, // timeout defaults to 120
		})
		if err != nil {
			t.Fatalf("CreateTemplate: unexpected error %v", err)
		}
		if got.KeepalivePing != 5 || got.KeepaliveTimeout != 120 {
			t.Errorf("keepalive = %d/%d, want 5/120", got.KeepalivePing, got.KeepaliveTimeout)
		}
	})

	t.Run("invalid entity - empty name", func(t *testing.T) {
		uc, _ := newOpenVPNUC(t)
		_, err := uc.CreateTemplate(context.Background(), &CreateOpenVPNClientTemplateRequest{
			TemplateName: "",
			InterfaceID:  1,
			TunnelType:   string(entities.TunnelTypeFull),
		})
		if err == nil {
			t.Fatal("expected error for empty name")
		}
	})

	t.Run("invalid push routes", func(t *testing.T) {
		uc, _ := newOpenVPNUC(t)
		_, err := uc.CreateTemplate(context.Background(), &CreateOpenVPNClientTemplateRequest{
			TemplateName: "bad-routes",
			InterfaceID:  1,
			TunnelType:   string(entities.TunnelTypeSplit),
			PushRoutes:   []string{"not-a-cidr"},
		})
		if err == nil {
			t.Fatal("expected error for invalid push route CIDR")
		}
	})

	t.Run("db insert error", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`INSERT INTO openvpn_client_templates`).
			WillReturnError(errBoom)

		_, err := uc.CreateTemplate(context.Background(), &CreateOpenVPNClientTemplateRequest{
			TemplateName: "ovpn-db-fail",
			InterfaceID:  1,
			TunnelType:   string(entities.TunnelTypeFull),
		})
		if err == nil {
			t.Fatal("expected db error")
		}
	})
}

func TestOpenVPNUC_GetTemplate(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).
			WithArgs(3).
			WillReturnRows(openvpnGetRow(3, "found"))

		got, err := uc.GetTemplate(context.Background(), 3)
		if err != nil {
			t.Fatalf("GetTemplate: %v", err)
		}
		if got.ID != 3 || got.TemplateName != "found" {
			t.Errorf("got %+v", got)
		}
		if got.InterfaceName != "ovpn0" || got.InterfaceRole != "server" {
			t.Errorf("join fields not populated: %+v", got)
		}
		if got.DefaultUsername != "user" || got.DefaultPassword != "pass" {
			t.Errorf("provider defaults not populated: %+v", got)
		}
	})

	t.Run("not found", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).
			WithArgs(404).
			WillReturnError(errors.New("sql: no rows in result set"))
		// go-sqlmock returns sql.ErrNoRows via WillReturnError when set explicitly
		mock.ExpectationsWereMet()

		_, err := uc.GetTemplate(context.Background(), 404)
		if err == nil {
			t.Fatal("expected not found error")
		}
	})

	t.Run("db error", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).
			WithArgs(5).
			WillReturnError(errBoom)

		_, err := uc.GetTemplate(context.Background(), 5)
		if err == nil {
			t.Fatal("expected db error")
		}
	})
}

func TestOpenVPNUC_ListTemplates(t *testing.T) {
	t.Run("rows returned", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		now := time.Now()
		rows := sqlmock.NewRows(openvpnGetColumns).
			AddRow(1, "a", 1, "ovpn0", "server", string(entities.TunnelTypeFull), true,
				"{}", "{}", "{}", "{}", "{}", "{}", string(entities.ClientTypeStandard), 10, 120,
				false, "d", "u", "user", "pass", now, now).
			AddRow(2, "b", 1, nil, nil, string(entities.TunnelTypeFull), true,
				"{}", "{}", "{}", "{}", "{}", "{}", string(entities.ClientTypeStandard), 10, 120,
				false, "d", "u", nil, nil, now, now)
		mock.ExpectQuery(`FROM openvpn_client_templates`).WillReturnRows(rows)

		got, err := uc.ListTemplates(context.Background())
		if err != nil {
			t.Fatalf("ListTemplates: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d templates, want 2", len(got))
		}
		if got[1].InterfaceName != "" {
			t.Errorf("nullable interface name should remain empty, got %q", got[1].InterfaceName)
		}
	})

	t.Run("query error", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).WillReturnError(errBoom)
		_, err := uc.ListTemplates(context.Background())
		if err == nil {
			t.Fatal("expected query error")
		}
	})

	t.Run("scan error", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		// Too few columns triggers a scan error.
		rows := sqlmock.NewRows([]string{"id"}).AddRow(1)
		mock.ExpectQuery(`FROM openvpn_client_templates`).WillReturnRows(rows)
		_, err := uc.ListTemplates(context.Background())
		if err == nil {
			t.Fatal("expected scan error")
		}
	})
}

func TestOpenVPNUC_ListTemplatesByInterface(t *testing.T) {
	t.Run("rows returned", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`WHERE oct.interface_id = \$1`).
			WithArgs(1).
			WillReturnRows(openvpnGetRow(1, "iface"))

		got, err := uc.ListTemplatesByInterface(context.Background(), 1)
		if err != nil {
			t.Fatalf("ListTemplatesByInterface: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("got %d, want 1", len(got))
		}
	})

	t.Run("query error", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`WHERE oct.interface_id = \$1`).
			WithArgs(2).
			WillReturnError(errBoom)
		_, err := uc.ListTemplatesByInterface(context.Background(), 2)
		if err == nil {
			t.Fatal("expected query error")
		}
	})
}

func TestOpenVPNUC_UpdateTemplate(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).
			WithArgs(3).
			WillReturnRows(openvpnGetRow(3, "old"))
		mock.ExpectQuery(`UPDATE openvpn_client_templates`).
			WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(time.Now()))

		newName := "new"
		split := string(entities.TunnelTypeSplit)
		redirect := false
		got, err := uc.UpdateTemplate(context.Background(), 3, &UpdateOpenVPNClientTemplateRequest{
			TemplateName:    &newName,
			TunnelType:      &split,
			RedirectGateway: &redirect,
			PushRoutes:      []string{"10.10.0.0/16"},
		})
		if err != nil {
			t.Fatalf("UpdateTemplate: %v", err)
		}
		if got.TemplateName != "new" {
			t.Errorf("name = %q, want new", got.TemplateName)
		}
		if got.TunnelType != entities.TunnelTypeSplit {
			t.Errorf("tunnel = %q, want split", got.TunnelType)
		}
	})

	t.Run("get fails", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).
			WithArgs(9).
			WillReturnError(errBoom)
		_, err := uc.UpdateTemplate(context.Background(), 9, &UpdateOpenVPNClientTemplateRequest{})
		if err == nil {
			t.Fatal("expected get error to propagate")
		}
	})

	t.Run("invalid tunnel type", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).
			WithArgs(3).
			WillReturnRows(openvpnGetRow(3, "old"))
		bad := "bogus"
		_, err := uc.UpdateTemplate(context.Background(), 3, &UpdateOpenVPNClientTemplateRequest{
			TunnelType: &bad,
		})
		if err == nil {
			t.Fatal("expected invalid tunnel type error")
		}
	})

	t.Run("invalid client type", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).
			WithArgs(3).
			WillReturnRows(openvpnGetRow(3, "old"))
		bad := "bogus-client"
		_, err := uc.UpdateTemplate(context.Background(), 3, &UpdateOpenVPNClientTemplateRequest{
			ClientType: &bad,
		})
		if err == nil {
			t.Fatal("expected invalid client type error")
		}
	})

	t.Run("update db error", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).
			WithArgs(3).
			WillReturnRows(openvpnGetRow(3, "old"))
		mock.ExpectQuery(`UPDATE openvpn_client_templates`).
			WillReturnError(errBoom)
		desc := "tweak"
		_, err := uc.UpdateTemplate(context.Background(), 3, &UpdateOpenVPNClientTemplateRequest{
			Description: &desc,
		})
		if err == nil {
			t.Fatal("expected update db error")
		}
	})
}

func TestOpenVPNUC_DeleteTemplate(t *testing.T) {
	t.Run("deleted", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectExec(`DELETE FROM openvpn_client_templates`).
			WithArgs(3).
			WillReturnResult(sqlmock.NewResult(0, 1))
		if err := uc.DeleteTemplate(context.Background(), 3); err != nil {
			t.Fatalf("DeleteTemplate: %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectExec(`DELETE FROM openvpn_client_templates`).
			WithArgs(404).
			WillReturnResult(sqlmock.NewResult(0, 0))
		if err := uc.DeleteTemplate(context.Background(), 404); err == nil {
			t.Fatal("expected not-found error")
		}
	})

	t.Run("db error", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectExec(`DELETE FROM openvpn_client_templates`).
			WithArgs(5).
			WillReturnError(errBoom)
		if err := uc.DeleteTemplate(context.Background(), 5); err == nil {
			t.Fatal("expected db error")
		}
	})

	t.Run("rows affected error", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectExec(`DELETE FROM openvpn_client_templates`).
			WithArgs(6).
			WillReturnResult(sqlmock.NewErrorResult(errBoom))
		if err := uc.DeleteTemplate(context.Background(), 6); err == nil {
			t.Fatal("expected rows-affected error")
		}
	})
}

func TestOpenVPNUC_GenerateCCDConfigFromTemplate(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).
			WithArgs(3).
			WillReturnRows(openvpnGetRow(3, "ccd"))
		cfg, err := uc.GenerateCCDConfigFromTemplate(context.Background(), 3)
		if err != nil {
			t.Fatalf("GenerateCCDConfigFromTemplate: %v", err)
		}
		// Full tunnel row (redirect_gateway true) emits the redirect directive.
		if cfg == "" {
			t.Error("expected non-empty CCD config")
		}
	})

	t.Run("get error", func(t *testing.T) {
		uc, mock := newOpenVPNUC(t)
		mock.ExpectQuery(`FROM openvpn_client_templates`).
			WithArgs(9).
			WillReturnError(errBoom)
		_, err := uc.GenerateCCDConfigFromTemplate(context.Background(), 9)
		if err == nil {
			t.Fatal("expected get error to propagate")
		}
	})
}

// ---------------------------------------------------------------------------
// WireGuard peer template use case
// ---------------------------------------------------------------------------

var peerGetColumns = []string{
	"id", "template_name", "interface_id", "interface_name", "interface_role",
	"tunnel_type", "server_networks", "peer_networks", "persistent_keepalive",
	"peer_type", "description", "created_by", "bypass_networks", "excluded_networks",
	"routing_policy", "round_robin_region", "round_robin_interval",
	"created_at", "updated_at",
}

func peerGetRow(id int, name string) *sqlmock.Rows {
	now := time.Now()
	return sqlmock.NewRows(peerGetColumns).AddRow(
		id, name, 1, "wg0", "server",
		string(entities.TunnelTypeFull), "{}", "{}", 25,
		"client", "desc", "tester", "{}", "{}",
		nil, nil, nil,
		now, now,
	)
}

func TestPeerUC_CreateTemplate(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		now := time.Now()
		mock.ExpectQuery(`INSERT INTO peer_templates`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
				AddRow(11, now, now))

		got, err := uc.CreateTemplate(context.Background(), &CreateTemplateRequest{
			TemplateName:        "wg-full",
			InterfaceID:         1,
			TunnelType:          string(entities.TunnelTypeFull),
			PersistentKeepalive: 25,
			PeerType:            "client",
			Description:         "a template",
		})
		if err != nil {
			t.Fatalf("CreateTemplate: %v", err)
		}
		if got.ID != 11 {
			t.Errorf("ID = %d, want 11", got.ID)
		}
	})

	t.Run("default peer type when empty", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		now := time.Now()
		mock.ExpectQuery(`INSERT INTO peer_templates`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
				AddRow(12, now, now))

		got, err := uc.CreateTemplate(context.Background(), &CreateTemplateRequest{
			TemplateName: "wg-default",
			InterfaceID:  1,
			TunnelType:   string(entities.TunnelTypeFull),
		})
		if err != nil {
			t.Fatalf("CreateTemplate: %v", err)
		}
		if got.PeerType != "other" {
			t.Errorf("PeerType = %q, want other default", got.PeerType)
		}
	})

	t.Run("invalid entity - bad tunnel type", func(t *testing.T) {
		uc, _ := newPeerUC(t)
		_, err := uc.CreateTemplate(context.Background(), &CreateTemplateRequest{
			TemplateName: "wg-bad",
			InterfaceID:  1,
			TunnelType:   "nonsense",
		})
		if err == nil {
			t.Fatal("expected invalid tunnel type error")
		}
	})

	t.Run("invalid server network", func(t *testing.T) {
		uc, _ := newPeerUC(t)
		_, err := uc.CreateTemplate(context.Background(), &CreateTemplateRequest{
			TemplateName:   "wg-split",
			InterfaceID:    1,
			TunnelType:     string(entities.TunnelTypeSplit),
			ServerNetworks: []string{"bad-cidr"},
		})
		if err == nil {
			t.Fatal("expected invalid network error")
		}
	})

	t.Run("db insert error", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`INSERT INTO peer_templates`).
			WillReturnError(errBoom)
		_, err := uc.CreateTemplate(context.Background(), &CreateTemplateRequest{
			TemplateName:        "wg-dbfail",
			InterfaceID:         1,
			TunnelType:          string(entities.TunnelTypeFull),
			PersistentKeepalive: 25,
		})
		if err == nil {
			t.Fatal("expected db error")
		}
	})
}

func TestPeerUC_GetTemplate(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`FROM peer_templates`).
			WithArgs(3).
			WillReturnRows(peerGetRow(3, "found"))
		got, err := uc.GetTemplate(context.Background(), 3)
		if err != nil {
			t.Fatalf("GetTemplate: %v", err)
		}
		if got.ID != 3 || got.InterfaceRole != "server" {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("db error", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`FROM peer_templates`).
			WithArgs(5).
			WillReturnError(errBoom)
		_, err := uc.GetTemplate(context.Background(), 5)
		if err == nil {
			t.Fatal("expected db error")
		}
	})
}

func TestPeerUC_ListTemplates(t *testing.T) {
	t.Run("rows returned", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		now := time.Now()
		rows := sqlmock.NewRows(peerGetColumns).
			AddRow(1, "a", 1, "wg0", "server", string(entities.TunnelTypeFull), "{}", "{}",
				25, "client", "d", "u", "{}", "{}", "policyA", "eu", 30, now, now).
			AddRow(2, "b", 1, "wg1", nil, string(entities.TunnelTypeFull), "{}", "{}",
				25, "client", "d", "u", "{}", "{}", nil, nil, nil, now, now)
		mock.ExpectQuery(`FROM peer_templates`).WillReturnRows(rows)
		got, err := uc.ListTemplates(context.Background())
		if err != nil {
			t.Fatalf("ListTemplates: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d, want 2", len(got))
		}
		if got[0].RoutingPolicy != "policyA" || got[0].RoundRobinRegion != "eu" || got[0].RoundRobinInterval != 30 {
			t.Errorf("nullable overlay fields not populated: %+v", got[0])
		}
	})

	t.Run("query error", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`FROM peer_templates`).WillReturnError(errBoom)
		_, err := uc.ListTemplates(context.Background())
		if err == nil {
			t.Fatal("expected query error")
		}
	})

	t.Run("scan error", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		rows := sqlmock.NewRows([]string{"id"}).AddRow(1)
		mock.ExpectQuery(`FROM peer_templates`).WillReturnRows(rows)
		_, err := uc.ListTemplates(context.Background())
		if err == nil {
			t.Fatal("expected scan error")
		}
	})
}

func TestPeerUC_ListTemplatesByInterface(t *testing.T) {
	t.Run("rows returned", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`WHERE pt.interface_id = \$1`).
			WithArgs(1).
			WillReturnRows(peerGetRow(1, "iface"))
		got, err := uc.ListTemplatesByInterface(context.Background(), 1)
		if err != nil {
			t.Fatalf("ListTemplatesByInterface: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("got %d, want 1", len(got))
		}
	})

	t.Run("query error", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`WHERE pt.interface_id = \$1`).
			WithArgs(2).
			WillReturnError(errBoom)
		_, err := uc.ListTemplatesByInterface(context.Background(), 2)
		if err == nil {
			t.Fatal("expected query error")
		}
	})
}

func TestPeerUC_UpdateTemplate(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`FROM peer_templates`).
			WithArgs(3).
			WillReturnRows(peerGetRow(3, "old"))
		mock.ExpectQuery(`UPDATE peer_templates`).
			WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(time.Now()))

		name := "new"
		desc := "changed"
		got, err := uc.UpdateTemplate(context.Background(), 3, &UpdateTemplateRequest{
			TemplateName: &name,
			Description:  &desc,
		})
		if err != nil {
			t.Fatalf("UpdateTemplate: %v", err)
		}
		if got.TemplateName != "new" || got.Description != "changed" {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("get fails", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`FROM peer_templates`).
			WithArgs(9).
			WillReturnError(errBoom)
		_, err := uc.UpdateTemplate(context.Background(), 9, &UpdateTemplateRequest{})
		if err == nil {
			t.Fatal("expected get error to propagate")
		}
	})

	t.Run("invalid tunnel type", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`FROM peer_templates`).
			WithArgs(3).
			WillReturnRows(peerGetRow(3, "old"))
		bad := "bogus"
		_, err := uc.UpdateTemplate(context.Background(), 3, &UpdateTemplateRequest{
			TunnelType: &bad,
		})
		if err == nil {
			t.Fatal("expected invalid tunnel type error")
		}
	})

	t.Run("invalid keepalive", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`FROM peer_templates`).
			WithArgs(3).
			WillReturnRows(peerGetRow(3, "old"))
		bad := 99999
		_, err := uc.UpdateTemplate(context.Background(), 3, &UpdateTemplateRequest{
			PersistentKeepalive: &bad,
		})
		if err == nil {
			t.Fatal("expected invalid keepalive error")
		}
	})

	t.Run("update db error", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectQuery(`FROM peer_templates`).
			WithArgs(3).
			WillReturnRows(peerGetRow(3, "old"))
		mock.ExpectQuery(`UPDATE peer_templates`).
			WillReturnError(errBoom)
		desc := "x"
		_, err := uc.UpdateTemplate(context.Background(), 3, &UpdateTemplateRequest{
			Description: &desc,
		})
		if err == nil {
			t.Fatal("expected update db error")
		}
	})
}

func TestPeerUC_DeleteTemplate(t *testing.T) {
	t.Run("deleted", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectExec(`DELETE FROM peer_templates`).
			WithArgs(3).
			WillReturnResult(sqlmock.NewResult(0, 1))
		if err := uc.DeleteTemplate(context.Background(), 3); err != nil {
			t.Fatalf("DeleteTemplate: %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectExec(`DELETE FROM peer_templates`).
			WithArgs(404).
			WillReturnResult(sqlmock.NewResult(0, 0))
		if err := uc.DeleteTemplate(context.Background(), 404); err == nil {
			t.Fatal("expected not-found error")
		}
	})

	t.Run("db error", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectExec(`DELETE FROM peer_templates`).
			WithArgs(5).
			WillReturnError(errBoom)
		if err := uc.DeleteTemplate(context.Background(), 5); err == nil {
			t.Fatal("expected db error")
		}
	})

	t.Run("rows affected error", func(t *testing.T) {
		uc, mock := newPeerUC(t)
		mock.ExpectExec(`DELETE FROM peer_templates`).
			WithArgs(6).
			WillReturnResult(sqlmock.NewErrorResult(errBoom))
		if err := uc.DeleteTemplate(context.Background(), 6); err == nil {
			t.Fatal("expected rows-affected error")
		}
	})
}

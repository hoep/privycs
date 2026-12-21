package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// An MTU-only update of an AmneziaWG interface used to decode the omitted
// obfuscation_enabled as false, store obfuscation NULL and deploy vanilla
// WireGuard; the agent then deleted the AmneziaWG config and twin autosync
// carried the vanilla config to every clone. These tests pin: an update that
// does not carry obfuscation_enabled keeps the stored AmneziaWG state, and an
// AmneziaWG interface renders its obfuscation lines.

const awgPreserveConfigJSON = `{"jc":15,"jmin":40,"jmax":500,"s1":64,"s2":64,"s3":32,"s4":24,"h1":1047075553,"h2":4170599664,"h3":4006317732,"h4":4277558432,"i1":"<b 0x16>"}`

func awgObfuscationRow(enabled bool, raw interface{}) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"obfuscation_enabled", "obfuscation_config"}).AddRow(enabled, raw)
}

const awgObfuscationQuery = `COALESCE\(obfuscation_enabled, false\), obfuscation_config`

func TestLoadInterfaceObfuscation_EnabledReturnsConfig(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(awgObfuscationQuery).WillReturnRows(awgObfuscationRow(true, []byte(awgPreserveConfigJSON)))

	enabled, cfg, err := g.loadInterfaceObfuscation(t.Context(), 7)
	if err != nil || !enabled || cfg == nil || cfg.Jc != 15 || cfg.H4 != 4277558432 || cfg.I1 != "<b 0x16>" {
		t.Fatalf("got enabled=%v cfg=%+v err=%v", enabled, cfg, err)
	}
}

// GUARANTEE: enabled without a config is an error, never "vanilla".
func TestLoadInterfaceObfuscation_EnabledWithoutConfigIsError(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(awgObfuscationQuery).WillReturnRows(awgObfuscationRow(true, nil))

	if _, _, err := g.loadInterfaceObfuscation(t.Context(), 7); err == nil {
		t.Fatal("want error for enabled AmneziaWG without config")
	}
}

func TestLoadInterfaceObfuscation_DisabledIsVanilla(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(awgObfuscationQuery).WillReturnRows(awgObfuscationRow(false, nil))

	enabled, cfg, err := g.loadInterfaceObfuscation(t.Context(), 7)
	if err != nil || enabled || cfg != nil {
		t.Fatalf("got enabled=%v cfg=%+v err=%v", enabled, cfg, err)
	}
}

func TestJSONHasKey(t *testing.T) {
	if !jsonHasKey([]byte(`{"mtu":1280,"obfuscation_enabled":false}`), "obfuscation_enabled") {
		t.Error("explicit false must count as sent")
	}
	if jsonHasKey([]byte(`{"mtu":1280}`), "obfuscation_enabled") {
		t.Error("omitted key must not count as sent")
	}
	if jsonHasKey([]byte(`not json`), "obfuscation_enabled") {
		t.Error("invalid body must not count as sent")
	}
}

// GUARANTEE: an update without obfuscation_enabled writes the stored
// AmneziaWG state back (obfuscation_enabled=true), not false/NULL.
func TestHandleUpdateInterface_OmittedObfuscationKeepsAWG(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(listen_port`).WillReturnRows(sqlmock.NewRows([]string{
		"agent_id", "interface_name", "private_key_encrypted",
		"listen_port", "mtu", "fw_mark",
		"address", "dns", "description",
		"autostart",
		"pre_up", "post_up", "pre_down", "post_down",
		"interface_role", "interface_mode",
		"overlay_provider_interface_id", "overlay_routing_policy", "routing_table",
	}).AddRow(
		"agent-1", "awgT", nil,
		0, 1420, 0,
		"", "", "",
		false,
		"", "", "", "",
		"", "",
		nil, "", "auto",
	))
	mock.ExpectQuery(awgObfuscationQuery).WillReturnRows(awgObfuscationRow(true, []byte(awgPreserveConfigJSON)))
	mock.ExpectQuery(`custom_post_up`).
		WillReturnRows(sqlmock.NewRows([]string{"custom_post_up", "custom_pre_down", "custom_post_down"}).AddRow("", "", ""))
	mock.ExpectExec(`UPDATE wireguard_interfaces SET`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			true, sqlmock.AnyArg(), "1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1", bytes.NewBufferString(`{"description":"x"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateInterface(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("AmneziaWG state not written back: %v", err)
	}
}

// GUARANTEE: the stored AmneziaWG state could not be read -> nothing deployed.
func TestHandleUpdateInterface_ObfuscationReadErrorNotDeployed(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(listen_port`).WillReturnRows(sqlmock.NewRows([]string{
		"agent_id", "interface_name", "private_key_encrypted",
		"listen_port", "mtu", "fw_mark",
		"address", "dns", "description",
		"autostart",
		"pre_up", "post_up", "pre_down", "post_down",
		"interface_role", "interface_mode",
		"overlay_provider_interface_id", "overlay_routing_policy", "routing_table",
	}).AddRow(
		"agent-1", "awgT", nil,
		0, 1420, 0,
		"", "", "",
		false,
		"", "", "", "",
		"", "",
		nil, "", "auto",
	))
	mock.ExpectQuery(awgObfuscationQuery).WillReturnRows(awgObfuscationRow(true, nil))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1", bytes.NewBufferString(`{"mtu":1280}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateInterface(w, req)

	if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "not deployed") {
		t.Fatalf("want 500 not deployed, got %d (%s)", w.Code, w.Body.String())
	}
}

// GUARANTEE: the legacy renderer emits the AmneziaWG lines for an enabled
// interface (the same req fields the update handler now fills from the DB).
func TestBuildWireGuardConfig_RendersAWGLines(t *testing.T) {
	g := &Gateway{}
	cfg := &entities.AWGObfuscationConfig{Jc: 15, Jmin: 40, Jmax: 500, S1: 64, S2: 64, H1: 1047075553, H2: 4170599664, H3: 4006317732, H4: 4277558432}
	out := g.buildWireGuardConfig(InterfaceCreateRequest{
		PrivateKey:         "cHJpdmF0ZS1rZXktZm9yLXRlc3RzLTAwMDAwMDAwMDA9",
		Address:            []string{"10.9.0.1/24"},
		ListenPort:         51824,
		MTU:                1280,
		ObfuscationEnabled: true,
		ObfuscationConfig:  cfg,
	})
	for _, want := range []string{"Jc = 15", "Jmax = 500", "H4 = 4277558432", "MTU = 1280"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

// GUARANTEE: a change of the AmneziaWG state is never treated as DB-only.
func TestSameObfuscation(t *testing.T) {
	a := &entities.AWGObfuscationConfig{Jc: 15, H1: 1}
	b := &entities.AWGObfuscationConfig{Jc: 15, H1: 1}
	c := &entities.AWGObfuscationConfig{Jc: 16, H1: 1}
	if !sameObfuscation(true, a, true, b) {
		t.Error("equal configs must match")
	}
	if sameObfuscation(true, a, true, c) {
		t.Error("different configs must not match")
	}
	if sameObfuscation(true, a, false, nil) || sameObfuscation(false, nil, true, a) {
		t.Error("enabling or disabling must not match")
	}
	if !sameObfuscation(false, nil, false, a) {
		t.Error("two disabled states render the same conf")
	}
}

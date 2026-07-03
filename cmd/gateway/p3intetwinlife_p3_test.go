package main

// Coverage for cmd/gateway/interface_twin_lifecycle_api.go
// Prefix: P3InteTwinLife
//
// All three handlers share the same shape: validate input, then require a
// non-nil DB, then query. We exercise the input-validation branches (no DB
// needed), the nil-dbManager branch, and the DB-error branch via the shared
// newSQLMockDBManager helper (no expectations registered -> any query
// errors, driving the handler's 500 path).

import (
	"bytes"
	"net/http/httptest"
	"testing"
)

func TestP3InteTwinLifeGetInterfaceTwinStatusMissingCloneID(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("GET", "/api/v1/interfaces/twin/status?protocol=wireguard", nil)
	rec := httptest.NewRecorder()

	g.HandleGetInterfaceTwinStatus(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for missing clone_interface_id, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeGetInterfaceTwinStatusNilDB(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("GET", "/api/v1/interfaces/twin/status?clone_interface_id=5", nil)
	rec := httptest.NewRecorder()

	g.HandleGetInterfaceTwinStatus(rec, req)

	if rec.Code != 500 {
		t.Fatalf("expected 500 for nil dbManager, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeGetInterfaceTwinStatusDBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	req := httptest.NewRequest("GET", "/api/v1/interfaces/twin/status?clone_interface_id=5", nil)
	rec := httptest.NewRecorder()

	g.HandleGetInterfaceTwinStatus(rec, req)

	if rec.Code != 500 {
		t.Fatalf("expected 500 for unmocked DB query error, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeUnlinkInterfaceTwinInvalidJSON(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("POST", "/api/v1/interfaces/twin/unlink", bytes.NewBufferString("{bad"))
	rec := httptest.NewRecorder()

	g.HandleUnlinkInterfaceTwin(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for invalid JSON, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeUnlinkInterfaceTwinMissingCloneID(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("POST", "/api/v1/interfaces/twin/unlink", bytes.NewBufferString(`{"protocol":"wireguard"}`))
	rec := httptest.NewRecorder()

	g.HandleUnlinkInterfaceTwin(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for missing clone_interface_id, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeUnlinkInterfaceTwinInvalidProtocol(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("POST", "/api/v1/interfaces/twin/unlink",
		bytes.NewBufferString(`{"protocol":"carrier-pigeon","clone_interface_id":5}`))
	rec := httptest.NewRecorder()

	g.HandleUnlinkInterfaceTwin(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for invalid protocol, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeUnlinkInterfaceTwinNilDB(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("POST", "/api/v1/interfaces/twin/unlink",
		bytes.NewBufferString(`{"protocol":"wireguard","clone_interface_id":5}`))
	rec := httptest.NewRecorder()

	g.HandleUnlinkInterfaceTwin(rec, req)

	if rec.Code != 500 {
		t.Fatalf("expected 500 for nil dbManager, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeUnlinkInterfaceTwinDBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	req := httptest.NewRequest("POST", "/api/v1/interfaces/twin/unlink",
		bytes.NewBufferString(`{"protocol":"wireguard","clone_interface_id":5}`))
	rec := httptest.NewRecorder()

	g.HandleUnlinkInterfaceTwin(rec, req)

	if rec.Code != 500 {
		t.Fatalf("expected 500 for unmocked DB query error, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeSetInterfaceTwinAutosyncInvalidJSON(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("POST", "/api/v1/interfaces/twin/autosync", bytes.NewBufferString("{bad"))
	rec := httptest.NewRecorder()

	g.HandleSetInterfaceTwinAutosync(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for invalid JSON, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeSetInterfaceTwinAutosyncMissingCloneID(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("POST", "/api/v1/interfaces/twin/autosync", bytes.NewBufferString(`{"protocol":"wireguard"}`))
	rec := httptest.NewRecorder()

	g.HandleSetInterfaceTwinAutosync(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for missing clone_interface_id, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeSetInterfaceTwinAutosyncInvalidProtocol(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("POST", "/api/v1/interfaces/twin/autosync",
		bytes.NewBufferString(`{"protocol":"carrier-pigeon","clone_interface_id":5}`))
	rec := httptest.NewRecorder()

	g.HandleSetInterfaceTwinAutosync(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for invalid protocol, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeSetInterfaceTwinAutosyncNilDB(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("POST", "/api/v1/interfaces/twin/autosync",
		bytes.NewBufferString(`{"protocol":"wireguard","clone_interface_id":5,"autosync":true}`))
	rec := httptest.NewRecorder()

	g.HandleSetInterfaceTwinAutosync(rec, req)

	if rec.Code != 500 {
		t.Fatalf("expected 500 for nil dbManager, got %d", rec.Code)
	}
}

func TestP3InteTwinLifeSetInterfaceTwinAutosyncDBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	req := httptest.NewRequest("POST", "/api/v1/interfaces/twin/autosync",
		bytes.NewBufferString(`{"protocol":"wireguard","clone_interface_id":5,"autosync":true}`))
	rec := httptest.NewRecorder()

	g.HandleSetInterfaceTwinAutosync(rec, req)

	if rec.Code != 500 {
		t.Fatalf("expected 500 for unmocked DB query error, got %d", rec.Code)
	}
}

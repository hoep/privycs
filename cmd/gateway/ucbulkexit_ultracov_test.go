package main

// Coverage tests for cmd/gateway/bulk_exit_import_processor.go.
//
// Targets the cleanly-reachable functions:
//   - readZipFile            (nil-entry error + real archive entry)
//   - enrichGeoFromHost      (empty host + geo-lookup-fails, both -> zero result)
//   - bulkCreateAndActivate  (unsupported-protocol default branch)
//   - uniqueBulkExitName     (no collision / collision-suffix / query-error)
//   - setBulkItemDone        (exitID>0 and exitID==0 branches)
//   - setBulkItemFailed      (exitID>0 and exitID==0 branches)
//   - finishBulkJob          (empty and non-empty error message)
//   - processBulkExitImportJob (job-load error early-return path)
//
// DB-backed cases use go-sqlmock with QueryMatcherRegexp; the WebSocket/agent
// activation happy-paths (bulkCreateWireGuardExit etc.) need a live agent and
// are intentionally not exercised here.
//
// All top-level identifiers are prefixed `UcBulkExit` / `TestUcBulkExit` to stay
// unique among sibling test files.

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ucBulkExitGateway builds a *Gateway whose dbManager is backed by a sqlmock
// *sql.DB using regexp query matching.
func ucBulkExitGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}, mock
}

// ---------------------------------------------------------------------------
// readZipFile
// ---------------------------------------------------------------------------

func TestUcBulkExit_ReadZipFile_Nil(t *testing.T) {
	if _, err := readZipFile(nil); err == nil {
		t.Fatal("expected error for nil zip entry, got nil")
	}
}

func TestUcBulkExit_ReadZipFile_Content(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("client.conf")
	if err != nil {
		t.Fatalf("zw.Create: %v", err)
	}
	const payload = "[Interface]\nPrivateKey = xxx\n"
	if _, err := w.Write([]byte(payload)); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zw.Close: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	if len(zr.File) != 1 {
		t.Fatalf("expected 1 file, got %d", len(zr.File))
	}
	got, err := readZipFile(zr.File[0])
	if err != nil {
		t.Fatalf("readZipFile: %v", err)
	}
	if string(got) != payload {
		t.Fatalf("content mismatch: got %q want %q", string(got), payload)
	}
}

// ---------------------------------------------------------------------------
// enrichGeoFromHost
// ---------------------------------------------------------------------------

func TestUcBulkExit_EnrichGeoFromHost_EmptyHost(t *testing.T) {
	g := &Gateway{}
	got := g.enrichGeoFromHost("")
	if got != (bulkGeoResult{}) {
		t.Fatalf("expected zero bulkGeoResult for empty host, got %+v", got)
	}
}

func TestUcBulkExit_EnrichGeoFromHost_LookupFails(t *testing.T) {
	// 127.0.0.1 resolves (it is already an IP), but the GeoLite2 DB is not
	// present in the test environment, so lookupIP fails and the function
	// returns a zero result without failing hard.
	g := &Gateway{}
	got := g.enrichGeoFromHost("127.0.0.1")
	if got != (bulkGeoResult{}) {
		t.Fatalf("expected zero bulkGeoResult when geo DB missing, got %+v", got)
	}
}

// ---------------------------------------------------------------------------
// bulkCreateAndActivate
// ---------------------------------------------------------------------------

func TestUcBulkExit_BulkCreateAndActivate_UnsupportedProtocol(t *testing.T) {
	g := &Gateway{}
	job := bulkJobMeta{ID: 1, Protocol: "does-not-exist"}
	id, err := g.bulkCreateAndActivate(context.Background(), job, "name", []byte("x"))
	if err == nil {
		t.Fatal("expected error for unsupported protocol, got nil")
	}
	if id != 0 {
		t.Fatalf("expected exit id 0 on error, got %d", id)
	}
}

// ---------------------------------------------------------------------------
// uniqueBulkExitName
// ---------------------------------------------------------------------------

func TestUcBulkExit_UniqueBulkExitName_NoCollision(t *testing.T) {
	g, mock := ucBulkExitGateway(t)
	mock.ExpectQuery(`SELECT count.* FROM wireguard_interfaces WHERE name`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	got := g.uniqueBulkExitName(context.Background(), "wireguard_interfaces", "name", "exit-a")
	if got != "exit-a" {
		t.Fatalf("expected base name returned, got %q", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcBulkExit_UniqueBulkExitName_Collision(t *testing.T) {
	g, mock := ucBulkExitGateway(t)
	// First candidate (base) collides -> count 1; second candidate (base_2)
	// is free -> count 0.
	mock.ExpectQuery(`SELECT count`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`SELECT count`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	got := g.uniqueBulkExitName(context.Background(), "wireguard_interfaces", "name", "exit-b")
	if got != "exit-b_2" {
		t.Fatalf("expected suffixed name exit-b_2, got %q", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcBulkExit_UniqueBulkExitName_QueryError(t *testing.T) {
	g, mock := ucBulkExitGateway(t)
	// On a query error the function returns the current candidate (the base).
	mock.ExpectQuery(`SELECT count`).WillReturnError(errors.New("boom"))

	got := g.uniqueBulkExitName(context.Background(), "wireguard_interfaces", "name", "exit-c")
	if got != "exit-c" {
		t.Fatalf("expected base name on query error, got %q", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// setBulkItemDone / setBulkItemFailed
// ---------------------------------------------------------------------------

func TestUcBulkExit_SetBulkItemDone_WithExitID(t *testing.T) {
	g, mock := ucBulkExitGateway(t)
	mock.ExpectExec(`UPDATE bulk_exit_import_job_items SET status='done'`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	g.setBulkItemDone(42, 7)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcBulkExit_SetBulkItemDone_NoExitID(t *testing.T) {
	g, mock := ucBulkExitGateway(t)
	mock.ExpectExec(`UPDATE bulk_exit_import_job_items SET status='done'`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	g.setBulkItemDone(42, 0)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcBulkExit_SetBulkItemFailed_WithExitID(t *testing.T) {
	g, mock := ucBulkExitGateway(t)
	mock.ExpectExec(`UPDATE bulk_exit_import_job_items SET status='failed'`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	g.setBulkItemFailed(42, 7, "parse error")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcBulkExit_SetBulkItemFailed_NoExitID(t *testing.T) {
	g, mock := ucBulkExitGateway(t)
	mock.ExpectExec(`UPDATE bulk_exit_import_job_items SET status='failed'`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	g.setBulkItemFailed(42, 0, "parse error")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// finishBulkJob
// ---------------------------------------------------------------------------

func TestUcBulkExit_FinishBulkJob_NoError(t *testing.T) {
	g, mock := ucBulkExitGateway(t)
	mock.ExpectExec(`UPDATE bulk_exit_import_jobs SET status=`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	g.finishBulkJob(3, "done", "")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcBulkExit_FinishBulkJob_WithError(t *testing.T) {
	g, mock := ucBulkExitGateway(t)
	mock.ExpectExec(`UPDATE bulk_exit_import_jobs SET status=`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	g.finishBulkJob(3, "error", "boom")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// processBulkExitImportJob (early error path)
// ---------------------------------------------------------------------------

func TestUcBulkExit_ProcessBulkExitImportJob_LoadJobError(t *testing.T) {
	g, mock := ucBulkExitGateway(t)
	// The initial job-metadata SELECT fails -> processBulkExitImportJob calls
	// finishBulkJob(status="error") and returns without touching the archive.
	mock.ExpectQuery(`SELECT protocol, provider_interface_id, agent_id FROM bulk_exit_import_jobs`).
		WillReturnError(errors.New("no such job"))
	mock.ExpectExec(`UPDATE bulk_exit_import_jobs SET status=`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	g.processBulkExitImportJob(999, nil)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

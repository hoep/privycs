package main

import (
	"context"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// p3OpenClieConfGenerator builds an *OpenVPNConfigGenerator backed by a
// sqlmock *sql.DB with no expectations registered, so any query issued by
// the generator fails with a generic (non sql.ErrNoRows) error -- exercising
// the "failed to get client" early-return branch of gatherConfigData without
// needing a real database.
func p3OpenClieConfGenerator(t *testing.T) *OpenVPNConfigGenerator {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewOpenVPNConfigGenerator(db, nil)
}

func TestP3OpenClieConfGatherConfigData_ClientNotFound(t *testing.T) {
	gen := p3OpenClieConfGenerator(t)

	data, err := gen.gatherConfigData(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error when client cannot be fetched")
	}
	if data != nil {
		t.Errorf("expected nil data on error, got %+v", data)
	}
	if !strings.Contains(err.Error(), "failed to get client") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestP3OpenClieConfGenerateClientConfig_ClientNotFound(t *testing.T) {
	gen := p3OpenClieConfGenerator(t)

	config, err := gen.GenerateClientConfig(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error when client cannot be fetched")
	}
	if config != "" {
		t.Errorf("expected empty config on error, got %q", config)
	}
	if !strings.Contains(err.Error(), "failed to gather config data") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestP3OpenClieConfGetConfigMetadata_ClientNotFound(t *testing.T) {
	gen := p3OpenClieConfGenerator(t)

	meta, err := gen.GetConfigMetadata(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error when client cannot be fetched")
	}
	if meta != nil {
		t.Errorf("expected nil metadata on error, got %+v", meta)
	}
	if !strings.Contains(err.Error(), "failed to get client") {
		t.Errorf("unexpected error: %v", err)
	}
}

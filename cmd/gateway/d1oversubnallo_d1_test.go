package main

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// d1OverSubnAlloMockDB returns a fresh *sql.DB backed by sqlmock with no
// expectations registered, so any query issued against it errors.
func d1OverSubnAlloMockDB(t *testing.T) *sql.DB {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestD1OverSubnAllo_getOverlayConfigForAgent_dbErrorReturnsDefault(t *testing.T) {
	db := d1OverSubnAlloMockDB(t)
	a := &OverlaySubnetAllocator{getDB: func() *sql.DB { return db }}

	cfg := a.getOverlayConfigForAgent(context.Background(), db, "agent-x")

	// /30 like the column default and the Overlay page (was /28 here).
	if cfg.BaseSubnet != "10.200.0.0/16" || cfg.PrefixLength != 30 ||
		cfg.FirstOctet != 10 || cfg.SecondOctet != 200 {
		t.Fatalf("expected default overlay config on DB error, got %+v", cfg)
	}
}

func TestD1OverSubnAllo_AllocateSubnetForAgent_dbErrorStillReturnsSubnet(t *testing.T) {
	db := d1OverSubnAlloMockDB(t)
	a := &OverlaySubnetAllocator{getDB: func() *sql.DB { return db }}

	subnet, encodedIndex, err := a.AllocateSubnetForAgent(context.Background(), 42, "agent-x")
	if err != nil {
		t.Fatalf("AllocateSubnetForAgent swallows internal DB errors, expected nil error, got %v", err)
	}
	if subnet == "" {
		t.Fatalf("expected a non-empty fallback subnet")
	}
	if !strings.HasSuffix(subnet, "/30") {
		t.Fatalf("expected default /30 subnet, got %q", subnet)
	}
	if encodedIndex < 0 {
		t.Fatalf("expected non-negative encoded index, got %d", encodedIndex)
	}
}

func TestD1OverSubnAllo_findFreeSubnetWithConfig_allBusyFallback(t *testing.T) {
	db := d1OverSubnAlloMockDB(t)
	config := OverlayNetworkConfig{
		BaseSubnet:   "10.200.0.0/16",
		PrefixLength: 28,
		FirstOctet:   10,
		SecondOctet:  200,
	}

	subnet, encodedIndex := findFreeSubnetWithConfig(context.Background(), db, 0, config)
	if !strings.HasPrefix(subnet, "10.200.") || !strings.HasSuffix(subnet, "/28") {
		t.Fatalf("expected a 10.200.x.x/28 fallback subnet, got %q", subnet)
	}
	if encodedIndex < 0 {
		t.Fatalf("expected non-negative encoded index, got %d", encodedIndex)
	}
}

func TestD1OverSubnAllo_ReleaseSubnet_dbError(t *testing.T) {
	db := d1OverSubnAlloMockDB(t)
	a := &OverlaySubnetAllocator{getDB: func() *sql.DB { return db }}

	err := a.ReleaseSubnet(context.Background(), 7)
	if err == nil {
		t.Fatalf("expected error from ClearPeerOverlayVethSubnet DB failure")
	}
}

func TestD1OverSubnAllo_GetAllocatedSubnet_dbError(t *testing.T) {
	db := d1OverSubnAlloMockDB(t)
	a := &OverlaySubnetAllocator{getDB: func() *sql.DB { return db }}

	subnet, err := a.GetAllocatedSubnet(context.Background(), 7)
	if err == nil {
		t.Fatalf("expected error from GetPeerOverlayVethSubnetRow DB failure")
	}
	if subnet != "" {
		t.Fatalf("expected empty subnet on error, got %q", subnet)
	}
}

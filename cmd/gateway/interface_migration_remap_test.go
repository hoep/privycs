package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestRemapClonedPeerSubnets_RemapsBothFamilies verifies the Phase-2b
// helper rewrites copied peers from the source interface subnet to the
// target interface subnet for IPv4 (allowed_ips + wg_interface_ip) and
// IPv6 (allowed_ips), preserving host octet / suffix via prefix REPLACE.
func TestRemapClonedPeerSubnets_RemapsBothFamilies(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).
			AddRow("10.100.114.254/24,fd45:43:45::ffff:ffff:ffff:ffff/64"))
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs(22).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).
			AddRow("10.101.114.254/24,fd55:43:45::ffff:ffff:ffff:ffff/64"))

	mock.ExpectExec("UPDATE wireguard_peers SET allowed_ips").
		WithArgs("10.100.114.", "10.101.114.", 22).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec("UPDATE wireguard_peers SET wg_interface_ip").
		WithArgs("10.100.114.", "10.101.114.", 22).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec("UPDATE wireguard_peers SET allowed_ips").
		WithArgs("fd45:43:45::", "fd55:43:45::", 22).
		WillReturnResult(sqlmock.NewResult(0, 2))

	ms := &MigrationService{}
	ms.remapClonedPeerSubnets(context.Background(), db, 11, 22)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// TestRemapClonedPeerSubnets_NoopWhenSameSubnet verifies that when the
// source and target interfaces share the same subnet (e.g. clone within
// the same network), no peer UPDATE is issued.
func TestRemapClonedPeerSubnets_NoopWhenSameSubnet(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).
			AddRow("10.101.114.254/24,fd55:43:45::ffff:ffff:ffff:ffff/64"))
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).
			AddRow("10.101.114.254/24,fd55:43:45::ffff:ffff:ffff:ffff/64"))
	// No ExpectExec: identical subnets must not trigger any UPDATE.

	ms := &MigrationService{}
	ms.remapClonedPeerSubnets(context.Background(), db, 1, 2)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// TestRemapClonedPeerSubnets_EarlyReturnWhenSourceInvalid verifies the
// helper bails out (no UPDATE) when the source interface address row is
// NULL/absent, after both lookups have been attempted.
func TestRemapClonedPeerSubnets_EarlyReturnWhenSourceInvalid(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).AddRow(nil))
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs(22).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).
			AddRow("10.101.114.254/24"))
	// No ExpectExec: invalid source address must short-circuit.

	ms := &MigrationService{}
	ms.remapClonedPeerSubnets(context.Background(), db, 11, 22)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

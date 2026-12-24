package main

import (
	"database/sql"
	"errors"

	"github.com/hoep/privycs/pkg/logger"
)

// readRows runs scan for every row and closes the result. It fails if the
// query failed, a row could not be read or the result ended early, so a caller
// never takes part of a list for the whole list.
//
// Use it for every list that decides what a site is told or what is deleted:
// there a missing row means "remove it".
func readRows(rows *sql.Rows, err error, scan func() error) error {
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(); err != nil {
			return err
		}
	}
	return rows.Err()
}

// logIncompleteRead reports a list that is missing or ended early where the
// caller goes on without it. rows may be nil when the query itself failed.
func logIncompleteRead(what string, rows *sql.Rows, err error) {
	if err == nil && rows != nil {
		err = rows.Err()
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		logger.Warning("Incomplete read of %s: %v", what, err)
	}
}

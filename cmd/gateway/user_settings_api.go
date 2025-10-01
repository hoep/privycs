package main

import (
	"database/sql"
)

// NewUserSettingsAPI creates a new user settings API handler
func NewUserSettingsAPI(getDB func() *sql.DB, gateway *Gateway) *UserSettingsAPI {
	return &UserSettingsAPI{
		getDB:   getDB,
		gateway: gateway,
	}
}

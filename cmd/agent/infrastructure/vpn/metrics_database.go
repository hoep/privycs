package vpn

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

// initDatabase initializes database connection
func (ws *MetricsWebSocketService) initDatabase(dbConnString string) error {
	db, err := sql.Open("postgres", dbConnString)
	if err != nil {
		return err
	}

	if err := db.Ping(); err != nil {
		return err
	}

	ws.db = db
	log.Printf("Database connection initialized successfully")
	return nil
}

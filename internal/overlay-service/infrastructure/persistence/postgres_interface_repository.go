package persistence

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
)

// PostgresInterfaceRepository implements InterfaceRepository using PostgreSQL
// This is a minimal implementation for overlay-service to verify interfaces exist
// without depending on the full vpn-service domain
type PostgresInterfaceRepository struct {
	db *sql.DB
}

// NewPostgresInterfaceRepository creates a new PostgreSQL repository instance
func NewPostgresInterfaceRepository(db *sql.DB) repositories.InterfaceRepository {
	return &PostgresInterfaceRepository{
		db: db,
	}
}

// Exists checks if an interface exists by ID
func (r *PostgresInterfaceRepository) Exists(
	ctx context.Context,
	interfaceID int,
) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM wireguard_interfaces WHERE id = $1)`

	err := r.db.QueryRowContext(ctx, query, interfaceID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check interface exists failed: %w", err)
	}

	return exists, nil
}

// GetName retrieves interface name by ID
func (r *PostgresInterfaceRepository) GetName(
	ctx context.Context,
	interfaceID int,
) (string, error) {
	var name string
	query := `SELECT interface_name FROM wireguard_interfaces WHERE id = $1`

	err := r.db.QueryRowContext(ctx, query, interfaceID).Scan(&name)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("interface not found")
	}
	if err != nil {
		return "", fmt.Errorf("get interface name failed: %w", err)
	}

	return name, nil
}

// ListAll retrieves all interface IDs
func (r *PostgresInterfaceRepository) ListAll(
	ctx context.Context,
) ([]int, error) {
	query := `SELECT id FROM wireguard_interfaces ORDER BY id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query interfaces failed: %w", err)
	}
	defer rows.Close()

	interfaceIDs := []int{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan interface id failed: %w", err)
		}
		interfaceIDs = append(interfaceIDs, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return interfaceIDs, nil
}

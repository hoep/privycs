package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/lib/pq"
)

// PostgresConfigImportRepository implements ConfigImportRepository using PostgreSQL
type PostgresConfigImportRepository struct {
	db *sql.DB
}

// NewPostgresConfigImportRepository creates a new PostgreSQL repository instance
func NewPostgresConfigImportRepository(db *sql.DB) repositories.ConfigImportRepository {
	return &PostgresConfigImportRepository{
		db: db,
	}
}

// Create creates a new config import tracking entry
func (r *PostgresConfigImportRepository) Create(
	ctx context.Context,
	configImport *entities.ConfigImport,
) error {
	if err := configImport.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	parsedDataJSON, err := json.Marshal(configImport.ParsedData)
	if err != nil {
		return fmt.Errorf("marshal parsed_data failed: %w", err)
	}

	query := `
		INSERT INTO interface_config_imports (
			id, interface_id, import_type, config_content, parsed_data,
			import_status, error_message, warnings,
			provider_name, country_code, created_provider_id,
			imported_by, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
		)`

	_, err = r.db.ExecContext(
		ctx, query,
		configImport.ID, configImport.InterfaceID, string(configImport.ImportType),
		configImport.ConfigContent, parsedDataJSON,
		string(configImport.ImportStatus), configImport.ErrorMessage, pq.Array(configImport.Warnings),
		configImport.ProviderName, configImport.CountryCode, configImport.CreatedProviderID,
		configImport.ImportedBy, configImport.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("create config import failed: %w", err)
	}

	return nil
}

// GetByID retrieves a config import by ID
func (r *PostgresConfigImportRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*entities.ConfigImport, error) {
	query := `
		SELECT id, interface_id, import_type, config_content, parsed_data,
			import_status, error_message, warnings,
			provider_name, country_code, created_provider_id,
			imported_by, created_at
		FROM interface_config_imports
		WHERE id = $1`

	ci := &entities.ConfigImport{}
	var importType, importStatus string
	var parsedDataJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&ci.ID, &ci.InterfaceID, &importType, &ci.ConfigContent, &parsedDataJSON,
		&importStatus, &ci.ErrorMessage, pq.Array(&ci.Warnings),
		&ci.ProviderName, &ci.CountryCode, &ci.CreatedProviderID,
		&ci.ImportedBy, &ci.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("config import not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get config import by id failed: %w", err)
	}

	ci.ImportType = entities.ImportType(importType)
	ci.ImportStatus = entities.ImportStatus(importStatus)

	if len(parsedDataJSON) > 0 {
		if err := json.Unmarshal(parsedDataJSON, &ci.ParsedData); err != nil {
			return nil, fmt.Errorf("unmarshal parsed_data failed: %w", err)
		}
	}

	return ci, nil
}

// GetByInterface retrieves config imports for an interface with pagination
func (r *PostgresConfigImportRepository) GetByInterface(
	ctx context.Context,
	interfaceID int,
	limit, offset int,
) ([]*entities.ConfigImport, error) {
	query := `
		SELECT id, interface_id, import_type, config_content, parsed_data,
			import_status, error_message, warnings,
			provider_name, country_code, created_provider_id,
			imported_by, created_at
		FROM interface_config_imports
		WHERE interface_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	return r.queryConfigImports(ctx, query, interfaceID, limit, offset)
}

// GetByStatus retrieves config imports filtered by status
func (r *PostgresConfigImportRepository) GetByStatus(
	ctx context.Context,
	status entities.ImportStatus,
	limit, offset int,
) ([]*entities.ConfigImport, error) {
	query := `
		SELECT id, interface_id, import_type, config_content, parsed_data,
			import_status, error_message, warnings,
			provider_name, country_code, created_provider_id,
			imported_by, created_at
		FROM interface_config_imports
		WHERE import_status = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	return r.queryConfigImports(ctx, query, string(status), limit, offset)
}

// UpdateStatus updates the import status and error message
func (r *PostgresConfigImportRepository) UpdateStatus(
	ctx context.Context,
	id uuid.UUID,
	status entities.ImportStatus,
	errorMsg *string,
) error {
	query := `
		UPDATE interface_config_imports SET
			import_status = $2,
			error_message = $3
		WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id, string(status), errorMsg)
	if err != nil {
		return fmt.Errorf("update import status failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("config import not found")
	}

	return nil
}

// Update updates the complete config import entity
func (r *PostgresConfigImportRepository) Update(
	ctx context.Context,
	configImport *entities.ConfigImport,
) error {
	if err := configImport.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	parsedDataJSON, err := json.Marshal(configImport.ParsedData)
	if err != nil {
		return fmt.Errorf("marshal parsed_data failed: %w", err)
	}

	query := `
		UPDATE interface_config_imports SET
			import_type = $2,
			config_content = $3,
			parsed_data = $4,
			import_status = $5,
			error_message = $6,
			warnings = $7,
			provider_name = $8,
			country_code = $9,
			created_provider_id = $10
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		configImport.ID,
		string(configImport.ImportType), configImport.ConfigContent, parsedDataJSON,
		string(configImport.ImportStatus), configImport.ErrorMessage, pq.Array(configImport.Warnings),
		configImport.ProviderName, configImport.CountryCode, configImport.CreatedProviderID,
	)

	if err != nil {
		return fmt.Errorf("update config import failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("config import not found")
	}

	return nil
}

// CountByInterface counts config imports for an interface
func (r *PostgresConfigImportRepository) CountByInterface(
	ctx context.Context,
	interfaceID int,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM interface_config_imports WHERE interface_id = $1",
		interfaceID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count config imports failed: %w", err)
	}

	return count, nil
}

// CountByStatus counts config imports by status
func (r *PostgresConfigImportRepository) CountByStatus(
	ctx context.Context,
	status entities.ImportStatus,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM interface_config_imports WHERE import_status = $1",
		string(status),
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count config imports by status failed: %w", err)
	}

	return count, nil
}

// queryConfigImports is a helper method to query multiple config imports
func (r *PostgresConfigImportRepository) queryConfigImports(
	ctx context.Context,
	query string,
	args ...interface{},
) ([]*entities.ConfigImport, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query config imports failed: %w", err)
	}
	defer rows.Close()

	imports := []*entities.ConfigImport{}
	for rows.Next() {
		ci := &entities.ConfigImport{}
		var importType, importStatus string
		var parsedDataJSON []byte

		err := rows.Scan(
			&ci.ID, &ci.InterfaceID, &importType, &ci.ConfigContent, &parsedDataJSON,
			&importStatus, &ci.ErrorMessage, pq.Array(&ci.Warnings),
			&ci.ProviderName, &ci.CountryCode, &ci.CreatedProviderID,
			&ci.ImportedBy, &ci.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan config import failed: %w", err)
		}

		ci.ImportType = entities.ImportType(importType)
		ci.ImportStatus = entities.ImportStatus(importStatus)

		if len(parsedDataJSON) > 0 {
			if err := json.Unmarshal(parsedDataJSON, &ci.ParsedData); err != nil {
				return nil, fmt.Errorf("unmarshal parsed_data failed: %w", err)
			}
		}

		imports = append(imports, ci)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return imports, nil
}

package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
)

// PostgresEndpointHistoryRepository implements EndpointHistoryRepository using PostgreSQL
type PostgresEndpointHistoryRepository struct {
	db *sql.DB
}

// NewPostgresEndpointHistoryRepository creates a new PostgreSQL repository instance
func NewPostgresEndpointHistoryRepository(db *sql.DB) repositories.EndpointHistoryRepository {
	return &PostgresEndpointHistoryRepository{
		db: db,
	}
}

// Create creates a new endpoint history entry
func (r *PostgresEndpointHistoryRepository) Create(
	ctx context.Context,
	history *entities.EndpointHistory,
) error {
	if err := history.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	metadataJSON, err := json.Marshal(history.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata failed: %w", err)
	}

	query := `
		INSERT INTO overlay_endpoint_history (
			id, interface_id, provider_id,
			event_type, trigger_type,
			provider_name, country_code, endpoint, latency_ms,
			activated_at, deactivated_at, created_at, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
		)`

	_, err = r.db.ExecContext(
		ctx, query,
		history.ID, history.InterfaceID, history.ProviderID,
		string(history.EventType), string(history.TriggerType),
		history.ProviderName, history.CountryCode, history.Endpoint, history.LatencyMs,
		history.ActivatedAt, history.DeactivatedAt, history.CreatedAt, metadataJSON,
	)

	if err != nil {
		return fmt.Errorf("create endpoint history failed: %w", err)
	}

	return nil
}

// GetByInterface retrieves history entries for an interface with pagination
func (r *PostgresEndpointHistoryRepository) GetByInterface(
	ctx context.Context,
	interfaceID int,
	limit, offset int,
) ([]*entities.EndpointHistory, error) {
	query := `
		SELECT id, interface_id, provider_id,
			event_type, trigger_type,
			provider_name, country_code, endpoint, latency_ms,
			activated_at, deactivated_at, created_at, metadata
		FROM overlay_endpoint_history
		WHERE interface_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	return r.queryHistory(ctx, query, interfaceID, limit, offset)
}

// GetByProvider retrieves history entries for a specific provider
func (r *PostgresEndpointHistoryRepository) GetByProvider(
	ctx context.Context,
	providerID uuid.UUID,
	limit, offset int,
) ([]*entities.EndpointHistory, error) {
	query := `
		SELECT id, interface_id, provider_id,
			event_type, trigger_type,
			provider_name, country_code, endpoint, latency_ms,
			activated_at, deactivated_at, created_at, metadata
		FROM overlay_endpoint_history
		WHERE provider_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	return r.queryHistory(ctx, query, providerID, limit, offset)
}

// GetRecent retrieves recent history entries across all interfaces
func (r *PostgresEndpointHistoryRepository) GetRecent(
	ctx context.Context,
	limit, offset int,
) ([]*entities.EndpointHistory, error) {
	query := `
		SELECT id, interface_id, provider_id,
			event_type, trigger_type,
			provider_name, country_code, endpoint, latency_ms,
			activated_at, deactivated_at, created_at, metadata
		FROM overlay_endpoint_history
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	return r.queryHistory(ctx, query, limit, offset)
}

// CountByInterface counts history entries for an interface
func (r *PostgresEndpointHistoryRepository) CountByInterface(
	ctx context.Context,
	interfaceID int,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM overlay_endpoint_history WHERE interface_id = $1",
		interfaceID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count history failed: %w", err)
	}

	return count, nil
}

// CountByProvider counts history entries for a provider
func (r *PostgresEndpointHistoryRepository) CountByProvider(
	ctx context.Context,
	providerID uuid.UUID,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM overlay_endpoint_history WHERE provider_id = $1",
		providerID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count history by provider failed: %w", err)
	}

	return count, nil
}

// GetCurrentActiveProvider retrieves the most recent activated provider
func (r *PostgresEndpointHistoryRepository) GetCurrentActiveProvider(
	ctx context.Context,
	interfaceID int,
) (*entities.EndpointHistory, error) {
	query := `
		SELECT id, interface_id, provider_id,
			event_type, trigger_type,
			provider_name, country_code, endpoint, latency_ms,
			activated_at, deactivated_at, created_at, metadata
		FROM overlay_endpoint_history
		WHERE interface_id = $1
		  AND event_type = 'activated'
		ORDER BY created_at DESC
		LIMIT 1`

	history := &entities.EndpointHistory{}
	var eventType, triggerType string
	var metadataJSON []byte

	err := r.db.QueryRowContext(ctx, query, interfaceID).Scan(
		&history.ID, &history.InterfaceID, &history.ProviderID,
		&eventType, &triggerType,
		&history.ProviderName, &history.CountryCode, &history.Endpoint, &history.LatencyMs,
		&history.ActivatedAt, &history.DeactivatedAt, &history.CreatedAt, &metadataJSON,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get current active provider failed: %w", err)
	}

	history.EventType = entities.EventType(eventType)
	history.TriggerType = entities.TriggerType(triggerType)

	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &history.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal metadata failed: %w", err)
		}
	}

	return history, nil
}

// queryHistory is a helper method to query multiple history entries
func (r *PostgresEndpointHistoryRepository) queryHistory(
	ctx context.Context,
	query string,
	args ...interface{},
) ([]*entities.EndpointHistory, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query history failed: %w", err)
	}
	defer rows.Close()

	histories := []*entities.EndpointHistory{}
	for rows.Next() {
		history := &entities.EndpointHistory{}
		var eventType, triggerType string
		var metadataJSON []byte

		err := rows.Scan(
			&history.ID, &history.InterfaceID, &history.ProviderID,
			&eventType, &triggerType,
			&history.ProviderName, &history.CountryCode, &history.Endpoint, &history.LatencyMs,
			&history.ActivatedAt, &history.DeactivatedAt, &history.CreatedAt, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("scan history failed: %w", err)
		}

		history.EventType = entities.EventType(eventType)
		history.TriggerType = entities.TriggerType(triggerType)

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &history.Metadata); err != nil {
				return nil, fmt.Errorf("unmarshal metadata failed: %w", err)
			}
		}

		histories = append(histories, history)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return histories, nil
}

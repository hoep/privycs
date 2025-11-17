package workers

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewProviderRotationWorker tests worker creation
func TestNewProviderRotationWorker(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	worker := NewProviderRotationWorker(db)

	assert.NotNil(t, worker)
	assert.NotNil(t, worker.db)
	assert.NotNil(t, worker.selectEndpointUseCase)
	assert.NotNil(t, worker.policyRepo)
	assert.NotNil(t, worker.stopChan)
	assert.NotNil(t, worker.doneChan)
}

// TestProviderRotationWorker_Stop tests graceful shutdown
func TestProviderRotationWorker_Stop(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	worker := NewProviderRotationWorker(db)

	// Start worker in goroutine
	go worker.Start()

	// Give it a moment to start
	time.Sleep(10 * time.Millisecond)

	// Stop worker
	worker.Stop()

	// Verify channels are closed by checking doneChan
	select {
	case <-worker.doneChan:
		// Successfully closed
	case <-time.After(1 * time.Second):
		t.Fatal("Worker did not stop within timeout")
	}
}

// TestShouldRotate tests rotation interval checking
func TestShouldRotate(t *testing.T) {
	worker := &ProviderRotationWorker{}

	tests := []struct {
		name  string
		iface RotationInterface
		want  bool
	}{
		{
			name: "no_last_rotation",
			iface: RotationInterface{
				InterfaceID:      1,
				RotationInterval: 60,
				LastRotation:     sql.NullTime{Valid: false},
			},
			want: true,
		},
		{
			name: "rotation_interval_elapsed",
			iface: RotationInterface{
				InterfaceID:      1,
				RotationInterval: 1, // 1 minute
				LastRotation: sql.NullTime{
					Valid: true,
					Time:  time.Now().Add(-2 * time.Minute),
				},
			},
			want: true,
		},
		{
			name: "rotation_interval_not_elapsed",
			iface: RotationInterface{
				InterfaceID:      1,
				RotationInterval: 60,
				LastRotation: sql.NullTime{
					Valid: true,
					Time:  time.Now().Add(-30 * time.Minute),
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := worker.shouldRotate(tt.iface)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestGetRotationEnabledInterfaces tests interface retrieval
func TestGetRotationEnabledInterfaces(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	worker := &ProviderRotationWorker{db: db}

	rows := sqlmock.NewRows([]string{
		"interface_id",
		"rotation_interval_minutes",
		"last_rotation",
	}).
		AddRow(1, 60, time.Now()).
		AddRow(2, 30, nil)

	mock.ExpectQuery("SELECT (.+) FROM overlay_routing_policies").
		WillReturnRows(rows)

	ctx := context.Background()
	interfaces, err := worker.getRotationEnabledInterfaces(ctx)

	require.NoError(t, err)
	assert.Len(t, interfaces, 2)
	assert.Equal(t, 1, interfaces[0].InterfaceID)
	assert.Equal(t, 60, interfaces[0].RotationInterval)
	assert.Equal(t, 2, interfaces[1].InterfaceID)
	assert.Equal(t, 30, interfaces[1].RotationInterval)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestGetRotationEnabledInterfaces_Error tests error handling
func TestGetRotationEnabledInterfaces_Error(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	worker := &ProviderRotationWorker{db: db}

	mock.ExpectQuery("SELECT (.+) FROM overlay_routing_policies").
		WillReturnError(sql.ErrConnDone)

	ctx := context.Background()
	interfaces, err := worker.getRotationEnabledInterfaces(ctx)

	assert.Error(t, err)
	assert.Nil(t, interfaces)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUpdateLastRotation tests rotation timestamp update
func TestUpdateLastRotation(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	worker := &ProviderRotationWorker{db: db}

	mock.ExpectExec("UPDATE overlay_routing_policies").
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ctx := context.Background()
	worker.updateLastRotation(ctx, 1)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestRotationInterface_Structure tests struct fields
func TestRotationInterface_Structure(t *testing.T) {
	now := time.Now()

	iface := RotationInterface{
		InterfaceID:      42,
		RotationInterval: 120,
		LastRotation: sql.NullTime{
			Valid: true,
			Time:  now,
		},
	}

	assert.Equal(t, 42, iface.InterfaceID)
	assert.Equal(t, 120, iface.RotationInterval)
	assert.True(t, iface.LastRotation.Valid)
	assert.Equal(t, now, iface.LastRotation.Time)
}

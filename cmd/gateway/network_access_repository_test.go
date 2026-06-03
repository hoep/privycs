package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

// TestGrantNetworkAccess tests granting network access to a user
func TestGrantNetworkAccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	userID := "user-123"
	networkID := "network-456"
	accessType := "full"
	priority := 100

	rows := sqlmock.NewRows([]string{
		"id", "user_id", "network_id", "access_type", "allowed_protocols", "allowed_ports", "denied_ports",
		"is_active", "priority", "starts_at", "expires_at", "created_at", "updated_at", "created_by", "updated_by",
	}).AddRow(
		"access-789", userID, networkID, accessType, pq.Array([]string{}), pq.Array([]int{}), pq.Array([]int{}),
		true, priority, nil, nil, time.Now(), time.Now(), nil, nil,
	)

	mock.ExpectQuery("INSERT INTO user_network_access").
		WithArgs(userID, networkID, accessType, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), priority, nil, nil, nil).
		WillReturnRows(rows)

	req := &GrantNetworkAccessRequest{
		UserID:     userID,
		NetworkID:  networkID,
		AccessType: accessType,
		Priority:   priority,
	}

	access, err := repo.GrantNetworkAccess(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, access)
	assert.Equal(t, userID, access.UserID)
	assert.Equal(t, networkID, access.NetworkID)
	assert.Equal(t, accessType, access.AccessType)
	assert.True(t, access.IsActive)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestGrantNetworkAccessInvalidType tests validation of access type
func TestGrantNetworkAccessInvalidType(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	req := &GrantNetworkAccessRequest{
		UserID:     "user-123",
		NetworkID:  "network-456",
		AccessType: "invalid_type",
	}

	access, err := repo.GrantNetworkAccess(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, access)
	assert.Contains(t, err.Error(), "invalid access_type")
}

// TestRevokeNetworkAccess tests revoking network access
func TestRevokeNetworkAccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	userID := "user-123"
	networkID := "network-456"

	mock.ExpectExec("UPDATE user_network_access").
		WithArgs(userID, networkID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.RevokeNetworkAccess(ctx, userID, networkID)

	assert.NoError(t, err)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestRevokeNetworkAccessNotFound tests revoking non-existent access
func TestRevokeNetworkAccessNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	userID := "user-123"
	networkID := "network-456"

	mock.ExpectExec("UPDATE user_network_access").
		WithArgs(userID, networkID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = repo.RevokeNetworkAccess(ctx, userID, networkID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no active network access found")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestListUserNetworkAccess tests listing user network access
func TestListUserNetworkAccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	userID := "user-123"

	rows := sqlmock.NewRows([]string{
		"id", "user_id", "network_id", "access_type", "allowed_protocols", "allowed_ports", "denied_ports",
		"is_active", "priority", "starts_at", "expires_at", "created_at", "updated_at", "created_by", "updated_by",
		"email", "network_name", "network_cidr",
	}).AddRow(
		"access-789", userID, "network-456", "full", pq.Array([]string{"tcp"}), pq.Array([]int{80, 443}), pq.Array([]int{}),
		true, 100, nil, nil, time.Now(), time.Now(), nil, nil,
		"user@example.com", "Engineering Network", "192.168.1.0/24",
	).AddRow(
		"access-790", userID, "network-457", "ssh_only", pq.Array([]string{"tcp"}), pq.Array([]int{22}), pq.Array([]int{}),
		true, 100, nil, nil, time.Now(), time.Now(), nil, nil,
		"user@example.com", "Dev Network", "10.0.0.0/24",
	)

	mock.ExpectQuery("SELECT (.+) FROM user_network_access").
		WithArgs(userID).
		WillReturnRows(rows)

	accessList, err := repo.ListUserNetworkAccess(ctx, userID)

	assert.NoError(t, err)
	assert.NotNil(t, accessList)
	assert.Len(t, accessList, 2)
	assert.Equal(t, "Engineering Network", accessList[0].NetworkName)
	assert.Equal(t, "Dev Network", accessList[1].NetworkName)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestCheckUserCanAccessNetwork tests checking user network access
func TestCheckUserCanAccessNetwork(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	userID := "user-123"
	networkID := "network-456"

	rows := sqlmock.NewRows([]string{
		"id", "user_id", "network_id", "access_type", "allowed_protocols", "allowed_ports", "denied_ports",
		"is_active", "priority", "starts_at", "expires_at", "created_at", "updated_at",
		"network_name", "network_cidr",
	}).AddRow(
		"access-789", userID, networkID, "full", pq.Array([]string{}), pq.Array([]int{}), pq.Array([]int{}),
		true, 100, nil, nil, time.Now(), time.Now(),
		"Engineering Network", "192.168.1.0/24",
	)

	mock.ExpectQuery("SELECT (.+) FROM user_network_access").
		WithArgs(userID, networkID).
		WillReturnRows(rows)

	hasAccess, access, err := repo.CheckUserCanAccessNetwork(ctx, userID, networkID)

	assert.NoError(t, err)
	assert.True(t, hasAccess)
	assert.NotNil(t, access)
	assert.Equal(t, "full", access.AccessType)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestCheckUserCanAccessNetworkNoAccess tests checking user without access
func TestCheckUserCanAccessNetworkNoAccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	userID := "user-123"
	networkID := "network-456"

	mock.ExpectQuery("SELECT (.+) FROM user_network_access").
		WithArgs(userID, networkID).
		WillReturnError(sql.ErrNoRows)

	hasAccess, access, err := repo.CheckUserCanAccessNetwork(ctx, userID, networkID)

	assert.NoError(t, err)
	assert.False(t, hasAccess)
	assert.Nil(t, access)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestListNetworkUsers tests listing users with network access
func TestListNetworkUsers(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	networkID := "network-456"

	rows := sqlmock.NewRows([]string{
		"id", "user_id", "network_id", "access_type", "allowed_protocols", "allowed_ports", "denied_ports",
		"is_active", "priority", "starts_at", "expires_at", "created_at", "updated_at",
		"email", "network_name", "network_cidr",
	}).AddRow(
		"access-789", "user-123", networkID, "full", pq.Array([]string{}), pq.Array([]int{}), pq.Array([]int{}),
		true, 100, nil, nil, time.Now(), time.Now(),
		"user1@example.com", "Engineering Network", "192.168.1.0/24",
	).AddRow(
		"access-790", "user-124", networkID, "ssh_only", pq.Array([]string{"tcp"}), pq.Array([]int{22}), pq.Array([]int{}),
		true, 100, nil, nil, time.Now(), time.Now(),
		"user2@example.com", "Engineering Network", "192.168.1.0/24",
	)

	mock.ExpectQuery("SELECT (.+) FROM user_network_access").
		WithArgs(networkID).
		WillReturnRows(rows)

	userList, err := repo.ListNetworkUsers(ctx, networkID)

	assert.NoError(t, err)
	assert.NotNil(t, userList)
	assert.Len(t, userList, 2)
	assert.Equal(t, "user1@example.com", userList[0].UserEmail)
	assert.Equal(t, "user2@example.com", userList[1].UserEmail)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestFindExpiredAccessGrants tests finding expired access grants
func TestFindExpiredAccessGrants(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	expiredTime := time.Now().Add(-1 * time.Hour)

	rows := sqlmock.NewRows([]string{
		"id", "user_id", "network_id", "access_type", "allowed_protocols", "allowed_ports", "denied_ports",
		"is_active", "priority", "starts_at", "expires_at", "created_at", "updated_at",
		"email", "network_name", "network_cidr",
	}).AddRow(
		"access-789", "user-123", "network-456", "full", pq.Array([]string{}), pq.Array([]int{}), pq.Array([]int{}),
		true, 100, nil, expiredTime, time.Now(), time.Now(),
		"user@example.com", "Engineering Network", "192.168.1.0/24",
	)

	mock.ExpectQuery("SELECT (.+) FROM user_network_access").
		WillReturnRows(rows)

	expiredList, err := repo.FindExpiredAccessGrants(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, expiredList)
	assert.Len(t, expiredList, 1)
	assert.Equal(t, "user-123", expiredList[0].UserID)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestBulkGrantAccess tests bulk granting access to multiple users
func TestBulkGrantAccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	userIDs := []string{"user-123", "user-124", "user-125"}
	networkID := "network-456"
	accessType := "full"

	mock.ExpectBegin()
	mock.ExpectPrepare("INSERT INTO user_network_access")

	for _, userID := range userIDs {
		mock.ExpectExec("INSERT INTO user_network_access").
			WithArgs(userID, networkID, accessType, nil).
			WillReturnResult(sqlmock.NewResult(1, 1))
	}

	mock.ExpectCommit()

	err = repo.BulkGrantAccess(ctx, userIDs, networkID, accessType, nil)

	assert.NoError(t, err)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestBulkGrantAccessInvalidType tests bulk grant with invalid access type
func TestBulkGrantAccessInvalidType(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	userIDs := []string{"user-123", "user-124"}
	networkID := "network-456"
	accessType := "invalid_type"

	err = repo.BulkGrantAccess(ctx, userIDs, networkID, accessType, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid access_type")
}

// TestDeactivateNetworkAccess tests deactivating network access
func TestDeactivateNetworkAccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}
	defer db.Close()

	repo := NewNetworkAccessRepository(db)
	ctx := context.Background()

	accessID := "access-789"

	mock.ExpectExec("UPDATE user_network_access").
		WithArgs(accessID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.DeactivateNetworkAccess(ctx, accessID)

	assert.NoError(t, err)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

// TestContainsHelper tests the contains helper function
func TestContainsHelper(t *testing.T) {
	slice := []string{"full", "ssh_only", "web_only"}

	assert.True(t, repository.Contains(slice, "full"))
	assert.True(t, repository.Contains(slice, "ssh_only"))
	assert.False(t, repository.Contains(slice, "invalid"))
	assert.False(t, repository.Contains([]string{}, "anything"))
}

// TestInt64ArrayToIntArray tests array conversion
func TestInt64ArrayToIntArray(t *testing.T) {
	int64Arr := pq.Int64Array{80, 443, 8080}
	intArr := repository.Int64ArrayToIntArray(int64Arr)

	assert.Len(t, intArr, 3)
	assert.Equal(t, 80, intArr[0])
	assert.Equal(t, 443, intArr[1])
	assert.Equal(t, 8080, intArr[2])
}

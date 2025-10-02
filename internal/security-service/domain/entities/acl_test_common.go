package entities

import "time"

// Shared test constants used across all ACL test modules
const (
	// Resource identifiers
	testResourceID = "test-resource-001"

	// ACL identifiers
	testACLName = "Test ACL"

	// User identifiers
	testCreatedBy = "test-creator"
	testUserID    = "test-user-001"

	// Entry identifiers
	testEntryID = "test-entry-001"
)

// Time duration constants for test scenarios
const (
	testHour = time.Hour
)

// testNow returns the current time for testing
// This function provides a consistent time reference across all test modules
func testNow() time.Time {
	return time.Now()
}

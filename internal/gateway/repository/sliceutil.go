package repository

import (
	"fmt"

	"github.com/lib/pq"
)

// Contains checks if a string slice contains a specific item.
// Relocated verbatim from cmd/gateway/network_access_repository_helpers.go in
// phase 3.9 (shared-helper consolidation) so the relocated repositories can use
// a single exported source instead of a package-main-only helper.
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// Int64ArrayToIntArray converts pq.Int64Array to []int.
func Int64ArrayToIntArray(int64Arr pq.Int64Array) []int {
	intArr := make([]int, len(int64Arr))
	for i, v := range int64Arr {
		intArr[i] = int(v)
	}
	return intArr
}

// StringArrayToIntArray converts pq.StringArray to []int by parsing strings.
func StringArrayToIntArray(strArr pq.StringArray) []int {
	intArr := make([]int, 0, len(strArr))
	for _, s := range strArr {
		var num int
		if n, err := fmt.Sscanf(s, "%d", &num); err == nil && n == 1 {
			intArr = append(intArr, num)
		}
	}
	return intArr
}

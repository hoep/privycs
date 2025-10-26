package main

import (
	"fmt"

	"github.com/lib/pq"
)

// contains checks if a string slice contains a specific item
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// int64ArrayToIntArray converts pq.Int64Array to []int
func int64ArrayToIntArray(int64Arr pq.Int64Array) []int {
	intArr := make([]int, len(int64Arr))
	for i, v := range int64Arr {
		intArr[i] = int(v)
	}
	return intArr
}

// stringArrayToIntArray converts pq.StringArray to []int by parsing strings
func stringArrayToIntArray(strArr pq.StringArray) []int {
	intArr := make([]int, 0, len(strArr))
	for _, s := range strArr {
		var num int
		if n, err := fmt.Sscanf(s, "%d", &num); err == nil && n == 1 {
			intArr = append(intArr, num)
		}
	}
	return intArr
}

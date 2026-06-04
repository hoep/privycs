package services

import (
	"fmt"
	"strconv"
	"strings"
)

// Database data conversion utilities, extracted verbatim from cmd/gateway's
// database_data_converters.go. PostgreSQL's database/sql driver hands back
// numeric columns as int64 / float64 depending on column type; these
// converters protect consuming code from having to remember which is which.
// Pure functions (no DB) so they live in the tested service layer.

// GetDBInt64Value safely extracts int64 values from map data with type conversion
func GetDBInt64Value(data map[string]interface{}, key string, fallback int64) int64 {
	if value, exists := data[key]; exists && value != nil {
		switch v := value.(type) {
		case int64:
			return v
		case int:
			return int64(v)
		case float64:
			return int64(v)
		}
	}
	return fallback
}

// GetDBFloat64Value safely extracts float64 values from map data with type conversion
func GetDBFloat64Value(data map[string]interface{}, key string, fallback float64) float64 {
	if value, exists := data[key]; exists && value != nil {
		switch v := value.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		case int64:
			return float64(v)
		}
	}
	return fallback
}

// GetDBIntValue safely extracts int values from map data with type conversion
func GetDBIntValue(data map[string]interface{}, key string, fallback int) int {
	if value, exists := data[key]; exists && value != nil {
		switch v := value.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		}
	}
	return fallback
}

// GetDBStringValue safely extracts string values from map data
func GetDBStringValue(data map[string]interface{}, key string, fallback string) string {
	if value, exists := data[key]; exists && value != nil {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return fallback
}

// NilIfEmpty returns nil if string is empty, otherwise returns the string
func NilIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// GetInterfaceStatusFromBool converts is_up boolean to interface status string
func GetInterfaceStatusFromBool(data map[string]interface{}, key string, fallback string) string {
	if value, exists := data[key]; exists && value != nil {
		if isUp, ok := value.(bool); ok {
			if isUp {
				return "up"
			}
			return "down"
		}
	}
	return fallback
}

// ParseHandshakeSecondsAgo converts WireGuard handshake strings to seconds
func ParseHandshakeSecondsAgo(handshakeStr string) int {
	if handshakeStr == "" || handshakeStr == "never" {
		return 999999 // Very high value for never
	}

	// Parse WireGuard handshake format: "X seconds ago", "X minutes ago", etc.
	parts := strings.Fields(handshakeStr)
	if len(parts) < 3 {
		return 0
	}

	value, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0
	}

	unit := parts[1]
	switch {
	case strings.Contains(unit, "second"):
		return value
	case strings.Contains(unit, "minute"):
		return value * 60
	case strings.Contains(unit, "hour"):
		return value * 3600
	case strings.Contains(unit, "day"):
		return value * 86400
	default:
		return 0
	}
}

// FormatBytes converts byte count to human-readable format
func FormatBytes(bytes int64) string {
	if bytes == 0 {
		return "0 B"
	}

	units := []string{"B", "KB", "MB", "GB", "TB"}
	unitIndex := 0
	size := float64(bytes)

	for size >= 1024 && unitIndex < len(units)-1 {
		size /= 1024
		unitIndex++
	}

	if unitIndex == 0 {
		return fmt.Sprintf("%.0f %s", size, units[unitIndex])
	}
	return fmt.Sprintf("%.1f %s", size, units[unitIndex])
}

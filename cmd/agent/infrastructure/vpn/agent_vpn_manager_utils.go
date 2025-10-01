package vpn

// containsString checks if a string slice contains a specific string
func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// mapToStruct converts a map to a struct using reflection
func mapToStruct(data interface{}, result interface{}) error {
	// This would use reflection or a library like mapstructure
	// For now, we'll return nil (implementation detail)
	return nil
}

// getEnvVar gets environment variable with fallback
func getEnvVar(key, fallback string) string {
	// This would use os.Getenv(key)
	// For now, return fallback (empty string)
	return fallback
}

package certmanager

// contains checks if a slice contains an item (generic function)
func contains[T comparable](slice []T, item T) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

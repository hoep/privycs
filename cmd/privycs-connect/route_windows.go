//go:build windows

package main

// LocalRoute represents a local network route that should bypass the VPN
type LocalRoute struct {
	Network   string
	Gateway   string
	Device    string
	IsDefault bool
}

// DetectLocalRoutes is a stub on Windows - route preservation is handled differently
func DetectLocalRoutes() ([]LocalRoute, error) {
	return nil, nil
}

// isPrivateNetwork checks if a CIDR is in RFC1918 ranges
func isPrivateNetwork(cidr string) bool {
	return false
}

// GetDefaultGateway returns the default gateway IP and device
func GetDefaultGateway(routes []LocalRoute) (gateway, device string) {
	return "", ""
}

// GetPrivateRoutes returns only the non-default private network routes
func GetPrivateRoutes(routes []LocalRoute) []LocalRoute {
	return nil
}

package main

// isValidRole validates if a role is valid
// Roles: admin (full access), user (self-service portal), api (API-only access)
func (s *UserManagementService) isValidRole(role string) bool {
	validRoles := map[string]bool{"admin": true, "user": true, "api": true}
	return validRoles[role]
}

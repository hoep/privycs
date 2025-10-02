package main

// isValidRole validates if a role is valid
func (s *UserManagementService) isValidRole(role string) bool {
	validRoles := map[string]bool{"admin": true, "manager": true, "user": true, "viewer": true}
	return validRoles[role]
}

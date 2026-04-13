package main

import (
	"context"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
)

// MigrateBrandCompliantProviders updates existing providers with brand-compliant icons and colors
func (s *OAuthProviderService) MigrateBrandCompliantProviders() error {
	// Brand-compliant provider data
	brandProviders := map[string]map[string]string{
		"google": {
			"icon_url":     "data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMTgiIGhlaWdodD0iMTgiIHZpZXdCb3g9IjAgMCAxOCAxOCIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj48ZyBmaWxsPSJub25lIiBmaWxsLXJ1bGU9ImV2ZW5vZGQiPjxwYXRoIGQ9Ik0xNy42NCA5LjIwNWMwLS42MzktLjA1Ny0xLjI1Mi0uMTY0LTEuODQxSDl2My40ODFoNC44NDRjLS4yMDkgMS4xMjUtLjg0MyAyLjA3OC0xLjc5NiAyLjcxN3YyLjI1OWgzLjkzMmMxLjcwNC0xLjU2OCAyLjY4NC00LjA4MSAyLjY4NC02LjY5NnoiIGZpbGw9IiM0Mjg1RjQiLz48cGF0aCBkPSJNOSAxOGMzLjI0IDAgNS45NTUtMS4wNzUgNy45NC0yLjkwNWwtMy45MzItMi4yNTljLTEuMDkzLjczMy0yLjQ4OCAxLjE2Ni00LjAwOCAxLjE2Ni0zLjA3OCAwLTUuNjgtMi4wNzgtNi42MDgtNS4xMjdIMy44NzN2Mi4zMzJDNS44NTQgMTYuMTQzIDcuMjc5IDE4IDkgMTh6IiBmaWxsPSIjMzRBODUzIi8+PHBhdGggZD0iTTIuMzkyIDEwLjQ3NEEzNi40MzYgMTAuNTgzIDEwLjczOCAzLjY1MyAxMC4zODIgMTAuNDc0SDMuODczdjIuMzMyQzMuODczIDEyLjc5IDMuODczIDEyLjc5MSAzLjg3NCAxMi43MTNMMTI5MjAgMTAuNDc0eiIgZmlsbD0iI0ZCQkMwNSIvPjxwYXRoIGQ9Ik05IDcuMjVjLjM3IDAgLjcxNS4xMjYgMS4wODguMzc1bC0uMDEzLjAxM0M5Ljk3NSA3LjU3NSAxMCA3Ljc1IDEwIDhsMS40NDQtMS40NDRDMTAuNjQyIDUuNzU2IDkuODY1IDUuMjUgOSA1LjI1Yy0xLjQzNSAwLTIuNzE2LjczMi0zLjQ1OCAyLjAzNGwzLjA1OCAwYzEuMDkzLS40MzQgMi4zMDktLjMzNCAzLjQzNCAyLjAzNHoiIGZpbGw9IiNFQTQzMzUiLz48L2c+PC9zdmc+",
			"button_color": "#FFFFFF",
		},
		"github": {
			"icon_url":     "data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjQiIGhlaWdodD0iMjQiIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0ibm9uZSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj48cGF0aCBkPSJNMTIgMEMxOC43NTUgMCAyNCA1LjM3NSAyNCAxMmMwIDUuMzAzLTMuNDQxIDkuODI0LTguMjA3IDExLjM4NS0uNi0uMTEtLjgyMy0uMjYxLS44MjMtLjU3NyAwLS4zOTYuMDE0LTEuNDQzLjAxNC0yLjgyNCAwLTEuNTE5LS41MjItMi41LS45ODYtMyAzLjQxMy0uMzc4IDcuMDA2LTEuNjc0IDcuMDA2LTcuNTY3IDAtMS42NzQtLjU5NS0zLjA0Mi0xLjU3NC00LjEwOC4xNTgtLjM4NC43MDEtMS45NDUtLjE1LTQuMDUzIDAtLjAxNy0xLjI4NS0uNDE3LTQuMjEgMS41Ny0xLjIyMy0uMzQxLTIuNTM2LS41MTItMy44MzgtLjUxOEMxNi43OCA3LjI3IDE2LjA3IDcuNzk2IDE0LjkyIDguMThDMTEuNjk0IDYuMTk2IDEwLjQxIDguMiAxMS4yNyA5LjE0OSAxNi4yNyA5LjY3OSAxNS44NCA5Ljk1OCAxNC42NyAxMS4wMTFjMCA0Ljg2NSAzLjU5MiA2LjAwNyA3LjAwNiA2LjM4NS0uNDQzLjM4NC0uODQzIDEuMDU3LS45ODYgMi4wNDctLjg4NC0uNCAxLjkyLS4xNyAyLjE5Ny0zLjU0IDAtLjEwNy0xLjQzMy0yLjI4LTMuMzQyLTIuMjYtLjQyNS0uMDE1LTEuNzIuMTgyLTEuODYgMS4yMjMtLjEyOS45NjctLjE4NSAzLjYwNC0uMTg1IDQuOTQgMCAuMjk4LS4yMjIuNDI5LS44MjMuNTc3QzMuNDQgMjEuODI0IDAgMTcuMzA0IDAgMTJDMCA1LjM3NSA1LjM3MyAwIDEyIDB6IiBmaWxsPSIjMjQyOTJlIi8+PC9zdmc+",
			"button_color": "#24292e",
		},
		"microsoft": {
			"icon_url":     "data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjEiIGhlaWdodD0iMjEiIHZpZXdCb3g9IjAgMCAyMSAyMSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj48ZyBmaWxsPSJub25lIiBmaWxsLXJ1bGU9ImV2ZW5vZGQiPjxwYXRoIGZpbGw9IiNGMjUwMjIiIGQ9Ik0xIDFoOXY5SDF6Ii8+PHBhdGggZmlsbD0iIzdGQkEwMCIgZD0iTTExIDFoOXY5aC05eiIvPjxwYXRoIGZpbGw9IiMwMEE0RUYiIGQ9Ik0xIDExaDl2OWgtOXoiLz48cGF0aCBmaWxsPSIjRkZCOTAwIiBkPSJNMTEgMTFoOXY5aC05eiIvPjwvZz48L3N2Zz4=",
			"button_color": "#FFFFFF",
		},
	}

	// Get all providers
	db := s.connectionPool.GetDB()
	query := `SELECT id, provider_type, icon_url, button_color FROM oauth_providers WHERE provider_type IN ('google', 'github', 'microsoft')`
	rows, err := db.QueryContext(context.Background(), query)
	if err != nil {
		return fmt.Errorf("failed to query providers: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var updates []struct {
		id           string
		providerType string
		currentIcon  string
		currentColor string
	}

	for rows.Next() {
		var id, providerType, iconURL, buttonColor string
		if err := rows.Scan(&id, &providerType, &iconURL, &buttonColor); err != nil {
			logger.Info("Failed to scan provider row: %v", err)
			continue
		}
		updates = append(updates, struct {
			id           string
			providerType string
			currentIcon  string
			currentColor string
		}{id, providerType, iconURL, buttonColor})
	}

	// Update providers with brand-compliant data
	updateCount := 0
	for _, provider := range updates {
		brandData, exists := brandProviders[provider.providerType]
		if !exists {
			continue
		}

		// Only update if current data doesn't match brand-compliant data
		needsUpdate := false
		if provider.currentIcon != brandData["icon_url"] || provider.currentColor != brandData["button_color"] {
			needsUpdate = true
		}

		if needsUpdate {
			updateQuery := `UPDATE oauth_providers SET icon_url = $1, button_color = $2 WHERE id = $3`
			_, err := db.ExecContext(context.Background(), updateQuery, brandData["icon_url"], brandData["button_color"], provider.id)
			if err != nil {
				logger.Info("Failed to update provider %s (%s): %v", provider.id, provider.providerType, err)
				continue
			}
			updateCount++
			logger.Info("Updated %s provider %s with brand-compliant icons and colors", provider.providerType, provider.id)
		}
	}

	if updateCount > 0 {
		logger.Info("Successfully migrated %d OAuth providers to brand-compliant styling", updateCount)
	} else {
		logger.Info("No OAuth providers needed brand-compliance migration")
	}

	return nil
}

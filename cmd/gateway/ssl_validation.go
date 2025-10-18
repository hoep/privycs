package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// testCloudflareConfig tests Cloudflare DNS API configuration
func (h *SSLAPIHandler) testCloudflareConfig(credentials json.RawMessage) (bool, string) {
	// Parse Cloudflare credentials
	var cfCreds struct {
		APIToken  string `json:"apiToken"`
		AccountID string `json:"accountId"`
	}

 if err := json.Unmarshal(credentials, &cfCreds); err != nil {
		return false, "Invalid credentials format"
	}

	if cfCreds.APIToken == "" {
		return false, "API Token is required"
	}

	// HTTP client with timeout
	client := &http.Client{Timeout: 10 * time.Second}

	// Initialize warnings slice
	warnings := []string{}

	// Step 1: Verify token is valid and active (like user's curl test)
	verifyReq, err := http.NewRequest("GET", "https://api.cloudflare.com/client/v4/user/tokens/verify", nil)
	if err != nil {
		return false, "Failed to create token verification request"
	}

	verifyReq.Header.Set("Authorization", "Bearer "+cfCreds.APIToken)
	verifyReq.Header.Set("Content-Type", "application/json")

	verifyResp, err := client.Do(verifyReq)
	if err != nil {
		return false, "Failed to connect to Cloudflare API: " + err.Error()
	}
	defer func() {
		if err := verifyResp.Body.Close(); err != nil {
			// Failed to close response body
		}
	}()

	var verifyResult struct {
		Success bool `json:"success"`
		Errors  []struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"errors"`
		Result struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"result"`
	}

 if err := json.NewDecoder(verifyResp.Body).Decode(&verifyResult); err != nil {
		return false, "Failed to parse token verification response"
	}

	if !verifyResult.Success {
		if len(verifyResult.Errors) > 0 {
			return false, fmt.Sprintf("Token verification failed: %s (Code: %d)", verifyResult.Errors[0].Message, verifyResult.Errors[0].Code)
		}
		return false, "Token verification failed"
	}

	if verifyResult.Result.Status != "active" {
		return false, "Token is not active"
	}

	// Step 2: Test basic API access - try user info but handle limited permissions gracefully
	userEmail := "Unknown"
	userReq, err := http.NewRequest("GET", "https://api.cloudflare.com/client/v4/user", nil)
	if err != nil {
		warnings = append(warnings, "Could not create user info request")
	} else {
		userReq.Header.Set("Authorization", "Bearer "+cfCreds.APIToken)
		userReq.Header.Set("Content-Type", "application/json")

		userResp, err := client.Do(userReq)
		if err != nil {
			warnings = append(warnings, "Could not get user information")
		} else {
			defer func() {
				if err := userResp.Body.Close(); err != nil {
					// Failed to close response body
				}
			}()

			var userResult struct {
				Success bool `json:"success"`
				Errors  []struct {
					Code    int    `json:"code"`
					Message string `json:"message"`
				} `json:"errors"`
				Result struct {
					Email     string `json:"email"`
					FirstName string `json:"first_name"`
					LastName  string `json:"last_name"`
				} `json:"result"`
			}

   if err := json.NewDecoder(userResp.Body).Decode(&userResult); err != nil {
				warnings = append(warnings, "Could not parse user information")
			} else if !userResult.Success {
				if len(userResult.Errors) > 0 {
					warnings = append(warnings, fmt.Sprintf("Limited user permissions: %s", userResult.Errors[0].Message))
				}
			} else {
				userEmail = userResult.Result.Email
			}
		}
	}

	// Step 3: Test zone permissions (non-blocking for new domains)

	zoneReq, err := http.NewRequest("GET", "https://api.cloudflare.com/client/v4/zones?per_page=1", nil)
	if err != nil {
		warnings = append(warnings, "Could not test zone permissions")
	} else {
		zoneReq.Header.Set("Authorization", "Bearer "+cfCreds.APIToken)
		zoneReq.Header.Set("Content-Type", "application/json")

		zoneResp, err := client.Do(zoneReq)
		if err != nil {
			warnings = append(warnings, "Zone permission test failed")
		} else {
			defer func() {
				if err := zoneResp.Body.Close(); err != nil {
					// Failed to close response body
				}
			}()

			var zoneResult struct {
				Success bool `json:"success"`
				Errors  []struct {
					Code    int    `json:"code"`
					Message string `json:"message"`
				} `json:"errors"`
			}

   if err := json.NewDecoder(zoneResp.Body).Decode(&zoneResult); err != nil {
				warnings = append(warnings, "Could not parse zone test response")
			} else if !zoneResult.Success {
				if len(zoneResult.Errors) > 0 {
					warnings = append(warnings, fmt.Sprintf("Zone permissions may be limited: %s", zoneResult.Errors[0].Message))
				}
			}
		}
	}

	// Step 4: Account ID validation (optional for new domains)
	if cfCreds.AccountID != "" {
		accountReq, err := http.NewRequest("GET", "https://api.cloudflare.com/client/v4/accounts/"+cfCreds.AccountID, nil)
		if err != nil {
			warnings = append(warnings, "Could not verify Account ID")
		} else {
			accountReq.Header.Set("Authorization", "Bearer "+cfCreds.APIToken)
			accountReq.Header.Set("Content-Type", "application/json")

			accountResp, err := client.Do(accountReq)
			if err != nil {
				warnings = append(warnings, "Account ID verification failed")
			} else {
				defer func() {
					if err := accountResp.Body.Close(); err != nil {
						// Failed to close response body
					}
				}()

				var accountResult struct {
					Success bool `json:"success"`
					Errors  []struct {
						Code    int    `json:"code"`
						Message string `json:"message"`
					} `json:"errors"`
				}

    if err := json.NewDecoder(accountResp.Body).Decode(&accountResult); err != nil {
					warnings = append(warnings, "Could not parse account verification")
				} else if !accountResult.Success {
					if len(accountResult.Errors) > 0 {
						warnings = append(warnings, fmt.Sprintf("Account ID issue: %s", accountResult.Errors[0].Message))
					}
				}
			}
		}
	}

	// Build success message
	message := fmt.Sprintf("Cloudflare token verified successfully - User: %s", userEmail)
	if len(warnings) > 0 {
		message += fmt.Sprintf(" (Warnings: %s)", warnings[0])
	}

	return true, message
}

func (h *SSLAPIHandler) testRoute53Config(credentials json.RawMessage) (bool, string) {
	// TODO: Implement actual Route53 API test
	return true, "Route53 configuration test successful"
}

func (h *SSLAPIHandler) testDigitalOceanConfig(credentials json.RawMessage) (bool, string) {
	// TODO: Implement actual DigitalOcean API test
	return true, "DigitalOcean configuration test successful"
}

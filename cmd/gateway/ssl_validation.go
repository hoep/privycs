package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// cloudflareAPIBase is a variable so that a test can answer instead.
var cloudflareAPIBase = cloudflareAPI

// testCloudflareConfig tests Cloudflare DNS API configuration
func (h *SSLAPIHandler) testCloudflareConfig(ctx context.Context, domain string, credentials json.RawMessage) (bool, string) {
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
	verifyReq, err := http.NewRequest("GET", cloudflareAPIBase+"/user/tokens/verify", nil)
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
		_ = verifyResp.Body.Close()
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
	userReq, err := http.NewRequest("GET", cloudflareAPIBase+"/user", nil)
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
				_ = userResp.Body.Close()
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

	// Step 3: the token must see the zone of the domain.
	zone, err := findCloudflareZone(ctx, client, cfCreds.APIToken, domain)
	if err != nil {
		return false, "The token cannot list zones (permission Zone:Read): " + err.Error()
	}
	if zone == "" {
		return false, fmt.Sprintf("The token has no access to a Cloudflare zone for %s", domain)
	}

	// Step 4: Account ID validation (optional for new domains)
	if cfCreds.AccountID != "" {
		accountReq, err := http.NewRequest("GET", cloudflareAPIBase+"/accounts/"+cfCreds.AccountID, nil)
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
					_ = accountResp.Body.Close()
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
	message := fmt.Sprintf("Cloudflare token verified successfully - Zone: %s, user: %s", zone, userEmail)
	if len(warnings) > 0 {
		message += fmt.Sprintf(" (Warnings: %s)", warnings[0])
	}

	return true, message
}

// findCloudflareZone looks for the zone that holds the domain, the way
// certbot does: the domain itself, then its parents. Without one the
// certificate cannot be issued, however valid the token is.
func findCloudflareZone(ctx context.Context, client *http.Client, token, domain string) (string, error) {
	labels := strings.Split(strings.ToLower(strings.TrimPrefix(strings.TrimSpace(domain), "*.")), ".")
	for i := 0; i < len(labels)-1; i++ {
		name := strings.Join(labels[i:], ".")
		req, err := http.NewRequestWithContext(ctx, http.MethodGet,
			cloudflareAPIBase+"/zones?name="+url.QueryEscape(name), nil)
		if err != nil {
			return "", err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		var result struct {
			Success bool `json:"success"`
			Errors  []struct {
				Message string `json:"message"`
			} `json:"errors"`
			Result []struct {
				Name string `json:"name"`
			} `json:"result"`
		}
		err = json.NewDecoder(resp.Body).Decode(&result)
		_ = resp.Body.Close()
		if err != nil {
			return "", fmt.Errorf("unreadable answer: %w", err)
		}
		if !result.Success {
			if len(result.Errors) > 0 {
				return "", errors.New(result.Errors[0].Message)
			}
			return "", errors.New("the request was refused")
		}
		if len(result.Result) > 0 {
			return result.Result[0].Name, nil
		}
	}
	return "", nil
}

// unsupportedDNSProviderMessage explains why a provider other than Cloudflare
// cannot be used: certificates are issued through certbot's Cloudflare plugin.
func unsupportedDNSProviderMessage(provider string) string {
	if provider == "" {
		return "Select a DNS provider"
	}
	return "Certificates can only be issued through Cloudflare so far; this DNS provider is not supported yet"
}

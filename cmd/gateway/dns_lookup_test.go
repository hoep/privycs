package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// HandleDNSLookup Tests
// ============================================================================

func TestHandleDNSLookup_Success(t *testing.T) {
	gateway := &Gateway{}

	tests := []struct {
		name             string
		fqdn             string
		expectSuccess    bool
		expectIPv4       bool
		expectIPv6       bool
		skipNetworkTests bool
	}{
		{
			name:             "valid domain with IPv4",
			fqdn:             "google.com",
			expectSuccess:    true,
			expectIPv4:       true,
			skipNetworkTests: false,
		},
		{
			name:             "valid subdomain",
			fqdn:             "www.github.com",
			expectSuccess:    true,
			expectIPv4:       true,
			skipNetworkTests: false,
		},
		{
			name:             "localhost",
			fqdn:             "localhost.localdomain",
			expectSuccess:    false,
			skipNetworkTests: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipNetworkTests {
				t.Skip("Skipping network-dependent test")
			}

			req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/dns/lookup?fqdn=%s", tt.fqdn), nil)
			w := httptest.NewRecorder()

			gateway.HandleDNSLookup(w, req)

			resp := w.Result()
			defer func() {
				if err := resp.Body.Close(); err != nil {
					// Failed to close response body
				}
			}()

			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var response DNSLookupResponse
			err := json.NewDecoder(resp.Body).Decode(&response)
			require.NoError(t, err)

			assert.Equal(t, tt.fqdn, response.FQDN)

			if tt.expectSuccess {
				assert.True(t, response.Success)
				if tt.expectIPv4 {
					assert.NotEmpty(t, response.IPv4, "Expected IPv4 addresses")
				}
			}
		})
	}
}

func TestHandleDNSLookup_MethodNotAllowed(t *testing.T) {
	gateway := &Gateway{}

	methods := []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/api/dns/lookup?fqdn=example.com", nil)
			w := httptest.NewRecorder()

			gateway.HandleDNSLookup(w, req)

			resp := w.Result()
			defer func() {
				if err := resp.Body.Close(); err != nil {
					// Failed to close response body
				}
			}()

			assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
		})
	}
}

func TestHandleDNSLookup_MissingFQDN(t *testing.T) {
	gateway := &Gateway{}

	req := httptest.NewRequest(http.MethodGet, "/api/dns/lookup", nil)
	w := httptest.NewRecorder()

	gateway.HandleDNSLookup(w, req)

	resp := w.Result()
	defer func() {
		if err := resp.Body.Close(); err != nil {
			// Failed to close response body
		}
	}()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var response DNSLookupResponse
	err := json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	assert.False(t, response.Success)
	assert.Contains(t, response.Error, "FQDN parameter is required")
}

func TestHandleDNSLookup_InvalidFQDN(t *testing.T) {
	gateway := &Gateway{}

	tests := []struct {
		name string
		fqdn string
	}{
		{
			name: "no dots",
			fqdn: "invalidfqdn",
		},
		{
			name: "too long",
			fqdn: "this-is-a-very-long-domain-name-that-exceeds-the-maximum-allowed-length-of-253-characters-for-a-fully-qualified-domain-name-according-to-rfc-standards-and-should-therefore-be-rejected-by-the-validation-function-to-prevent-potential-issues-with-dns-resolution.com",
		},
		{
			name: "label too long",
			fqdn: "this-label-is-way-too-long-and-exceeds-63-characters-limit-set-by-rfc.example.com",
		},
		{
			name: "starts with hyphen",
			fqdn: "-invalid.example.com",
		},
		{
			name: "ends with hyphen",
			fqdn: "invalid-.example.com",
		},
		{
			name: "special characters",
			fqdn: "invalid@domain.com",
		},
		{
			name: "underscore at start",
			fqdn: "_invalid.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/dns/lookup?fqdn=%s", tt.fqdn), nil)
			w := httptest.NewRecorder()

			gateway.HandleDNSLookup(w, req)

			resp := w.Result()
			defer func() {
				if err := resp.Body.Close(); err != nil {
					// Failed to close response body
				}
			}()

			assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

			var response DNSLookupResponse
			err := json.NewDecoder(resp.Body).Decode(&response)
			require.NoError(t, err)

			assert.False(t, response.Success)
			assert.Contains(t, response.Error, "Invalid FQDN format")
		})
	}
}

func TestHandleDNSLookup_NonExistentDomain(t *testing.T) {
	gateway := &Gateway{}

	req := httptest.NewRequest(http.MethodGet, "/api/dns/lookup?fqdn=this-domain-definitely-does-not-exist-12345.com", nil)
	w := httptest.NewRecorder()

	gateway.HandleDNSLookup(w, req)

	resp := w.Result()
	defer func() {
		if err := resp.Body.Close(); err != nil {
			// Failed to close response body
		}
	}()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response DNSLookupResponse
	err := json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	assert.False(t, response.Success)
	assert.Contains(t, response.Error, "DNS lookup failed")
	assert.Equal(t, "this-domain-definitely-does-not-exist-12345.com", response.FQDN)
}

// ============================================================================
// isValidFQDN Tests
// ============================================================================

func TestIsValidFQDN_ValidDomains(t *testing.T) {
	tests := []struct {
		name string
		fqdn string
	}{
		{
			name: "simple domain",
			fqdn: "example.com",
		},
		{
			name: "subdomain",
			fqdn: "www.example.com",
		},
		{
			name: "multiple subdomains",
			fqdn: "api.v1.example.com",
		},
		{
			name: "hyphenated domain",
			fqdn: "my-domain.example.com",
		},
		{
			name: "numeric domain",
			fqdn: "123.example.com",
		},
		{
			name: "mixed alphanumeric",
			fqdn: "api2.v1.example.com",
		},
		{
			name: "long valid domain",
			fqdn: "subdomain.example.co.uk",
		},
		{
			name: "maximum length label",
			fqdn: "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijk.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidFQDN(tt.fqdn)
			assert.True(t, result, "Expected %s to be valid", tt.fqdn)
		})
	}
}

func TestIsValidFQDN_InvalidDomains(t *testing.T) {
	tests := []struct {
		name string
		fqdn string
	}{
		{
			name: "empty string",
			fqdn: "",
		},
		{
			name: "no dots",
			fqdn: "nodots",
		},
		{
			name: "too long overall",
			fqdn: "this-is-a-very-long-subdomain-name-that-exceeds.the-maximum-allowed-length-of-253-characters.for-a-fully-qualified-domain-name-according-to-rfc.standards-and-should-therefore-be-rejected-by-the.validation-function-to-prevent-potential-issues-with-dns-resolution.example.com",
		},
		{
			name: "label too long",
			fqdn: "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijkl.com",
		},
		{
			name: "starts with hyphen",
			fqdn: "-invalid.example.com",
		},
		{
			name: "ends with hyphen",
			fqdn: "invalid-.example.com",
		},
		{
			name: "special characters",
			fqdn: "invalid@domain.com",
		},
		{
			name: "spaces",
			fqdn: "invalid domain.com",
		},
		{
			name: "double dots",
			fqdn: "invalid..example.com",
		},
		{
			name: "ends with dot only",
			fqdn: "example.",
		},
		{
			name: "starts with dot",
			fqdn: ".example.com",
		},
		{
			name: "underscore at start",
			fqdn: "_service.example.com",
		},
		{
			name: "asterisk wildcard",
			fqdn: "*.example.com",
		},
		{
			name: "slash",
			fqdn: "example.com/path",
		},
		{
			name: "colon",
			fqdn: "example.com:8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidFQDN(tt.fqdn)
			assert.False(t, result, "Expected %s to be invalid", tt.fqdn)
		})
	}
}

func TestIsValidFQDN_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		fqdn     string
		expected bool
	}{
		{
			name:     "single character labels",
			fqdn:     "a.b.c",
			expected: true,
		},
		{
			name:     "63 character label",
			fqdn:     "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghij.com",
			expected: true,
		},
		{
			name:     "64 character label",
			fqdn:     "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijkl.com",
			expected: false,
		},
		{
			name:     "all numeric",
			fqdn:     "123.456.789",
			expected: true,
		},
		{
			name:     "hyphen in middle",
			fqdn:     "my-valid-domain.com",
			expected: true,
		},
		{
			name:     "multiple hyphens",
			fqdn:     "my-super-long-domain-name.example.com",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidFQDN(tt.fqdn)
			assert.Equal(t, tt.expected, result, "Expected %s validation to be %v", tt.fqdn, tt.expected)
		})
	}
}

// ============================================================================
// isAlphanumeric Tests
// ============================================================================

func TestIsAlphanumeric_ValidCharacters(t *testing.T) {
	tests := []struct {
		name string
		char rune
	}{
		{name: "lowercase a", char: 'a'},
		{name: "lowercase z", char: 'z'},
		{name: "uppercase A", char: 'A'},
		{name: "uppercase Z", char: 'Z'},
		{name: "digit 0", char: '0'},
		{name: "digit 9", char: '9'},
		{name: "digit 5", char: '5'},
		{name: "lowercase m", char: 'm'},
		{name: "uppercase M", char: 'M'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isAlphanumeric(tt.char)
			assert.True(t, result, "Expected %c to be alphanumeric", tt.char)
		})
	}
}

func TestIsAlphanumeric_InvalidCharacters(t *testing.T) {
	tests := []struct {
		name string
		char rune
	}{
		{name: "hyphen", char: '-'},
		{name: "underscore", char: '_'},
		{name: "dot", char: '.'},
		{name: "space", char: ' '},
		{name: "at sign", char: '@'},
		{name: "hash", char: '#'},
		{name: "asterisk", char: '*'},
		{name: "slash", char: '/'},
		{name: "backslash", char: '\\'},
		{name: "pipe", char: '|'},
		{name: "ampersand", char: '&'},
		{name: "dollar", char: '$'},
		{name: "percent", char: '%'},
		{name: "caret", char: '^'},
		{name: "tilde", char: '~'},
		{name: "backtick", char: '`'},
		{name: "question", char: '?'},
		{name: "exclamation", char: '!'},
		{name: "colon", char: ':'},
		{name: "semicolon", char: ';'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isAlphanumeric(tt.char)
			assert.False(t, result, "Expected %c to not be alphanumeric", tt.char)
		})
	}
}

func TestIsAlphanumeric_BoundaryCharacters(t *testing.T) {
	tests := []struct {
		name     string
		char     rune
		expected bool
	}{
		{name: "before lowercase a", char: 'a' - 1, expected: false},
		{name: "after lowercase z", char: 'z' + 1, expected: false},
		{name: "before uppercase A", char: 'A' - 1, expected: false},
		{name: "after uppercase Z", char: 'Z' + 1, expected: false},
		{name: "before digit 0", char: '0' - 1, expected: false},
		{name: "after digit 9", char: '9' + 1, expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isAlphanumeric(tt.char)
			assert.Equal(t, tt.expected, result, "Character %c (%d) validation mismatch", tt.char, tt.char)
		})
	}
}

// ============================================================================
// DNSLookupResponse Tests
// ============================================================================

func TestDNSLookupResponse_JSONSerialization(t *testing.T) {
	tests := []struct {
		name     string
		response DNSLookupResponse
	}{
		{
			name: "success response with IPv4",
			response: DNSLookupResponse{
				Success: true,
				FQDN:    "example.com",
				IPv4:    []string{"93.184.216.34"},
			},
		},
		{
			name: "success response with IPv6",
			response: DNSLookupResponse{
				Success: true,
				FQDN:    "example.com",
				IPv6:    []string{"2606:2800:220:1:248:1893:25c8:1946"},
			},
		},
		{
			name: "success response with both",
			response: DNSLookupResponse{
				Success: true,
				FQDN:    "example.com",
				IPv4:    []string{"93.184.216.34"},
				IPv6:    []string{"2606:2800:220:1:248:1893:25c8:1946"},
			},
		},
		{
			name: "error response",
			response: DNSLookupResponse{
				Success: false,
				FQDN:    "invalid.example.com",
				Error:   "DNS lookup failed: no such host",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonData, err := json.Marshal(tt.response)
			require.NoError(t, err)

			var decoded DNSLookupResponse
			err = json.Unmarshal(jsonData, &decoded)
			require.NoError(t, err)

			assert.Equal(t, tt.response.Success, decoded.Success)
			assert.Equal(t, tt.response.FQDN, decoded.FQDN)
			assert.Equal(t, tt.response.Error, decoded.Error)

			// Compare slices handling both nil and empty cases
			if tt.response.IPv4 != nil {
				assert.Equal(t, tt.response.IPv4, decoded.IPv4)
			} else if len(decoded.IPv4) > 0 {
				t.Errorf("Expected nil IPv4, got %v", decoded.IPv4)
			}
			if tt.response.IPv6 != nil {
				assert.Equal(t, tt.response.IPv6, decoded.IPv6)
			} else if len(decoded.IPv6) > 0 {
				t.Errorf("Expected nil IPv6, got %v", decoded.IPv6)
			}
		})
	}
}

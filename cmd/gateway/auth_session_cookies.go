package main

import "net/http"

// setSessionCookies sets the httpOnly session cookies exactly as a login
// does. The MFA challenges call it once MFA has succeeded: until v0.9.6.37
// they returned the full token in the body only, and the browser kept the
// cookie a login set before MFA, holding the intermediate token.
func setSessionCookies(w http.ResponseWriter, r *http.Request, token, refreshToken string) {
	domain := getCookieDomainFromRequest(r)
	secure := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
	http.SetCookie(w, &http.Cookie{
		Name:     "auth-token",
		Value:    token,
		Domain:   domain,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})
	if refreshToken != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     "refresh-token",
			Value:    refreshToken,
			Domain:   domain,
			Path:     "/api/v1/auth/refresh",
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteStrictMode,
			MaxAge:   604800,
		})
	}
}

package main

import "testing"

func TestValidateOAuthProviderURLs(t *testing.T) {
	ok := []OAuthProvider{
		{AuthURL: "https://idp.example.test/auth", TokenURL: "https://idp.example.test/token", UserInfoURL: "https://idp.example.test/me"},
		{AuthURL: "http://localhost:9000/auth", TokenURL: "http://127.0.0.1:9000/token"},
		{},
	}
	for _, p := range ok {
		p := p
		if err := validateOAuthProviderURLs(&p); err != nil {
			t.Errorf("%+v: unexpected %v", p, err)
		}
	}
	bad := []OAuthProvider{
		{TokenURL: "http://idp.example.test/token"},
		{AuthURL: "ftp://idp.example.test/auth"},
		{UserInfoURL: "not a url"},
		{AuthURL: "https://"},
	}
	for _, p := range bad {
		p := p
		if err := validateOAuthProviderURLs(&p); err == nil {
			t.Errorf("%+v: accepted", p)
		}
	}
}

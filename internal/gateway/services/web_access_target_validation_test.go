package services

import (
	"context"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

func targetResource() *repository.WebAccessResource {
	return &repository.WebAccessResource{Name: "App", Subdomain: "app", DomainID: 1,
		TargetHost: "10.0.0.5", TargetPort: 8080, TargetProtocol: "http", HealthCheckPath: "/"}
}

func TestValidateResourceTarget(t *testing.T) {
	if err := validateResourceTarget(targetResource()); err != nil {
		t.Fatalf("valid resource refused: %v", err)
	}
	bad := map[string]func(r *repository.WebAccessResource){
		"upper-case subdomain": func(r *repository.WebAccessResource) { r.Subdomain = "App" },
		"dotted subdomain":     func(r *repository.WebAccessResource) { r.Subdomain = "a.b" },
		"leading hyphen":       func(r *repository.WebAccessResource) { r.Subdomain = "-a" },
		"protocol":             func(r *repository.WebAccessResource) { r.TargetProtocol = "ftp" },
		"port 0":               func(r *repository.WebAccessResource) { r.TargetPort = 0 },
		"port 70000":           func(r *repository.WebAccessResource) { r.TargetPort = 70000 },
		"host with path":       func(r *repository.WebAccessResource) { r.TargetHost = "10.0.0.5/x" },
		"host with userinfo":   func(r *repository.WebAccessResource) { r.TargetHost = "u@10.0.0.5" },
		"health path":          func(r *repository.WebAccessResource) { r.HealthCheckPath = "health" },
	}
	for name, mutate := range bad {
		r := targetResource()
		mutate(r)
		var ve *ValidationError
		if err := validateResourceTarget(r); !errors.As(err, &ve) {
			t.Errorf("%s: want a ValidationError, got %v", name, err)
		}
	}
}

// The update replaces every column: an empty required field must be refused,
// not stored as empty.
func TestUpdateResource_RequiresFields(t *testing.T) {
	s := NewWebAccessService(nil)
	r := targetResource()
	r.Name = ""
	var ve *ValidationError
	if _, err := s.UpdateResource(context.Background(), 1, r); !errors.As(err, &ve) {
		t.Fatalf("want a ValidationError, got %v", err)
	}
}

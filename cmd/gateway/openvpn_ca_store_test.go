package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

type fakeCAStore struct {
	cas     map[string]*OpenVPNCA
	lookErr error
	created *CreateOpenVPNCARequest
}

func (f *fakeCAStore) GetByName(_ context.Context, _, name string) (*OpenVPNCA, error) {
	if f.lookErr != nil {
		return nil, f.lookErr
	}
	if ca, ok := f.cas[name]; ok {
		return ca, nil
	}
	return nil, sql.ErrNoRows
}

func (f *fakeCAStore) Create(_ context.Context, req *CreateOpenVPNCARequest) (*OpenVPNCA, error) {
	f.created = req
	ca := &OpenVPNCA{}
	ca.ID = 99
	return ca, nil
}

func storedCA(id int, cert string) *OpenVPNCA {
	ca := &OpenVPNCA{}
	ca.ID = id
	ca.CACert = cert
	return ca
}

func TestStoreOpenVPNServerCA(t *testing.T) {
	const base = "Privycs OpenVPN CA - office"
	tests := []struct {
		name     string
		cas      map[string]*OpenVPNCA
		wantID   int
		wantName string // "" = nothing created
	}{
		{"first server", nil, 99, base},
		{"name used by an earlier server", map[string]*OpenVPNCA{base: storedCA(3, "old")}, 99, base + " (2)"},
		{"second reuse", map[string]*OpenVPNCA{base: storedCA(3, "old"), base + " (2)": storedCA(4, "older")}, 99, base + " (3)"},
		{"same CA again", map[string]*OpenVPNCA{base: storedCA(3, "new")}, 3, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeCAStore{cas: tt.cas}
			id, err := storeOpenVPNServerCA(context.Background(), repo, "site-1", "office", "new", "enc")
			if err != nil || id != tt.wantID {
				t.Fatalf("id=%d err=%v, want %d", id, err, tt.wantID)
			}
			if tt.wantName == "" {
				if repo.created != nil {
					t.Fatalf("created %q, want none", repo.created.Name)
				}
				return
			}
			if repo.created == nil || repo.created.Name != tt.wantName || repo.created.CACert != "new" ||
				repo.created.CAKeyEncrypted != "enc" || repo.created.CommonName != base {
				t.Fatalf("created %+v, want name %q", repo.created, tt.wantName)
			}
		})
	}
}

func TestStoreOpenVPNServerCA_LookupError(t *testing.T) {
	repo := &fakeCAStore{lookErr: errors.New("db down")}
	if _, err := storeOpenVPNServerCA(context.Background(), repo, "site-1", "office", "new", "enc"); err == nil {
		t.Fatal("want an error")
	}
	if repo.created != nil {
		t.Fatal("nothing may be created when the lookup fails")
	}
}

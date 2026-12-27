package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// openvpnCAStore is what storeOpenVPNServerCA needs from the CA repository.
type openvpnCAStore interface {
	GetByName(ctx context.Context, agentID, name string) (*OpenVPNCA, error)
	Create(ctx context.Context, req *CreateOpenVPNCARequest) (*OpenVPNCA, error)
}

// storeOpenVPNServerCA stores the CA a site made for a new server and returns
// its id. The site makes a new CA for every server, so a stored CA of the same
// name belongs to an earlier server and must not be used: its clients would be
// refused and its revocation list rejected. The new CA then gets a number.
func storeOpenVPNServerCA(ctx context.Context, repo openvpnCAStore, agentID, interfaceName, caCert, caKeyEncrypted string) (int, error) {
	commonName := fmt.Sprintf("Privycs OpenVPN CA - %s", interfaceName)
	name := commonName
	for n := 2; ; n++ {
		existing, err := repo.GetByName(ctx, agentID, name)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && existing == nil) {
			break
		}
		if err != nil {
			return 0, fmt.Errorf("look up CA %q: %w", name, err)
		}
		if existing.CACert == caCert {
			return existing.ID, nil
		}
		name = fmt.Sprintf("%s (%d)", commonName, n)
	}

	created, err := repo.Create(ctx, &CreateOpenVPNCARequest{
		Name:           name,
		AgentID:        agentID,
		CACert:         caCert,
		CAKeyEncrypted: caKeyEncrypted,
		OVPNCAConfig: OVPNCAConfig{
			KeySize:   4096,
			Digest:    "sha256",
			DaysValid: 3650, // 10 years
		},
		OVPNCASubject: OVPNCASubject{
			Country:      stringPtr("DE"),
			Organization: stringPtr("Privycs OpenVPN"),
			CommonName:   commonName,
		},
	})
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}

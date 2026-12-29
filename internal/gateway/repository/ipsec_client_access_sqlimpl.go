package repository

import (
	"context"
	"database/sql"
)

// GetClientSessionRow reads what a site needs to recognise one IPSec client's
// sessions: interface, identity, certificate name and last virtual addresses.
func (r *IPSecSQL) GetClientSessionRow(ctx context.Context, connID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT c.interface_id, i.interface_name, i.agent_id, COALESCE(i.interface_role, ''),
		       c.connection_name, COALESCE(c.remote_id, ''), COALESCE(c.is_connected, false),
		       split_part(COALESCE(c.virtual_ip, ''), '/', 1), split_part(COALESCE(c.virtual_ip_ipv6, ''), '/', 1),
		       COALESCE(cert.id, 0), COALESCE(cert.common_name, ''),
		       `+clientAccessEnded+`
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON i.id = c.interface_id
		LEFT JOIN ipsec_certificates cert ON cert.id = c.remote_cert_id
		WHERE c.id = $1`, connID)
}

// CountOtherConnectionsWithCertificate counts the clients other than connID
// that use certificate certID.
func (r *IPSecSQL) CountOtherConnectionsWithCertificate(ctx context.Context, certID, connID int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM ipsec_connections WHERE remote_cert_id = $1 AND id <> $2`, certID, connID).Scan(&n)
	return n, err
}

// ListConnectionIDsWithCertificateRows lists the clients using certificate
// certID.
func (r *IPSecSQL) ListConnectionIDsWithCertificateRows(ctx context.Context, certID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT id FROM ipsec_connections WHERE remote_cert_id = $1`, certID)
}

// ListSiteCertificatesForCRLRows lists, for every CA of a site (all sites when
// agentID is empty), its certificates and what decides whether the site has to
// refuse them: revoked, used by a client whose access is valid, used by one
// whose access has ended (expired, or its user is deactivated). A CA without certificates yields one row with an empty
// certificate.
func (r *IPSecSQL) ListSiteCertificatesForCRLRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT ca.agent_id, COALESCE(NULLIF(ca.ca_certificate, ''), ca.ca_cert, ''),
		       COALESCE(ca.ca_key_encrypted, ''), COALESCE(cert.certificate_pem, ''),
		       COALESCE(cert.revoked, false) OR cert.revoked_at IS NOT NULL,
		       COALESCE(cert.revoked_at, NOW()),
		       EXISTS (SELECT 1 FROM ipsec_connections c WHERE c.remote_cert_id IN (cert.id, cert.renewed_to_id)
		                 AND NOT `+clientAccessEnded+`),
		       EXISTS (SELECT 1 FROM ipsec_connections c WHERE c.remote_cert_id IN (cert.id, cert.renewed_to_id)
		                 AND `+clientAccessEnded+`)
		FROM ipsec_certificate_authorities ca
		LEFT JOIN ipsec_certificates cert ON cert.ca_id = ca.id
		WHERE ($1 = '' OR ca.agent_id = $1)
		ORDER BY ca.agent_id, ca.id, cert.id`, agentID)
}

// IdentityOnlyRevoked reports whether the site knows commonName only from
// revoked client certificates.
func (r *IPSecSQL) IdentityOnlyRevoked(ctx context.Context, agentID, commonName string) (bool, error) {
	var revoked sql.NullBool
	err := r.db.QueryRowContext(ctx, `
		SELECT bool_and(cert.revoked)
		FROM ipsec_certificates cert
		JOIN ipsec_certificate_authorities ca ON ca.id = cert.ca_id
		WHERE ca.agent_id = $1 AND cert.certificate_type = 'client'
		  AND LOWER(cert.common_name) = LOWER($2)`, agentID, commonName).Scan(&revoked)
	return revoked.Valid && revoked.Bool, err
}

// CopyConnectionExpiry gives a cloned client the end of access of its source.
func (r *IPSecSQL) CopyConnectionExpiry(ctx context.Context, newConnID, srcConnID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections SET expires_at = (SELECT expires_at FROM ipsec_connections WHERE id = $2)
		WHERE id = $1`, newConnID, srcConnID)
	return err
}

// IsConnectionOwnedBy reports whether connection connID belongs to userID.
func (r *IPSecSQL) IsConnectionOwnedBy(ctx context.Context, connID int, userID string) (bool, error) {
	var owned bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM ipsec_connections WHERE id = $1 AND user_id = $2)`, connID, userID).Scan(&owned)
	return owned, err
}

// GetCertificateSerial returns a certificate's CA and serial number.
func (r *IPSecSQL) GetCertificateSerial(ctx context.Context, certID int) (caID int, serial string, err error) {
	err = r.db.QueryRowContext(ctx,
		`SELECT ca_id, COALESCE(serial_number, '') FROM ipsec_certificates WHERE id = $1`, certID).Scan(&caID, &serial)
	return caID, serial, err
}

// ReactivateCertificateLike lifts the revocation of certificate certID when
// srcCertID, the same certificate elsewhere, is valid: a client that moves back
// to a site signs in with the certificate that was revoked there when it left.
func (r *IPSecSQL) ReactivateCertificateLike(ctx context.Context, certID, srcCertID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_certificates SET revoked = false, revoked_at = NULL, revocation_reason = NULL
		WHERE id = $1 AND (revoked = true OR revoked_at IS NOT NULL)
		  AND EXISTS (SELECT 1 FROM ipsec_certificates s WHERE s.id = $2 AND s.revoked = false AND s.revoked_at IS NULL)`,
		certID, srcCertID)
	return err
}

// SetConnectionCertificate links a client to its certificate.
func (r *IPSecSQL) SetConnectionCertificate(ctx context.Context, connID, certID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_connections SET remote_cert_id = $1, updated_at = NOW() WHERE id = $2`, certID, connID)
	return err
}

// FindConflictingClientRow finds a client on the interface, other than
// exceptID, that already has this name or identity.
func (r *IPSecSQL) FindConflictingClientRow(ctx context.Context, interfaceID, exceptID int, name, remoteID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT connection_name, COALESCE(remote_id, ''), LOWER(connection_name) = LOWER($3)
		FROM ipsec_connections
		WHERE interface_id = $1 AND id <> $2
		  AND (LOWER(connection_name) = LOWER($3)
		       OR ($4 NOT IN ('', '%any') AND LOWER(remote_id) = LOWER($4)))
		ORDER BY 3 DESC LIMIT 1`, interfaceID, exceptID, name, remoteID)
}

// IsUsableClientCertificate reports whether certificate certID is a valid
// client certificate of the interface's CA.
func (r *IPSecSQL) IsUsableClientCertificate(ctx context.Context, interfaceID, certID int) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM ipsec_certificates cert JOIN ipsec_interfaces i ON i.ca_id = cert.ca_id
			WHERE i.id = $1 AND cert.id = $2 AND cert.certificate_type <> 'server'
			  AND NOT COALESCE(cert.revoked, false) AND cert.revoked_at IS NULL
			  AND (cert.expires_at IS NULL OR cert.expires_at > NOW()))`, interfaceID, certID).Scan(&ok)
	return ok, err
}

package repository

import (
	"context"
	"database/sql"
	"time"
)

// CertificateRenewalSQL reads and links the certificates of VPN devices and
// IPSec servers for their automatic renewal.
type CertificateRenewalSQL struct {
	db *sql.DB
}

// NewCertificateRenewalSQL returns the repository on db.
func NewCertificateRenewalSQL(db *sql.DB) *CertificateRenewalSQL {
	return &CertificateRenewalSQL{db: db}
}

// ListIPSecDueRows lists the IPSec certificates in use that expire before the
// given time: those of clients whose access is valid, and those of servers.
// Clients of a clone are left out, they get the certificate of their source.
func (r *CertificateRenewalSQL) ListIPSecDueRows(ctx context.Context, before time.Time) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT cert.id, cert.certificate_type = 'server', cert.expires_at, ca.agent_id, u.name, u.interface_name
		FROM ipsec_certificates cert
		JOIN ipsec_certificate_authorities ca ON ca.id = cert.ca_id
		JOIN LATERAL (
			SELECT c.connection_name AS name, i.interface_name
			FROM ipsec_connections c JOIN ipsec_interfaces i ON i.id = c.interface_id
			WHERE c.remote_cert_id = cert.id AND cert.certificate_type = 'client'
			  AND NOT `+clientAccessEnded+`
			  AND NOT EXISTS (SELECT 1 FROM interface_twins t
			                  WHERE t.protocol = 'ipsec' AND t.clone_interface_id = i.id)
			UNION ALL
			SELECT i.interface_name, i.interface_name
			FROM ipsec_interfaces i
			WHERE i.local_cert_id = cert.id AND cert.certificate_type = 'server'
			LIMIT 1
		) u ON true
		WHERE COALESCE(cert.revoked, false) = false AND cert.revoked_at IS NULL
		  AND cert.expires_at IS NOT NULL AND cert.expires_at < $1
		ORDER BY cert.expires_at`, before)
}

// ListInterfacesPresentingCertRows lists the running interfaces that identify
// themselves with the certificate. An interface with a publicly trusted
// certificate does not present its own.
func (r *CertificateRenewalSQL) ListInterfacesPresentingCertRows(ctx context.Context, certID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id FROM ipsec_interfaces
		WHERE local_cert_id = $1 AND status = 'active' AND COALESCE(public_cert_domain, '') = ''
		ORDER BY id`, certID)
}

// LinkRenewedIPSecCertificate records that newID replaces oldID, which stays
// valid until it expires.
func (r *CertificateRenewalSQL) LinkRenewedIPSecCertificate(ctx context.Context, oldID, newID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ipsec_certificates SET renewed_to_id = $2 WHERE id = $1`, oldID, newID)
	return err
}

// ListReplacedIPSecRows lists the certificates of clients that were renewed
// before renewedBefore and expire between now and expiresBefore.
func (r *CertificateRenewalSQL) ListReplacedIPSecRows(ctx context.Context, renewedBefore, expiresBefore time.Time) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT DISTINCT ON (old.id) c.connection_name, i.interface_name, old.expires_at
		FROM ipsec_certificates old
		JOIN ipsec_certificates cur ON cur.id = old.renewed_to_id
		JOIN ipsec_connections c ON c.remote_cert_id = cur.id
		JOIN ipsec_interfaces i ON i.id = c.interface_id
		WHERE COALESCE(old.revoked, false) = false AND old.revoked_at IS NULL
		  AND cur.issued_at < $1 AND old.expires_at > NOW() AND old.expires_at < $2
		  AND NOT EXISTS (SELECT 1 FROM interface_twins t
		                  WHERE t.protocol = 'ipsec' AND t.clone_interface_id = i.id)
		ORDER BY old.id`, renewedBefore, expiresBefore)
}

// SetPreviousOpenVPNCertificate remembers the certificate a client holds
// until it installs its renewed one.
func (r *CertificateRenewalSQL) SetPreviousOpenVPNCertificate(ctx context.Context, clientID int, certPEM string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_clients SET previous_certificate_pem = $2 WHERE id = $1`, clientID, certPEM)
	return err
}

// CopyPreviousOpenVPNCertificate gives the copy of a client on a clone the
// previous certificate of its source.
func (r *CertificateRenewalSQL) CopyPreviousOpenVPNCertificate(ctx context.Context, srcClientID, cloneClientID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_clients SET previous_certificate_pem =
			(SELECT previous_certificate_pem FROM openvpn_clients WHERE id = $1)
		WHERE id = $2`, srcClientID, cloneClientID)
	return err
}

// PreviousOpenVPNCertificate returns the certificate a client held before its
// last renewal, "" when there is none.
func (r *CertificateRenewalSQL) PreviousOpenVPNCertificate(ctx context.Context, clientID int) (string, error) {
	var certPEM string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(previous_certificate_pem, '') FROM openvpn_clients WHERE id = $1`, clientID).Scan(&certPEM)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return certPEM, err
}

// ListReplacedOpenVPNRows lists the previous certificates of the clients that
// were renewed before renewedBefore.
func (r *CertificateRenewalSQL) ListReplacedOpenVPNRows(ctx context.Context, renewedBefore time.Time) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT c.client_name, i.interface_name, c.previous_certificate_pem
		FROM openvpn_clients c JOIN openvpn_interfaces i ON i.id = c.interface_id
		WHERE COALESCE(c.previous_certificate_pem, '') <> '' AND c.certificate_revoked = false
		  AND c.certificate_issued_at < $1
		  AND NOT EXISTS (SELECT 1 FROM interface_twins t
		                  WHERE t.protocol = 'openvpn' AND t.clone_interface_id = i.id)
		ORDER BY c.id`, renewedBefore)
}

// SetOpenVPNServerCertificate stores the renewed certificate of a server and its
// encrypted key.
func (r *CertificateRenewalSQL) SetOpenVPNServerCertificate(ctx context.Context, interfaceID int, certPEM, keyEncrypted string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_interfaces SET server_cert = $2, server_key_encrypted = $3, updated_at = NOW()
		WHERE id = $1`, interfaceID, certPEM, keyEncrypted)
	return err
}

package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// Recording where each certificate is actually being served.
//
// ssl_service_deployments had no writer. The obvious candidate, DeployCertificate,
// would have recorded the wrong thing: it accepts a targetServices list and never
// passes it to its deploy script -- the script receives only PRIVYCS_DOMAIN -- so
// writing that list down would record what someone asked for, not what happened.
// GetAvailableServices is no better a source; it returns a hardcoded list that reports
// every entry as "active".
//
// So this observes instead. For every certificate in ssl_certificates it finds the
// nginx server blocks whose ssl_certificate lives in that certificate's lineage
// directory, then performs a TLS handshake against each server name and compares the
// serial actually served with the serial on disk:
//
//	same serial       deployed / serving
//	different serial  stale    / serving_other_certificate
//	no handshake      configured / unreachable
//
// "stale" is the case worth having a table for: certbot renewed the file but nginx was
// never reloaded, so the old certificate keeps being served until it expires. That is
// not hypothetical on this platform -- certificate renewal has failed here before in
// ways that looked fine on disk.
//
// The directory, not the file, decides the match: ssl_certificates records cert.pem
// while nginx references fullchain.pem from the same lineage directory.
//
// The gateway itself is not probed. On this platform TLS terminates at nginx; the
// gateway's own listener answers plain HTTP, so there is no certificate for it to be
// serving.

// nginxSitesDir is where enabled nginx sites live. A variable so tests can point it at
// a fixture directory.
var nginxSitesDir = "/etc/nginx/sites-enabled"

// tlsProbeAddress is where nginx listens for TLS on this host.
var tlsProbeAddress = "127.0.0.1:443"

// tlsProbeTimeout bounds one handshake. A dead listener must not stall the sweep.
const tlsProbeTimeout = 5 * time.Second

// nginxTLSServer is one server block that terminates TLS.
type nginxTLSServer struct {
	serverNames     []string
	certificatePath string
}

var (
	nginxServerNameRe = regexp.MustCompile(`^\s*server_name\s+([^;]+);`)
	nginxSSLCertRe    = regexp.MustCompile(`^\s*ssl_certificate\s+([^;\s]+)\s*;`)
)

// parseNginxTLSServers extracts the server blocks that name an ssl_certificate.
//
// This is deliberately a small parser, not an nginx configuration parser: it tracks
// brace depth to know which directives belong to which top-level server block, and
// reads only server_name and ssl_certificate. A block without ssl_certificate -- the
// port-80 redirect blocks -- is not a TLS server and is skipped. Comments are stripped
// first so a commented-out directive is not mistaken for a live one.
func parseNginxTLSServers(text string) []nginxTLSServer {
	var servers []nginxTLSServer
	var current *nginxTLSServer
	depth := 0

	for _, rawLine := range strings.Split(text, "\n") {
		line := rawLine
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		trimmed := strings.TrimSpace(line)

		if depth == 0 && strings.HasPrefix(trimmed, "server") &&
			strings.Contains(trimmed, "{") {
			current = &nginxTLSServer{}
		}

		// Directives are only read at server-block level, not inside nested location
		// blocks, where ssl_certificate cannot appear anyway.
		if current != nil && depth == 1 {
			if m := nginxServerNameRe.FindStringSubmatch(line); m != nil {
				current.serverNames = append(current.serverNames, strings.Fields(m[1])...)
			}
			if m := nginxSSLCertRe.FindStringSubmatch(line); m != nil {
				current.certificatePath = m[1]
			}
		}

		depth += strings.Count(line, "{") - strings.Count(line, "}")

		if current != nil && depth == 0 && strings.Contains(line, "}") {
			if current.certificatePath != "" && len(current.serverNames) > 0 {
				servers = append(servers, *current)
			}
			current = nil
		}
	}
	return servers
}

// tlsServedSerial performs a handshake for sni and returns the serial of the leaf
// certificate actually served, in the same decimal form ssl_certificates stores.
//
// A variable so tests can replace it without opening sockets.
var tlsServedSerial = func(ctx context.Context, sni string) (string, error) {
	dialer := &net.Dialer{Timeout: tlsProbeTimeout}
	conn, err := tls.DialWithDialer(dialer, "tcp", tlsProbeAddress, &tls.Config{
		ServerName: sni,
		// #nosec G402 -- this is inspection, not trust: the handshake reads the
		// certificate being served and sends nothing. Verification is exactly what
		// must NOT gate it, because the interesting case is an expired or stale
		// certificate still being served, which a verifying handshake would reject
		// before we could see which certificate it was.
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS12,
	})
	if err != nil {
		return "", err
	}
	defer func() { _ = conn.Close() }()

	peers := conn.ConnectionState().PeerCertificates
	if len(peers) == 0 {
		return "", fmt.Errorf("no certificate presented for %s", sni)
	}
	return peers[0].SerialNumber.String(), nil
}

// serviceObservation is what one probe found for one server name.
type serviceObservation struct {
	serviceName      string
	deploymentStatus string
	healthStatus     string
}

// sniForServerName turns an nginx server_name into a name a client could send.
//
// "*.example.com" is valid as a server_name but not as SNI -- no client sends a
// literal asterisk. A concrete label under the wildcard reaches the same server block,
// and one unlikely to collide with a more specific block that would answer instead.
// The service keeps its real name ("nginx:*.example.com"); only the probe changes.
func sniForServerName(serverName string) string {
	if strings.HasPrefix(serverName, "*.") {
		return "privycs-sni-probe." + strings.TrimPrefix(serverName, "*.")
	}
	return serverName
}

// observeServing classifies one server name against the serial on disk.
func observeServing(ctx context.Context, serverName, diskSerial string) serviceObservation {
	obs := serviceObservation{serviceName: "nginx:" + serverName}

	served, err := tlsServedSerial(ctx, sniForServerName(serverName))
	switch {
	case err != nil:
		obs.deploymentStatus = "configured"
		obs.healthStatus = "unreachable"
	case served == diskSerial:
		obs.deploymentStatus = "deployed"
		obs.healthStatus = "serving"
	default:
		// Renewed on disk, not reloaded: the old certificate is still in memory.
		obs.deploymentStatus = "stale"
		obs.healthStatus = "serving_other_certificate"
	}
	return obs
}

// recordServiceDeployments refreshes ssl_service_deployments from what nginx serves.
//
// The table is an observation mirror: each sweep writes what it saw and removes nginx
// rows it no longer sees, so a server block that was deleted does not linger as
// "deployed". That removal is safe here because nothing else writes this table and
// nothing is derived from its absence -- unlike desired-state tables, where deleting
// on absence is how routing state gets destroyed.
func recordServiceDeployments(ctx context.Context, db *sql.DB) {
	certs, err := loadCertificatesForProbe(ctx, db)
	if err != nil {
		logger.Warning("ssl: cannot load certificates for deployment probe: %v", err)
		return
	}
	if len(certs) == 0 {
		return
	}

	servers, err := readNginxTLSServers()
	if err != nil {
		logger.Warning("ssl: cannot read nginx sites, deployment status not refreshed: %v", err)
		return
	}

	var deployed, stale, unreachable int
	for _, c := range certs {
		lineageDir := filepath.Dir(c.certificatePath)
		seen := map[string]bool{}

		for _, s := range servers {
			if filepath.Dir(s.certificatePath) != lineageDir {
				continue
			}
			// One probe per block, on its first name: every name in a block is
			// served the same certificate.
			name := s.serverNames[0]
			if seen["nginx:"+name] {
				continue
			}

			obs := observeServing(ctx, name, c.serial)
			seen[obs.serviceName] = true

			if err := upsertServiceDeployment(ctx, db, c.id, obs); err != nil {
				logger.Warning("ssl: cannot record deployment %s: %v", obs.serviceName, err)
				continue
			}
			switch obs.deploymentStatus {
			case "deployed":
				deployed++
			case "stale":
				stale++
				logger.Warning("ssl: %s serves a different certificate than %s holds on "+
					"disk -- renewed but not reloaded?", name, c.certificatePath)
			default:
				unreachable++
			}
		}

		if err := removeUnseenDeployments(ctx, db, c.id, seen); err != nil {
			logger.Warning("ssl: cannot prune deployments for certificate %d: %v", c.id, err)
		}
	}

	if stale > 0 || unreachable > 0 {
		logger.Info("ssl: deployments -- %d serving, %d stale, %d unreachable",
			deployed, stale, unreachable)
	} else {
		logger.Debug("ssl: deployments -- %d serving", deployed)
	}
}

// probeCertificate is one certificate row the probe needs.
type probeCertificate struct {
	id              int
	serial          string
	certificatePath string
}

func loadCertificatesForProbe(ctx context.Context, db *sql.DB) ([]probeCertificate, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, serial_number, certificate_path
		FROM ssl_certificates
		WHERE serial_number IS NOT NULL AND certificate_path IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []probeCertificate
	for rows.Next() {
		var c probeCertificate
		if err := rows.Scan(&c.id, &c.serial, &c.certificatePath); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// readNginxTLSServers parses every enabled site. Symlinks are followed by ReadFile,
// which is how most of sites-enabled is laid out.
func readNginxTLSServers() ([]nginxTLSServer, error) {
	entries, err := os.ReadDir(nginxSitesDir)
	if err != nil {
		return nil, err
	}
	var all []nginxTLSServer
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		body, err := os.ReadFile(filepath.Join(nginxSitesDir, e.Name())) // #nosec G304 -- fixed nginx directory, operator-owned
		if err != nil {
			logger.Debug("ssl: skipping unreadable nginx site %s: %v", e.Name(), err)
			continue
		}
		all = append(all, parseNginxTLSServers(string(body))...)
	}
	return all, nil
}

// upsertServiceDeployment writes one observation.
//
// last_deployed is set when a service is first seen serving the current certificate,
// and on a transition into 'deployed' from anything else. It is never invented for a
// row that has not been observed serving.
//
// $3 and $4 carry explicit ::text casts. $3 is used twice -- as a column value and in a
// comparison -- and without a cast PostgreSQL deduces varchar for one and text for the
// other and refuses the statement ("inconsistent types deduced for parameter $3"). Go
// does not check SQL against the schema, so that surfaced only on the first live run.
func upsertServiceDeployment(ctx context.Context, db *sql.DB, certID int, obs serviceObservation) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO ssl_service_deployments (
			certificate_id, service_name, service_type, deployment_status,
			health_status, last_deployed, health_checked_at
		) VALUES (
			$1, $2, 'nginx', $3::text, $4::text,
			CASE WHEN $3::text = 'deployed' THEN NOW() END,
			NOW()
		)
		ON CONFLICT (certificate_id, service_name) DO UPDATE SET
			deployment_status = EXCLUDED.deployment_status,
			health_status     = EXCLUDED.health_status,
			health_checked_at = NOW(),
			last_deployed     = CASE
				WHEN EXCLUDED.deployment_status = 'deployed'
				 AND ssl_service_deployments.deployment_status <> 'deployed'
				THEN NOW()
				ELSE ssl_service_deployments.last_deployed
			END
	`, certID, obs.serviceName, obs.deploymentStatus, obs.healthStatus)
	return err
}

// removeUnseenDeployments drops nginx rows for a certificate that this sweep did not
// observe. Only service_type 'nginx' is touched, so a future writer recording other
// service types is not undone by this one.
func removeUnseenDeployments(ctx context.Context, db *sql.DB, certID int, seen map[string]bool) error {
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	_, err := db.ExecContext(ctx, `
		DELETE FROM ssl_service_deployments
		WHERE certificate_id = $1
		  AND service_type = 'nginx'
		  AND NOT (service_name = ANY($2))
	`, certID, pq.Array(names))
	return err
}

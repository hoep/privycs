package main

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// Automatic renewal of the certificates of VPN devices and servers. For OpenVPN
// servers see openvpn_server_certificate_renewal.go.
//
// Certificates used to run out without a word, and the device could no longer
// connect. deviceCertRenewBefore ahead of the expiry the gateway now issues a
// new one. The certificate the device still holds stays valid until its own
// expiry, so nothing is interrupted while the new profile is installed; it is
// remembered (previous_certificate_pem, renewed_to_id) and blocked together
// with the new one when the device is revoked or deleted.
//
// A server certificate is replaced on its site; devices trust the CA and
// notice nothing.

const (
	deviceCertRenewBefore     = 30 * 24 * time.Hour
	deviceCertRenewalInterval = 6 * time.Hour
	deviceCertRenewalFirstRun = 6 * time.Minute
	// deviceCertReminderDelay keeps the reminder from following the message
	// about the renewal immediately.
	deviceCertReminderDelay = 24 * time.Hour
)

// errDeviceCertCAEnds: a new certificate would not be valid for longer.
var errDeviceCertCAEnds = errors.New("its certificate authority expires soon as well")

// errServerCertNotOnSite is reported at once: the site may hold half of the new
// certificate, and then no device can connect.
var errServerCertNotOnSite = errors.New("the site did not take the new certificate")

// startDeviceCertRenewalWorker runs the renewal shortly after start and then
// every deviceCertRenewalInterval. It changes sites, so it never runs inside
// tests.
func (g *Gateway) startDeviceCertRenewalWorker() {
	if testing.Testing() {
		return
	}
	var alerted map[string]bool
	timer := time.NewTimer(deviceCertRenewalFirstRun)
	defer timer.Stop()
	for range timer.C {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		db := g.dbManager.GetDB()
		if alerted == nil {
			alerted = loadReportedCerts(ctx, db, reportedDeviceCertsKey)
		}
		known := len(alerted)
		for _, event := range g.renewDeviceCertificates(ctx, alerted) {
			g.notificationDispatcher.Dispatch(event)
		}
		if len(alerted) != known {
			saveReportedCerts(ctx, db, reportedDeviceCertsKey, alerted)
		}
		cancel()
		timer.Reset(deviceCertRenewalInterval)
	}
}

// deviceCert is a certificate that is due for renewal.
type deviceCert struct {
	protocol, name, interfaceName string
	server                        bool
	expiresAt                     time.Time
}

// place names the interface for a message, e.g. "OpenVPN, ovnShield1".
func (c deviceCert) place() string { return c.protocol + ", " + c.interfaceName }

// renewDeviceCertificates renews what is due and returns the messages to send.
// alerted remembers what was reported before, also across restarts: its keys
// carry the expiry date, so the next certificate is reported again.
func (g *Gateway) renewDeviceCertificates(ctx context.Context, alerted map[string]bool) []NotificationEvent {
	criticalDays := 7
	if g.healthMonitor != nil {
		criticalDays = g.healthMonitor.getEffectiveConfig(ctx).CertCriticalDays
	}
	var events []NotificationEvent
	once := func(key string, event NotificationEvent) {
		if !alerted[key] {
			alerted[key] = true
			events = append(events, event)
		}
	}
	done := func(cert deviceCert, err error) {
		if err == nil {
			logger.Info("[Certificates] %s (%s): renewed, the old one expires %s", cert.name, cert.place(), cert.expiresAt.Format("2006-01-02"))
			events = append(events, certificateRenewedEvent(cert, time.Now()))
			return
		}
		logger.Warning("[Certificates] %s (%s): not renewed: %v", cert.name, cert.place(), err)
		// A site that is away for a moment is no news while there is time.
		daysLeft := int(time.Until(cert.expiresAt).Hours() / 24)
		if errors.Is(err, errDeviceCertCAEnds) || errors.Is(err, errServerCertNotOnSite) || daysLeft <= criticalDays {
			stage := certificateExpiryStage(daysLeft, time.Now().After(cert.expiresAt), criticalDays)
			once(fmt.Sprintf("failed|%s|%s|%s|%s", cert.place(), cert.name, cert.expiresAt.UTC().Format(time.RFC3339), stage), certificateNotRenewedEvent(cert, err))
		}
	}
	g.renewDueOpenVPNCertificates(ctx, done)
	g.renewDueOpenVPNServerCertificates(ctx, done)
	g.renewDueIPSecCertificates(ctx, done)
	for _, cert := range g.replacedCertificatesEndingSoon(ctx, criticalDays) {
		once(fmt.Sprintf("reminder|%s|%s|%s", cert.place(), cert.name, cert.expiresAt.UTC().Format(time.RFC3339)), certificateReminderEvent(cert))
	}
	return events
}

func (g *Gateway) renewDueOpenVPNCertificates(ctx context.Context, done func(deviceCert, error)) {
	db := g.dbManager.GetDB()
	days := int(deviceCertRenewBefore.Hours() / 24)
	clients, err := NewOpenVPNClientsRepository(db).GetExpiringCertificates(ctx, days)
	if err != nil {
		logger.Error("[Certificates] OpenVPN clients not readable: %v", err)
		return
	}
	for i := range clients {
		client := &clients[i]
		ended := client.ExpiresAt != nil && client.ExpiresAt.Before(time.Now())
		if client.PendingDeletion || ended || client.CertificateExpiresAt == nil ||
			isManagedTwinClone(ctx, db, "openvpn", client.InterfaceID) {
			continue
		}
		done(deviceCert{
			protocol: "OpenVPN", name: client.ClientName, interfaceName: client.InterfaceName,
			expiresAt: *client.CertificateExpiresAt,
		}, g.renewOpenVPNClientCertificate(ctx, client))
	}
}

// renewOpenVPNClientCertificate issues a client's next certificate and keeps
// the one it holds valid.
func (g *Gateway) renewOpenVPNClientCertificate(ctx context.Context, client *OpenVPNClient) error {
	db := g.dbManager.GetDB()
	iface, err := NewOpenVPNInterfacesRepository(db).GetByID(ctx, client.InterfaceID)
	if err != nil {
		return fmt.Errorf("its interface could not be read: %w", err)
	}
	if g.GetAgentByID(iface.AgentID) == nil {
		return errOpenVPNSiteOffline
	}
	if iface.CAID == nil {
		return errors.New("its interface has no certificate authority")
	}
	ca, err := NewOpenVPNCARepository(db).GetByID(ctx, *iface.CAID)
	if err != nil {
		return fmt.Errorf("its certificate authority could not be read: %w", err)
	}
	if !certificateGainsTime(*client.CertificateExpiresAt, g.deviceCertDays(ctx, ca.CACert)) {
		return errDeviceCertCAEnds
	}
	// Remembered first: from here on no failure can leave a valid certificate
	// that nobody knows about.
	if client.CertificatePEM != nil {
		if err := repository.NewCertificateRenewalSQL(db).SetPreviousOpenVPNCertificate(ctx, client.ID, *client.CertificatePEM); err != nil {
			return fmt.Errorf("its current certificate could not be kept: %w", err)
		}
	}
	if err := g.regenerateOpenVPNClientCertForRename(ctx, client.ID, client.ClientName); err != nil {
		return err
	}
	if err := NewOpenVPNConfigGenerator(db, g.agentKeyManager).UpdateClientConfigFile(ctx, client.ID); err != nil {
		logger.Warning("[Certificates] OpenVPN client %d: config file not updated: %v", client.ID, err)
	}
	g.propagateOpenVPNClientCertToTwins(ctx, client.ID, false)
	return nil
}

// certificateGainsTime reports whether a certificate valid for days from now
// lasts clearly longer than one that ends at expiresAt. Without this check a CA
// near its end would be asked for a new certificate again and again.
func certificateGainsTime(expiresAt time.Time, days int) bool {
	end := time.Now().AddDate(0, 0, days)
	return end.After(expiresAt.Add(24*time.Hour)) && time.Until(end) > deviceCertRenewBefore
}

func (g *Gateway) renewDueIPSecCertificates(ctx context.Context, done func(deviceCert, error)) {
	type due struct {
		deviceCert
		id      int
		agentID string
	}
	var list []due
	rows, err := repository.NewCertificateRenewalSQL(g.dbManager.GetDB()).ListIPSecDueRows(ctx, time.Now().Add(deviceCertRenewBefore))
	if err = readRows(rows, err, func() error {
		d := due{deviceCert: deviceCert{protocol: "IPSec"}}
		err := rows.Scan(&d.id, &d.server, &d.expiresAt, &d.agentID, &d.name, &d.interfaceName)
		list = append(list, d)
		return err
	}); err != nil {
		logger.Error("[Certificates] IPSec certificates not readable: %v", err)
		return
	}
	for _, d := range list {
		if g.GetAgentByID(d.agentID) == nil {
			done(d.deviceCert, errOpenVPNSiteOffline)
			continue
		}
		done(d.deviceCert, g.renewIPSecCertificate(ctx, d.id))
	}
}

// renewIPSecCertificate issues the next certificate of a client or server and
// keeps the current one valid.
func (g *Gateway) renewIPSecCertificate(ctx context.Context, certID int) error {
	existing, err := g.getIPSecCertificateByID(ctx, certID)
	if err != nil {
		return fmt.Errorf("it could not be read: %w", err)
	}
	ca, err := g.getIPSecCAByID(ctx, existing.CAID)
	if err != nil {
		return fmt.Errorf("its certificate authority could not be read: %w", err)
	}
	server := existing.CertificateType == "server"
	days := g.deviceCertDays(ctx, ca.CACertificate)
	if server {
		// Servers keep their lifetime, at least a year: they are renewed
		// without anyone's help.
		now := time.Now()
		lifetime := max(existing.ExpiresAt.Sub(existing.IssuedAt), 365*24*time.Hour)
		days = certDaysWithinCA(now, now.Add(lifetime), ca.CACertificate)
	}
	if !certificateGainsTime(existing.ExpiresAt, days) {
		return errDeviceCertCAEnds
	}
	issued, err := g.issueIPSecCertLike(ctx, existing, ca, existing.CommonName, certificateSANs(existing.Certificate), days)
	if err != nil {
		return err
	}
	// Linked before it is used, so the old one is never valid and unknown.
	repo := repository.NewCertificateRenewalSQL(g.dbManager.GetDB())
	if err := repo.LinkRenewedIPSecCertificate(ctx, certID, issued.cert.ID); err != nil {
		return fmt.Errorf("the new certificate could not be linked: %w", err)
	}
	if server {
		// Not assigned when this fails, so the next run tries again.
		if err := g.installIPSecServerCert(ctx, ca.AgentID, certID, existing.CommonName, issued); err != nil {
			return fmt.Errorf("%w: %w", errServerCertNotOnSite, err)
		}
	} else if err := g.deployIPSecCertToAgent(ca.AgentID, issued.cert.ID, existing.CommonName, issued.certPEM, issued.keyPEM); err != nil {
		logger.Warning("[Certificates] IPSec certificate %d not on site %s: %v", issued.cert.ID, ca.AgentID, err)
	}
	if err := g.repointIPSecCertReferences(ctx, certID, issued.cert.ID); err != nil {
		return fmt.Errorf("the new certificate could not be assigned: %w", err)
	}
	if !server {
		g.propagateIPSecCertRegenToTwins(ctx, certID, issued.cert.ID)
	}
	return nil
}

// installIPSecServerCert puts a server's new certificate and key in place of
// certID's and waits for the site to confirm. strongSwan reads the certificate
// with the connections, so the running interfaces are loaded again; sessions
// stay up.
func (g *Gateway) installIPSecServerCert(ctx context.Context, agentID string, certID int, commonName string, issued *issuedIPSecCert) error {
	var interfaceIDs []int
	rows, err := repository.NewCertificateRenewalSQL(g.dbManager.GetDB()).ListInterfacesPresentingCertRows(ctx, certID)
	if err = readRows(rows, err, func() error {
		var id int
		err := rows.Scan(&id)
		interfaceIDs = append(interfaceIDs, id)
		return err
	}); err != nil {
		return err
	}
	name := services.SanitizeCertName(commonName)
	for _, load := range []struct {
		command string
		args    map[string]interface{}
	}{
		{"ipsec_load_cert", map[string]interface{}{"type": "x509", "name": name, "data": issued.certPEM}},
		{"ipsec_load_key", map[string]interface{}{"type": "rsa", "name": name, "data": issued.keyPEM}},
	} {
		if _, err := g.SendCommandAndWait(agentID, load.command, load.args, ipsecCommandTimeout); err != nil {
			return err
		}
	}
	for _, id := range interfaceIDs {
		if err := g.deployIPSecInterfaceToAgent(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// issuedIPSecCert is a new certificate with its key in clear, for the site.
type issuedIPSecCert struct {
	cert            *IPSecCertificate
	certPEM, keyPEM string
}

// issueIPSecCertLike issues and stores a certificate of the same kind as
// existing, by the same CA.
func (g *Gateway) issueIPSecCertLike(ctx context.Context, existing *IPSecCertificate, ca *IPSecCertificateAuthority, commonName string, sans []string, days int) (*issuedIPSecCert, error) {
	if ca.CACertificate == "" || ca.CAKeyEncrypted == "" {
		return nil, fmt.Errorf("CA %d has no certificate data", existing.CAID)
	}
	req := CreateIPSecCertificateRequest{
		CAID:                  existing.CAID,
		CommonName:            commonName,
		CertificateType:       existing.CertificateType,
		SubjectAltNames:       sans,
		KeyUsage:              existing.KeyUsage,
		ExtKeyUsage:           existing.ExtKeyUsage,
		ValidityDays:          days,
		CRLDistributionPoints: ca.CRLDistributionPoints,
	}
	nextSerial, err := g.getAndIncrementCASerial(ctx, existing.CAID)
	if err != nil {
		return nil, fmt.Errorf("allocate serial: %w", err)
	}
	caKeyPlain, err := g.decryptIPSecKey(ca.AgentID, ca.CAKeyEncrypted)
	if err != nil {
		return nil, fmt.Errorf("decrypt CA key: %w", err)
	}
	certPEM, keyPEM, err := generateIPSecCertKeyPair(ca.CACertificate, caKeyPlain, &req, nextSerial)
	if err != nil {
		return nil, fmt.Errorf("generate cert+key: %w", err)
	}
	created, err := g.createIPSecCertificate(ctx, &req, certPEM, keyPEM)
	if err != nil {
		return nil, fmt.Errorf("persist new cert: %w", err)
	}
	return &issuedIPSecCert{cert: created, certPEM: certPEM, keyPEM: keyPEM}, nil
}

// replacedCertificatesEndingSoon lists the old certificates of renewed devices
// that end within criticalDays.
func (g *Gateway) replacedCertificatesEndingSoon(ctx context.Context, criticalDays int) []deviceCert {
	repo := repository.NewCertificateRenewalSQL(g.dbManager.GetDB())
	now := time.Now()
	renewedBefore, limit := now.Add(-deviceCertReminderDelay), now.AddDate(0, 0, criticalDays)
	var list []deviceCert
	rows, err := repo.ListReplacedIPSecRows(ctx, renewedBefore, limit)
	if err = readRows(rows, err, func() error {
		cert := deviceCert{protocol: "IPSec"}
		err := rows.Scan(&cert.name, &cert.interfaceName, &cert.expiresAt)
		list = append(list, cert)
		return err
	}); err != nil {
		logger.Error("[Certificates] replaced IPSec certificates not readable: %v", err)
	}
	rows, err = repo.ListReplacedOpenVPNRows(ctx, renewedBefore)
	if err = readRows(rows, err, func() error {
		cert := deviceCert{protocol: "OpenVPN"}
		var certPEM string
		if err := rows.Scan(&cert.name, &cert.interfaceName, &certPEM); err != nil {
			return err
		}
		if old := parseCertificatePEM(certPEM); old != nil && old.NotAfter.After(now) && old.NotAfter.Before(limit) {
			cert.expiresAt = old.NotAfter
			list = append(list, cert)
		}
		return nil
	}); err != nil {
		logger.Error("[Certificates] replaced OpenVPN certificates not readable: %v", err)
	}
	return list
}

// openvpnClientSerials are the serials of all certificates a client can still
// sign in with: its own and the one it held before its last renewal.
func (g *Gateway) openvpnClientSerials(ctx context.Context, client *OpenVPNClient) ([]*big.Int, error) {
	var serials []*big.Int
	if serial := openvpnClientSerial(client); serial != nil {
		serials = append(serials, serial)
	}
	previous, err := repository.NewCertificateRenewalSQL(g.dbManager.GetDB()).PreviousOpenVPNCertificate(ctx, client.ID)
	if err != nil {
		return nil, fmt.Errorf("read the previous certificate: %w", err)
	}
	if serial := certificateSerial(previous); serial != nil &&
		!slices.ContainsFunc(serials, func(s *big.Int) bool { return s.Cmp(serial) == 0 }) {
		serials = append(serials, serial)
	}
	return serials, nil
}

func certificateRenewedEvent(cert deviceCert, now time.Time) NotificationEvent {
	date := cert.expiresAt.Format("2006-01-02")
	event := deviceCertEvent(cert, EventCertificateExpiringSoon, SeverityWarning)
	event.Title = fmt.Sprintf("New VPN Profile Needed: %s", cert.name)
	event.Message = fmt.Sprintf("The certificate of '%s' (%s) expires on %s and has been renewed. Install the new profile on the device by then. Until that date the old one keeps working.", cert.name, cert.place(), date)
	switch {
	case cert.server:
		event.Severity = SeveritySuccess
		event.Title = fmt.Sprintf("Server Certificate Renewed: %s", cert.name)
		event.Message = fmt.Sprintf("The certificate of the server '%s' was due on %s and has been renewed. The devices need no change.", cert.name, date)
	case now.After(cert.expiresAt):
		event.Type = EventCertificateExpired
		event.Message = fmt.Sprintf("The certificate of '%s' (%s) expired on %s and has been renewed. The device can connect again once the new profile is installed.", cert.name, cert.place(), date)
	}
	return event
}

func certificateReminderEvent(cert deviceCert) NotificationEvent {
	event := deviceCertEvent(cert, EventCertificateExpiringSoon, SeverityWarning)
	event.Title = fmt.Sprintf("Old VPN Profile Ends Soon: %s", cert.name)
	event.Message = fmt.Sprintf("The old profile of '%s' (%s) stops working on %s. Install the new one if the device does not have it yet.", cert.name, cert.place(), cert.expiresAt.Format("2006-01-02"))
	return event
}

func certificateNotRenewedEvent(cert deviceCert, reason error) NotificationEvent {
	event := deviceCertEvent(cert, EventCertificateExpiringSoon, SeverityCritical)
	event.Title = fmt.Sprintf("Certificate Not Renewed: %s", cert.name)
	event.Message = fmt.Sprintf("The certificate of '%s' (%s) expires on %s and could not be renewed: %v", cert.name, cert.place(), cert.expiresAt.Format("2006-01-02"), reason)
	return event
}

func deviceCertEvent(cert deviceCert, eventType NotificationEventType, severity NotificationSeverity) NotificationEvent {
	return NotificationEvent{
		Type:     eventType,
		Severity: severity,
		Category: CategoryCertificateExpiry,
		Source:   cert.name,
		SourceID: cert.place() + ", " + cert.name,
		Metadata: map[string]interface{}{
			"device":      cert.name,
			"protocol":    cert.protocol,
			"interface":   cert.interfaceName,
			"expiry_date": cert.expiresAt,
		},
		NotifyAll: true,
	}
}

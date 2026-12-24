package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/gorilla/mux"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Automatic renewal is certbot's own: its timer runs twice a day and renews
// every lineage under <config dir>/renewal unless that lineage says
// "autorenew = False". The switch sets exactly that, for certificates of the
// console as for those of Web Access. Until v0.9.6.91 it wrote a crontab entry
// for a script no installation has, which could not renew anything.

// certbotTimerUnits are the names the distributions give certbot's timer.
var certbotTimerUnits = []string{"certbot.timer", "certbot-renew.timer", "snap.certbot.renew.timer"}

// consoleLineage returns the lineage certbot uses for a configured domain:
// a wildcard is stored under its base name.
func consoleLineage(domain string) (string, error) {
	name := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(domain), "*."))
	if !isValidFQDN(name) || !lineageNamePattern.MatchString(name) {
		return "", fmt.Errorf("%q is not a valid domain name", domain)
	}
	return name, nil
}

// lineageExists reports whether certbot has a renewal configuration.
func lineageExists(lineage string) bool {
	if err := webAccessRootIO(); err != nil {
		return false
	}
	// #nosec G204 -- path is <certbot dir>/renewal/<validated lineage>.conf
	return execCommand("sudo", "test", "-f", renewalConfPath(lineage)).Run() == nil
}

// certbotTimerActive returns the active timer that runs certbot, "" if none.
func certbotTimerActive() string {
	for _, unit := range certbotTimerUnits {
		// #nosec G204 -- unit is one of the fixed names above
		if execCommand("systemctl", "is-active", "--quiet", unit).Run() == nil {
			return unit
		}
	}
	return ""
}

// ensureCertbotTimer makes sure something runs "certbot renew". On RHEL the
// package ships its timer switched off.
func ensureCertbotTimer() error {
	if certbotTimerActive() != "" {
		return nil
	}
	if testing.Testing() && !webAccessRootIOAllowed {
		return errors.New("refused under go test")
	}
	for _, unit := range certbotTimerUnits {
		// #nosec G204 -- unit is one of the fixed names above
		if execCommand("sudo", "systemctl", "enable", "--now", unit).Run() == nil {
			logger.Info("ssl: enabled %s for automatic certificate renewal", unit)
			return nil
		}
	}
	return errors.New("no certbot timer is available on this server, so certificates are not renewed")
}

// ConfigureAutoRenewal switches the automatic renewal of a domain's
// certificate on or off.
func (h *SSLAPIHandler) ConfigureAutoRenewal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Domain  string `json:"domain"`
		Enabled bool   `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.Domain == "" {
		respondWithError(w, http.StatusBadRequest, "Domain is required", nil)
		return
	}
	lineage, err := consoleLineage(req.Domain)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	verb := map[bool]string{true: "enabled", false: "disabled"}[req.Enabled]
	message := "Auto-renewal " + verb + " successfully"
	if lineageExists(lineage) {
		if err := setLineageAutoRenew(lineage, req.Enabled); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to change certificate renewal: "+err.Error(), nil)
			return
		}
		if req.Enabled {
			if err := ensureCertbotTimer(); err != nil {
				respondWithError(w, http.StatusInternalServerError, "Failed to enable auto-renewal: "+err.Error(), nil)
				return
			}
		}
		removeLegacyRenewalCronJob(lineage)
	} else {
		message = "Saved. It takes effect when the certificate has been issued."
	}

	found, err := repository.NewSSLConfigSQL(h.getDB()).SetSSLAutoRenewal(r.Context(), req.Domain, req.Enabled)
	if err != nil {
		logger.Error("ssl: cannot store auto-renewal of %s: %v", req.Domain, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to store the auto-renewal setting", nil)
		return
	}
	if !found {
		respondWithError(w, http.StatusNotFound, "Save the SSL configuration of this domain first", nil)
		return
	}
	h.logEvent(req.Domain, "auto_renewal_"+verb, "info", "Auto-renewal "+verb, nil)

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{"success": true, "message": message, "enabled": req.Enabled})
}

// GetAutoRenewalStatus returns what certbot does with the certificate, not
// what was last stored.
func (h *SSLAPIHandler) GetAutoRenewalStatus(w http.ResponseWriter, r *http.Request) {
	domain := mux.Vars(r)["domain"]
	if domain == "" {
		respondWithError(w, http.StatusBadRequest, "Domain is required", nil)
		return
	}
	lineage, err := consoleLineage(domain)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	response := map[string]interface{}{
		"success":     true,
		"domain":      domain,
		"certificate": false,
		"enabled":     false,
	}
	if lineageExists(lineage) {
		renews, err := lineageAutoRenew(lineage)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to check auto-renewal status", err)
			return
		}
		timer := certbotTimerActive()
		response["certificate"] = true
		response["enabled"] = renews && timer != ""
		response["timer"] = timer
	} else {
		var stored bool
		err := repository.NewSSLConfigSQL(h.getDB()).GetSSLAutoRenewalRow(r.Context(), domain).Scan(&stored)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusInternalServerError, "Failed to check auto-renewal status", err)
			return
		}
		response["enabled"] = stored
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, response)
}

// withoutLegacyRenewalJob removes the crontab lines earlier versions wrote for
// a domain. The domain is compared as a whole word.
func withoutLegacyRenewalJob(crontab, domain string) (string, bool) {
	kept := []string{}
	removed := false
	for _, line := range strings.Split(crontab, "\n") {
		fields := strings.Fields(line)
		n := len(fields)
		ours := n >= 2 && fields[n-1] == domain &&
			(strings.HasSuffix(fields[n-2], "/ssl/auto-renew.sh") ||
				strings.HasPrefix(line, "# Privycs SSL Auto-Renewal for "))
		if ours {
			removed = true
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n"), removed
}

// removeLegacyRenewalCronJob drops the entry of earlier versions from the
// gateway user's crontab. A failure leaves a job that does nothing.
func removeLegacyRenewalCronJob(domain string) {
	output, err := execCommand("crontab", "-l").Output()
	if err != nil {
		return // no crontab
	}
	rest, removed := withoutLegacyRenewalJob(string(output), domain)
	if !removed {
		return
	}
	cmd := execCommand("crontab", "-")
	cmd.Stdin = strings.NewReader(rest)
	if err := cmd.Run(); err != nil {
		logger.Warning("ssl: cannot remove the old renewal cron job of %s: %v", domain, err)
	}
}

// consoleNginxSites are the files install.sh writes for the console.
var consoleNginxSites = []string{
	"/etc/nginx/sites-available/privycs.conf",
	"/etc/nginx/conf.d/privycs.conf",
}

const (
	placeholderCertPath = "/etc/ssl/certs/ssl-cert-snakeoil.pem"
	placeholderKeyPath  = "/etc/ssl/private/ssl-cert-snakeoil.key"
)

// activateConsoleCertificate makes nginx serve the current certificate of a
// lineage: a console still on the self-signed placeholder of the installer is
// switched over, and nginx is reloaded, because it keeps a renewed
// certificate's predecessor in memory until then.
func activateConsoleCertificate(lineage string) error {
	if err := webAccessRootIO(); err != nil {
		return err
	}
	live := getDefaultSSLConfig().Certbot.LiveDir
	helper := &SSLCertificateHelper{}
	for _, site := range consoleNginxSites {
		if _, err := os.Stat(site); err != nil {
			continue
		}
		data, err := rootReadFile(site)
		if err != nil {
			return err
		}
		old := string(data)
		if !strings.Contains(old, placeholderCertPath) {
			continue
		}
		cert, err := helper.parseCertificateFile(live + "/" + lineage + "/cert.pem")
		if err != nil {
			return err
		}
		if name := nginxServerName(old); name == "" || cert.VerifyHostname(name) != nil {
			return fmt.Errorf("the console is served as %q, which this certificate does not cover", name)
		}
		updated := strings.NewReplacer(
			placeholderCertPath, live+"/"+lineage+"/fullchain.pem",
			placeholderKeyPath, live+"/"+lineage+"/privkey.pem",
		).Replace(old)
		if err := rootWriteFile(site, []byte(updated)); err != nil {
			return err
		}
		if out, err := execCommand("sudo", "nginx", "-t").CombinedOutput(); err != nil {
			if rerr := rootWriteFile(site, data); rerr != nil {
				logger.Error("ssl: cannot restore %s: %v", site, rerr)
			}
			return fmt.Errorf("nginx rejected the certificate: %s", strings.TrimSpace(string(out)))
		}
	}
	if out, err := execCommand("sudo", "systemctl", "reload", "nginx").CombinedOutput(); err != nil {
		return fmt.Errorf("nginx could not be reloaded: %v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// nginxServerName returns the first real server_name of an nginx file.
func nginxServerName(conf string) string {
	for _, line := range strings.Split(conf, "\n") {
		fields := strings.Fields(strings.TrimSuffix(strings.TrimSpace(line), ";"))
		if len(fields) >= 2 && fields[0] == "server_name" && fields[1] != "_" {
			return fields[1]
		}
	}
	return ""
}

package main

import (
	"context"
	"sort"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ipsecCredFiles are file names (without extension) in the site's swanctl
// directories: caNames in x509ca, certNames in x509 and private.
type ipsecCredFiles struct{ caNames, certNames []string }

// ipsecCredFilesOfCA lists the files a CA and its certificates have on the
// site, leaving out names that another CA or its certificates use as well.
func (g *Gateway) ipsecCredFilesOfCA(ctx context.Context, agentID string, caID int) (ipsecCredFiles, error) {
	rows, err := repository.NewIPSecSQL(g.dbManager.GetDB()).ListSiteCredentialNamesRows(ctx, agentID)
	if err != nil {
		return ipsecCredFiles{}, err
	}
	defer func() { _ = rows.Close() }()

	own, others := map[bool]map[string]bool{true: {}, false: {}}, map[bool]map[string]bool{true: {}, false: {}}
	for rows.Next() {
		var id int
		var isCA bool
		var name string
		if err := rows.Scan(&id, &isCA, &name); err != nil {
			return ipsecCredFiles{}, err
		}
		target := others
		if id == caID {
			target = own
		}
		if name != "" {
			target[isCA][services.SanitizeCertName(name)] = true
		}
	}
	if err := rows.Err(); err != nil {
		return ipsecCredFiles{}, err
	}
	only := func(isCA bool) []string {
		names := []string{}
		for name := range own[isCA] {
			if !others[isCA][name] {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		return names
	}
	return ipsecCredFiles{caNames: only(true), certNames: only(false)}, nil
}

// removeIPSecCredFiles deletes the files of a deleted CA from its site. The CA
// is gone from the database already, so a failure is logged, not returned.
func (g *Gateway) removeIPSecCredFiles(agentID, caName string, files ipsecCredFiles) {
	if len(files.caNames)+len(files.certNames) == 0 {
		return
	}
	if _, err := g.SendCommandAndWait(agentID, "ipsec_remove_creds", map[string]interface{}{
		"ca_names": files.caNames, "cert_names": files.certNames,
	}, ipsecCommandTimeout); err != nil {
		logger.Warning("IPSec CA %q deleted, but its certificate and key files are still on %s: %v", caName, agentID, err)
	}
}

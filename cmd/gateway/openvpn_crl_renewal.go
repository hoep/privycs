package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// OpenVPN CRL renewal.
//
// A CRL has a next-update date. OpenVPN servers with crl-verify must always
// have a current one, and nothing renewed them: CRLs written when a server
// was created ran out after their validity, and the query for expired CRLs
// (GetCAsWithExpiredCRL) had no caller.
//
// Every openvpnCRLRenewalInterval the gateway republishes (publishOpenVPNCRL)
// the CRL of every CA that has interfaces and whose CRL expires within
// openvpnCRLRenewBefore, or that has no CRL published by the gateway yet (a
// CRL a site generated itself, with an expiry the gateway does not know).
// Sites refuse a CRL their server's CA did not sign, so this cannot lock a
// server out.

// openvpnCRLUnsignableLogged remembers the CAs already reported as unable
// to sign CRLs during this run of the gateway.
var openvpnCRLUnsignableLogged sync.Map

const (
	openvpnCRLRenewalInterval = 6 * time.Hour
	openvpnCRLRenewBefore     = 30 * 24 * time.Hour
	openvpnCRLRenewalFirstRun = 5 * time.Minute
)

// openvpnCRLNeedsRenewal reports whether ca's CRL should be republished now.
func openvpnCRLNeedsRenewal(ca OpenVPNCA, now time.Time) bool {
	if ca.InterfaceCount == 0 {
		return false
	}
	if ca.CRL == nil || *ca.CRL == "" || ca.CRLNextUpdate == nil {
		return true
	}
	return ca.CRLNextUpdate.Before(now.Add(openvpnCRLRenewBefore))
}

// renewOpenVPNCRLs republishes every CRL that needs it and returns how many
// were renewed and how many failed (a failure is retried on the next run).
func (g *Gateway) renewOpenVPNCRLs(ctx context.Context) (renewed, failed int) {
	// GetAll caps a page at 1000 (a larger limit silently becomes 100).
	repo := NewOpenVPNCARepository(g.dbManager.GetDB())
	var cas []OpenVPNCA
	for offset := 0; ; offset += 1000 {
		page, _, err := repo.GetAll(ctx, &OpenVPNCAListFilters{Limit: 1000, Offset: offset})
		if err != nil {
			logger.Warning("[OpenVPN CRL] renewal: listing CAs failed: %v", err)
			return 0, 0
		}
		cas = append(cas, page...)
		if len(page) < 1000 {
			break
		}
	}
	now := time.Now()
	for _, ca := range cas {
		if !openvpnCRLNeedsRenewal(ca, now) {
			continue
		}
		if err := g.publishOpenVPNCRL(ctx, ca.ID); err != nil {
			if errors.Is(err, errOpenVPNCANoCRLSign) {
				// Cannot be fixed by retrying: note it once per start, not
				// every run.
				if _, seen := openvpnCRLUnsignableLogged.LoadOrStore(ca.ID, true); !seen {
					logger.Info("[OpenVPN CRL] CA %d (%s) cannot sign revocation lists; its servers do not check revocations", ca.ID, ca.Name)
				}
				continue
			}
			failed++
			logger.Warning("[OpenVPN CRL] renewal of CA %d (%s) not complete: %v", ca.ID, ca.Name, err)
			continue
		}
		renewed++
	}
	if renewed+failed > 0 {
		logger.Info("[OpenVPN CRL] renewal: %d renewed, %d to retry", renewed, failed)
	}
	return renewed, failed
}

// startOpenVPNCRLRenewalWorker runs renewOpenVPNCRLs shortly after start and
// then every openvpnCRLRenewalInterval. It changes sites, so it never runs
// inside tests.
func (g *Gateway) startOpenVPNCRLRenewalWorker() {
	if testing.Testing() {
		return
	}
	timer := time.NewTimer(openvpnCRLRenewalFirstRun)
	defer timer.Stop()
	for range timer.C {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		g.renewOpenVPNCRLs(ctx)
		cancel()
		timer.Reset(openvpnCRLRenewalInterval)
	}
}

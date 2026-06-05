package services

// IPSec interface partial-update "effective config" merge extracted from
// cmd/gateway's HandleUpdateIPSecInterface. A partial PUT carries only the
// changed fields; the agent must receive the FULL effective config (merged
// req + existing), not just the delta, or nil/empty optional fields would wipe
// out existing values. Pure; the DB read, subnet/port validation, IPSec sanity
// check, agent command send, and DB persist all stay in the handler.
//
// Semantics are POINTER-based (use the request value when SET, else keep the
// existing DB value), distinct from the WireGuard update's zero-value semantics:
//   - *string fields: use *req when req != nil, else the existing string
//   - []string fields: use req when len(req) > 0, else the existing slice
// plus the one special case: an unset IPv6 pool is auto-derived from the
// effective IPv4 pool (services.GenerateIPv6PoolFromIPv4), exactly as the
// original did and in the same order (IPv4 effective value computed first).

// IPSecUpdateInput is the request side of the merge (the partial PUT).
type IPSecUpdateInput struct {
	VirtualIPPool     *string
	VirtualIPPoolIPv6 *string
	LocalID           *string
	RemoteID          *string
	IKELifetime       *string
	ESPLifetime       *string
	DPDDelay          *string
	DPDTimeout        *string
	PushDNS           []string
	IKEProposals      []string
	ESPProposals      []string
	LocalAddrs        []string
	RemoteAddrs       []string
	LocalTS           []string
	RemoteTS          []string
}

// IPSecExistingConfig is the existing-DB side of the merge.
type IPSecExistingConfig struct {
	VirtualIPPool     *string
	VirtualIPPoolIPv6 *string
	LocalID           *string
	RemoteID          *string
	IKELifetime       *string
	ESPLifetime       *string
	DPDDelay          *string
	DPDTimeout        *string
	PushDNS           []string
	IKEProposals      []string
	ESPProposals      []string
	LocalAddrs        []string
	RemoteAddrs       []string
	LocalTS           []string
	RemoteTS          []string
}

// IPSecEffectiveConfig is the merged result the handler feeds to the IPSec
// sanity check and the ipsec_update_interface agent command.
type IPSecEffectiveConfig struct {
	PoolAddrs     string
	PoolAddrsIPv6 string
	LocalID       string
	RemoteID      string
	IKELifetime   string
	ESPLifetime   string
	DPDDelay      string
	DPDTimeout    string
	DNS           []string
	IKEProposals  []string
	ESPProposals  []string
	LocalAddrs    []string
	RemoteAddrs   []string
	LocalTS       []string
	RemoteTS      []string
}

// ComputeEffectiveIPSecConfig merges the partial-update request with the existing
// config, byte-identically to the original inline block.
func ComputeEffectiveIPSecConfig(in IPSecUpdateInput, ex IPSecExistingConfig) IPSecEffectiveConfig {
	eff := IPSecEffectiveConfig{
		PoolAddrs:    effStringOr(ex.VirtualIPPool, in.VirtualIPPool),
		LocalID:      effStringOr(ex.LocalID, in.LocalID),
		RemoteID:     effStringOr(ex.RemoteID, in.RemoteID),
		IKELifetime:  effStringOr(ex.IKELifetime, in.IKELifetime),
		ESPLifetime:  effStringOr(ex.ESPLifetime, in.ESPLifetime),
		DPDDelay:     effStringOr(ex.DPDDelay, in.DPDDelay),
		DPDTimeout:   effStringOr(ex.DPDTimeout, in.DPDTimeout),
		DNS:          effSliceOr(ex.PushDNS, in.PushDNS),
		IKEProposals: effSliceOr(ex.IKEProposals, in.IKEProposals),
		ESPProposals: effSliceOr(ex.ESPProposals, in.ESPProposals),
		LocalAddrs:   effSliceOr(ex.LocalAddrs, in.LocalAddrs),
		RemoteAddrs:  effSliceOr(ex.RemoteAddrs, in.RemoteAddrs),
		LocalTS:      effSliceOr(ex.LocalTS, in.LocalTS),
		RemoteTS:     effSliceOr(ex.RemoteTS, in.RemoteTS),
	}

	// IPv6 pool: explicit request wins; else keep existing; else auto-derive
	// from the (already-resolved) effective IPv4 pool. Order matters and matches
	// the original (PoolAddrs computed above, before this).
	eff.PoolAddrsIPv6 = effPtrToString(ex.VirtualIPPoolIPv6)
	if in.VirtualIPPoolIPv6 != nil {
		eff.PoolAddrsIPv6 = *in.VirtualIPPoolIPv6
	} else if eff.PoolAddrsIPv6 == "" && eff.PoolAddrs != "" {
		eff.PoolAddrsIPv6 = GenerateIPv6PoolFromIPv4(eff.PoolAddrs)
	}

	return eff
}

// effPtrToString mirrors cmd/gateway's ptrToString: nil -> "", else *s.
func effPtrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// effStringOr returns *req when req is set, otherwise the existing string value.
func effStringOr(existing, req *string) string {
	if req != nil {
		return *req
	}
	return effPtrToString(existing)
}

// effSliceOr returns req when non-empty, otherwise the existing slice.
func effSliceOr(existing, req []string) []string {
	if len(req) > 0 {
		return req
	}
	return existing
}

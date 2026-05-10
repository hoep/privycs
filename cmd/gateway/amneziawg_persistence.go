package main

import (
	"encoding/json"
	"fmt"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// serializeObfuscationConfig prepares the AWG-config payload for the
// `obfuscation_config JSONB` column on wireguard_interfaces.
//
// Returns:
//
//	nil, nil   when ObfuscationEnabled=false (DB stores SQL NULL — matches
//	           pre-AWG behaviour byte-for-byte).
//	[]byte, nil when ObfuscationEnabled=true and config is valid (DB
//	           stores the JSONB-encoded shape).
//	nil, error when caller's request is internally inconsistent (toggle
//	           on without config, or config out of spec ranges) — handler
//	           must return 400 BadRequest.
//
// Validation lives on AWGObfuscationConfig.Validate() in entities; this
// helper just routes the call. Keeping it in one place means every DB
// write path uses identical semantics — no chance of one writer storing
// `false / null` and another `true / null` (which would be ambiguous).
func serializeObfuscationConfig(enabled bool, cfg *entities.AWGObfuscationConfig) ([]byte, error) {
	if !enabled {
		// Toggle off — store NULL regardless of what the caller sent in
		// cfg. This deliberately ignores stale config values so toggling
		// off truly resets the interface to vanilla-WG semantics.
		return nil, nil
	}
	if cfg == nil {
		return nil, fmt.Errorf("obfuscation_enabled=true requires obfuscation_config")
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid obfuscation_config: %w", err)
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		// Practically unreachable for our struct shape — but a defensive
		// check is cheaper than debugging a corrupt JSONB row.
		return nil, fmt.Errorf("marshal obfuscation_config: %w", err)
	}
	return raw, nil
}

// serializeObfuscationOverrides prepares the per-peer override payload
// for the `obfuscation_overrides JSONB` column on wireguard_peers.
// Stores SQL NULL when the override is empty (peer inherits the
// interface default), or the JSONB-encoded {jc,jmin,jmax} subset.
//
// Per AmneziaWG specification only Jc/Jmin/Jmax may differ between the
// interface and an individual peer. The custom UnmarshalJSON on
// AWGPeerObfuscationOverrides has already rejected any other AWG field
// at decode time, so by the time we reach this helper the input shape
// is guaranteed valid.
func serializeObfuscationOverrides(overrides *entities.AWGPeerObfuscationOverrides) ([]byte, error) {
	if overrides == nil || overrides.IsEmpty() {
		return nil, nil
	}
	if err := overrides.Validate(); err != nil {
		return nil, fmt.Errorf("invalid obfuscation_overrides: %w", err)
	}
	raw, err := json.Marshal(overrides)
	if err != nil {
		return nil, fmt.Errorf("marshal obfuscation_overrides: %w", err)
	}
	return raw, nil
}

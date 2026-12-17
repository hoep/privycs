package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ipsecDurationUnits are the strongSwan duration suffixes, in seconds.
var ipsecDurationUnits = map[byte]int{'s': 1, 'm': 60, 'h': 3600, 'd': 86400}

// normalizeIPSecDuration rewrites a strongSwan duration ("45s", "30m", "4h",
// "1d" or plain seconds) to plain seconds ("45"). The interface's timer
// columns (ike_lifetime, esp_lifetime, dpd_delay, dpd_timeout) are integer
// seconds, while the console sends them with a unit, as its placeholders
// show: "45s" reached the site and then failed the database write, leaving
// the site changed and the console unchanged. Plain seconds are what the
// database stores and what swanctl reads as seconds. An empty value means
// "not set" and becomes nil.
func normalizeIPSecDuration(field string, value **string) error {
	if *value == nil {
		return nil
	}
	raw := strings.ToLower(strings.TrimSpace(**value))
	if raw == "" {
		*value = nil
		return nil
	}
	multiplier := 1
	if unit, ok := ipsecDurationUnits[raw[len(raw)-1]]; ok {
		multiplier = unit
		raw = raw[:len(raw)-1]
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > (1<<31-1)/multiplier {
		return fmt.Errorf("%s: %q is not a duration; use seconds or a number with s, m, h or d (for example 30s or 4h)", field, **value)
	}
	seconds := strconv.Itoa(n * multiplier)
	*value = &seconds
	return nil
}

// normalizeIPSecTimers applies normalizeIPSecDuration to an interface's four
// timer fields and returns the first error.
func normalizeIPSecTimers(ikeLifetime, espLifetime, dpdDelay, dpdTimeout **string) error {
	for _, f := range []struct {
		name  string
		value **string
	}{
		{"ike_lifetime", ikeLifetime}, {"esp_lifetime", espLifetime},
		{"dpd_delay", dpdDelay}, {"dpd_timeout", dpdTimeout},
	} {
		if err := normalizeIPSecDuration(f.name, f.value); err != nil {
			return err
		}
	}
	return nil
}

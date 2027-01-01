package main

import "strings"

// maxIPSecSelectors is the most traffic selectors an IKEv2 TS payload can
// carry: their number is a single byte (RFC 7296, 3.13). strongSwan does not
// check it. With 305 it writes 49 in front of 305 entries, reports the
// connection as established, and the client cannot read the answer.
const maxIPSecSelectors = 255

// limitIPSecSelectors shortens the selectors of a client whose excluded
// networks leave more than an answer can carry. IPv6 goes first, because one
// excluded /64 alone costs up to 64 entries; IPv4 follows only if that is not
// enough. The family is then sent as a whole, as for clients without excluded
// networks, and left out for IPv6 when the interface has no IPv6.
// Apple profiles also list the excluded networks themselves.
func limitIPSecSelectors(localTS []string, interfaceHasV6 bool) []string {
	if len(localTS) <= maxIPSecSelectors {
		return localTS
	}
	var v4, v6 []string
	for _, ts := range localTS {
		if !strings.Contains(ts, ":") {
			v4 = append(v4, ts)
		}
	}
	if interfaceHasV6 {
		v6 = []string{"::/0"}
	}
	if len(v4)+len(v6) > maxIPSecSelectors {
		v4 = []string{"0.0.0.0/0"}
	}
	return append(v4, v6...)
}

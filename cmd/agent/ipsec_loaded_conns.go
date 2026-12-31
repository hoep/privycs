package main

import (
	"sort"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// The console's IPsec status was only what the last start or stop button
// wrote: after a reboot it showed "active" for an interface strongSwan had not
// loaded, and "inactive" for one it had. The SA monitor now also reports which
// connections strongSwan has loaded, whenever that changes and on the first
// poll after each (re)connect, so the gateway can show what the site runs.

// parseLoadedConns returns the connection names in `swanctl --list-conns`
// output: the unindented lines, "name: IKEv2, ...".
func parseLoadedConns(out string) []string {
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if line == "" || line[0] == ' ' || line[0] == '\t' {
			continue
		}
		if i := strings.Index(line, ":"); i > 0 {
			names = append(names, line[:i])
		}
	}
	sort.Strings(names)
	return names
}

// reportLoadedConns sends ipsec_loaded_conns when the loaded set changed or
// has not been sent by this monitor yet. strongSwan not running means none.
func (m *ipsecSAMonitor) reportLoadedConns() {
	out, err := execCommand("swanctl", "--list-conns").Output() // #nosec G204
	var names []string
	if err == nil {
		names = parseLoadedConns(string(out))
	}
	key := strings.Join(names, ",")
	if m.loadedSent && key == m.lastLoaded {
		return
	}
	if names == nil {
		names = []string{}
	}
	msg := GatewayMessage{
		Type:      "ipsec_loaded_conns",
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"connections": names, "strongswan_running": err == nil},
	}
	if serr := m.agent.sendMessage(msg); serr != nil {
		logger.Debug("IPSec: loaded connections not sent: %v", serr)
		return
	}
	m.lastLoaded, m.loadedSent = key, true
}

// reportLiveClients sends once per connection who is connected right now. The
// connect and disconnect events of the time without a connection are lost; with
// the list the gateway notices the clients that left meanwhile.
func (m *ipsecSAMonitor) reportLiveClients(sas map[string]*ipsecSAState) {
	if m.liveSent {
		return
	}
	clients := make([]map[string]string, 0, len(sas))
	for _, sa := range sas {
		clients = append(clients, map[string]string{"connection_name": sa.ConnectionName, "remote_id": sa.RemoteID})
	}
	if err := m.agent.sendMessage(GatewayMessage{
		Type:      "ipsec_live_clients",
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"clients": clients},
	}); err != nil {
		logger.Debug("IPSec: connected clients not sent: %v", err)
		return
	}
	m.liveSent = true
}

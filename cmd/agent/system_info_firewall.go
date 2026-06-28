package main

// FirewallSystemInfo represents firewall system information
type FirewallSystemInfo struct {
	IptablesActive  bool `json:"iptables_active"`
	Ip6tablesActive bool `json:"ip6tables_active"`
}

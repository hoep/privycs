package services

import (
	"reflect"
	"testing"
)

// Pins the field order and the optional-field omissions of the iptables command
// builder: -s, -d, -p (skipped for "" and "all"), --dport (skipped for 0),
// -m comment, then -j <action> last.
func TestConvertRulesToIptablesCommands(t *testing.T) {
	cases := []struct {
		name string
		in   []FirewallRule
		want []string
	}{
		{
			name: "full rule -- all fields in order",
			in: []FirewallRule{{
				Chain: "FORWARD", SourceIP: "10.0.0.1", DestinationCIDR: "10.1.0.0/24",
				Protocol: "tcp", DestinationPort: 443, Comment: "web", Action: "ACCEPT",
			}},
			want: []string{`iptables -A FORWARD -s 10.0.0.1 -d 10.1.0.0/24 -p tcp --dport 443 -m comment --comment "web" -j ACCEPT`},
		},
		{
			name: "minimal -- only chain + action",
			in:   []FirewallRule{{Chain: "INPUT", Action: "DROP"}},
			want: []string{"iptables -A INPUT -j DROP"},
		},
		{
			name: `protocol "all" is omitted`,
			in:   []FirewallRule{{Chain: "FORWARD", Protocol: "all", Action: "ACCEPT"}},
			want: []string{"iptables -A FORWARD -j ACCEPT"},
		},
		{
			name: "zero dport is omitted, empty source/dest omitted",
			in:   []FirewallRule{{Chain: "OUTPUT", Protocol: "udp", DestinationPort: 0, Action: "ACCEPT"}},
			want: []string{"iptables -A OUTPUT -p udp -j ACCEPT"},
		},
		{
			name: "multiple rules preserve order",
			in: []FirewallRule{
				{Chain: "FORWARD", SourceIP: "10.0.0.1", Action: "ACCEPT"},
				{Chain: "FORWARD", DestinationCIDR: "0.0.0.0/0", Action: "DROP"},
			},
			want: []string{
				"iptables -A FORWARD -s 10.0.0.1 -j ACCEPT",
				"iptables -A FORWARD -d 0.0.0.0/0 -j DROP",
			},
		},
		{
			name: "empty input -> nil",
			in:   []FirewallRule{},
			want: nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ConvertRulesToIptablesCommands(c.in)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("ConvertRulesToIptablesCommands() =\n %#v\n want\n %#v", got, c.want)
			}
		})
	}
}

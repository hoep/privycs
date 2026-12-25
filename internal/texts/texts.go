// Package texts translates what the server says to people: the messages of its
// API, its notifications and its e-mails.
//
// The server itself speaks English; a text is its own key. "{0}", "{1}", ...
// stand for the values that the format string of the source fills in, so a
// finished message is recognized by its pattern. The console uses the same
// files (frontend/src/i18n/server.js) and must read them the same way:
// cases.json is tested on both sides.
package texts

import (
	"embed"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

//go:embed locales/*.json
var files embed.FS

// words are values of messages that are translated as well.
var words = []string{
	"info", "success", "warning", "critical", "error",
	"enabled", "disabled", "activated", "deactivated", "unknown", "down", "inactive", "failed", "stopped",
	"connectivity", "certificate_expiry", "health_alerts", "maintenance", "peer_status", "security_alerts", "server_status", "vpn_changes",
	"CPU usage", "Memory usage", "Disk usage",
	"Severity", "Category", "Type", "Source", "Time",
	"SMTP server", "Encryption", "From",
	"Hourly digest", "Daily digest", "Weekly digest",
	"Latency to the gateway", "Packet loss to the gateway",
	" from IP {0}",
	// What is done, in "Could not {0}" and similar.
	"the registration form", "command timeout after {0}", "start", "stop", "restart", "reload", "create", "update",
	"delete", "load", "enable", "disable", "add the site to the group", "remove the site from the group",
	"create the agent group", "save the agent group", "delete the agent group", "create the network", "save the network",
	"delete the network", "save the network group", "delete the network group", "create the route assignment",
	"save the route assignment", "create the route template", "save the route template", "delete the route template",
}

const maxDepth = 4 // a message in a message

var (
	place     = regexp.MustCompile(`\{(\d+)(?:\|([^|{}]*)\|([^|{}]*))?\}`)
	mu        sync.Mutex
	languages = map[string]*catalog{}
)

type pattern struct {
	re           *regexp.Regexp
	start, end   string // literal text, to pass over most patterns quickly
	literals     int
	places       []int
	key, meaning string
}

type catalog struct {
	french   bool
	texts    map[string]string
	patterns []pattern
}

func load(language string) *catalog {
	mu.Lock()
	defer mu.Unlock()
	if c, ok := languages[language]; ok {
		return c
	}
	languages[language] = nil
	raw, err := files.ReadFile("locales/" + language + ".json")
	if err != nil {
		return nil
	}
	c := &catalog{french: language == "fr"}
	if json.Unmarshal(raw, &c.texts) != nil {
		return nil
	}
	for key, meaning := range c.texts {
		if p, ok := newPattern(key, meaning); ok {
			c.patterns = append(c.patterns, p)
		}
	}
	// The most specific one first.
	sort.Slice(c.patterns, func(i, j int) bool {
		a, b := c.patterns[i], c.patterns[j]
		return a.literals > b.literals || a.literals == b.literals && a.key < b.key
	})
	languages[language] = c
	return c
}

func newPattern(key, meaning string) (pattern, bool) {
	found := place.FindAllStringSubmatchIndex(key, -1)
	if len(found) == 0 {
		return pattern{}, false
	}
	p := pattern{key: key, meaning: meaning}
	var expr strings.Builder
	at := 0
	for _, m := range found {
		expr.WriteString(regexp.QuoteMeta(key[at:m[0]]) + "(.*?)")
		p.literals += m[0] - at
		n, _ := strconv.Atoi(key[m[2]:m[3]])
		p.places = append(p.places, n)
		at = m[1]
	}
	expr.WriteString(regexp.QuoteMeta(key[at:]))
	p.literals += len(key) - at
	p.start, p.end = key[:found[0][0]], key[at:]
	p.re = regexp.MustCompile("(?s)^" + expr.String() + "$")
	return p, true
}

// Translate returns the message in the language, or as it is when the language
// or the message is not known.
func Translate(language, text string) string {
	if language == "" || language == "en" || text == "" {
		return text
	}
	if c := load(language); c != nil {
		if translated, ok := c.translate(text, 0); ok {
			return translated
		}
	}
	return text
}

func (c *catalog) translate(text string, depth int) (string, bool) {
	if meaning, ok := c.texts[text]; ok {
		return meaning, true
	}
	if depth == maxDepth || !strings.Contains(text, " ") {
		return text, false
	}
	orSame := func(s string) string { t, _ := c.translate(s, depth+1); return t }
	for _, p := range c.patterns {
		if !strings.HasPrefix(text, p.start) || !strings.HasSuffix(text, p.end) {
			continue
		}
		if m := p.re.FindStringSubmatch(text); m != nil {
			values := map[int]string{}
			for i, n := range p.places {
				values[n] = orSame(m[i+1])
			}
			return c.fill(p.meaning, values), true
		}
	}
	// Several sentences, or a reason after what failed.
	for _, between := range []string{"\n", ". ", "; "} {
		first, rest, found := strings.Cut(text, between)
		if !found {
			continue
		}
		if between == ". " {
			first += "."
			between = " "
		}
		a, okA := c.translate(first, depth+1)
		b, okB := c.translate(rest, depth+1)
		if okA || okB {
			return a + between + b, true
		}
	}
	if first, rest, found := strings.Cut(text, ": "); found {
		if a, ok := c.texts[first]; ok {
			return a + ": " + orSame(rest), true
		}
	}
	return text, false
}

// fill puts the values into a translation: "{0}", or one of two words by the
// number, "{0|peer|peers}".
func (c *catalog) fill(meaning string, values map[int]string) string {
	return place.ReplaceAllStringFunc(meaning, func(found string) string {
		m := place.FindStringSubmatch(found)
		n, _ := strconv.Atoi(m[1])
		if !strings.Contains(found, "|") {
			return values[n]
		}
		if v := values[n]; v == "1" || v == "" || v == "y" || c.french && v == "0" {
			return m[2]
		}
		return m[3]
	})
}

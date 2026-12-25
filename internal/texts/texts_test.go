package texts

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func locales(t *testing.T) map[string]map[string]string {
	paths, _ := filepath.Glob("locales/*.json")
	if len(paths) == 0 {
		t.Fatal("no locales")
	}
	all := map[string]map[string]string{}
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		texts := map[string]string{}
		if err := json.Unmarshal(raw, &texts); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		all[strings.TrimSuffix(filepath.Base(p), ".json")] = texts
	}
	return all
}

// Every text of the source has a translation in every language, and there is
// none for a text that is gone. TEXTS_OUT=<file> writes the texts of the source.
func TestEveryTextIsTranslated(t *testing.T) {
	found := collect(t, "../..")
	if out := os.Getenv("TEXTS_OUT"); out != "" {
		raw, _ := json.MarshalIndent(found, "", " ")
		if err := os.WriteFile(out, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for language, texts := range locales(t) {
		var missing, old []string
		for k, where := range found {
			if texts[k] == "" {
				missing = append(missing, where+": "+k)
			}
		}
		for k := range texts {
			if _, ok := found[k]; !ok {
				old = append(old, k)
			}
		}
		sort.Strings(missing)
		sort.Strings(old)
		if len(missing) > 0 {
			t.Errorf("locales/%s.json lacks %d texts:\n%s", language, len(missing), strings.Join(missing[:min(len(missing), 20)], "\n"))
		}
		if len(old) > 0 {
			t.Errorf("locales/%s.json has %d texts that the source no longer has:\n%s", language, len(old), strings.Join(old[:min(len(old), 20)], "\n"))
		}
	}
}

func TestTranslationsUseOnlyTheValuesOfTheText(t *testing.T) {
	for language, texts := range locales(t) {
		for k, meaning := range texts {
			for _, m := range place.FindAllStringSubmatch(meaning, -1) {
				if !strings.Contains(k, "{"+m[1]+"}") {
					t.Errorf("%s: %q uses {%s}, which %q does not have", language, meaning, m[1], k)
				}
			}
		}
	}
}

// The console has the same cases: frontend/src/i18n/server.spec.js.
func TestTranslate(t *testing.T) {
	raw, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Texts map[string]string `json:"texts"`
		Cases []struct{ Text, French, Want string }
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	build := func(french bool) *catalog {
		c := &catalog{french: french, texts: data.Texts}
		for k, meaning := range data.Texts {
			if p, ok := newPattern(k, meaning); ok {
				c.patterns = append(c.patterns, p)
			}
		}
		sort.Slice(c.patterns, func(i, j int) bool { return c.patterns[i].literals > c.patterns[j].literals })
		return c
	}
	for _, tc := range data.Cases {
		if got, _ := build(false).translate(tc.Text, 0); got != tc.Want {
			t.Errorf("%q: got %q, want %q", tc.Text, got, tc.Want)
		}
		if tc.French != "" {
			if got, _ := build(true).translate(tc.Text, 0); got != tc.French {
				t.Errorf("French %q: got %q, want %q", tc.Text, got, tc.French)
			}
		}
	}
}

func TestTranslateLeavesTheUnknownAlone(t *testing.T) {
	for _, language := range []string{"", "en", "xx", "../de", "de"} {
		if got := Translate(language, "zzz never said this"); got != "zzz never said this" {
			t.Errorf("%q: %q", language, got)
		}
	}
	if got := Translate("de", "Privycs notification"); got == "Privycs notification" {
		t.Error("German is not used")
	}
}

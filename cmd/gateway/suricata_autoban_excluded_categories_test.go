package main

import (
	"os"
	"strings"
	"testing"
)

// Auto-ban category deny list (migration 20261008120000).
//
// p2suriautoservConfig mirrors the live configuration of every agent when this
// was written: auto-ban on, all four severities enabled, allow list empty. Under
// that configuration a ping ("Misc activity") was banned 82 times.

func TestAutoBanExcluded_DefaultDenyListBlocksMiscActivity(t *testing.T) {
	svc := &SuricataAutoBanService{}
	config := p2suriautoservConfig(true) // AutoBanExcludedCategories unset

	for _, category := range []string{"Misc activity", "Not Suspicious Traffic"} {
		alert := p2suriautoservAlert("GPL ICMP PING *NIX", 2100366, "medium", category)
		shouldBan, reason := svc.ShouldTriggerAutoBan(alert, config)
		if shouldBan {
			t.Errorf("category %q: expected no ban under the default deny list, reason=%q", category, reason)
		}
		if !strings.Contains(reason, "excluded") {
			t.Errorf("category %q: reason should name the exclusion, got %q", category, reason)
		}
	}
}

func TestAutoBanExcluded_OtherCategoriesStillBanned(t *testing.T) {
	svc := &SuricataAutoBanService{}
	config := p2suriautoservConfig(true)

	alert := p2suriautoservAlert("ET DROP Dshield Block Listed Source", 2402000, "medium", "Misc Attack")
	if shouldBan, reason := svc.ShouldTriggerAutoBan(alert, config); !shouldBan {
		t.Errorf("Misc Attack must still be banned, reason=%q", reason)
	}
}

func TestAutoBanExcluded_EmptyListExcludesNothing(t *testing.T) {
	svc := &SuricataAutoBanService{}
	config := p2suriautoservConfig(true)
	config.AutoBanExcludedCategories = `[]`

	alert := p2suriautoservAlert("GPL ICMP PING *NIX", 2100366, "medium", "Misc activity")
	if shouldBan, reason := svc.ShouldTriggerAutoBan(alert, config); !shouldBan {
		t.Errorf("an explicit [] must restore banning, reason=%q", reason)
	}
}

func TestAutoBanExcluded_MatchIgnoresCaseAndSpace(t *testing.T) {
	if _, ok := autoBanCategoryExcluded("Misc activity", `["  misc ACTIVITY "]`); !ok {
		t.Error("expected a case- and whitespace-insensitive match")
	}
}

func TestAutoBanExcluded_CorruptListExcludesNothing(t *testing.T) {
	// A corrupt row must not silently switch banning off.
	if _, ok := autoBanCategoryExcluded("Misc Attack", `not json`); ok {
		t.Error("a list that does not parse must exclude nothing")
	}
}

func TestAutoBanExcluded_EmptyCategoryNeverExcluded(t *testing.T) {
	if _, ok := autoBanCategoryExcluded("", `[""]`); ok {
		t.Error("an alert without a category must not match")
	}
}

func TestEncodeExcludedCategories(t *testing.T) {
	got := encodeExcludedCategories([]string{" Misc activity ", "", "misc activity", "Not Suspicious Traffic"})
	want := `["Misc activity","Not Suspicious Traffic"]`
	if got != want {
		t.Errorf("encode = %s, want %s", got, want)
	}
	if got := encodeExcludedCategories(nil); got != `[]` {
		t.Errorf("encode(nil) = %s, want []", got)
	}
}

func TestDecodeExcludedCategories(t *testing.T) {
	if got := decodeExcludedCategories(""); len(got) != 2 {
		t.Errorf("unset must resolve to the two default categories, got %v", got)
	}
	if got := decodeExcludedCategories(`[]`); got == nil || len(got) != 0 {
		t.Errorf("[] must decode to an empty, non-nil list, got %#v", got)
	}
}

func TestValidateConfigUpdateRequest_ExcludedCategories(t *testing.T) {
	long := strings.Repeat("x", maxExcludedCategoryLen+1)
	many := make([]string, maxExcludedCategories+1)
	for i := range many {
		many[i] = "c"
	}
	cases := []struct {
		name string
		list []string
		ok   bool
	}{
		{"defaults", []string{"Misc activity", "Not Suspicious Traffic"}, true},
		{"empty", []string{}, true},
		{"too long", []string{long}, false},
		{"too many", many, false},
		{"control char", []string{"Misc\nactivity"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			list := c.list
			req := &SuricataConfigUpdateRequest{AgentID: "a-1", AutoBanExcludedCategories: &list}
			err := validateConfigUpdateRequest(req)
			if (err == nil) != c.ok {
				t.Errorf("ok=%v, err=%v", c.ok, err)
			}
		})
	}
}

// The default in Go must match the column default the migration sets, or a row
// written through UpsertConfig would differ from one created by the migration.
func TestDefaultExcludedCategoriesMatchesMigration(t *testing.T) {
	raw, err := os.ReadFile("../../migrations/20261008120000_suricata_autoban_excluded_categories.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "'"+defaultAutoBanExcludedCategories+"'::jsonb") {
		t.Errorf("migration default does not match defaultAutoBanExcludedCategories %s", defaultAutoBanExcludedCategories)
	}
}

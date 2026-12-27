//go:build integration

package main

import "testing"

func TestEnsureBuiltinDomainTemplates_Integration(t *testing.T) {
	_, db := newIntegrationGateway(t)
	count := func(q string) (n int) {
		t.Helper()
		if err := db.QueryRow(q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const builtin = `SELECT count(*) FROM domain_service_templates WHERE is_builtin`
	const domains = `SELECT count(*) FROM domain_service_template_domains`

	// The user's own template of the same name stays.
	if _, err := db.Exec(`INSERT INTO domain_service_templates (name, display_name) VALUES ('netflix', 'Mine')`); err != nil {
		t.Fatal(err)
	}
	ensureBuiltinDomainTemplates(db)
	if n := count(builtin); n != 23 {
		t.Fatalf("%d built-in templates, want 23", n)
	}
	if n := count(`SELECT count(*) FROM domain_service_templates WHERE name = 'netflix' AND display_name = 'Mine' AND NOT is_builtin`); n != 1 {
		t.Error("the user's template was changed")
	}
	if n := count(`SELECT count(*) FROM domain_service_templates t WHERE is_builtin AND NOT EXISTS
		(SELECT 1 FROM domain_service_template_domains d WHERE d.template_id = t.id AND d.entry_type = 'domain')`); n != 0 {
		t.Errorf("%d templates without a domain", n)
	}
	if n := count(domains + ` WHERE entry_type = 'ip_range' AND domain_pattern::inet IS NULL`); n != 0 {
		t.Errorf("%d unusable networks", n)
	}

	// Changed domains survive the next start.
	if _, err := db.Exec(`DELETE FROM domain_service_template_domains WHERE domain_pattern = 'youtube.com'`); err != nil {
		t.Fatal(err)
	}
	before := count(domains)
	ensureBuiltinDomainTemplates(db)
	if n := count(domains); n != before || count(builtin) != 23 {
		t.Errorf("second start changed the templates: %d domains, had %d", n, before)
	}
}

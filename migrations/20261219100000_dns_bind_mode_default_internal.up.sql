-- New sites' CoreDNS bound on all interfaces by default ('all'), so on hosts
-- with a public IP it answered recursive queries from anywhere on :5353. The
-- gateway now inserts the global bind mode; this default covers any other
-- insert. Existing rows are left as they are.
ALTER TABLE dns_configurations ALTER COLUMN bind_mode SET DEFAULT 'internal';

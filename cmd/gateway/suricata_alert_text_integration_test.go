//go:build integration

package main

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// An alert whose traffic fields carry a NUL byte failed to store on
// PostgreSQL ("invalid byte sequence for encoding UTF8: 0x00") and was lost.
func TestSuricataRecordAlert_NULByteStoresOnRealDatabase(t *testing.T) {
	_, db := newIntegrationGateway(t)
	if _, err := db.Exec(`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ('agent-it', 'nul-host')`); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	repo := NewSuricataRepository(func() *sql.DB { return db })
	alert := &SuricataAlert{
		AlertID: "it-nul-1", AgentID: "agent-it", Timestamp: time.Now(), EventType: "alert",
		SrcIP: "192.0.2.1", DestIP: "192.0.2.2", Proto: "TCP", Signature: "test",
		HTTPURL: "/x\x00y", HTTPUserAgent: "ua\x00", PayloadPrintable: "GET \x00",
		Metadata: `{"http":{"url":"/x\u0000y"}}`,
	}
	if err := repo.RecordAlert(context.Background(), alert); err != nil {
		t.Fatalf("record alert: %v", err)
	}
	var url, meta string
	if err := db.QueryRow(`SELECT http_url, metadata::text FROM suricata_alerts WHERE alert_id = 'it-nul-1'`).Scan(&url, &meta); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if url != "/xy" {
		t.Fatalf("stored url %q", url)
	}
}

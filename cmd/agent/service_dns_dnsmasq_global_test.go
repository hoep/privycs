package main

import (
	"strings"
	"testing"
)

func TestDnsmasqGlobalRecordLines(t *testing.T) {
	recs := []GlobalInternalDNSRecord{
		{Hostname: "files", IP: "192.168.40.10", Type: "A", Domain: "privycs.internal"},
		{Hostname: "nas", IP: "fd00::5", Type: "AAAA"},               // no domain: every suffix
		{Hostname: "", IP: "10.0.0.1"},                               // no name: skipped
		{Hostname: "bad", IP: "not-an-ip"},                           // invalid IP: skipped
		{Hostname: "evil,x", IP: "10.0.0.2", Domain: "corp.example"}, // comma: skipped
	}
	got := dnsmasqGlobalRecordLines(recs, "privycs.internal", []string{"privycs.internal", "corp.example"})
	want := []string{
		"host-record=files.privycs.internal,192.168.40.10",
		"host-record=nas.privycs.internal,fd00::5",
		"host-record=nas.corp.example,fd00::5",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Without CoreDNS the custom records must end up in the dnsmasq file; they
// used to be dropped.
func TestWriteServiceDNSConfigDnsmasq_IncludesGlobalRecords(t *testing.T) {
	uc2DnsSyncStubMkdirOK(t)
	capture := uc2DnsSyncStubWrite(t, nil)
	_, err := writeServiceDNSConfigDnsmasq(nil, "privycs.internal", "",
		[]GlobalInternalDNSRecord{{Hostname: "files", IP: "192.168.40.10", Domain: "privycs.internal"}},
		[]string{"privycs.internal"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(capture.Content, "host-record=files.privycs.internal,192.168.40.10") {
		t.Fatalf("custom record missing from dnsmasq config:\n%s", capture.Content)
	}
}

// An identical sync must not count as a change: the caller restarts dnsmasq
// only on a change, so every sync would otherwise cut DNS briefly.
func TestWriteServiceDNSConfigDnsmasq_UnchangedFileIsNotRewritten(t *testing.T) {
	uc2DnsSyncStubMkdirOK(t)
	capture := uc2DnsSyncStubWrite(t, nil)
	recs := []GlobalInternalDNSRecord{{Hostname: "files", IP: "192.168.40.10", Domain: "privycs.internal"}}
	changed, err := writeServiceDNSConfigDnsmasq(nil, "privycs.internal", "", recs, []string{"privycs.internal"})
	if err != nil || !changed {
		t.Fatalf("first write: changed=%v err=%v", changed, err)
	}
	written := capture.Content
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = func(string) ([]byte, error) { return []byte(written), nil }
	changed, err = writeServiceDNSConfigDnsmasq(nil, "privycs.internal", "", recs, []string{"privycs.internal"})
	if err != nil || changed {
		t.Fatalf("identical write: changed=%v err=%v, want false", changed, err)
	}
	if capture.Calls != 1 {
		t.Fatalf("file written %d times, want 1", capture.Calls)
	}
}

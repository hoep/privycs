package main

// Tests for the VICI wire-format DECODER and packet framing (plan D-VICI,
// complementary to ipsec_vici_client_test.go which pins the encoders).
//
// These exercise the pure bytes-in / message-out side of the protocol:
//
//   - decodeMessage        (key/value, list, nested-section parsing + the
//                           defensive truncation/overflow guards)
//   - encodeMessage round-trip through decodeMessage (the property that
//                           matters most: what we send, strongSwan reads back)
//   - sendPacket / readPacket over net.Pipe (full frame round-trip:
//                           [len:4][type:1][nameLen:1][name][payload])
//   - GetSAStats           (SA-message statistics extraction)
//   - encodeElement default branch (unsupported type rejection)
//
// All assertions are byte-faithful to the implementation in
// ipsec_vici_client.go. No exec, no real charon socket, no DB.

import (
	"bytes"
	"net"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// ===== decodeMessage: key/value =====

func TestDecodeMessage_Empty(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	got, err := c.decodeMessage(nil)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got = %v, want empty message", got)
	}

	got2, err := c.decodeMessage([]byte{})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got2) != 0 {
		t.Errorf("got = %v, want empty message", got2)
	}
}

func TestDecodeMessage_SingleKeyValue(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	// type(1) keyLen(1) "key" valLen(2 BE) "value"
	data := []byte{
		VICIKeyValue,
		3, 'k', 'e', 'y',
		0x00, 0x05,
		'v', 'a', 'l', 'u', 'e',
	}
	got, err := c.decodeMessage(data)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if v, ok := got["key"].(string); !ok || v != "value" {
		t.Errorf("got[key] = %v, want \"value\"", got["key"])
	}
}

func TestDecodeMessage_EmptyValue(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	data := []byte{
		VICIKeyValue,
		1, 'k',
		0x00, 0x00, // zero-length value
	}
	got, err := c.decodeMessage(data)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if v, ok := got["k"].(string); !ok || v != "" {
		t.Errorf("got[k] = %q (ok=%v), want empty string", got["k"], ok)
	}
}

// ===== decodeMessage: lists =====

func TestDecodeMessage_List(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	data := []byte{
		VICIListStart,
		5, 'i', 't', 'e', 'm', 's',
		VICIListItem, 0x00, 0x01, 'a',
		VICIListItem, 0x00, 0x02, 'b', 'b',
		VICIListEnd,
	}
	got, err := c.decodeMessage(data)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	items, ok := got["items"].([]string)
	if !ok {
		t.Fatalf("got[items] = %T, want []string", got["items"])
	}
	if !reflect.DeepEqual(items, []string{"a", "bb"}) {
		t.Errorf("items = %v, want [a bb]", items)
	}
}

func TestDecodeMessage_EmptyList(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	data := []byte{
		VICIListStart,
		1, 'l',
		VICIListEnd,
	}
	got, err := c.decodeMessage(data)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	// An empty list yields a nil []string value stored under the key.
	if _, ok := got["l"]; !ok {
		t.Errorf("expected key \"l\" present for an empty list")
	}
	if items, ok := got["l"].([]string); !ok || len(items) != 0 {
		t.Errorf("got[l] = %v, want empty []string", got["l"])
	}
}

func TestDecodeMessage_ListBadItemMarker(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	// List body contains a stray VICIKeyValue (3) instead of a list item (5).
	data := []byte{
		VICIListStart,
		1, 'l',
		VICIKeyValue, 0x00, 0x01, 'x', // not a VICIListItem
		VICIListEnd,
	}
	_, err := c.decodeMessage(data)
	if err == nil {
		t.Fatal("expected error for non-item element inside a list")
	}
	if !strings.Contains(err.Error(), "expected list item") {
		t.Errorf("error = %q, want it to mention \"expected list item\"", err)
	}
}

// ===== decodeMessage: nested sections =====

func TestDecodeMessage_NestedSection(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	data := []byte{
		VICISectionStart,
		7, 's', 'e', 'c', 't', 'i', 'o', 'n',
		VICIKeyValue, 5, 'i', 'n', 'n', 'e', 'r', 0x00, 0x01, 'x',
		VICISectionEnd,
	}
	got, err := c.decodeMessage(data)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	sec, ok := got["section"].(VICIMessage)
	if !ok {
		t.Fatalf("got[section] = %T, want VICIMessage", got["section"])
	}
	if v, ok := sec["inner"].(string); !ok || v != "x" {
		t.Errorf("section[inner] = %v, want \"x\"", sec["inner"])
	}
}

func TestDecodeMessage_DeeplyNestedSections(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	// outer { mid { leaf = v } }
	data := []byte{
		VICISectionStart, 5, 'o', 'u', 't', 'e', 'r',
		VICISectionStart, 3, 'm', 'i', 'd',
		VICIKeyValue, 4, 'l', 'e', 'a', 'f', 0x00, 0x01, 'v',
		VICISectionEnd,
		VICISectionEnd,
	}
	got, err := c.decodeMessage(data)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	outer, ok := got["outer"].(VICIMessage)
	if !ok {
		t.Fatalf("outer = %T, want VICIMessage", got["outer"])
	}
	mid, ok := outer["mid"].(VICIMessage)
	if !ok {
		t.Fatalf("mid = %T, want VICIMessage", outer["mid"])
	}
	if v, ok := mid["leaf"].(string); !ok || v != "v" {
		t.Errorf("leaf = %v, want \"v\"", mid["leaf"])
	}
}

// ===== decodeMessage: defensive guards =====

func TestDecodeMessage_TruncatedInputs(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	cases := []struct {
		name string
		data []byte
		want string // substring expected in error
	}{
		{
			name: "kv truncated before key length",
			data: []byte{VICIKeyValue},
			want: "reading key length",
		},
		{
			name: "kv key longer than data",
			data: []byte{VICIKeyValue, 10, 'k'},
			want: "reading key",
		},
		{
			name: "kv truncated before value length",
			data: []byte{VICIKeyValue, 1, 'k'},
			want: "reading value length",
		},
		{
			name: "kv value longer than data",
			data: []byte{VICIKeyValue, 1, 'k', 0x00, 0x10, 'x'},
			want: "reading value",
		},
		{
			name: "section truncated before name length",
			data: []byte{VICISectionStart},
			want: "reading section name length",
		},
		{
			name: "section name longer than data",
			data: []byte{VICISectionStart, 10, 's'},
			want: "reading section name",
		},
		{
			name: "list truncated before name length",
			data: []byte{VICIListStart},
			want: "reading list name length",
		},
		{
			name: "list name longer than data",
			data: []byte{VICIListStart, 10, 'l'},
			want: "reading list name",
		},
		{
			name: "list item truncated before length",
			data: []byte{VICIListStart, 1, 'l', VICIListItem},
			want: "reading list item length",
		},
		{
			name: "list item longer than data",
			data: []byte{VICIListStart, 1, 'l', VICIListItem, 0x00, 0x10, 'x'},
			want: "reading list item",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := c.decodeMessage(tc.data)
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want substring %q", err, tc.want)
			}
		})
	}
}

func TestDecodeMessage_UnbalancedSection(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	// Section start with no matching end: depth stays 1 -> "unbalanced section".
	data := []byte{
		VICISectionStart, 3, 's', 'e', 'c',
		VICIKeyValue, 1, 'k', 0x00, 0x01, 'v',
		// missing VICISectionEnd
	}
	_, err := c.decodeMessage(data)
	if err == nil {
		t.Fatal("expected error for unbalanced section")
	}
	if !strings.Contains(err.Error(), "unbalanced section") {
		t.Errorf("error = %q, want \"unbalanced section\"", err)
	}
}

func TestDecodeMessage_SectionEndAtTopLevel(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	// A stray VICISectionEnd at top level returns the (empty) message early.
	got, err := c.decodeMessage([]byte{VICISectionEnd})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got = %v, want empty message", got)
	}
}

func TestDecodeMessage_UnknownElementConsumesTwoBytes(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	// The decoder's default branch advances past the element-type byte AND one
	// more byte (it does `pos++` twice). So an unknown marker swallows the byte
	// after it. A trailing valid KV preceded by a one-byte filler still decodes.
	// Layout: [unknown 0x42][filler 0x00 swallowed by default][KV k=v]
	data := []byte{
		0x42, // unknown element type
		0x00, // filler -- consumed by the default branch's extra pos++
		VICIKeyValue, 1, 'k', 0x00, 0x01, 'v',
	}
	got, err := c.decodeMessage(data)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if v, _ := got["k"].(string); v != "v" {
		t.Errorf("got[k] = %v, want \"v\"", got["k"])
	}
}

// ===== Encode -> Decode round-trips (the property that matters) =====

func TestEncodeDecode_RoundTrip(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	cases := []struct {
		name string
		msg  VICIMessage
		want VICIMessage // decoded form (ints become strings, []byte become strings)
	}{
		{
			name: "simple key/value",
			msg:  VICIMessage{"key": "value"},
			want: VICIMessage{"key": "value"},
		},
		{
			name: "int stringified",
			msg:  VICIMessage{"timeout": 42},
			want: VICIMessage{"timeout": "42"},
		},
		{
			name: "string list",
			msg:  VICIMessage{"local_addrs": []string{"10.0.0.1", "10.0.0.2"}},
			want: VICIMessage{"local_addrs": []string{"10.0.0.1", "10.0.0.2"}},
		},
		{
			name: "nested section",
			msg:  VICIMessage{"conn": VICIMessage{"version": "2"}},
			want: VICIMessage{"conn": VICIMessage{"version": "2"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			encoded, err := c.encodeMessage(tc.msg)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			decoded, err := c.decodeMessage(encoded)
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !reflect.DeepEqual(decoded, tc.want) {
				t.Errorf("round-trip:\n got = %#v\nwant = %#v", decoded, tc.want)
			}
		})
	}
}

func TestEncodeDecode_BinaryValueRoundTripsAsString(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	// []byte values encode as a key/value and decode back as a string with the
	// identical bytes (the decoder has no separate binary type).
	raw := []byte{0x00, 0x01, 0x7f, 0x80, 0xff}
	encoded, err := c.encodeMessage(VICIMessage{"data": raw})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := c.decodeMessage(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got := decoded["data"].(string); got != string(raw) {
		t.Errorf("data round-trip mismatch: got %x, want %x", got, raw)
	}
}

func TestEncodeDecode_MaxLengthValue(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	// Largest value that fits the 2-byte length field (65535).
	big := strings.Repeat("z", viciMaxValueLen)
	encoded, err := c.encodeMessage(VICIMessage{"k": big})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := c.decodeMessage(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got := decoded["k"].(string); got != big {
		t.Errorf("max-length value round-trip mismatch: len got=%d want=%d", len(got), len(big))
	}
}

// ===== encodeElement: unsupported type (default branch) =====

func TestEncodeElement_UnsupportedType(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	_, err := c.encodeElement("k", 3.14) // float64 is not a handled type
	if err == nil {
		t.Fatal("expected error for unsupported value type")
	}
	if !strings.Contains(err.Error(), "unsupported type") {
		t.Errorf("error = %q, want \"unsupported type\"", err)
	}
}

// ===== sendPacket / readPacket framing over net.Pipe =====

// pipeRoundTrip writes one packet through sendPacket on one end of a net.Pipe
// and reads it back with readPacket on the other end.
func pipeRoundTrip(t *testing.T, pktType uint8, name string, payload []byte) (uint8, string, []byte) {
	t.Helper()
	cliConn, srvConn := net.Pipe()
	t.Cleanup(func() { _ = cliConn.Close(); _ = srvConn.Close() })

	writer := &VICIClient{conn: cliConn}
	reader := &VICIClient{conn: srvConn}

	var (
		wg         sync.WaitGroup
		writeErr   error
		gotType    uint8
		gotName    string
		gotPayload []byte
		gotReadErr error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		writeErr = writer.sendPacket(pktType, name, payload)
	}()
	go func() {
		defer wg.Done()
		gotType, gotName, gotPayload, gotReadErr = reader.readPacket()
	}()

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("pipe round-trip timed out")
	}

	if writeErr != nil {
		t.Fatalf("sendPacket: %v", writeErr)
	}
	if gotReadErr != nil {
		t.Fatalf("readPacket: %v", gotReadErr)
	}
	return gotType, gotName, gotPayload
}

func TestSendReadPacket_RoundTrip(t *testing.T) {
	t.Parallel()
	payload := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	gotType, gotName, gotPayload := pipeRoundTrip(t, VICICmdRequest, "load-conn", payload)
	if gotType != VICICmdRequest {
		t.Errorf("type = %d, want %d", gotType, VICICmdRequest)
	}
	if gotName != "load-conn" {
		t.Errorf("name = %q, want \"load-conn\"", gotName)
	}
	if !bytes.Equal(gotPayload, payload) {
		t.Errorf("payload = %x, want %x", gotPayload, payload)
	}
}

func TestSendReadPacket_EmptyNameAndPayload(t *testing.T) {
	t.Parallel()
	gotType, gotName, gotPayload := pipeRoundTrip(t, VICIEventRegister, "", nil)
	if gotType != VICIEventRegister {
		t.Errorf("type = %d, want %d", gotType, VICIEventRegister)
	}
	if gotName != "" {
		t.Errorf("name = %q, want empty", gotName)
	}
	if len(gotPayload) != 0 {
		t.Errorf("payload = %x, want empty", gotPayload)
	}
}

func TestSendPacket_NameTooLong(t *testing.T) {
	t.Parallel()
	cliConn, srvConn := net.Pipe()
	defer cliConn.Close()
	defer srvConn.Close()
	c := &VICIClient{conn: cliConn}
	// A 256-byte name overflows the single-byte name-length field. The guard
	// must reject it before any bytes are written, so no reader is needed.
	err := c.sendPacket(VICICmdRequest, strings.Repeat("n", 256), nil)
	if err == nil {
		t.Fatal("expected error for over-long packet name")
	}
	if !strings.Contains(err.Error(), "1-byte field") {
		t.Errorf("error = %q, want it to describe the 1-byte field", err)
	}
}

func TestReadPacket_ZeroLength(t *testing.T) {
	t.Parallel()
	cliConn, srvConn := net.Pipe()
	defer cliConn.Close()
	defer srvConn.Close()
	reader := &VICIClient{conn: srvConn}

	go func() {
		// A 4-byte zero length prefix => empty packet, no body to follow.
		_, _ = cliConn.Write([]byte{0x00, 0x00, 0x00, 0x00})
	}()

	pktType, name, payload, err := reader.readPacket()
	if err != nil {
		t.Fatalf("readPacket: %v", err)
	}
	if pktType != 0 || name != "" || payload != nil {
		t.Errorf("zero-length packet = (%d, %q, %v), want (0, \"\", nil)", pktType, name, payload)
	}
}

// ===== GetSAStats =====

func TestGetSAStats(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		sa        VICIMessage
		wantIn    int64
		wantOut   int64
		wantEstab bool
	}{
		{
			name:      "established with counters",
			sa:        VICIMessage{"state": "ESTABLISHED", "bytes-in": "1024", "bytes-out": "2048"},
			wantIn:    1024,
			wantOut:   2048,
			wantEstab: true,
		},
		{
			name:      "not established",
			sa:        VICIMessage{"state": "CONNECTING"},
			wantIn:    0,
			wantOut:   0,
			wantEstab: false,
		},
		{
			name:      "missing fields default to zero",
			sa:        VICIMessage{},
			wantIn:    0,
			wantOut:   0,
			wantEstab: false,
		},
		{
			name:      "non-numeric counters parse to zero",
			sa:        VICIMessage{"state": "ESTABLISHED", "bytes-in": "notanumber"},
			wantIn:    0,
			wantOut:   0,
			wantEstab: true,
		},
		{
			name:      "wrong types are ignored",
			sa:        VICIMessage{"state": 1, "bytes-in": 5},
			wantIn:    0,
			wantOut:   0,
			wantEstab: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, out, estab := GetSAStats(tc.sa)
			if in != tc.wantIn || out != tc.wantOut || estab != tc.wantEstab {
				t.Errorf("GetSAStats = (%d, %d, %v), want (%d, %d, %v)",
					in, out, estab, tc.wantIn, tc.wantOut, tc.wantEstab)
			}
		})
	}
}

package main

import (
	"bytes"
	"encoding/binary"
	"net"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// uc7vici_ultracov_test.go — coverage for cmd/agent/ipsec_vici_client.go
//
// Pure VICI protocol code: no exec/file package-var swaps are needed. The
// socket-backed methods are exercised through an in-memory fake net.Conn so
// no real charon daemon, kernel state, or goroutine is required. No package
// globals are mutated, so these tests are race-clean.
// ============================================================================

// uc7ViciFakeConn is an in-memory net.Conn: Read drains readBuf, Write appends
// to writeBuf. Deadlines are no-ops. It never spawns a goroutine.
type uc7ViciFakeConn struct {
	readBuf  *bytes.Buffer
	writeBuf *bytes.Buffer
}

func (f *uc7ViciFakeConn) Read(b []byte) (int, error)         { return f.readBuf.Read(b) }
func (f *uc7ViciFakeConn) Write(b []byte) (int, error)        { return f.writeBuf.Write(b) }
func (f *uc7ViciFakeConn) Close() error                       { return nil }
func (f *uc7ViciFakeConn) LocalAddr() net.Addr                { return nil }
func (f *uc7ViciFakeConn) RemoteAddr() net.Addr               { return nil }
func (f *uc7ViciFakeConn) SetDeadline(t time.Time) error      { return nil }
func (f *uc7ViciFakeConn) SetReadDeadline(t time.Time) error  { return nil }
func (f *uc7ViciFakeConn) SetWriteDeadline(t time.Time) error { return nil }

// uc7ViciNewFakeClient returns a VICIClient wired to a fake conn preloaded with
// readData, plus the fake conn so the caller can inspect what was written.
func uc7ViciNewFakeClient(readData []byte) (*VICIClient, *uc7ViciFakeConn) {
	fc := &uc7ViciFakeConn{
		readBuf:  bytes.NewBuffer(append([]byte(nil), readData...)),
		writeBuf: &bytes.Buffer{},
	}
	return &VICIClient{conn: fc, socketPath: "/nonexistent/uc7vici.sock"}, fc
}

// uc7ViciBuildPacket assembles a raw VICI wire packet the same way sendPacket
// does: [len:4][type:1][namelen:1][name][payload].
func uc7ViciBuildPacket(pktType uint8, name string, payload []byte) []byte {
	nameBytes := []byte(name)
	total := 1 + 1 + len(nameBytes) + len(payload)
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, uint32(total))
	buf = append(buf, pktType, byte(len(nameBytes)))
	buf = append(buf, nameBytes...)
	buf = append(buf, payload...)
	return buf
}

// uc7ViciEncode encodes a message using a bare client (no conn needed).
func uc7ViciEncode(t *testing.T, msg VICIMessage) []byte {
	t.Helper()
	c := &VICIClient{}
	b, err := c.encodeMessage(msg)
	if err != nil {
		t.Fatalf("encodeMessage: %v", err)
	}
	return b
}

// uc7ViciSuccessPacket builds a CmdResponse packet carrying success=yes.
func uc7ViciSuccessPacket(t *testing.T) []byte {
	t.Helper()
	return uc7ViciBuildPacket(VICICmdResponse, "", uc7ViciEncode(t, VICIMessage{"success": "yes"}))
}

// ----------------------------------------------------------------------------
// Pure length-prefix helpers.
// ----------------------------------------------------------------------------

func TestUc7ViciKeyLenByte(t *testing.T) {
	if b, err := viciKeyLenByte(""); err != nil || b != 0 {
		t.Fatalf("empty: b=%d err=%v", b, err)
	}
	if b, err := viciKeyLenByte("abc"); err != nil || b != 3 {
		t.Fatalf("abc: b=%d err=%v", b, err)
	}
	max := strings.Repeat("k", viciMaxKeyLen)
	if b, err := viciKeyLenByte(max); err != nil || b != 0xFF {
		t.Fatalf("max: b=%d err=%v", b, err)
	}
	if _, err := viciKeyLenByte(strings.Repeat("k", viciMaxKeyLen+1)); err == nil {
		t.Fatal("expected error for over-long key")
	}
}

func TestUc7ViciValueLenBytes(t *testing.T) {
	if b, err := viciValueLenBytes(0); err != nil || !bytes.Equal(b, []byte{0, 0}) {
		t.Fatalf("0: b=%v err=%v", b, err)
	}
	if b, err := viciValueLenBytes(0x0102); err != nil || !bytes.Equal(b, []byte{0x01, 0x02}) {
		t.Fatalf("0x0102: b=%v err=%v", b, err)
	}
	if b, err := viciValueLenBytes(viciMaxValueLen); err != nil || !bytes.Equal(b, []byte{0xFF, 0xFF}) {
		t.Fatalf("max: b=%v err=%v", b, err)
	}
	if _, err := viciValueLenBytes(-1); err == nil {
		t.Fatal("expected error for negative length")
	}
	if _, err := viciValueLenBytes(viciMaxValueLen + 1); err == nil {
		t.Fatal("expected error for over-long value")
	}
}

// ----------------------------------------------------------------------------
// encode/decode round-trip and encode error branches.
// ----------------------------------------------------------------------------

func TestUc7ViciEncodeDecodeRoundTrip(t *testing.T) {
	c := &VICIClient{}
	msg := VICIMessage{
		"key1":    "value1",
		"num":     42,
		"bin":     []byte("rawbytes"),
		"mylist":  []string{"a", "b", "c"},
		"section": VICIMessage{"inner": "x", "innerlist": []string{"z"}},
		"altsec":  map[string]interface{}{"deep": "d"},
	}
	enc, err := c.encodeMessage(msg)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	dec, err := c.decodeMessage(enc)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if dec["key1"] != "value1" {
		t.Errorf("key1=%v", dec["key1"])
	}
	if dec["num"] != "42" {
		t.Errorf("num=%v", dec["num"])
	}
	if dec["bin"] != "rawbytes" {
		t.Errorf("bin=%v", dec["bin"])
	}
	if list, ok := dec["mylist"].([]string); !ok || len(list) != 3 || list[0] != "a" || list[2] != "c" {
		t.Errorf("mylist=%v", dec["mylist"])
	}
	sec, ok := dec["section"].(VICIMessage)
	if !ok || sec["inner"] != "x" {
		t.Errorf("section=%v", dec["section"])
	}
	alt, ok := dec["altsec"].(VICIMessage)
	if !ok || alt["deep"] != "d" {
		t.Errorf("altsec=%v", dec["altsec"])
	}
}

func TestUc7ViciEncodeMessageNil(t *testing.T) {
	c := &VICIClient{}
	b, err := c.encodeMessage(nil)
	if err != nil || b != nil {
		t.Fatalf("nil message: b=%v err=%v", b, err)
	}
}

func TestUc7ViciEncodeElementErrors(t *testing.T) {
	c := &VICIClient{}
	longKey := strings.Repeat("k", viciMaxKeyLen+1)
	longVal := strings.Repeat("v", viciMaxValueLen+1)

	if _, err := c.encodeElement(longKey, "v"); err == nil {
		t.Error("expected over-long key error")
	}
	if _, err := c.encodeElement("k", longVal); err == nil {
		t.Error("expected over-long string value error")
	}
	if _, err := c.encodeElement("k", []byte(longVal)); err == nil {
		t.Error("expected over-long []byte value error")
	}
	if _, err := c.encodeElement("k", []string{longVal}); err == nil {
		t.Error("expected over-long list item error")
	}
	if _, err := c.encodeElement("k", 3.14); err == nil {
		t.Error("expected unsupported-type error")
	}
	// Encode error must propagate through encodeMessage.
	if _, err := c.encodeMessage(VICIMessage{"k": 3.14}); err == nil {
		t.Error("expected encodeMessage to propagate element error")
	}
}

func TestUc7ViciEncodeElementBoundaryValue(t *testing.T) {
	c := &VICIClient{}
	// Exactly max-length value must encode without error.
	maxVal := strings.Repeat("v", viciMaxValueLen)
	if _, err := c.encodeElement("k", maxVal); err != nil {
		t.Fatalf("max value should encode: %v", err)
	}
	maxKey := strings.Repeat("k", viciMaxKeyLen)
	if _, err := c.encodeElement(maxKey, "v"); err != nil {
		t.Fatalf("max key should encode: %v", err)
	}
}

// ----------------------------------------------------------------------------
// decodeMessage error / edge branches.
// ----------------------------------------------------------------------------

func TestUc7ViciDecodeErrors(t *testing.T) {
	c := &VICIClient{}
	cases := []struct {
		name string
		data []byte
	}{
		{"kv-no-keylen", []byte{VICIKeyValue}},
		{"kv-short-key", []byte{VICIKeyValue, 5, 'a'}},
		{"kv-no-vallen", []byte{VICIKeyValue, 1, 'a'}},
		{"kv-short-val", []byte{VICIKeyValue, 1, 'a', 0, 5}},
		{"sec-no-namelen", []byte{VICISectionStart}},
		{"sec-short-name", []byte{VICISectionStart, 3, 'a'}},
		{"sec-unbalanced", []byte{VICISectionStart, 1, 'a'}},
		{"list-no-namelen", []byte{VICIListStart}},
		{"list-short-name", []byte{VICIListStart, 3, 'a'}},
		{"list-bad-item", []byte{VICIListStart, 1, 'a', 99}},
		{"list-item-no-len", []byte{VICIListStart, 1, 'a', VICIListItem}},
		{"list-item-short", []byte{VICIListStart, 1, 'a', VICIListItem, 0, 5}},
	}
	for _, tc := range cases {
		if _, err := c.decodeMessage(tc.data); err == nil {
			t.Errorf("%s: expected error", tc.name)
		}
	}
}

func TestUc7ViciDecodeEdgeCases(t *testing.T) {
	c := &VICIClient{}

	// Empty input decodes to an empty (non-nil) message.
	if m, err := c.decodeMessage(nil); err != nil || m == nil || len(m) != 0 {
		t.Fatalf("empty: m=%v err=%v", m, err)
	}

	// A top-level section end returns early with the accumulated message.
	if m, err := c.decodeMessage([]byte{VICISectionEnd}); err != nil || m == nil {
		t.Fatalf("section-end: m=%v err=%v", m, err)
	}

	// An unknown element type is skipped rather than erroring.
	if _, err := c.decodeMessage([]byte{0x7F}); err != nil {
		t.Fatalf("unknown element skip: %v", err)
	}

	// An empty list decodes to an empty (or nil) []string under its name.
	data := []byte{VICIListStart, 1, 'l', VICIListEnd}
	m, err := c.decodeMessage(data)
	if err != nil {
		t.Fatalf("empty list: %v", err)
	}
	if _, ok := m["l"]; !ok {
		t.Fatalf("expected list key present: %v", m)
	}
}

// ----------------------------------------------------------------------------
// sendPacket / readPacket over the fake conn.
// ----------------------------------------------------------------------------

func TestUc7ViciSendPacket(t *testing.T) {
	c, fc := uc7ViciNewFakeClient(nil)
	if err := c.sendPacket(VICICmdRequest, "cmd", []byte("payload")); err != nil {
		t.Fatalf("sendPacket: %v", err)
	}
	want := uc7ViciBuildPacket(VICICmdRequest, "cmd", []byte("payload"))
	if !bytes.Equal(fc.writeBuf.Bytes(), want) {
		t.Fatalf("bytes mismatch:\n got %v\nwant %v", fc.writeBuf.Bytes(), want)
	}
}

func TestUc7ViciSendPacketEmptyNameAndPayload(t *testing.T) {
	c, fc := uc7ViciNewFakeClient(nil)
	if err := c.sendPacket(VICIEventRegister, "", nil); err != nil {
		t.Fatalf("sendPacket: %v", err)
	}
	want := uc7ViciBuildPacket(VICIEventRegister, "", nil)
	if !bytes.Equal(fc.writeBuf.Bytes(), want) {
		t.Fatalf("bytes mismatch:\n got %v\nwant %v", fc.writeBuf.Bytes(), want)
	}
}

func TestUc7ViciSendPacketOverlongName(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(nil)
	if err := c.sendPacket(VICICmdRequest, strings.Repeat("n", viciMaxKeyLen+1), nil); err == nil {
		t.Fatal("expected over-long name error")
	}
}

func TestUc7ViciReadPacket(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(uc7ViciBuildPacket(VICICmdResponse, "hello", []byte("data")))
	pt, name, payload, err := c.readPacket()
	if err != nil {
		t.Fatalf("readPacket: %v", err)
	}
	if pt != VICICmdResponse || name != "hello" || string(payload) != "data" {
		t.Fatalf("got type=%d name=%q payload=%q", pt, name, payload)
	}
}

func TestUc7ViciReadPacketZeroLength(t *testing.T) {
	c, _ := uc7ViciNewFakeClient([]byte{0, 0, 0, 0})
	pt, name, payload, err := c.readPacket()
	if err != nil || pt != 0 || name != "" || payload != nil {
		t.Fatalf("zero-length: type=%d name=%q payload=%v err=%v", pt, name, payload, err)
	}
}

func TestUc7ViciReadPacketTruncatedHeader(t *testing.T) {
	c, _ := uc7ViciNewFakeClient([]byte{0, 1})
	if _, _, _, err := c.readPacket(); err == nil {
		t.Fatal("expected truncated header error")
	}
}

func TestUc7ViciReadPacketTruncatedBody(t *testing.T) {
	// Length prefix claims 10 bytes but no body follows.
	c, _ := uc7ViciNewFakeClient([]byte{0, 0, 0, 10})
	if _, _, _, err := c.readPacket(); err == nil {
		t.Fatal("expected truncated body error")
	}
}

func TestUc7ViciSendReadRoundTrip(t *testing.T) {
	c, fc := uc7ViciNewFakeClient(nil)
	if err := c.sendPacket(VICIEvent, "list-sas", uc7ViciEncode(t, VICIMessage{"a": "b"})); err != nil {
		t.Fatalf("sendPacket: %v", err)
	}
	// Feed what we wrote back into the read buffer and parse it.
	fc.readBuf = bytes.NewBuffer(fc.writeBuf.Bytes())
	pt, name, payload, err := c.readPacket()
	if err != nil {
		t.Fatalf("readPacket: %v", err)
	}
	if pt != VICIEvent || name != "list-sas" {
		t.Fatalf("got type=%d name=%q", pt, name)
	}
	dec, err := c.decodeMessage(payload)
	if err != nil || dec["a"] != "b" {
		t.Fatalf("decode round-trip: dec=%v err=%v", dec, err)
	}
}

// ----------------------------------------------------------------------------
// request() success / failure paths.
// ----------------------------------------------------------------------------

func TestUc7ViciRequestSuccess(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(uc7ViciSuccessPacket(t))
	res, err := c.request("stats", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if res["success"] != "yes" {
		t.Fatalf("res=%v", res)
	}
}

func TestUc7ViciRequestFailureWithErrmsg(t *testing.T) {
	payload := uc7ViciEncode(t, VICIMessage{"success": "no", "errmsg": "boom"})
	c, _ := uc7ViciNewFakeClient(uc7ViciBuildPacket(VICICmdResponse, "", payload))
	res, err := c.request("stats", nil)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected boom error, got %v", err)
	}
	if res == nil {
		t.Fatal("expected result returned alongside error")
	}
}

func TestUc7ViciRequestFailureNoErrmsg(t *testing.T) {
	payload := uc7ViciEncode(t, VICIMessage{"success": "no"})
	c, _ := uc7ViciNewFakeClient(uc7ViciBuildPacket(VICICmdResponse, "", payload))
	if _, err := c.request("stats", nil); err == nil {
		t.Fatal("expected command-failed error")
	}
}

func TestUc7ViciRequestUnknownCommand(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(uc7ViciBuildPacket(VICICmdUnknown, "", nil))
	if _, err := c.request("bogus", nil); err == nil {
		t.Fatal("expected unknown-command error")
	}
}

func TestUc7ViciRequestUnexpectedType(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(uc7ViciBuildPacket(VICIEvent, "", nil))
	if _, err := c.request("stats", nil); err == nil {
		t.Fatal("expected unexpected-packet-type error")
	}
}

func TestUc7ViciRequestEncodeError(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(nil)
	if _, err := c.request("cmd", VICIMessage{"bad": 3.14}); err == nil {
		t.Fatal("expected encode error")
	}
}

// ----------------------------------------------------------------------------
// High-level command wrappers (each performs exactly one request).
// ----------------------------------------------------------------------------

func TestUc7ViciHighLevelCommands(t *testing.T) {
	run := func(name string, fn func(c *VICIClient) error) {
		t.Helper()
		c, _ := uc7ViciNewFakeClient(uc7ViciSuccessPacket(t))
		if err := fn(c); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}

	run("LoadConnection", func(c *VICIClient) error {
		return c.LoadConnection("conn1", VICIMessage{"version": 2})
	})
	run("UnloadConnection", func(c *VICIClient) error { return c.UnloadConnection("conn1") })
	run("InitiateConnection", func(c *VICIClient) error { return c.InitiateConnection("child", "ike", 30) })
	run("InitiateConnectionMinimal", func(c *VICIClient) error { return c.InitiateConnection("child", "", 0) })
	run("TerminateConnection", func(c *VICIClient) error { return c.TerminateConnection("child", "ike", true) })
	run("TerminateConnectionMinimal", func(c *VICIClient) error { return c.TerminateConnection("", "", false) })
	run("LoadCert", func(c *VICIClient) error { return c.LoadCert("X509", []byte("cert")) })
	run("LoadKey", func(c *VICIClient) error { return c.LoadKey("RSA", []byte("key")) })
	run("LoadShared", func(c *VICIClient) error {
		return c.LoadShared("id1", "IKE", []byte("psk"), []string{"a", "b"})
	})
	run("LoadSharedNoOwners", func(c *VICIClient) error {
		return c.LoadShared("id1", "IKE", []byte("psk"), nil)
	})
	run("UnloadShared", func(c *VICIClient) error { return c.UnloadShared("id1") })
	run("RekeyChildSA", func(c *VICIClient) error { return c.RekeyChildSA("child", "ike") })
	run("RekeyChildSAMinimal", func(c *VICIClient) error { return c.RekeyChildSA("", "") })
	run("GetStats", func(c *VICIClient) error { _, e := c.GetStats(); return e })
	run("GetVersion", func(c *VICIClient) error { _, e := c.GetVersion(); return e })
}

// ----------------------------------------------------------------------------
// streamingRequest() and its wrappers.
// ----------------------------------------------------------------------------

func uc7ViciStreamingReadData(t *testing.T, eventName string) []byte {
	t.Helper()
	saData := uc7ViciEncode(t, VICIMessage{"ike-1": VICIMessage{"state": "ESTABLISHED"}})
	var buf []byte
	buf = append(buf, uc7ViciBuildPacket(VICIEventConfirm, eventName, nil)...) // register confirm
	buf = append(buf, uc7ViciBuildPacket(VICIEvent, eventName, saData)...)     // one event
	buf = append(buf, uc7ViciBuildPacket(VICICmdResponse, "", nil)...)         // command complete
	buf = append(buf, uc7ViciBuildPacket(VICIEventConfirm, eventName, nil)...) // unregister confirm (ignored)
	return buf
}

func TestUc7ViciStreamingRequestSuccess(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(uc7ViciStreamingReadData(t, "list-sas"))
	res, err := c.streamingRequest("list-sas", nil)
	if err != nil {
		t.Fatalf("streamingRequest: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("expected 1 result, got %d", len(res))
	}
	if _, ok := res[0]["list-sas"]; !ok {
		t.Fatalf("expected event wrapped under name: %v", res[0])
	}
}

func TestUc7ViciListSAs(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(uc7ViciStreamingReadData(t, "list-sas"))
	if res, err := c.ListSAs(); err != nil || len(res) != 1 {
		t.Fatalf("ListSAs: res=%v err=%v", res, err)
	}
}

func TestUc7ViciListConns(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(uc7ViciStreamingReadData(t, "list-conns"))
	if res, err := c.ListConns(); err != nil || len(res) != 1 {
		t.Fatalf("ListConns: res=%v err=%v", res, err)
	}
}

func TestUc7ViciStreamingRequestUnknownEvent(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(uc7ViciBuildPacket(VICIEventUnknown, "list-sas", nil))
	if _, err := c.streamingRequest("list-sas", nil); err == nil {
		t.Fatal("expected unknown-event error")
	}
}

func TestUc7ViciStreamingRequestBadConfirm(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(uc7ViciBuildPacket(VICICmdResponse, "list-sas", nil))
	if _, err := c.streamingRequest("list-sas", nil); err == nil {
		t.Fatal("expected unexpected-confirm-type error")
	}
}

func TestUc7ViciStreamingRequestUnknownCommand(t *testing.T) {
	var buf []byte
	buf = append(buf, uc7ViciBuildPacket(VICIEventConfirm, "list-sas", nil)...)
	buf = append(buf, uc7ViciBuildPacket(VICICmdUnknown, "", nil)...)
	c, _ := uc7ViciNewFakeClient(buf)
	if _, err := c.streamingRequest("list-sas", nil); err == nil {
		t.Fatal("expected unknown-command error in stream")
	}
}

// ----------------------------------------------------------------------------
// Connection lifecycle helpers.
// ----------------------------------------------------------------------------

func TestUc7ViciCloseNilConn(t *testing.T) {
	c := &VICIClient{}
	if err := c.Close(); err != nil {
		t.Fatalf("Close nil conn: %v", err)
	}
}

func TestUc7ViciCloseFakeConn(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(nil)
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestUc7ViciIsConnectedNilConn(t *testing.T) {
	c := &VICIClient{}
	if c.IsConnected() {
		t.Fatal("nil conn should not be connected")
	}
}

func TestUc7ViciIsConnectedTrue(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(uc7ViciSuccessPacket(t))
	if !c.IsConnected() {
		t.Fatal("expected connected when version request succeeds")
	}
}

func TestUc7ViciIsConnectedFalseOnError(t *testing.T) {
	// Unknown-command response makes GetVersion fail -> not connected.
	c, _ := uc7ViciNewFakeClient(uc7ViciBuildPacket(VICICmdUnknown, "", nil))
	if c.IsConnected() {
		t.Fatal("expected not connected on version error")
	}
}

func TestUc7ViciNewClientBadPath(t *testing.T) {
	if _, err := NewVICIClientWithPath("/nonexistent/uc7vici-does-not-exist.sock"); err == nil {
		t.Fatal("expected dial error for missing socket")
	}
}

func TestUc7ViciReconnectBadPath(t *testing.T) {
	c, _ := uc7ViciNewFakeClient(nil)
	c.socketPath = "/nonexistent/uc7vici-reconnect.sock"
	if err := c.Reconnect(); err == nil {
		t.Fatal("expected reconnect error for missing socket")
	}
}

// ----------------------------------------------------------------------------
// GetSAStats pure helper.
// ----------------------------------------------------------------------------

func TestUc7ViciGetSAStats(t *testing.T) {
	in, out, est := GetSAStats(VICIMessage{
		"state":     "ESTABLISHED",
		"bytes-in":  "1024",
		"bytes-out": "2048",
	})
	if in != 1024 || out != 2048 || !est {
		t.Fatalf("got in=%d out=%d est=%v", in, out, est)
	}

	in, out, est = GetSAStats(VICIMessage{"state": "CONNECTING"})
	if in != 0 || out != 0 || est {
		t.Fatalf("non-established: in=%d out=%d est=%v", in, out, est)
	}

	in, out, est = GetSAStats(VICIMessage{})
	if in != 0 || out != 0 || est {
		t.Fatalf("empty: in=%d out=%d est=%v", in, out, est)
	}
}

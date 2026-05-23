package main

// Tests for the VICI wire-format encoders (plan 0.4, plan D-VICI).
//
// The VICI protocol prefixes:
//
//   - keys with a 1-byte length
//   - values with a 2-byte big-endian length
//   - whole packets with a 4-byte big-endian length
//
// A length that overflows its field would silently wrap and hand strongSwan
// a corrupt frame, so the encoders explicitly reject over-length input. These
// tests pin that behaviour at the exact field-width boundaries (255 / 65535)
// and walk every type the encoder accepts (string, []byte, int, []string,
// VICIMessage, map[string]interface{}).
//
// The tests use `&VICIClient{}` directly -- encodeMessage and encodeElement
// only touch the receiver for recursion, so an empty VICIClient is sufficient.

import (
	"bytes"
	"strings"
	"testing"
)

// ===== Length-prefix helpers =====

func TestViciKeyLenByte_Boundary(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		want    byte
		wantErr bool
	}{
		{"empty", "", 0, false},
		{"one byte", "a", 1, false},
		{"max length 255", strings.Repeat("k", 255), 255, false},
		{"overflow by one", strings.Repeat("k", 256), 0, true},
		{"way too long", strings.Repeat("k", 1024), 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := viciKeyLenByte(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("got = %d, want = %d", got, tt.want)
			}
		})
	}
}

func TestViciValueLenBytes_Boundary(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   int
		want    []byte
		wantErr bool
	}{
		{"zero", 0, []byte{0x00, 0x00}, false},
		{"one", 1, []byte{0x00, 0x01}, false},
		{"256", 256, []byte{0x01, 0x00}, false},
		{"max length 65535", 65535, []byte{0xFF, 0xFF}, false},
		{"overflow by one", 65536, nil, true},
		{"negative", -1, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := viciValueLenBytes(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if !tt.wantErr && !bytes.Equal(got, tt.want) {
				t.Errorf("got = %v, want = %v", got, tt.want)
			}
		})
	}
}

// ===== Element encoder =====

func TestEncodeElement_StringKV(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	got, err := c.encodeElement("name", "value")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	// Wire format:
	//   type(1) keyLen(1) key("name") valLen(2 BE) val("value")
	want := []byte{
		VICIKeyValue,
		4,
		'n', 'a', 'm', 'e',
		0x00, 0x05,
		'v', 'a', 'l', 'u', 'e',
	}
	if !bytes.Equal(got, want) {
		t.Errorf("got = %v\nwant = %v", got, want)
	}
}

func TestEncodeElement_BinaryValue(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	got, err := c.encodeElement("k", []byte{0xDE, 0xAD, 0xBE, 0xEF})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	want := []byte{
		VICIKeyValue,
		1, 'k',
		0x00, 0x04,
		0xDE, 0xAD, 0xBE, 0xEF,
	}
	if !bytes.Equal(got, want) {
		t.Errorf("got = %v\nwant = %v", got, want)
	}
}

func TestEncodeElement_IntStringification(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	got, err := c.encodeElement("num", 42)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	// 42 stringifies to "42" (2 bytes).
	want := []byte{
		VICIKeyValue,
		3, 'n', 'u', 'm',
		0x00, 0x02,
		'4', '2',
	}
	if !bytes.Equal(got, want) {
		t.Errorf("got = %v\nwant = %v", got, want)
	}
}

func TestEncodeElement_StringList(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	got, err := c.encodeElement("items", []string{"a", "bb"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	want := []byte{
		VICIListStart,
		5, 'i', 't', 'e', 'm', 's',
		// item 1: length 1, "a"
		VICIListItem, 0x00, 0x01, 'a',
		// item 2: length 2, "bb"
		VICIListItem, 0x00, 0x02, 'b', 'b',
		VICIListEnd,
	}
	if !bytes.Equal(got, want) {
		t.Errorf("got = %v\nwant = %v", got, want)
	}
}

func TestEncodeElement_NestedSection_VICIMessage(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	got, err := c.encodeElement("section", VICIMessage{"inner": "x"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	// Expected: VICISectionStart, keyLen, "section",
	//           [inner element: VICIKeyValue, 5, "inner", 0x00 0x01, "x"]
	//           VICISectionEnd
	want := []byte{
		VICISectionStart,
		7, 's', 'e', 'c', 't', 'i', 'o', 'n',
		VICIKeyValue, 5, 'i', 'n', 'n', 'e', 'r', 0x00, 0x01, 'x',
		VICISectionEnd,
	}
	if !bytes.Equal(got, want) {
		t.Errorf("got = %v\nwant = %v", got, want)
	}
}

func TestEncodeElement_NestedSection_MapStringInterface(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	got, err := c.encodeElement("section", map[string]interface{}{"inner": "x"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	want := []byte{
		VICISectionStart,
		7, 's', 'e', 'c', 't', 'i', 'o', 'n',
		VICIKeyValue, 5, 'i', 'n', 'n', 'e', 'r', 0x00, 0x01, 'x',
		VICISectionEnd,
	}
	if !bytes.Equal(got, want) {
		t.Errorf("got = %v\nwant = %v", got, want)
	}
}

// ===== Boundary rejection =====

func TestEncodeElement_KeyTooLong(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	_, err := c.encodeElement(strings.Repeat("k", 256), "v")
	if err == nil {
		t.Fatal("expected error for 256-byte key, got nil")
	}
	if !strings.Contains(err.Error(), "1-byte field") {
		t.Errorf("error should describe the 1-byte field, got %q", err)
	}
}

func TestEncodeElement_StringValueTooLong(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	bigValue := strings.Repeat("v", 65536)
	_, err := c.encodeElement("k", bigValue)
	if err == nil {
		t.Fatal("expected error for 64KiB string value, got nil")
	}
	if !strings.Contains(err.Error(), "2-byte field") {
		t.Errorf("error should describe the 2-byte field, got %q", err)
	}
}

func TestEncodeElement_BinaryValueTooLong(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	bigValue := make([]byte, 65536)
	_, err := c.encodeElement("k", bigValue)
	if err == nil {
		t.Fatal("expected error for 64KiB binary value, got nil")
	}
}

func TestEncodeElement_ListItemTooLong(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	huge := strings.Repeat("x", 65536)
	_, err := c.encodeElement("items", []string{"ok", huge})
	if err == nil {
		t.Fatal("expected error for list item exceeding 2-byte field, got nil")
	}
}

func TestEncodeElement_NestedSectionPropagatesError(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	// Build a nested message whose inner key overflows the 1-byte field.
	inner := VICIMessage{strings.Repeat("k", 300): "v"}
	_, err := c.encodeElement("section", inner)
	if err == nil {
		t.Fatal("expected error to propagate from nested encode, got nil")
	}
	if !strings.Contains(err.Error(), "1-byte field") {
		t.Errorf("error should describe nested key length, got %q", err)
	}
}

// ===== Message-level encoder =====

func TestEncodeMessage_NilReturnsNil(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	got, err := c.encodeMessage(nil)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got != nil {
		t.Errorf("got = %v, want nil", got)
	}
}

func TestEncodeMessage_EmptyReturnsEmpty(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	got, err := c.encodeMessage(VICIMessage{})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got = %v, want empty", got)
	}
}

func TestEncodeMessage_SingleStringElement(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	got, err := c.encodeMessage(VICIMessage{"key": "value"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	want := []byte{
		VICIKeyValue,
		3, 'k', 'e', 'y',
		0x00, 0x05,
		'v', 'a', 'l', 'u', 'e',
	}
	if !bytes.Equal(got, want) {
		t.Errorf("got = %v\nwant = %v", got, want)
	}
}

func TestEncodeMessage_PropagatesElementError(t *testing.T) {
	t.Parallel()
	c := &VICIClient{}
	_, err := c.encodeMessage(VICIMessage{strings.Repeat("k", 300): "v"})
	if err == nil {
		t.Fatal("expected error to propagate from element encode, got nil")
	}
}

package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

// ============================================================================
// VICI CLIENT - Versatile IKE Configuration Interface
// ============================================================================
// Communicates with strongSwan's charon daemon via Unix socket
// Protocol documentation: https://docs.strongswan.org/docs/5.9/plugins/vici.html
//
// IMPORTANT: This runs ONLY on the Agent (not Gateway)
// All local system operations are Agent-only per architecture constraints
// ============================================================================

const (
	// Default VICI socket path
	DefaultVICISocketPath = "/var/run/charon.vici"

	// VICI packet types
	VICICmdRequest      uint8 = 0 // Client sends command request
	VICICmdResponse     uint8 = 1 // Daemon sends command response
	VICICmdUnknown      uint8 = 2 // Unknown command response
	VICIEventRegister   uint8 = 3 // Register for events
	VICIEventUnregister uint8 = 4 // Unregister from events
	VICIEventConfirm    uint8 = 5 // Event registration confirmed
	VICIEventUnknown    uint8 = 6 // Unknown event
	VICIEvent           uint8 = 7 // Event notification

	// VICI element types (for TLV encoding)
	VICISectionStart uint8 = 1 // Section start
	VICISectionEnd   uint8 = 2 // Section end
	VICIKeyValue     uint8 = 3 // Key-value pair
	VICIListStart    uint8 = 4 // List start
	VICIListItem     uint8 = 5 // List item
	VICIListEnd      uint8 = 6 // List end

	// Timeouts
	VICIConnectTimeout = 5 * time.Second
	VICIReadTimeout    = 30 * time.Second
	VICIWriteTimeout   = 10 * time.Second

	// VICI wire-format field-width limits. The protocol encodes a key/name
	// length in a single byte, a value length in two big-endian bytes, and
	// the total packet length in a four-byte prefix. Encoding a field that
	// exceeds its width would silently wrap and hand strongSwan a corrupt
	// frame, so the encoders reject it with an explicit error instead.
	viciMaxKeyLen    = 0xFF       // one-byte length prefix
	viciMaxValueLen  = 0xFFFF     // two-byte length prefix
	viciMaxPacketLen = 0xFFFFFFFF // four-byte length prefix
)

// viciKeyLenByte returns the one-byte VICI length prefix for a key or name,
// or an error if it does not fit the single-byte field.
func viciKeyLenByte(s string) (byte, error) {
	if len(s) > viciMaxKeyLen {
		return 0, fmt.Errorf("vici: key/name length %d exceeds the 1-byte field", len(s))
	}
	return byte(len(s)), nil // #nosec G115 -- length bounded to <= 255 by the guard above
}

// viciValueLenBytes returns the two-byte big-endian VICI length prefix for a
// value, or an error if it does not fit the two-byte field.
func viciValueLenBytes(n int) ([]byte, error) {
	if n < 0 || n > viciMaxValueLen {
		return nil, fmt.Errorf("vici: value length %d exceeds the 2-byte field", n)
	}
	return []byte{byte(n >> 8), byte(n)}, nil // #nosec G115 -- length bounded to <= 65535 by the guard above
}

// VICIClient communicates with charon daemon via VICI protocol
type VICIClient struct {
	socketPath string
	conn       net.Conn
	mu         sync.Mutex
}

// VICIMessage represents a VICI message with nested sections
type VICIMessage map[string]interface{}

// NewVICIClient creates a new VICI client and connects to the socket
func NewVICIClient() (*VICIClient, error) {
	return NewVICIClientWithPath(DefaultVICISocketPath)
}

// NewVICIClientWithPath creates a VICI client with custom socket path
func NewVICIClientWithPath(socketPath string) (*VICIClient, error) {
	conn, err := net.DialTimeout("unix", socketPath, VICIConnectTimeout)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to VICI socket %s: %w", socketPath, err)
	}

	return &VICIClient{
		socketPath: socketPath,
		conn:       conn,
	}, nil
}

// Close closes the VICI connection
func (c *VICIClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// ============================================================================
// HIGH-LEVEL COMMANDS
// ============================================================================

// LoadConnection loads a connection configuration into charon
// This is the primary command for adding IPSec connections
func (c *VICIClient) LoadConnection(name string, config VICIMessage) error {
	msg := VICIMessage{
		name: config,
	}
	_, err := c.request("load-conn", msg)
	return err
}

// UnloadConnection removes a connection configuration
func (c *VICIClient) UnloadConnection(name string) error {
	_, err := c.request("unload-conn", VICIMessage{
		"name": name,
	})
	return err
}

// InitiateConnection initiates an IKE/Child SA
func (c *VICIClient) InitiateConnection(child string, ike string, timeout int) error {
	msg := VICIMessage{
		"child": child,
	}
	if ike != "" {
		msg["ike"] = ike
	}
	if timeout > 0 {
		msg["timeout"] = timeout
	}
	_, err := c.request("initiate", msg)
	return err
}

// TerminateConnection terminates an IKE/Child SA
func (c *VICIClient) TerminateConnection(child string, ike string, force bool) error {
	msg := VICIMessage{}
	if child != "" {
		msg["child"] = child
	}
	if ike != "" {
		msg["ike"] = ike
	}
	if force {
		msg["force"] = "yes"
	}
	_, err := c.request("terminate", msg)
	return err
}

// ListSAs returns all active Security Associations
func (c *VICIClient) ListSAs() ([]VICIMessage, error) {
	return c.streamingRequest("list-sas", nil)
}

// ListConns returns all loaded connection configurations
func (c *VICIClient) ListConns() ([]VICIMessage, error) {
	return c.streamingRequest("list-conns", nil)
}

// GetStats returns daemon statistics
func (c *VICIClient) GetStats() (VICIMessage, error) {
	return c.request("stats", nil)
}

// GetVersion returns the strongSwan version
func (c *VICIClient) GetVersion() (VICIMessage, error) {
	return c.request("version", nil)
}

// LoadCert loads a certificate into charon
func (c *VICIClient) LoadCert(certType string, certData []byte) error {
	_, err := c.request("load-cert", VICIMessage{
		"type": certType,
		"data": certData,
	})
	return err
}

// LoadKey loads a private key into charon
func (c *VICIClient) LoadKey(keyType string, keyData []byte) error {
	_, err := c.request("load-key", VICIMessage{
		"type": keyType,
		"data": keyData,
	})
	return err
}

// LoadShared loads a shared secret (PSK)
func (c *VICIClient) LoadShared(id string, secretType string, data []byte, owners []string) error {
	msg := VICIMessage{
		"id":   id,
		"type": secretType,
		"data": data,
	}
	if len(owners) > 0 {
		msg["owners"] = owners
	}
	_, err := c.request("load-shared", msg)
	return err
}

// UnloadShared removes a shared secret
func (c *VICIClient) UnloadShared(id string) error {
	_, err := c.request("unload-shared", VICIMessage{
		"id": id,
	})
	return err
}

// RekeyChildSA rekeys a Child SA
func (c *VICIClient) RekeyChildSA(child string, ike string) error {
	msg := VICIMessage{}
	if child != "" {
		msg["child"] = child
	}
	if ike != "" {
		msg["ike"] = ike
	}
	_, err := c.request("rekey", msg)
	return err
}

// ============================================================================
// PROTOCOL IMPLEMENTATION
// ============================================================================

// request sends a command and waits for response
func (c *VICIClient) request(cmd string, msg VICIMessage) (VICIMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Encode message
	payload, err := c.encodeMessage(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to encode message: %w", err)
	}

	// Send command request
	if err := c.sendPacket(VICICmdRequest, cmd, payload); err != nil {
		return nil, fmt.Errorf("failed to send command %s: %w", cmd, err)
	}

	// Read response
	pktType, _, respPayload, err := c.readPacket()
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if pktType == VICICmdUnknown {
		return nil, fmt.Errorf("unknown command: %s", cmd)
	}

	if pktType != VICICmdResponse {
		return nil, fmt.Errorf("unexpected packet type: %d", pktType)
	}

	// Decode response
	result, err := c.decodeMessage(respPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Check for errors in response
	if success, ok := result["success"]; ok {
		if success == "no" {
			if errMsg, ok := result["errmsg"].(string); ok {
				return result, fmt.Errorf("command failed: %s", errMsg)
			}
			return result, fmt.Errorf("command failed")
		}
	}

	return result, nil
}

// streamingRequest handles commands that return multiple messages (list-sas, list-conns, etc.)
func (c *VICIClient) streamingRequest(cmd string, msg VICIMessage) ([]VICIMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Register for the event first
	eventName := cmd
	if err := c.sendPacket(VICIEventRegister, eventName, nil); err != nil {
		return nil, fmt.Errorf("failed to register for event %s: %w", eventName, err)
	}

	// Read confirmation
	pktType, _, _, err := c.readPacket()
	if err != nil {
		return nil, fmt.Errorf("failed to read event registration confirmation: %w", err)
	}
	if pktType == VICIEventUnknown {
		return nil, fmt.Errorf("unknown event: %s", eventName)
	}
	if pktType != VICIEventConfirm {
		return nil, fmt.Errorf("unexpected packet type for event confirm: %d", pktType)
	}

	// Encode and send command
	payload, err := c.encodeMessage(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to encode message: %w", err)
	}

	if err := c.sendPacket(VICICmdRequest, cmd, payload); err != nil {
		return nil, fmt.Errorf("failed to send command %s: %w", cmd, err)
	}

	// Collect streaming results
	var results []VICIMessage

	for {
		pktType, name, respPayload, err := c.readPacket()
		if err != nil {
			return nil, fmt.Errorf("failed to read streaming response: %w", err)
		}

		switch pktType {
		case VICIEvent:
			// Decode and collect event data
			result, err := c.decodeMessage(respPayload)
			if err != nil {
				return nil, fmt.Errorf("failed to decode event: %w", err)
			}
			// Wrap in the event name for context
			results = append(results, VICIMessage{name: result})

		case VICICmdResponse:
			// Command complete
			// Unregister from event
			_ = c.sendPacket(VICIEventUnregister, eventName, nil)
			// Read unregister confirmation (ignore errors)
			_, _, _, _ = c.readPacket()
			return results, nil

		case VICICmdUnknown:
			return nil, fmt.Errorf("unknown command: %s", cmd)

		default:
			// Continue reading
		}
	}
}

// sendPacket sends a VICI packet
func (c *VICIClient) sendPacket(pktType uint8, name string, payload []byte) error {
	_ = c.conn.SetWriteDeadline(time.Now().Add(VICIWriteTimeout))

	// Calculate total length
	// Format: [length:4][type:1][name_len:1][name:N][payload:M]
	nameBytes := []byte(name)
	totalLen := 1 + 1 + len(nameBytes) + len(payload)

	// Encode the one-byte name-length prefix (rejects an over-long name)
	// and bound the four-byte packet-length prefix.
	nameLen, err := viciKeyLenByte(name)
	if err != nil {
		return err
	}
	if totalLen < 0 || totalLen > viciMaxPacketLen {
		return fmt.Errorf("vici: packet length %d exceeds the 4-byte field", totalLen)
	}

	// Write length (big-endian)
	lenBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBuf, uint32(totalLen)) // #nosec G115 -- length bounded by the guard above
	if _, err := c.conn.Write(lenBuf); err != nil {
		return err
	}

	// Write type
	if _, err := c.conn.Write([]byte{pktType}); err != nil {
		return err
	}

	// Write name length and name
	if _, err := c.conn.Write([]byte{nameLen}); err != nil {
		return err
	}
	if len(nameBytes) > 0 {
		if _, err := c.conn.Write(nameBytes); err != nil {
			return err
		}
	}

	// Write payload
	if len(payload) > 0 {
		if _, err := c.conn.Write(payload); err != nil {
			return err
		}
	}

	return nil
}

// readPacket reads a VICI packet
func (c *VICIClient) readPacket() (pktType uint8, name string, payload []byte, err error) {
	_ = c.conn.SetReadDeadline(time.Now().Add(VICIReadTimeout))

	// Read length
	lenBuf := make([]byte, 4)
	if _, err := io.ReadFull(c.conn, lenBuf); err != nil {
		return 0, "", nil, err
	}
	totalLen := binary.BigEndian.Uint32(lenBuf)

	if totalLen == 0 {
		return 0, "", nil, nil
	}

	// Read packet data
	data := make([]byte, totalLen)
	if _, err := io.ReadFull(c.conn, data); err != nil {
		return 0, "", nil, err
	}

	// Parse packet
	pktType = data[0]
	nameLen := int(data[1])
	name = string(data[2 : 2+nameLen])
	payload = data[2+nameLen:]

	return pktType, name, payload, nil
}

// ============================================================================
// MESSAGE ENCODING/DECODING
// ============================================================================

// encodeMessage encodes a VICIMessage to bytes
func (c *VICIClient) encodeMessage(msg VICIMessage) ([]byte, error) {
	if msg == nil {
		return nil, nil
	}

	var buf []byte
	for key, value := range msg {
		encoded, err := c.encodeElement(key, value)
		if err != nil {
			return nil, err
		}
		buf = append(buf, encoded...)
	}
	return buf, nil
}

// encodeElement encodes a single element
func (c *VICIClient) encodeElement(key string, value interface{}) ([]byte, error) {
	// The key length is a single byte in every VICI element type.
	keyLen, err := viciKeyLenByte(key)
	if err != nil {
		return nil, err
	}

	var buf []byte

	switch v := value.(type) {
	case string:
		// Key-value pair
		buf = append(buf, VICIKeyValue)
		buf = append(buf, keyLen)
		buf = append(buf, []byte(key)...)
		valBytes := []byte(v)
		valLen, err := viciValueLenBytes(len(valBytes))
		if err != nil {
			return nil, err
		}
		buf = append(buf, valLen...)
		buf = append(buf, valBytes...)

	case []byte:
		// Binary key-value pair
		buf = append(buf, VICIKeyValue)
		buf = append(buf, keyLen)
		buf = append(buf, []byte(key)...)
		valLen, err := viciValueLenBytes(len(v))
		if err != nil {
			return nil, err
		}
		buf = append(buf, valLen...)
		buf = append(buf, v...)

	case int:
		// Integer as string
		valStr := fmt.Sprintf("%d", v)
		buf = append(buf, VICIKeyValue)
		buf = append(buf, keyLen)
		buf = append(buf, []byte(key)...)
		valLen, err := viciValueLenBytes(len(valStr))
		if err != nil {
			return nil, err
		}
		buf = append(buf, valLen...)
		buf = append(buf, []byte(valStr)...)

	case []string:
		// List of strings
		buf = append(buf, VICIListStart)
		buf = append(buf, keyLen)
		buf = append(buf, []byte(key)...)
		for _, item := range v {
			itemBytes := []byte(item)
			itemLen, err := viciValueLenBytes(len(itemBytes))
			if err != nil {
				return nil, err
			}
			buf = append(buf, VICIListItem)
			buf = append(buf, itemLen...)
			buf = append(buf, itemBytes...)
		}
		buf = append(buf, VICIListEnd)

	case VICIMessage:
		// Nested section
		buf = append(buf, VICISectionStart)
		buf = append(buf, keyLen)
		buf = append(buf, []byte(key)...)
		nested, err := c.encodeMessage(v)
		if err != nil {
			return nil, err
		}
		buf = append(buf, nested...)
		buf = append(buf, VICISectionEnd)

	case map[string]interface{}:
		// Nested section (alternative type)
		buf = append(buf, VICISectionStart)
		buf = append(buf, keyLen)
		buf = append(buf, []byte(key)...)
		nested, err := c.encodeMessage(VICIMessage(v))
		if err != nil {
			return nil, err
		}
		buf = append(buf, nested...)
		buf = append(buf, VICISectionEnd)

	default:
		return nil, fmt.Errorf("unsupported type for key %s: %T", key, value)
	}

	return buf, nil
}

// decodeMessage decodes bytes to a VICIMessage
func (c *VICIClient) decodeMessage(data []byte) (VICIMessage, error) {
	msg := make(VICIMessage)
	pos := 0

	for pos < len(data) {
		if pos >= len(data) {
			break
		}

		elemType := data[pos]
		pos++

		switch elemType {
		case VICISectionStart:
			// Read section name
			if pos >= len(data) {
				return nil, fmt.Errorf("unexpected end of data reading section name length")
			}
			nameLen := int(data[pos])
			pos++
			if pos+nameLen > len(data) {
				return nil, fmt.Errorf("unexpected end of data reading section name")
			}
			name := string(data[pos : pos+nameLen])
			pos += nameLen

			// Find section end and decode nested
			depth := 1
			start := pos
			for pos < len(data) && depth > 0 {
				switch data[pos] {
				case VICISectionStart:
					depth++
					pos++
					// Skip name
					if pos < len(data) {
						nameLen := int(data[pos])
						pos += 1 + nameLen
					}
				case VICISectionEnd:
					depth--
					if depth > 0 {
						pos++
					}
				case VICIKeyValue:
					pos++
					if pos < len(data) {
						kl := int(data[pos])
						pos += 1 + kl
						if pos+1 < len(data) {
							vl := int(data[pos])<<8 | int(data[pos+1])
							pos += 2 + vl
						}
					}
				case VICIListStart:
					pos++
					if pos < len(data) {
						kl := int(data[pos])
						pos += 1 + kl
					}
				case VICIListItem:
					pos++
					if pos+1 < len(data) {
						vl := int(data[pos])<<8 | int(data[pos+1])
						pos += 2 + vl
					}
				case VICIListEnd:
					pos++
				default:
					pos++
				}
			}

			if depth != 0 {
				return nil, fmt.Errorf("unbalanced section")
			}

			// Decode nested section
			nested, err := c.decodeMessage(data[start:pos])
			if err != nil {
				return nil, err
			}
			msg[name] = nested
			pos++ // Skip section end

		case VICISectionEnd:
			// Should not happen at this level
			return msg, nil

		case VICIKeyValue:
			// Read key
			if pos >= len(data) {
				return nil, fmt.Errorf("unexpected end of data reading key length")
			}
			keyLen := int(data[pos])
			pos++
			if pos+keyLen > len(data) {
				return nil, fmt.Errorf("unexpected end of data reading key")
			}
			key := string(data[pos : pos+keyLen])
			pos += keyLen

			// Read value
			if pos+1 >= len(data) {
				return nil, fmt.Errorf("unexpected end of data reading value length")
			}
			valLen := int(data[pos])<<8 | int(data[pos+1])
			pos += 2
			if pos+valLen > len(data) {
				return nil, fmt.Errorf("unexpected end of data reading value")
			}
			value := string(data[pos : pos+valLen])
			pos += valLen
			msg[key] = value

		case VICIListStart:
			// Read list name
			if pos >= len(data) {
				return nil, fmt.Errorf("unexpected end of data reading list name length")
			}
			nameLen := int(data[pos])
			pos++
			if pos+nameLen > len(data) {
				return nil, fmt.Errorf("unexpected end of data reading list name")
			}
			name := string(data[pos : pos+nameLen])
			pos += nameLen

			// Read list items
			var items []string
			for pos < len(data) && data[pos] != VICIListEnd {
				if data[pos] != VICIListItem {
					return nil, fmt.Errorf("expected list item, got %d", data[pos])
				}
				pos++
				if pos+1 >= len(data) {
					return nil, fmt.Errorf("unexpected end of data reading list item length")
				}
				itemLen := int(data[pos])<<8 | int(data[pos+1])
				pos += 2
				if pos+itemLen > len(data) {
					return nil, fmt.Errorf("unexpected end of data reading list item")
				}
				items = append(items, string(data[pos:pos+itemLen]))
				pos += itemLen
			}
			if pos < len(data) && data[pos] == VICIListEnd {
				pos++
			}
			msg[name] = items

		default:
			// Unknown element type, skip
			pos++
		}
	}

	return msg, nil
}

// ============================================================================
// UTILITY FUNCTIONS
// ============================================================================

// IsConnected checks if the VICI socket is still connected
func (c *VICIClient) IsConnected() bool {
	if c.conn == nil {
		return false
	}
	// Try to get version to check connection
	_, err := c.GetVersion()
	return err == nil
}

// Reconnect attempts to reconnect to the VICI socket
func (c *VICIClient) Reconnect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		_ = c.conn.Close()
	}

	conn, err := net.DialTimeout("unix", c.socketPath, VICIConnectTimeout)
	if err != nil {
		return fmt.Errorf("failed to reconnect to VICI socket: %w", err)
	}

	c.conn = conn
	return nil
}

// GetSAStats extracts statistics from a SA message
func GetSAStats(sa VICIMessage) (bytesIn, bytesOut int64, established bool) {
	if state, ok := sa["state"].(string); ok {
		established = state == "ESTABLISHED"
	}

	if bi, ok := sa["bytes-in"].(string); ok {
		_, _ = fmt.Sscanf(bi, "%d", &bytesIn)
	}
	if bo, ok := sa["bytes-out"].(string); ok {
		_, _ = fmt.Sscanf(bo, "%d", &bytesOut)
	}

	return bytesIn, bytesOut, established
}

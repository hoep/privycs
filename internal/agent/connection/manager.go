package connection

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Message represents a message sent/received via WebSocket
type Message struct {
	ID        string                 `json:"id"`
	Type      MessageType            `json:"type"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp time.Time              `json:"timestamp"`
}

// MessageType represents the type of message
type MessageType string

const (
	// MessageTypeHeartbeat is sent periodically to maintain connection
	MessageTypeHeartbeat MessageType = "heartbeat"
	// MessageTypeRegistration is sent during agent registration
	MessageTypeRegistration MessageType = "registration"
	// MessageTypeCommand is sent when control plane issues commands
	MessageTypeCommand MessageType = "command"
	// MessageTypeResponse is sent as response to commands
	MessageTypeResponse MessageType = "response"
	// MessageTypeMetrics is sent when reporting metrics
	MessageTypeMetrics MessageType = "metrics"
	// MessageTypeEvent is sent for various events
	MessageTypeEvent MessageType = "event"
	// MessageTypeAck is sent to acknowledge receipt
	MessageTypeAck MessageType = "ack"
)

// Handler represents a message handler function
type Handler func(message *Message) error

// Manager manages WebSocket connection to control plane
type Manager struct {
	url               string
	tlsConfig         *tls.Config
	conn              *websocket.Conn
	connMutex         sync.RWMutex
	handlers          map[MessageType]Handler
	handlersMutex     sync.RWMutex
	reconnectDelay    time.Duration
	heartbeatInterval time.Duration
	maxRetries        int
	connected         bool
	ctx               context.Context
	cancel            context.CancelFunc
	sendChan          chan *Message
	receiveChan       chan *Message
}

// NewManager creates a new connection manager
func NewManager(controlPlaneURL string, tlsConfig *tls.Config) *Manager {
	return &Manager{
		url:               controlPlaneURL,
		tlsConfig:         tlsConfig,
		handlers:          make(map[MessageType]Handler),
		reconnectDelay:    5 * time.Second,
		heartbeatInterval: 30 * time.Second,
		maxRetries:        5,
		sendChan:          make(chan *Message, 100),
		receiveChan:       make(chan *Message, 100),
	}
}

// Connect establishes connection to control plane
func (m *Manager) Connect(ctx context.Context) error {
	m.ctx, m.cancel = context.WithCancel(ctx)

	u, err := url.Parse(m.url)
	if err != nil {
		return fmt.Errorf("invalid control plane URL: %w", err)
	}

	dialer := websocket.Dialer{
		TLSClientConfig: m.tlsConfig,
	}

	conn, _, err := dialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("failed to connect to control plane: %w", err)
	}

	m.connMutex.Lock()
	m.conn = conn
	m.connected = true
	m.connMutex.Unlock()

	go m.sendLoop()
	go m.receiveLoop()
	go m.heartbeatLoop()

	log.Printf("Connected to control plane: %s", m.url)
	return nil
}

// Disconnect closes connection to control plane
func (m *Manager) Disconnect() error {
	if m.cancel != nil {
		m.cancel()
	}

	m.connMutex.Lock()
	defer m.connMutex.Unlock()

	if m.conn != nil {
		err := m.conn.Close()
		m.conn = nil
		m.connected = false
		return err
	}

	return nil
}

// IsConnected returns connection status
func (m *Manager) IsConnected() bool {
	m.connMutex.RLock()
	defer m.connMutex.RUnlock()
	return m.connected
}

// Send sends a message to control plane
func (m *Manager) Send(messageType MessageType, payload map[string]interface{}) error {
	message := &Message{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		Type:      messageType,
		Payload:   payload,
		Timestamp: time.Now().UTC(),
	}

	select {
	case m.sendChan <- message:
		return nil
	case <-m.ctx.Done():
		return fmt.Errorf("connection closed")
	default:
		return fmt.Errorf("send buffer full")
	}
}

// Register registers the agent with control plane
func (m *Manager) Register(registration map[string]interface{}) error {
	return m.Send(MessageTypeRegistration, registration)
}

// SendMetrics sends metrics to control plane
func (m *Manager) SendMetrics(metrics interface{}) error {
	payload := map[string]interface{}{
		"metrics": metrics,
	}
	return m.Send(MessageTypeMetrics, payload)
}

// SendCommandResponse sends command execution response
func (m *Manager) SendCommandResponse(commandID string, result interface{}) error {
	payload := map[string]interface{}{
		"command_id": commandID,
		"result":     result,
	}
	return m.Send(MessageTypeResponse, payload)
}

// RegisterHandler registers a message handler
func (m *Manager) RegisterHandler(messageType MessageType, handler Handler) {
	m.handlersMutex.Lock()
	defer m.handlersMutex.Unlock()
	m.handlers[messageType] = handler
}

// sendLoop handles outgoing messages
func (m *Manager) sendLoop() {
	for {
		select {
		case <-m.ctx.Done():
			return
		case message := <-m.sendChan:
			if err := m.sendMessage(message); err != nil {
				log.Printf("Failed to send message: %v", err)
				m.reconnect()
			}
		}
	}
}

// receiveLoop handles incoming messages
func (m *Manager) receiveLoop() {
	for {
		select {
		case <-m.ctx.Done():
			return
		default:
			message, err := m.receiveMessage()
			if err != nil {
				log.Printf("Failed to receive message: %v", err)
				m.reconnect()
				continue
			}

			if message != nil {
				m.handleMessage(message)
			}
		}
	}
}

// heartbeatLoop sends periodic heartbeat messages
func (m *Manager) heartbeatLoop() {
	ticker := time.NewTicker(m.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			payload := map[string]interface{}{
				"timestamp": time.Now().UTC(),
				"status":    "alive",
			}

			if err := m.Send(MessageTypeHeartbeat, payload); err != nil {
				log.Printf("Failed to send heartbeat: %v", err)
			}
		}
	}
}

// sendMessage sends a message via WebSocket
func (m *Manager) sendMessage(message *Message) error {
	m.connMutex.RLock()
	conn := m.conn
	m.connMutex.RUnlock()

	if conn == nil {
		return fmt.Errorf("not connected")
	}

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	return nil
}

// receiveMessage receives a message via WebSocket
func (m *Manager) receiveMessage() (*Message, error) {
	m.connMutex.RLock()
	conn := m.conn
	m.connMutex.RUnlock()

	if conn == nil {
		return nil, fmt.Errorf("not connected")
	}

	_, data, err := conn.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("failed to read message: %w", err)
	}

	var message Message
	if err := json.Unmarshal(data, &message); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %w", err)
	}

	return &message, nil
}

// handleMessage processes received messages
func (m *Manager) handleMessage(message *Message) {
	m.handlersMutex.RLock()
	handler, exists := m.handlers[message.Type]
	m.handlersMutex.RUnlock()

	if exists {
		if err := handler(message); err != nil {
			log.Printf("Message handler failed: %v", err)
		}
	} else {
		log.Printf("No handler for message type: %s", message.Type)
	}

	// Send acknowledgment for non-heartbeat messages
	if message.Type != MessageTypeHeartbeat && message.Type != MessageTypeAck {
		ackPayload := map[string]interface{}{
			"message_id": message.ID,
			"status":     "received",
		}

		if err := m.Send(MessageTypeAck, ackPayload); err != nil {
			log.Printf("Failed to send acknowledgment: %v", err)
		}
	}
}

// reconnect attempts to reconnect to control plane
func (m *Manager) reconnect() {
	m.connMutex.Lock()
	if m.conn != nil {
		_ = m.conn.Close()
		m.conn = nil
		m.connected = false
	}
	m.connMutex.Unlock()

	retries := 0
	for retries < m.maxRetries {
		select {
		case <-m.ctx.Done():
			return
		case <-time.After(m.reconnectDelay):
			log.Printf("Attempting to reconnect (attempt %d/%d)", retries+1, m.maxRetries)

			if err := m.Connect(m.ctx); err != nil {
				log.Printf("Reconnect failed: %v", err)
				retries++
				m.reconnectDelay *= 2
				if m.reconnectDelay > 60*time.Second {
					m.reconnectDelay = 60 * time.Second
				}
				continue
			}

			log.Printf("Reconnected successfully")
			m.reconnectDelay = 5 * time.Second
			return
		}
	}

	log.Printf("Failed to reconnect after %d attempts", m.maxRetries)
}

// GetReceiveChannel returns the receive channel for external message handling
func (m *Manager) GetReceiveChannel() <-chan *Message {
	return m.receiveChan
}

// SetReconnectDelay sets the reconnection delay
func (m *Manager) SetReconnectDelay(delay time.Duration) {
	m.reconnectDelay = delay
}

// SetHeartbeatInterval sets the heartbeat interval
func (m *Manager) SetHeartbeatInterval(interval time.Duration) {
	m.heartbeatInterval = interval
}

// SetMaxRetries sets the maximum number of reconnection retries
func (m *Manager) SetMaxRetries(maxRetries int) {
	m.maxRetries = maxRetries
}

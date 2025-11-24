package vertexws

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/domain"
)

// VertexClient handles WebSocket connection to Vertex trading platform
type VertexClient struct {
	url            string
	token          string
	conn           *websocket.Conn
	mu             sync.RWMutex
	connected      bool
	reconnectDelay time.Duration
	onOrder        func(*domain.Order)
	onClose        func(int64)
	onModify       func(int64, float64, float64)
	logger         func(string)
	closeCh        chan struct{}
}

// Config holds configuration for Vertex WebSocket client
type Config struct {
	URL            string
	Token          string
	ReconnectDelay time.Duration
}

// New creates a new Vertex WebSocket client
func New(cfg Config) *VertexClient {
	if cfg.ReconnectDelay == 0 {
		cfg.ReconnectDelay = 5 * time.Second
	}

	return &VertexClient{
		url:            cfg.URL,
		token:          cfg.Token,
		reconnectDelay: cfg.ReconnectDelay,
		logger:         func(s string) { log.Println("[vertexws]", s) },
		closeCh:        make(chan struct{}),
	}
}

// OnOrder registers a callback for new orders
func (v *VertexClient) OnOrder(fn func(*domain.Order)) {
	v.onOrder = fn
}

// OnClose registers a callback for close position requests
func (v *VertexClient) OnClose(fn func(ticket int64)) {
	v.onClose = fn
}

// OnModify registers a callback for modify position requests
func (v *VertexClient) OnModify(fn func(ticket int64, sl, tp float64)) {
	v.onModify = fn
}

// Connect establishes WebSocket connection to Vertex
func (v *VertexClient) Connect(ctx context.Context) error {
	v.logger(fmt.Sprintf("connecting to vertex: %s", v.url))

	headers := http.Header{}
	headers.Add("Authorization", "Bearer "+v.token)

	dialer := websocket.Dialer{
		TLSClientConfig:  &tls.Config{InsecureSkipVerify: true},
		HandshakeTimeout: 10 * time.Second,
	}

	conn, resp, err := dialer.Dial(v.url, headers)
	if err != nil {
		if resp != nil {
			v.logger(fmt.Sprintf("connection failed: %v, status: %d", err, resp.StatusCode))
		}
		return fmt.Errorf("failed to connect to vertex: %w", err)
	}

	v.mu.Lock()
	v.conn = conn
	v.connected = true
	v.mu.Unlock()

	v.logger("connected to vertex successfully")

	// Start message reader
	go v.readLoop()

	// Start keepalive/ping
	go v.pingLoop()

	return nil
}

// Close closes the WebSocket connection
func (v *VertexClient) Close() error {
	close(v.closeCh)

	v.mu.Lock()
	defer v.mu.Unlock()

	if v.conn != nil {
		err := v.conn.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
		v.conn.Close()
		v.conn = nil
		v.connected = false
		return err
	}

	return nil
}

// readLoop continuously reads messages from WebSocket
func (v *VertexClient) readLoop() {
	for {
		select {
		case <-v.closeCh:
			return
		default:
		}

		v.mu.RLock()
		conn := v.conn
		v.mu.RUnlock()

		if conn == nil {
			time.Sleep(v.reconnectDelay)
			continue
		}

		messageType, message, err := conn.ReadMessage()
		if err != nil {
			v.logger(fmt.Sprintf("read error: %v", err))
			v.mu.Lock()
			v.connected = false
			v.mu.Unlock()

			// Attempt reconnection
			v.reconnect()
			continue
		}

		if messageType == websocket.TextMessage || messageType == websocket.BinaryMessage {
			v.handleMessage(message)
		}
	}
}

// handleMessage processes incoming WebSocket messages
func (v *VertexClient) handleMessage(data []byte) {
	v.logger(fmt.Sprintf("received message: %s", string(data)))

	var msg map[string]interface{}
	if err := json.Unmarshal(data, &msg); err != nil {
		v.logger(fmt.Sprintf("failed to parse message: %v", err))
		return
	}

	// Determine message type
	msgType, ok := msg["type"].(string)
	if !ok {
		v.logger("message missing 'type' field")
		return
	}

	switch msgType {
	case "order", "new_order":
		v.handleNewOrder(msg)
	case "close_position":
		v.handleClosePosition(msg)
	case "modify_position":
		v.handleModifyPosition(msg)
	case "heartbeat", "ping":
		v.handleHeartbeat(msg)
	default:
		v.logger(fmt.Sprintf("unknown message type: %s", msgType))
	}
}

// handleNewOrder processes new order messages from Vertex
func (v *VertexClient) handleNewOrder(msg map[string]interface{}) {
	// Extract order data
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		data = msg // Fallback if data is at root level
	}

	order := &domain.Order{
		VertexOrderID: getString(data, "order_id"),
		ClientID:      getString(data, "client_id"),
		Symbol:        getString(data, "symbol"),
		Side:          getString(data, "side"),
		Volume:        getFloat(data, "volume"),
		Type:          getString(data, "type"),
		Status:        "NEW",
	}

	// Validate required fields
	if order.VertexOrderID == "" || order.Symbol == "" || order.Side == "" || order.Volume == 0 {
		v.logger(fmt.Sprintf("invalid order data: %+v", data))
		return
	}

	v.logger(fmt.Sprintf("new order: %s %s %.2f %s", order.Side, order.Symbol, order.Volume, order.Type))

	if v.onOrder != nil {
		go v.onOrder(order)
	}
}

// handleClosePosition processes close position requests
func (v *VertexClient) handleClosePosition(msg map[string]interface{}) {
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		data = msg
	}

	ticket := int64(getFloat(data, "ticket"))
	if ticket == 0 {
		v.logger("close position: invalid ticket")
		return
	}

	v.logger(fmt.Sprintf("close position: ticket %d", ticket))

	if v.onClose != nil {
		go v.onClose(ticket)
	}
}

// handleModifyPosition processes modify position requests
func (v *VertexClient) handleModifyPosition(msg map[string]interface{}) {
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		data = msg
	}

	ticket := int64(getFloat(data, "ticket"))
	sl := getFloat(data, "stop_loss")
	tp := getFloat(data, "take_profit")

	if ticket == 0 {
		v.logger("modify position: invalid ticket")
		return
	}

	v.logger(fmt.Sprintf("modify position: ticket %d, SL: %.5f, TP: %.5f", ticket, sl, tp))

	if v.onModify != nil {
		go v.onModify(ticket, sl, tp)
	}
}

// handleHeartbeat responds to heartbeat/ping messages
func (v *VertexClient) handleHeartbeat(msg map[string]interface{}) {
	// Optionally send pong response
	v.logger("heartbeat received")
}

// pingLoop sends periodic ping messages to keep connection alive
func (v *VertexClient) pingLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-v.closeCh:
			return
		case <-ticker.C:
			v.mu.RLock()
			conn := v.conn
			connected := v.connected
			v.mu.RUnlock()

			if !connected || conn == nil {
				continue
			}

			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				v.logger(fmt.Sprintf("ping error: %v", err))
				v.mu.Lock()
				v.connected = false
				v.mu.Unlock()
			}
		}
	}
}

// reconnect attempts to reconnect to Vertex
func (v *VertexClient) reconnect() {
	v.logger("attempting to reconnect...")

	time.Sleep(v.reconnectDelay)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := v.Connect(ctx); err != nil {
		v.logger(fmt.Sprintf("reconnection failed: %v", err))
	}
}

// SendOrderStatus sends order execution status back to Vertex
func (v *VertexClient) SendOrderStatus(vertexOrderID, status, mt5OrderID string) error {
	v.mu.RLock()
	conn := v.conn
	connected := v.connected
	v.mu.RUnlock()

	if !connected || conn == nil {
		return fmt.Errorf("not connected")
	}

	msg := map[string]interface{}{
		"type":            "order_status",
		"vertex_order_id": vertexOrderID,
		"status":          status,
		"mt5_order_id":    mt5OrderID,
		"timestamp":       time.Now().UTC().Format(time.RFC3339),
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return conn.WriteMessage(websocket.TextMessage, data)
}

// Helper functions
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getFloat(m map[string]interface{}, key string) float64 {
	if v, ok := m[key]; ok {
		switch val := v.(type) {
		case float64:
			return val
		case int:
			return float64(val)
		case int64:
			return float64(val)
		}
	}
	return 0
}

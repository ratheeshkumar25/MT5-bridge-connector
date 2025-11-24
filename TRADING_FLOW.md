# Complete Trading Activity Flow

## Overview

This document describes the complete bidirectional trading flow between Vertex Platform, Golang Bridge, and MT5 Terminal.

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    Vertex Platform                           │
│                  (Trading Platform)                          │
└────────────────────────┬─────────────────────────────────────┘
                         │
                         │ WebSocket (wss://api.hybridsolutions.com:2083/ws)
                         │ Bearer Token Authentication
                         │
          ┌──────────────▼──────────────┐
          │   Golang Bridge Service     │
          │  ┌──────────────────────┐   │
          │  │ Vertex WS Client     │───┼─── Receives orders from Vertex
          │  └──────────────────────┘   │
          │  ┌──────────────────────┐   │
          │  │ Fiber REST API       │───┼─── Manual order submission
          │  └──────────────────────┘   │
          │  ┌──────────────────────┐   │
          │  │ Order UseCase        │───┼─── Business logic
          │  └──────────────────────┘   │
          │  ┌──────────────────────┐   │
          │  │ MTSocket TCP Client  │───┼─── Communicates with MT5
          │  └──────────────────────┘   │
          │  ┌──────────────────────┐   │
          │  │ MySQL + NATS         │───┼─── Persistence + Events
          │  └──────────────────────┘   │
          └──────────────┬───────────────┘
                         │
                         │ TCP Socket (Framed JSON Protocol)
                         │ Port 5001
                         │
          ┌──────────────▼──────────────┐
          │      VPS/Server             │
          │  ┌──────────────────────┐   │
          │  │ MT5 Terminal         │   │
          │  │ ┌──────────────────┐ │   │
          │  │ │ MT5BridgeEA_JSON │ │   │
          │  │ │ (Socket Server)  │ │   │
          │  │ └──────────────────┘ │   │
          │  └──────────────────────┘   │
          └─────────────────────────────┘
```

## Complete Trading Operations

### 1. Order Creation Flow (Vertex → MT5)

**Steps:**
1. Vertex sends order via WebSocket to Bridge
2. Bridge validates order and stores in MySQL
3. Bridge sends order to MT5 EA via TCP
4. MT5 EA executes trade using `OrderSend()`
5. MT5 EA returns ticket number
6. Bridge updates MySQL with ticket
7. Bridge publishes event to NATS
8. Bridge sends status back to Vertex

**Message Types:**
- **Vertex → Bridge:** `{"type": "order", "data": {...}}`
- **Bridge → MT5:** `{"req_id": "r-123", "type": "order", "body": {...}}`
- **MT5 → Bridge:** `{"req_id": "r-123", "type": "ack", "status": "ack", "mt5_order_id": "123456"}`

**API Endpoint:**
```bash
POST http://localhost:8080/orders
Content-Type: application/json

{
  "vertex_order_id": "VERTEX123",
  "client_id": "CLIENT001",
  "symbol": "EURUSD",
  "side": "BUY",
  "volume": 0.1,
  "type": "MARKET"
}
```

---

### 2. Get Open Positions (Query Balance & Positions)

**Steps:**
1. Request positions via API or Vertex WebSocket
2. Bridge sends query to MT5 EA
3. MT5 EA iterates through all positions using `PositionsTotal()` and `PositionGetTicket()`
4. MT5 EA serializes positions to JSON array
5. MT5 EA returns all open positions
6. Bridge parses and returns to client

**Message Types:**
- **Bridge → MT5:** `{"req_id": "r-124", "type": "get_positions", "body": {"symbol": ""}}`
- **MT5 → Bridge:** `{"req_id": "r-124", "type": "positions", "status": "ok", "body": [...]}`

**API Endpoint:**
```bash
GET http://localhost:8080/positions?symbol=EURUSD
```

**Response Example:**
```json
{
  "positions": [
    {
      "ticket": 123456,
      "symbol": "EURUSD",
      "type": "BUY",
      "volume": 0.1,
      "open_price": 1.12345,
      "current_price": 1.12456,
      "stop_loss": 1.12000,
      "take_profit": 1.13000,
      "profit": 11.00,
      "swap": -0.50,
      "open_time": "2025-11-24 10:30:00"
    }
  ]
}
```

---

### 3. Close Position

**Steps:**
1. Request to close position (via API or Vertex WS)
2. Bridge sends close request to MT5 EA
3. MT5 EA selects position using `PositionSelectByTicket()`
4. MT5 EA executes opposite trade to close using `OrderSend()` with `TRADE_ACTION_DEAL`
5. MT5 EA confirms closure
6. Bridge updates database
7. Bridge notifies Vertex

**Message Types:**
- **Bridge → MT5:** `{"req_id": "r-125", "type": "close_position", "body": {"ticket": 123456}}`
- **MT5 → Bridge:** `{"req_id": "r-125", "type": "ack", "status": "ok"}`

**API Endpoint:**
```bash
POST http://localhost:8080/positions/123456/close
Content-Type: application/json

{
  "volume": 0.05,     // Optional: partial close
  "slippage": 20      // Optional: slippage in points
}
```

---

### 4. Modify Position (Update SL/TP)

**Steps:**
1. Request to modify SL/TP
2. Bridge sends modify request to MT5 EA
3. MT5 EA uses `OrderSend()` with `TRADE_ACTION_SLTP`
4. MT5 EA updates position
5. Bridge confirms modification

**Message Types:**
- **Bridge → MT5:** `{"req_id": "r-126", "type": "modify_position", "body": {"ticket": 123456, "stop_loss": 1.12000, "take_profit": 1.13000}}`
- **MT5 → Bridge:** `{"req_id": "r-126", "type": "ack", "status": "ok"}`

**API Endpoint:**
```bash
POST http://localhost:8080/positions/123456/modify
Content-Type: application/json

{
  "stop_loss": 1.12000,
  "take_profit": 1.13000
}
```

---

### 5. Get Account Information

**Steps:**
1. Request account info
2. Bridge queries MT5 EA
3. MT5 EA gathers all account data using `AccountInfo*()` functions
4. MT5 EA returns JSON with balance, equity, margin, profit
5. Bridge returns to client

**Message Types:**
- **Bridge → MT5:** `{"req_id": "r-127", "type": "get_account"}`
- **MT5 → Bridge:** `{"req_id": "r-127", "type": "account", "status": "ok", "body": {...}}`

**API Endpoint:**
```bash
GET http://localhost:8080/account
```

**Response Example:**
```json
{
  "balance": 10000.00,
  "equity": 10150.00,
  "margin": 500.00,
  "free_margin": 9650.00,
  "margin_level": 2030.00,
  "profit": 150.00,
  "currency": "USD",
  "leverage": 100,
  "account_number": "12345678",
  "account_name": "Demo Account",
  "server": "MetaQuotes-Demo"
}
```

---

## Protocol Details

### Framed JSON Protocol

All messages between Bridge and MT5 use a framed protocol:

```
[4-byte length (big-endian)] + [JSON payload]
```

**Example:**
```
Length: 0x00000045 (69 bytes)
Payload: {"req_id":"r-123","type":"order","body":{"symbol":"EURUSD","side":"BUY","volume":0.1}}
```

### Message Types Supported

**Bridge → MT5:**
- `ping` - Heartbeat
- `order` - Create new order
- `close_position` - Close position
- `modify_position` - Modify SL/TP
- `get_positions` - Query open positions
- `get_account` - Query account info

**MT5 → Bridge:**
- `pong` - Heartbeat response
- `ack` - Acknowledgment with status
- `positions` - Position list
- `account` - Account information
- `error` - Error response

---

## Vertex WebSocket Integration

### Connection Setup

```go
// Configuration
cfg := vertexws.Config{
    URL:            "wss://api.hybridsolutions.com:2083/ws",
    Token:          "<bearer_token>",
    ReconnectDelay: 5 * time.Second,
}

client := vertexws.New(cfg)

// Register callbacks
client.OnOrder(func(order *domain.Order) {
    // Handle new order from Vertex
    log.Printf("New order: %+v", order)
})

client.OnClose(func(ticket int64) {
    // Handle close position request
    log.Printf("Close position: %d", ticket)
})

// Connect
ctx := context.Background()
err := client.Connect(ctx)
```

### Expected Message Format from Vertex

```json
{
  "type": "order",
  "data": {
    "order_id": "VERTEX123",
    "client_id": "CLIENT001",
    "symbol": "EURUSD",
    "side": "BUY",
    "volume": 0.1,
    "type": "MARKET"
  }
}
```

---

## Complete API Endpoints

### Orders
- `POST /orders` - Create order
- `GET /orders/:id` - Get order by ID
- `GET /orders` - List orders

### Positions
- `GET /positions` - Get all open positions
- `POST /positions/:ticket/close` - Close position
- `POST /positions/:ticket/modify` - Modify SL/TP

### Account
- `GET /account` - Get account info
- `GET /health` - Health check

---

## Data Flow Summary

### Order Execution Flow
```
Vertex WS → Bridge (validates) → MySQL (stores) → MT5 EA (executes) → MySQL (updates) → NATS (publishes) → Vertex WS (notifies)
```

### Position Query Flow
```
API Request → Bridge → MT5 EA → Bridge → API Response
```

### Real-time Updates Flow
```
MT5 EA (detects fill/close) → Bridge (onMessage) → NATS (publishes) → Vertex WS (pushes)
```

---

## Environment Variables

```bash
# MySQL Configuration
export MYSQL_DSN="root:password@tcp(127.0.0.1:3306)/bridge?parseTime=true"

# NATS Configuration
export NATS_URL="nats://127.0.0.1:4222"

# MT5 Socket Configuration
export MTSOCKET_ADDR="192.168.1.232:5001"

# Vertex WebSocket Configuration
export VERTEX_WS_URL="wss://api.hybridsolutions.com:2083/ws"
export VERTEX_TOKEN="<your_bearer_token>"

# HTTP API Configuration
export HTTP_ADDR=":8080"

# Logging
export LOG_LEVEL="debug"
export LOG_JSON=false
```

---

## Deployment Checklist

### Bridge Service
- [x] MySQL database running
- [x] NATS server running
- [x] Environment variables configured
- [x] Binary built: `go build -o bin/bridge ./cmd`
- [x] Service started: `./bin/bridge`

### MT5 Terminal
- [ ] MT5BridgeEA_JSON.mq5 compiled in MetaEditor
- [ ] EA attached to any chart
- [ ] Port 5001 listening
- [ ] EA showing "Socket Server READY" message
- [ ] Firewall allowing TCP 5001

### Vertex Integration
- [ ] Bearer token obtained from Vertex API
- [ ] WebSocket URL verified
- [ ] Test connection established
- [ ] Message format validated

---

## Testing Commands

```bash
# Test health
curl http://localhost:8080/health

# Create order
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "vertex_order_id": "TEST001",
    "symbol": "EURUSD",
    "side": "BUY",
    "volume": 0.01,
    "type": "MARKET"
  }'

# Get positions
curl http://localhost:8080/positions

# Get account
curl http://localhost:8080/account

# Close position
curl -X POST http://localhost:8080/positions/123456/close

# Modify position
curl -X POST http://localhost:8080/positions/123456/modify \
  -H "Content-Type: application/json" \
  -d '{
    "stop_loss": 1.12000,
    "take_profit": 1.13000
  }'
```

---

## Next Steps

1. **Test Vertex WebSocket Connection**
   - Obtain valid Bearer token
   - Run `test_vertex_ws.go` to observe message format
   - Adjust parsing logic if needed

2. **Update MT5 EA on Production**
   - Copy `MT5BridgeEA_JSON.mq5` to MT5 terminal
   - Compile in MetaEditor
   - Attach to chart and verify connection

3. **Integrate Vertex Client into Bridge**
   - Add VertexWS initialization to `app.go`
   - Wire up callbacks to order usecase
   - Test end-to-end flow

4. **Add Real-time Notifications**
   - Implement unsolicited message handling from MT5
   - Send position updates back to Vertex
   - Add WebSocket broadcast for trading activity

5. **Production Hardening**
   - Add authentication to REST API
   - Implement rate limiting
   - Add monitoring and alerting
   - Setup error recovery and circuit breakers

---

## Support & Maintenance

### Logs Location
- Bridge logs: stdout (can redirect to file)
- MT5 EA logs: MT5 Terminal → Experts tab
- MySQL logs: `/var/log/mysql/`
- NATS logs: stdout

### Common Issues

**Bridge can't connect to MT5:**
- Check MT5 EA is running
- Verify port 5001 is listening: `netstat -an | grep 5001`
- Check firewall rules
- Verify MTSOCKET_ADDR environment variable

**Vertex WebSocket connection fails:**
- Verify bearer token is valid
- Check network connectivity
- Review WebSocket URL
- Check TLS certificate (using InsecureSkipVerify for testing)

**Orders not executing:**
- Check MT5 terminal has valid login
- Verify symbol exists and is tradeable
- Check account has sufficient margin
- Review MT5 EA logs for errors

---

## Architecture Benefits

✅ **Separation of Concerns** - Clean hexagonal architecture
✅ **Scalability** - Can add multiple bridges for different MT5 accounts
✅ **Reliability** - Automatic reconnection for all connections
✅ **Observability** - MySQL persistence + NATS events
✅ **Flexibility** - Support for both WebSocket and REST API
✅ **Real-time** - Bidirectional communication
✅ **Complete Trading Lifecycle** - Create, modify, close, query


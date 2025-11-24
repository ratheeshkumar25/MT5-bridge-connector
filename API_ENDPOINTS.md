# MT5 Bridge - API Endpoints Reference

Base URL: `http://localhost:8080`

---

## 1. Health Check

**Endpoint:** `GET /health`

```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "ok",
  "timestamp": "2025-11-24T12:00:00Z",
  "service": "mt5-bridge"
}
```

---

## 2. Create Order

**Endpoint:** `POST /orders`

### BUY Order
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "vertex_order_id": "VERTEX123",
    "client_id": "CLIENT001",
    "symbol": "EURUSD",
    "side": "BUY",
    "volume": 0.1,
    "type": "MARKET"
  }'
```

### SELL Order
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "vertex_order_id": "VERTEX456",
    "client_id": "CLIENT001",
    "symbol": "GBPUSD",
    "side": "SELL",
    "volume": 0.05,
    "type": "MARKET"
  }'
```

**Response:**
```json
{
  "vertex_order_id": "VERTEX123",
  "status": "accepted",
  "message": "Order submitted successfully",
  "timestamp": "2025-11-24T12:00:00Z"
}
```

---

## 3. Get All Orders

**Endpoint:** `GET /orders`

```bash
# Get all orders
curl http://localhost:8080/orders

# Get orders with filters
curl "http://localhost:8080/orders?client_id=CLIENT001&status=NEW&limit=10&offset=0"
```

**Query Parameters:**
- `client_id` - Filter by client ID
- `status` - Filter by status (NEW, FILLED, etc.)
- `limit` - Max number of results (default: 100)
- `offset` - Offset for pagination (default: 0)

---

## 4. Get Order by ID

**Endpoint:** `GET /orders/:id`

```bash
curl http://localhost:8080/orders/VERTEX123
```

---

## 5. Get Open Positions

**Endpoint:** `GET /positions`

```bash
# Get all positions
curl http://localhost:8080/positions

# Get positions for specific symbol
curl "http://localhost:8080/positions?symbol=EURUSD"
```

**Response:**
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
      "open_time": "2025-11-24T10:30:00Z"
    }
  ]
}
```

---

## 6. Close Position

**Endpoint:** `POST /positions/:ticket/close`

### Full Close (Close Entire Position)
```bash
curl -X POST http://localhost:8080/positions/123456/close
```

### Partial Close (Close Specific Volume)
```bash
curl -X POST http://localhost:8080/positions/123456/close \
  -H "Content-Type: application/json" \
  -d '{
    "volume": 0.05,
    "slippage": 20
  }'
```

**Request Body (Optional):**
- `volume` - Volume to close (omit for full close)
- `slippage` - Maximum slippage in points (default: 20)

---

## 7. Modify Position (Update SL/TP)

**Endpoint:** `POST /positions/:ticket/modify`

```bash
curl -X POST http://localhost:8080/positions/123456/modify \
  -H "Content-Type: application/json" \
  -d '{
    "stop_loss": 1.12000,
    "take_profit": 1.13000
  }'
```

**Request Body:**
- `stop_loss` - New stop loss price
- `take_profit` - New take profit price

---

## 8. Get Account Information

**Endpoint:** `GET /account`

```bash
curl http://localhost:8080/account
```

**Response:**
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

## Error Responses

All errors follow this format:

```json
{
  "error": "Error message here",
  "status": 400,
  "timestamp": "2025-11-24T12:00:00Z"
}
```

**Common HTTP Status Codes:**
- `200 OK` - Success
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request parameters
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

---

## Validation Examples

### Missing Required Fields
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "symbol": "EURUSD",
    "side": "BUY",
    "volume": 0.1
  }'
# Error: Missing required fields: vertex_order_id, symbol, side
```

### Invalid Side
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "vertex_order_id": "TEST123",
    "symbol": "EURUSD",
    "side": "INVALID",
    "volume": 0.1
  }'
# Error: Side must be BUY or SELL
```

### Invalid Volume
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "vertex_order_id": "TEST123",
    "symbol": "EURUSD",
    "side": "BUY",
    "volume": 0
  }'
# Error: Volume must be greater than 0
```

---

## Quick Test Script

Run all tests at once:
```bash
chmod +x API_TEST_COMMANDS.sh
./API_TEST_COMMANDS.sh
```

Or run individual commands from above.

---

## Using with jq (Pretty Print JSON)

All examples above can be piped through `jq` for pretty formatting:

```bash
curl -s http://localhost:8080/health | jq
curl -s http://localhost:8080/positions | jq
curl -s http://localhost:8080/account | jq
```

---

## Postman Collection

You can also import these endpoints into Postman:

1. Create new collection: "MT5 Bridge"
2. Add requests for each endpoint above
3. Set base URL: `http://localhost:8080`
4. Add Content-Type header: `application/json` for POST requests

---

## WebSocket Integration (Coming from Vertex)

When Vertex sends orders via WebSocket, they'll be processed automatically through the same flow as the REST API.

Expected message format from Vertex:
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

The bridge will:
1. Receive via WebSocket
2. Validate and store in MySQL
3. Send to MT5 EA
4. Return status to Vertex
5. Publish event to NATS

---

## Summary Table

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | /health | Health check |
| POST | /orders | Create new order |
| GET | /orders | List all orders |
| GET | /orders/:id | Get specific order |
| GET | /positions | Get open positions |
| POST | /positions/:ticket/close | Close position |
| POST | /positions/:ticket/modify | Modify SL/TP |
| GET | /account | Get account info |

---

**Total Endpoints:** 8
**Authentication:** None (add in production)
**Rate Limiting:** None (add in production)
**API Version:** v1.0

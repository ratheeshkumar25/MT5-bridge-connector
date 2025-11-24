#!/bin/bash

# MT5 Bridge API Test Commands
# Base URL
BASE_URL="http://localhost:8080"

echo "=================================================="
echo "MT5 Bridge API - Complete Test Suite"
echo "=================================================="
echo ""

# 1. Health Check
echo "1. Health Check"
echo "GET $BASE_URL/health"
curl -s $BASE_URL/health | jq
echo ""
echo "=================================================="
echo ""

# 2. Create Order (BUY)
echo "2. Create Order - BUY EURUSD"
echo "POST $BASE_URL/orders"
curl -s -X POST $BASE_URL/orders \
  -H "Content-Type: application/json" \
  -d '{
    "vertex_order_id": "VERTEX_BUY_001",
    "client_id": "CLIENT001",
    "symbol": "EURUSD",
    "side": "BUY",
    "volume": 0.01,
    "type": "MARKET"
  }' | jq
echo ""
echo "=================================================="
echo ""

# 3. Create Order (SELL)
echo "3. Create Order - SELL GBPUSD"
echo "POST $BASE_URL/orders"
curl -s -X POST $BASE_URL/orders \
  -H "Content-Type: application/json" \
  -d '{
    "vertex_order_id": "VERTEX_SELL_001",
    "client_id": "CLIENT001",
    "symbol": "GBPUSD",
    "side": "SELL",
    "volume": 0.02,
    "type": "MARKET"
  }' | jq
echo ""
echo "=================================================="
echo ""

# 4. Get All Orders
echo "4. Get All Orders"
echo "GET $BASE_URL/orders"
curl -s "$BASE_URL/orders" | jq
echo ""
echo "=================================================="
echo ""

# 5. Get Orders with Filters
echo "5. Get Orders with Filters (client_id, status, limit)"
echo "GET $BASE_URL/orders?client_id=CLIENT001&status=NEW&limit=10"
curl -s "$BASE_URL/orders?client_id=CLIENT001&status=NEW&limit=10" | jq
echo ""
echo "=================================================="
echo ""

# 6. Get Specific Order by ID
echo "6. Get Specific Order by ID"
echo "GET $BASE_URL/orders/VERTEX_BUY_001"
curl -s $BASE_URL/orders/VERTEX_BUY_001 | jq
echo ""
echo "=================================================="
echo ""

# 7. Get All Positions
echo "7. Get All Positions"
echo "GET $BASE_URL/positions"
curl -s $BASE_URL/positions | jq
echo ""
echo "=================================================="
echo ""

# 8. Get Positions Filtered by Symbol
echo "8. Get Positions Filtered by Symbol"
echo "GET $BASE_URL/positions?symbol=EURUSD"
curl -s "$BASE_URL/positions?symbol=EURUSD" | jq
echo ""
echo "=================================================="
echo ""

# 9. Close Position (Full)
echo "9. Close Position (Full Close)"
echo "POST $BASE_URL/positions/123456/close"
curl -s -X POST $BASE_URL/positions/123456/close | jq
echo ""
echo "=================================================="
echo ""

# 10. Close Position (Partial with Volume)
echo "10. Close Position (Partial Close - 0.05 lots)"
echo "POST $BASE_URL/positions/123456/close"
curl -s -X POST $BASE_URL/positions/123456/close \
  -H "Content-Type: application/json" \
  -d '{
    "volume": 0.05,
    "slippage": 20
  }' | jq
echo ""
echo "=================================================="
echo ""

# 11. Modify Position (Update SL/TP)
echo "11. Modify Position - Update Stop Loss & Take Profit"
echo "POST $BASE_URL/positions/123456/modify"
curl -s -X POST $BASE_URL/positions/123456/modify \
  -H "Content-Type: application/json" \
  -d '{
    "stop_loss": 1.12000,
    "take_profit": 1.13000
  }' | jq
echo ""
echo "=================================================="
echo ""

# 12. Get Account Information
echo "12. Get Account Information (Balance, Equity, Margin, Profit)"
echo "GET $BASE_URL/account"
curl -s $BASE_URL/account | jq
echo ""
echo "=================================================="
echo ""

# 13. Test Invalid Order (Missing Required Fields)
echo "13. Test Validation - Missing Required Fields"
echo "POST $BASE_URL/orders"
curl -s -X POST $BASE_URL/orders \
  -H "Content-Type: application/json" \
  -d '{
    "symbol": "EURUSD",
    "side": "BUY",
    "volume": 0.1
  }' | jq
echo ""
echo "=================================================="
echo ""

# 14. Test Invalid Side
echo "14. Test Validation - Invalid Side"
echo "POST $BASE_URL/orders"
curl -s -X POST $BASE_URL/orders \
  -H "Content-Type: application/json" \
  -d '{
    "vertex_order_id": "TEST123",
    "symbol": "EURUSD",
    "side": "INVALID",
    "volume": 0.1
  }' | jq
echo ""
echo "=================================================="
echo ""

# 15. Test Invalid Volume (Zero or Negative)
echo "15. Test Validation - Invalid Volume (0)"
echo "POST $BASE_URL/orders"
curl -s -X POST $BASE_URL/orders \
  -H "Content-Type: application/json" \
  -d '{
    "vertex_order_id": "TEST456",
    "symbol": "EURUSD",
    "side": "BUY",
    "volume": 0
  }' | jq
echo ""
echo "=================================================="
echo ""

echo "All API tests completed!"
echo ""

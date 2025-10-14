# CryptoStream Gateway - API Documentation

## Overview

The CryptoStream Gateway API provides both WebSocket streaming and REST endpoints for real-time crypto market data and system control.

## Base URLs

- **WebSocket**: `ws://localhost:8080`
- **REST API**: `http://localhost:3000`

## Authentication

### JWT Authentication (Optional)

When `REQUIRE_AUTH=true`, all requests require a valid JWT token.

#### Get Token

```http
POST /api/admin/token
Content-Type: application/json

{
  "username": "admin",
  "password": "admin123"
}
```

**Response:**
```json
{
  "success": true,
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expiresIn": "24h"
}
```

#### Use Token

**WebSocket:**
```
ws://localhost:8080/ws?symbol=BTC-USD&token=YOUR_JWT_TOKEN
```

**REST API:**
```http
GET /api/symbols/BTC-USD/status
Authorization: Bearer YOUR_JWT_TOKEN
```

## WebSocket API

### Connect to Stream

**Endpoint:** `ws://localhost:8080/ws`

**Query Parameters:**
- `symbol` (required): Symbol to stream (e.g., `BTC-USD`, `ETH-USD`)
- `token` (optional): JWT authentication token

**Example:**
```javascript
const ws = new WebSocket('ws://localhost:8080/ws?symbol=BTC-USD');

ws.onopen = () => {
  console.log('Connected');
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Received:', data);
};

ws.onerror = (error) => {
  console.error('Error:', error);
};

ws.onclose = () => {
  console.log('Disconnected');
};
```

### Message Types

#### Tick Message

Real-time bid/ask quotes.

```json
{
  "type": "tick",
  "symbol": "BTC-USD",
  "bid": 67890.12,
  "ask": 67891.05,
  "ts": 1714412345678,
  "v": 1,
  "processed_at": 1714412345690,
  "router_id": "router-1"
}
```

**Fields:**
- `type`: Message type (`"tick"`)
- `symbol`: Trading pair
- `bid`: Best bid price
- `ask`: Best ask price
- `ts`: Original timestamp (milliseconds since epoch)
- `v`: Schema version
- `processed_at`: Processing timestamp (added by stream-router)
- `router_id`: Router instance ID

#### Trade Message

Executed trades.

```json
{
  "type": "trade",
  "symbol": "BTC-USD",
  "price": 67890.50,
  "size": 0.005,
  "side": "buy",
  "ts": 1714412345680,
  "v": 1,
  "processed_at": 1714412345695,
  "router_id": "router-1"
}
```

**Fields:**
- `type`: Message type (`"trade"`)
- `symbol`: Trading pair
- `price`: Execution price
- `size`: Trade size
- `side`: `"buy"` or `"sell"`
- `ts`: Original timestamp
- `v`: Schema version
- `processed_at`: Processing timestamp
- `router_id`: Router instance ID

### Connection Management

#### Ping/Pong

The server sends ping frames every 54 seconds. Clients must respond with pong frames or the connection will be closed after 60 seconds.

Most WebSocket libraries handle this automatically.

#### Reconnection

If disconnected, clients should implement exponential backoff:

```javascript
let reconnectDelay = 1000; // Start with 1 second

function connect() {
  const ws = new WebSocket('ws://localhost:8080/ws?symbol=BTC-USD');
  
  ws.onclose = () => {
    setTimeout(() => {
      reconnectDelay = Math.min(reconnectDelay * 2, 30000); // Max 30s
      connect();
    }, reconnectDelay);
  };
  
  ws.onopen = () => {
    reconnectDelay = 1000; // Reset on successful connection
  };
}
```

### Error Responses

#### 400 Bad Request
```json
{
  "error": "symbol parameter required"
}
```

#### 401 Unauthorized
```json
{
  "error": "unauthorized"
}
```

#### 429 Too Many Requests
Connection rejected due to rate limiting or max connections reached.

## REST API

### Health Endpoints

#### Liveness Check

Check if service is alive.

```http
GET /health/liveness
```

**Response:**
```json
{
  "status": "ok"
}
```

#### Readiness Check

Check if service is ready to serve traffic.

```http
GET /health/readiness
```

**Response (Ready):**
```json
{
  "status": "ready",
  "checks": {
    "redis": "ok",
    "kafka": "ok"
  }
}
```

**Response (Not Ready):**
```json
{
  "status": "not ready",
  "checks": {
    "redis": "ok",
    "kafka": "error"
  }
}
```

### Symbol Endpoints

#### Get Symbol Status

Get operational status of a symbol.

```http
GET /api/symbols/:symbol/status
```

**Parameters:**
- `symbol`: Symbol name (e.g., `BTC-USD`)

**Response:**
```json
{
  "symbol": "BTC-USD",
  "paused": false,
  "status": {
    "paused": false
  }
}
```

**Response (Paused):**
```json
{
  "symbol": "BTC-USD",
  "paused": true,
  "status": {
    "paused": true,
    "reason": "Manual pause",
    "timestamp": 1714412345678
  }
}
```

#### Get Latest Market Data

Get latest cached market data for a symbol.

```http
GET /api/symbols/:symbol/latest
```

**Parameters:**
- `symbol`: Symbol name

**Response:**
```json
{
  "symbol": "BTC-USD",
  "data": {
    "type": "tick",
    "symbol": "BTC-USD",
    "bid": 67890.12,
    "ask": 67891.05,
    "ts": 1714412345678,
    "v": 1
  }
}
```

**Response (No Data):**
```http
HTTP/1.1 404 Not Found
```
```json
{
  "error": "No data found for symbol"
}
```

#### Pause Symbol

Pause market data generation for a symbol.

```http
POST /api/symbols/:symbol/pause
Content-Type: application/json
Authorization: Bearer YOUR_JWT_TOKEN

{
  "reason": "Maintenance"
}
```

**Parameters:**
- `symbol`: Symbol name

**Body:**
- `reason` (optional): Reason for pausing

**Response:**
```json
{
  "success": true,
  "message": "Symbol BTC-USD paused",
  "symbol": "BTC-USD"
}
```

#### Resume Symbol

Resume market data generation for a symbol.

```http
POST /api/symbols/:symbol/resume
Authorization: Bearer YOUR_JWT_TOKEN
```

**Parameters:**
- `symbol`: Symbol name

**Response:**
```json
{
  "success": true,
  "message": "Symbol BTC-USD resumed",
  "symbol": "BTC-USD"
}
```

### Admin Endpoints

#### Generate Token

Generate JWT authentication token.

```http
POST /api/admin/token
Content-Type: application/json

{
  "username": "admin",
  "password": "admin123"
}
```

**Response:**
```json
{
  "success": true,
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expiresIn": "24h"
}
```

**Response (Invalid Credentials):**
```http
HTTP/1.1 401 Unauthorized
```
```json
{
  "error": "Invalid credentials"
}
```

#### Get System Stats

Get system statistics.

```http
GET /api/admin/stats
Authorization: Bearer YOUR_JWT_TOKEN
```

**Response:**
```json
{
  "uptime": 3600,
  "memory": {
    "rss": 50331648,
    "heapTotal": 20971520,
    "heapUsed": 15728640,
    "external": 1048576
  },
  "version": "v18.17.0",
  "env": "production"
}
```

### Metrics Endpoint

Prometheus metrics endpoint.

```http
GET /metrics
```

**Response:**
```
# HELP api_control_http_requests_total Total number of HTTP requests
# TYPE api_control_http_requests_total counter
api_control_http_requests_total{method="GET",route="/api/symbols/:symbol/status",status="200"} 1234

# HELP api_control_http_request_duration_seconds Duration of HTTP requests in seconds
# TYPE api_control_http_request_duration_seconds histogram
api_control_http_request_duration_seconds_bucket{method="GET",route="/api/symbols/:symbol/status",status="200",le="0.005"} 1000
...
```

## Error Handling

### Standard Error Response

```json
{
  "error": {
    "message": "Error description",
    "status": 400
  }
}
```

### HTTP Status Codes

- `200 OK`: Successful request
- `400 Bad Request`: Invalid request parameters
- `401 Unauthorized`: Missing or invalid authentication
- `403 Forbidden`: Insufficient permissions
- `404 Not Found`: Resource not found
- `429 Too Many Requests`: Rate limit exceeded
- `500 Internal Server Error`: Server error
- `503 Service Unavailable`: Service not ready

## Rate Limits

### API Control

- **Rate**: 100 requests per minute per IP
- **Headers:**
  - `X-RateLimit-Limit`: Rate limit ceiling
  - `X-RateLimit-Remaining`: Requests remaining
  - `X-RateLimit-Reset`: Time when limit resets (Unix timestamp)

### WebSocket

- **Connections**: Maximum 60,000 concurrent connections per gateway instance
- **Message Rate**: No explicit limit, but slow clients may be disconnected

## Code Examples

### Node.js

```javascript
const WebSocket = require('ws');
const axios = require('axios');

// WebSocket streaming
const ws = new WebSocket('ws://localhost:8080/ws?symbol=BTC-USD');

ws.on('open', () => {
  console.log('Connected to stream');
});

ws.on('message', (data) => {
  const message = JSON.parse(data);
  console.log(`${message.type}: ${message.symbol} @ ${message.price || message.bid}`);
});

// REST API
async function pauseSymbol(symbol) {
  const response = await axios.post(
    `http://localhost:3000/api/symbols/${symbol}/pause`,
    { reason: 'Maintenance' }
  );
  console.log(response.data);
}
```

### Python

```python
import websocket
import json
import requests

# WebSocket streaming
def on_message(ws, message):
    data = json.loads(message)
    print(f"{data['type']}: {data['symbol']} @ {data.get('price', data.get('bid'))}")

def on_open(ws):
    print("Connected to stream")

ws = websocket.WebSocketApp(
    "ws://localhost:8080/ws?symbol=BTC-USD",
    on_open=on_open,
    on_message=on_message
)

ws.run_forever()

# REST API
def pause_symbol(symbol):
    response = requests.post(
        f"http://localhost:3000/api/symbols/{symbol}/pause",
        json={"reason": "Maintenance"}
    )
    print(response.json())
```

### Go

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "github.com/gorilla/websocket"
)

type Message struct {
    Type   string  `json:"type"`
    Symbol string  `json:"symbol"`
    Bid    float64 `json:"bid,omitempty"`
    Ask    float64 `json:"ask,omitempty"`
    Price  float64 `json:"price,omitempty"`
    TS     int64   `json:"ts"`
}

func main() {
    url := "ws://localhost:8080/ws?symbol=BTC-USD"
    
    conn, _, err := websocket.DefaultDialer.Dial(url, nil)
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    for {
        _, message, err := conn.ReadMessage()
        if err != nil {
            log.Fatal(err)
        }

        var msg Message
        if err := json.Unmarshal(message, &msg); err != nil {
            log.Println("Error parsing:", err)
            continue
        }

        fmt.Printf("%s: %s\n", msg.Type, msg.Symbol)
    }
}
```

## Troubleshooting

### Connection Issues

**Problem:** WebSocket connection fails

**Solutions:**
1. Check if service is running: `curl http://localhost:8080/healthz`
2. Verify symbol parameter is provided
3. Check authentication token if auth is enabled
4. Review connection limit

### Authentication Errors

**Problem:** 401 Unauthorized

**Solutions:**
1. Verify token is valid and not expired
2. Check token is passed correctly (query param or header)
3. Ensure `REQUIRE_AUTH` is configured correctly

### No Data Received

**Problem:** Connected but no messages received

**Solutions:**
1. Verify market-sim is generating data
2. Check stream-router is processing
3. Verify Redis pub/sub is working
4. Review symbol name is correct

## Support

For issues or questions:
- GitHub Issues: https://github.com/yourusername/CryptoStream-Gateway/issues
- Email: support@example.com


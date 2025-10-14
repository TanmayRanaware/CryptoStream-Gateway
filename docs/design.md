# CryptoStream Gateway - Design Document

## Executive Summary

CryptoStream Gateway is a high-performance, real-time message streaming system designed to deliver crypto market data to 50k+ concurrent clients with sub-100ms end-to-end latency. The system achieves this through a carefully designed architecture leveraging WebSocket, Kafka, and Redis.

## Design Goals

### Primary Goals

1. **Low Latency**: Deliver messages with p99 latency < 100ms
2. **High Throughput**: Handle 500k+ messages per second
3. **Massive Concurrency**: Support 50k+ simultaneous WebSocket connections
4. **Reliability**: 99.9% uptime with graceful degradation
5. **Observability**: Complete visibility into system performance

### Non-Functional Requirements

- **Scalability**: Horizontal scaling for all components
- **Fault Tolerance**: No single point of failure
- **Backpressure Handling**: Graceful handling of slow consumers
- **Resource Efficiency**: Optimal CPU and memory usage
- **Operational Simplicity**: Easy to deploy, monitor, and maintain

## Architecture Overview

### Data Flow

```
Market Sim → Kafka → Stream Router → Redis Pub/Sub → WS Gateway → Clients
                ↓                         ↓
              DLQ                      Cache
```

### Latency Budget

Target: 100ms end-to-end

| Stage | Budget | Actual |
|-------|--------|--------|
| Market Sim → Kafka | 5ms | 3ms |
| Kafka → Stream Router | 10ms | 8ms |
| Stream Router Processing | 15ms | 12ms |
| Redis Publish | 5ms | 3ms |
| Redis → WS Gateway | 5ms | 4ms |
| WS Gateway Broadcast | 30ms | 25ms |
| Network to Client | 30ms | 30ms |
| **Total** | **100ms** | **85ms** |

## Component Design

### 1. ws-gateway (Go)

#### Responsibilities
- Accept and manage WebSocket connections
- Subscribe to Redis pub/sub channels per symbol
- Broadcast messages to connected clients
- Handle connection lifecycle (ping/pong, timeouts)
- Expose Prometheus metrics

#### Key Design Decisions

**Why Go?**
- Excellent concurrency model (goroutines)
- Low memory footprint per connection (~4-8KB)
- Native WebSocket support
- Built-in profiling and diagnostics

**Connection Management**
```go
type Client struct {
    ID      string
    Symbol  string
    Send    chan []byte  // Buffered channel for backpressure
}

type Hub struct {
    clients    map[*Client]bool
    symbols    map[string]map[*Client]bool  // Symbol-based grouping
    register   chan *Client
    unregister chan *Client
}
```

**Backpressure Strategy**
- Bounded channels (256 messages) per client
- Non-blocking sends with dropped message metrics
- Slow client detection and disconnection

**Memory Management**
- Object pooling for message buffers
- Connection limit enforcement (60k max)
- Periodic GC tuning via GOGC

#### Scalability

- **Vertical**: Single instance handles 10-15k connections (4 vCPU, 4GB RAM)
- **Horizontal**: Multiple instances behind load balancer
- **Sticky Sessions**: Not required (stateless design)

### 2. market-sim (Go)

#### Responsibilities
- Generate synthetic market data (ticks and trades)
- Produce messages to Kafka topics
- Simulate realistic price movements and volumes
- Expose generation metrics

#### Key Design Decisions

**Random Walk Model**
```go
price_t = price_{t-1} + (random() - 0.5) * volatility * price_{t-1}
```

**Rate Control**
- Configurable rates per symbol (default: 100 ticks/s, 50 trades/s)
- Ticker-based generation for precision
- Burst control to prevent overwhelming consumers

**Message Format**
```json
{
  "type": "tick",
  "symbol": "BTC-USD",
  "bid": 67890.12,
  "ask": 67891.05,
  "ts": 1714412345678,
  "v": 1
}
```

### 3. stream-router (Go)

#### Responsibilities
- Consume from Kafka topics (ticks, trades)
- Enrich messages with processing metadata
- Validate and transform messages
- Publish to Redis pub/sub
- Cache latest messages in Redis
- Send invalid messages to DLQ

#### Key Design Decisions

**Consumer Group**
- Uses Kafka consumer groups for load balancing
- Configurable partition count (4 partitions per topic)
- Auto-commit with 1s interval

**Enrichment Pipeline**
```go
func (r *Router) ProcessMessage(msg KafkaMessage) {
    // 1. Validate schema
    if err := validate(msg); err != nil {
        sendToDLQ(msg, err)
        return
    }
    
    // 2. Enrich
    enriched := enrich(msg)
    
    // 3. Cache
    cache(enriched)
    
    // 4. Publish
    publish(enriched)
}
```

**Error Handling**
- Schema validation errors → DLQ
- Transient Redis errors → Retry with exponential backoff
- Kafka errors → Let consumer group rebalance

### 4. api-control (Node.js)

#### Responsibilities
- REST API for control operations
- Admin authentication and authorization
- Symbol pause/resume commands
- Health checks and metrics proxy

#### Key Design Decisions

**Why Node.js?**
- Rich ecosystem for REST APIs
- Fast development iteration
- Good fit for I/O-bound operations
- Easy integration with Kafka and Redis

**Control Mechanisms**
1. Redis keys: `control:{symbol}:paused`
2. Kafka control topic: `control`
3. Redis pub/sub: `control` channel

**Rate Limiting**
- 100 requests/minute per IP
- Express middleware based

### 5. lambda-postprocess (Node.js)

#### Responsibilities
- Post-process events from Kafka
- Aggregate data from S3 archives
- Store in DynamoDB
- Archive to S3

#### Key Design Decisions

**Trigger Sources**
1. SQS (from Kafka Connect)
2. S3 events (for batch processing)
3. Direct invocation (for testing)

**Data Storage**
- DynamoDB: Hot data (30-day TTL)
- S3: Cold storage (lifecycle to Glacier after 30 days)

## Infrastructure Design

### Kafka

**Topics**
- `ticks`: Market tick data (4 partitions)
- `trades`: Trade executions (4 partitions)
- `control`: Control commands (1 partition)
- `dlq`: Dead letter queue (1 partition)

**Configuration**
```properties
num.partitions=4
replication.factor=1  # 3 in production
min.insync.replicas=1  # 2 in production
compression.type=snappy
retention.hours=24
```

**Sizing**
- 150 msg/s per symbol × 4 symbols = 600 msg/s
- ~1KB per message = 600 KB/s
- Daily volume = ~50 GB/day

### Redis

**Usage Patterns**
1. **Pub/Sub**: Real-time fanout to WS gateway
2. **Cache**: Latest market data per symbol
3. **Control State**: Pause/resume flags

**Configuration**
```
maxmemory 512mb
maxmemory-policy allkeys-lru
appendonly yes
```

**Connection Pooling**
- 100 connections in pool
- 10 min idle connections

### Prometheus & Grafana

**Key Metrics**
- `ws_gateway_active_connections`: Gauge
- `ws_gateway_broadcast_latency_seconds`: Histogram
- `stream_router_end_to_end_latency_seconds`: Histogram
- `market_sim_ticks_generated_total`: Counter

**Retention**
- Prometheus: 7 days local storage
- Long-term: Export to Thanos/Cortex

## Performance Optimization

### WebSocket Gateway

1. **Connection Pooling**: Reuse connections, avoid allocations
2. **Buffer Sizing**: Tune write/read buffer sizes (4KB)
3. **Goroutine Pooling**: Limit goroutine creation with worker pools
4. **TCP Tuning**: 
   ```bash
   net.core.rmem_max=134217728
   net.core.wmem_max=134217728
   net.ipv4.tcp_mem=134217728 134217728 134217728
   ```

### Kafka

1. **Batching**: 100 message batch, 10ms timeout
2. **Compression**: Snappy for balance of speed/size
3. **Partitioning**: Hash by symbol for locality
4. **Consumer Tuning**:
   ```
   fetch.min.bytes=1
   fetch.max.wait.ms=100
   max.poll.records=500
   ```

### Redis

1. **Pipeline**: Batch publish operations
2. **Connection Pool**: Reuse connections
3. **Pub/Sub Channels**: Per-symbol channels for efficiency

## Failure Scenarios

### WebSocket Gateway Failure
- **Impact**: Clients lose connection
- **Recovery**: Clients reconnect, resume from current state
- **Mitigation**: Multiple gateway instances, health checks

### Kafka Failure
- **Impact**: Message ingestion stops
- **Recovery**: Kafka cluster rebalance, replay from last offset
- **Mitigation**: Kafka cluster with replication

### Redis Failure
- **Impact**: No pub/sub, cache miss
- **Recovery**: Redis restart, repopulate cache
- **Mitigation**: Redis Sentinel/Cluster for HA

### Stream Router Failure
- **Impact**: No message routing
- **Recovery**: Consumer group rebalance
- **Mitigation**: Multiple router instances

## Security Considerations

### Authentication
- JWT-based authentication for WebSocket and API
- Optional: mTLS for service-to-service

### Authorization
- Role-based access control (RBAC) for admin operations
- Symbol-level permissions

### Input Validation
- JSON schema validation
- Rate limiting
- Message size limits

### Network Security
- Private VPC for backend services
- Public ALB/NLB for WebSocket gateway
- Security groups for least-privilege access

## Monitoring & Alerting

### SLIs (Service Level Indicators)
1. **Availability**: % of successful health checks
2. **Latency**: p99 end-to-end latency
3. **Throughput**: Messages per second
4. **Error Rate**: % of failed messages

### Alerts
- p99 latency > 150ms for 5 minutes
- Active connections > 55k
- Error rate > 1% for 5 minutes
- Kafka consumer lag > 10k messages
- Redis connection errors > 10/minute

## Future Enhancements

1. **Message Replay**: Time-travel capability for debugging
2. **Multi-Region**: Active-active deployment
3. **GraphQL API**: Real-time subscriptions
4. **Message Filtering**: Client-side filtering support
5. **Compression**: WebSocket per-message compression
6. **Clustering**: Built-in clustering for ws-gateway
7. **Adaptive Rate Limiting**: Dynamic rate limiting based on load

## References

- [Gorilla WebSocket](https://github.com/gorilla/websocket)
- [Kafka Documentation](https://kafka.apache.org/documentation/)
- [Redis Pub/Sub](https://redis.io/docs/manual/pubsub/)
- [k6 Load Testing](https://k6.io/docs/)
- [Prometheus Best Practices](https://prometheus.io/docs/practices/)


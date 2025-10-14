# CryptoStream Gateway - Runbook

## Overview

This runbook provides operational guidance for running and troubleshooting the CryptoStream Gateway system.

## Quick Reference

### Service URLs

- **WebSocket Gateway**: `ws://localhost:8080/ws`
- **API Control**: `http://localhost:3000`
- **Prometheus**: `http://localhost:9090`
- **Grafana**: `http://localhost:3001`
- **Kafka UI**: `http://localhost:8081`

### Health Checks

```bash
# WS Gateway
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz

# API Control
curl http://localhost:3000/health/liveness
curl http://localhost:3000/health/readiness

# Prometheus
curl http://localhost:9090/-/healthy
```

## Startup Procedures

### Starting the System

```bash
# 1. Clone repository
git clone https://github.com/yourusername/CryptoStream-Gateway.git
cd CryptoStream-Gateway

# 2. Start all services
docker-compose up -d

# 3. Wait for services to be ready
./scripts/wait-for-services.sh

# 4. Verify services
./scripts/check-health.sh
```

### Startup Sequence

The system starts components in this order:

1. **Zookeeper** (dependency for Kafka)
2. **Kafka** (waits for Zookeeper)
3. **Redis** (independent)
4. **Market Sim** (waits for Kafka)
5. **Stream Router** (waits for Kafka and Redis)
6. **WS Gateway** (waits for Redis)
7. **API Control** (waits for Kafka and Redis)
8. **Prometheus** (waits for scrape targets)
9. **Grafana** (waits for Prometheus)

### Verification

```bash
# Check all services are running
docker-compose ps

# Expected output: All services "Up" status

# Check logs for errors
docker-compose logs | grep -i error
```

## Shutdown Procedures

### Graceful Shutdown

```bash
# Stop all services
docker-compose down

# Stop with volume cleanup (WARNING: deletes all data)
docker-compose down -v

# Stop specific service
docker-compose stop ws-gateway
```

### Emergency Shutdown

```bash
# Force stop all services
docker-compose kill

# Remove all containers
docker-compose rm -f
```

## Monitoring

### Dashboard Access

1. Open Grafana: `http://localhost:3001`
2. Login: `admin` / `admin123`
3. Navigate to "CryptoStream Gateway - Overview"

### Key Metrics to Watch

#### WebSocket Gateway
```promql
# Active connections
ws_gateway_active_connections

# Broadcast latency p99
histogram_quantile(0.99, sum(rate(ws_gateway_broadcast_latency_seconds_bucket[1m])) by (le))

# Messages sent per second
sum(rate(ws_gateway_messages_sent_total[1m]))

# Dropped messages
sum(rate(ws_gateway_dropped_messages_total[1m])) by (reason)
```

#### Stream Router
```promql
# Processing rate
sum(rate(stream_router_messages_processed_total[1m]))

# End-to-end latency p99
histogram_quantile(0.99, sum(rate(stream_router_end_to_end_latency_seconds_bucket[1m])) by (le))

# Error rate
sum(rate(stream_router_processing_errors_total[1m])) by (error_type)
```

#### Market Simulator
```promql
# Generation rate
sum(rate(market_sim_ticks_generated_total[1m]))
sum(rate(market_sim_trades_generated_total[1m]))

# Producer errors
sum(rate(market_sim_producer_errors_total[1m]))
```

### Alerts

#### Critical Alerts

**High Latency**
```
Alert: p99 latency > 150ms for 5 minutes
Action: 
1. Check ws-gateway CPU/memory
2. Check Redis latency
3. Review slow clients
4. Consider scaling horizontally
```

**Connection Limit**
```
Alert: Active connections > 55k
Action:
1. Verify connection limit not reached
2. Scale ws-gateway horizontally
3. Check for connection leaks
```

**High Error Rate**
```
Alert: Error rate > 1% for 5 minutes
Action:
1. Check service logs
2. Verify Kafka/Redis connectivity
3. Review recent deployments
```

## Common Issues

### Issue: High Latency

**Symptoms**
- p99 latency > 100ms
- Clients reporting delays

**Diagnosis**
```bash
# Check gateway latency
curl http://localhost:8080/metrics | grep broadcast_latency

# Check Redis latency
docker-compose exec redis redis-cli --latency

# Check Kafka consumer lag
docker-compose exec kafka kafka-consumer-groups \
  --bootstrap-server localhost:9092 \
  --describe --group stream-router-group
```

**Resolution**
1. **High CPU**: Scale horizontally or increase CPU limit
2. **High Memory**: Check for memory leaks, increase limits
3. **Redis Slow**: Check Redis memory, increase `maxmemory`
4. **Kafka Lag**: Scale stream-router replicas

### Issue: WebSocket Connections Dropping

**Symptoms**
- Clients disconnecting frequently
- High rejected connection rate

**Diagnosis**
```bash
# Check rejection reasons
curl http://localhost:8080/metrics | grep rejected_connections

# Check connection count
curl http://localhost:8080/metrics | grep active_connections

# View gateway logs
docker-compose logs ws-gateway | grep -i disconnect
```

**Resolution**
1. **Max Clients Reached**: Increase `MAX_CLIENTS` or scale horizontally
2. **Timeout Issues**: Adjust `PONG_WAIT_SEC` and `PING_PERIOD_SEC`
3. **Auth Failures**: Check JWT configuration
4. **Network Issues**: Review network configuration

### Issue: Kafka Consumer Lag

**Symptoms**
- Messages delayed
- Consumer lag increasing

**Diagnosis**
```bash
# Check consumer group
docker-compose exec kafka kafka-consumer-groups \
  --bootstrap-server localhost:9092 \
  --describe --group stream-router-group

# Check stream-router processing rate
curl http://localhost:9092/metrics | grep messages_processed
```

**Resolution**
1. **Slow Processing**: Optimize stream-router code
2. **Too Few Consumers**: Increase partition count and consumer replicas
3. **Kafka Issues**: Check Kafka broker health

### Issue: Redis Out of Memory

**Symptoms**
- Redis evicting keys
- Cache misses increasing

**Diagnosis**
```bash
# Check Redis memory
docker-compose exec redis redis-cli INFO memory

# Check eviction rate
docker-compose exec redis redis-cli INFO stats | grep evicted
```

**Resolution**
1. **Increase Memory**: Adjust `maxmemory` in docker-compose.yml
2. **Reduce TTL**: Lower `CACHE_TTL_SEC` in stream-router
3. **Disable Cache**: Set `ENABLE_CACHE=false` if not critical

### Issue: No Messages Flowing

**Symptoms**
- Clients not receiving data
- Zero message rate

**Diagnosis**
```bash
# Check market-sim is generating
curl http://localhost:9091/metrics | grep ticks_generated

# Check Kafka topics have messages
docker-compose exec kafka kafka-console-consumer \
  --bootstrap-server localhost:9092 \
  --topic ticks --from-beginning --max-messages 10

# Check stream-router is consuming
curl http://localhost:9092/metrics | grep messages_processed

# Check Redis pub/sub
docker-compose exec redis redis-cli PUBSUB CHANNELS "stream:*"
```

**Resolution**
1. **Market Sim Down**: Restart market-sim
2. **Kafka Issues**: Check Kafka logs, restart if needed
3. **Stream Router Down**: Restart stream-router
4. **Redis Pub/Sub Issues**: Restart Redis (last resort)

## Scaling

### Horizontal Scaling

#### WebSocket Gateway

```yaml
# docker-compose.yml
ws-gateway:
  deploy:
    replicas: 3
```

Add load balancer:
```bash
# Use nginx or HAProxy
upstream ws_backend {
    least_conn;
    server ws-gateway-1:8080;
    server ws-gateway-2:8080;
    server ws-gateway-3:8080;
}
```

#### Stream Router

```yaml
stream-router:
  deploy:
    replicas: 2
```

Ensure Kafka topic has enough partitions:
```bash
docker-compose exec kafka kafka-topics \
  --bootstrap-server localhost:9092 \
  --alter --topic ticks --partitions 8
```

### Vertical Scaling

#### Increase Resources

```yaml
ws-gateway:
  deploy:
    resources:
      limits:
        cpus: '4'
        memory: 4G
```

#### Tune Application

```yaml
environment:
  MAX_CLIENTS: 80000
  CHANNEL_BUFFER: 512
```

## Backup & Recovery

### Kafka Data

```bash
# Export topics (for disaster recovery)
docker-compose exec kafka kafka-console-consumer \
  --bootstrap-server localhost:9092 \
  --topic ticks --from-beginning > backup-ticks.json
```

### Redis Data

```bash
# Create snapshot
docker-compose exec redis redis-cli BGSAVE

# Copy RDB file
docker cp cryptostream-redis:/data/dump.rdb backup-redis.rdb
```

### Restore

```bash
# Stop services
docker-compose down

# Restore Redis
docker cp backup-redis.rdb cryptostream-redis:/data/dump.rdb

# Start services
docker-compose up -d
```

## Performance Tuning

### System Limits

```bash
# Increase file descriptors
ulimit -n 100000

# Tune TCP stack
sudo sysctl -w net.core.rmem_max=134217728
sudo sysctl -w net.core.wmem_max=134217728
sudo sysctl -w net.ipv4.tcp_mem="134217728 134217728 134217728"
```

### Go Runtime

```yaml
# Set GOMAXPROCS and GOGC
environment:
  GOMAXPROCS: 4
  GOGC: 100  # Lower for more frequent GC, less memory
```

### Kafka

```yaml
# Producer tuning
environment:
  KAFKA_LINGER_MS: 10
  KAFKA_BATCH_SIZE: 100
  KAFKA_COMPRESSION_TYPE: snappy
```

### Redis

```yaml
# Memory optimization
command: >
  redis-server
  --maxmemory 1gb
  --maxmemory-policy allkeys-lru
  --save ""
  --appendonly yes
```

## Maintenance

### Log Rotation

```bash
# Rotate Docker logs
echo '{"log-driver":"json-file","log-opts":{"max-size":"10m","max-file":"3"}}' \
  | sudo tee /etc/docker/daemon.json
sudo systemctl restart docker
```

### Cleanup

```bash
# Remove old containers
docker system prune -a

# Remove unused volumes
docker volume prune

# Remove old images
docker rmi $(docker images -f "dangling=true" -q)
```

### Updates

```bash
# Pull latest images
docker-compose pull

# Restart with new images (rolling update)
docker-compose up -d --no-deps ws-gateway
docker-compose up -d --no-deps market-sim
docker-compose up -d --no-deps stream-router
```

## Contact & Escalation

### On-Call Rotation
- Primary: ops-team@company.com
- Secondary: backend-team@company.com
- Manager: engineering-manager@company.com

### Escalation Path
1. Check runbook for known issues
2. Review recent changes in Git
3. Check monitoring dashboards
4. Contact primary on-call
5. If critical, escalate to secondary
6. Page engineering manager for P0 incidents

## Useful Commands

```bash
# View real-time logs
docker-compose logs -f

# Execute command in container
docker-compose exec ws-gateway sh

# Check resource usage
docker stats

# Test WebSocket connection
websocat ws://localhost:8080/ws?symbol=BTC-USD

# Query Prometheus
curl 'http://localhost:9090/api/v1/query?query=up'

# Check Kafka topics
docker-compose exec kafka kafka-topics --list --bootstrap-server localhost:9092
```


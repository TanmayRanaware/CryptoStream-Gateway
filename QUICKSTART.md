# CryptoStream Gateway - Quick Start Guide

## 🚀 Get Started in 5 Minutes

### Step 1: Clone and Setup

```bash
cd /Users/tanmayranaware/Desktop/Projects/CryptoStream-Gateway

# Make scripts executable (already done)
chmod +x scripts/*.sh

# Setup development environment (optional for local dev)
./scripts/dev-setup.sh
```

### Step 2: Start the System

```bash
# Start all services
docker-compose up -d

# Wait for services to be ready (takes ~60 seconds)
./scripts/wait-for-services.sh
```

Expected output:
```
Waiting for services to be ready...

Waiting for WebSocket Gateway... ✓
Waiting for API Control... ✓
Waiting for Market Sim... ✓
Waiting for Stream Router... ✓
Waiting for Prometheus... ✓
Waiting for Grafana... ✓

All services are ready!

Access points:
  WebSocket: ws://localhost:8080/ws?symbol=BTC-USD
  API: http://localhost:3000
  Grafana: http://localhost:3001 (admin/admin123)
  Prometheus: http://localhost:9090
  Kafka UI: http://localhost:8081
```

### Step 3: Test WebSocket Connection

```bash
# Test WebSocket streaming
./scripts/test-websocket.sh BTC-USD
```

Or using curl + websocat:
```bash
# Install websocat if needed
brew install websocat  # macOS

# Connect and view messages
websocat ws://localhost:8080/ws?symbol=BTC-USD
```

### Step 4: Test REST API

```bash
# Check symbol status
curl http://localhost:3000/api/symbols/BTC-USD/status | jq

# Get latest market data
curl http://localhost:3000/api/symbols/BTC-USD/latest | jq

# Pause a symbol
curl -X POST http://localhost:3000/api/symbols/BTC-USD/pause \
  -H "Content-Type: application/json" \
  -d '{"reason":"Testing"}' | jq

# Resume a symbol
curl -X POST http://localhost:3000/api/symbols/BTC-USD/resume | jq
```

### Step 5: View Metrics

```bash
# View key metrics in terminal
./scripts/view-metrics.sh

# Or open Grafana dashboard
open http://localhost:3001
# Login: admin / admin123
# Go to: Dashboards → CryptoStream Gateway - Overview
```

## 📊 View Dashboards

### Grafana (Recommended)
- URL: http://localhost:3001
- Login: `admin` / `admin123`
- Dashboard: "CryptoStream Gateway - Overview"

### Prometheus
- URL: http://localhost:9090
- Query examples:
  - `ws_gateway_active_connections`
  - `histogram_quantile(0.99, sum(rate(ws_gateway_broadcast_latency_seconds_bucket[1m])) by (le))`

### Kafka UI
- URL: http://localhost:8081
- View topics, messages, consumer groups

## 🧪 Run Load Tests

```bash
# Small test (1k connections)
VUS=1000 DURATION=1m ./scripts/run-load-test.sh websocket

# Medium test (10k connections)
VUS=10000 DURATION=5m ./scripts/run-load-test.sh websocket

# Full test (50k connections - requires tuning)
k6 run load/websocket-load-test.js

# Test REST API
./scripts/run-load-test.sh api

# Run all tests
./scripts/run-load-test.sh all
```

## 🛠️ Useful Commands

### Using Makefile

```bash
# Start system
make up

# Check health
make health

# View logs
make logs

# View logs for specific service
make logs SERVICE=ws-gateway

# Run load test
make test-load TEST_TYPE=websocket

# View metrics
make metrics

# Restart system
make restart

# Clean up
make clean
```

### Using Docker Compose

```bash
# Start services
docker-compose up -d

# Stop services
docker-compose down

# View logs
docker-compose logs -f

# View logs for specific service
docker-compose logs -f ws-gateway

# Restart specific service
docker-compose restart ws-gateway

# Rebuild and restart
docker-compose up -d --build

# View running services
docker-compose ps
```

### Using Scripts

```bash
# Check health
./scripts/check-health.sh

# View metrics
./scripts/view-metrics.sh

# Test WebSocket
./scripts/test-websocket.sh BTC-USD

# Build all images
./scripts/build-all.sh

# View logs
./scripts/logs.sh ws-gateway

# Cleanup
./scripts/cleanup.sh
```

## 📈 What to Monitor

Key metrics to watch:

1. **Active Connections**: Should be stable, no rapid fluctuations
2. **Broadcast Latency p99**: Should be < 100ms
3. **End-to-End Latency p99**: Should be < 100ms
4. **Message Throughput**: Should be consistent with generation rate
5. **Error Rate**: Should be < 0.1%

## 🔧 Troubleshooting

### Services won't start

```bash
# Check Docker is running
docker ps

# Check logs for errors
docker-compose logs

# Clean and restart
docker-compose down -v
docker-compose up -d
```

### High latency

```bash
# Check resource usage
docker stats

# Check Redis latency
docker-compose exec redis redis-cli --latency

# Check Kafka consumer lag
docker-compose exec kafka kafka-consumer-groups \
  --bootstrap-server localhost:9092 \
  --describe --group stream-router-group
```

### No messages flowing

```bash
# Check market-sim is generating
curl http://localhost:9091/metrics | grep ticks_generated

# Check stream-router is processing
curl http://localhost:9092/metrics | grep messages_processed

# Check WebSocket gateway is broadcasting
curl http://localhost:8080/metrics | grep messages_sent
```

## 🎯 Next Steps

1. **Read Documentation**
   - [README.md](README.md) - Full documentation
   - [docs/design.md](docs/design.md) - Architecture details
   - [docs/runbook.md](docs/runbook.md) - Operations guide
   - [docs/api.md](docs/api.md) - API reference

2. **Experiment**
   - Add more symbols
   - Adjust generation rates
   - Tune performance parameters
   - Scale services horizontally

3. **Customize**
   - Add authentication
   - Implement custom message types
   - Add filtering capabilities
   - Integrate with real data sources

4. **Deploy**
   - Set up production environment
   - Configure monitoring alerts
   - Implement backups
   - Set up CI/CD pipeline

## 📚 Additional Resources

- **Load Testing Guide**: [load/README.md](load/README.md)
- **Lambda Setup**: [lambda-postprocess/README.md](lambda-postprocess/README.md)
- **GitHub Actions**: [.github/workflows/](.github/workflows/)

## 🆘 Need Help?

- Check the [runbook](docs/runbook.md) for common issues
- Review service logs: `docker-compose logs [service]`
- Check health endpoints: `./scripts/check-health.sh`
- View metrics: `./scripts/view-metrics.sh`

## 🎉 You're Ready!

Your CryptoStream Gateway is now running and ready for high-performance real-time streaming!

Test the WebSocket connection:
```bash
./scripts/test-websocket.sh BTC-USD
```

View the dashboard:
```bash
open http://localhost:3001
```

Happy streaming! 🚀


# Load Testing with k6

This directory contains k6 load testing scripts for the CryptoStream Gateway.

## Prerequisites

Install k6:
```bash
# macOS
brew install k6

# Linux
sudo gpg -k
sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69
echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | sudo tee /etc/apt/sources.list.d/k6.list
sudo apt-get update
sudo apt-get install k6

# Windows
choco install k6
```

## Test Scenarios

### 1. WebSocket Load Test (50k concurrent connections)

Simulates 50,000 concurrent WebSocket connections with gradual ramp-up.

```bash
k6 run --vus 50000 --duration 10m websocket-load-test.js
```

**Thresholds:**
- p99 latency < 100ms
- p95 latency < 50ms
- Success rate > 99%
- Connection errors < 1%

### 2. Spike Test

Tests system behavior under sudden load increases.

```bash
k6 run spike-test.js
```

### 3. Stress Test

Gradually increases load beyond system capacity to find breaking points.

```bash
k6 run stress-test.js
```

### 4. API Load Test

Tests REST API endpoints under load.

```bash
k6 run api-test.js
```

## Environment Variables

```bash
# WebSocket URL
export WS_URL=ws://localhost:8080/ws

# API URL
export API_URL=http://localhost:3000

# Run test
k6 run websocket-load-test.js
```

## Running Tests

### Local Environment

```bash
# Start the system
docker-compose up -d

# Wait for services to be ready
sleep 30

# Run WebSocket load test
k6 run --out json=results/ws-load-test.json websocket-load-test.js

# Run API test
k6 run --out json=results/api-test.json api-test.js
```

### Cloud Environment

```bash
# Login to k6 Cloud
k6 login cloud

# Run test in k6 Cloud
k6 cloud websocket-load-test.js
```

## Analyzing Results

### JSON Output

```bash
# Save results to JSON
k6 run --out json=results.json websocket-load-test.js

# Analyze with jq
cat results.json | jq '.metrics.e2e_latency'
```

### Summary Report

```bash
# Generate HTML report (requires k6-reporter)
k6 run --out json=results.json websocket-load-test.js
k6-reporter results.json --output report.html
```

### Grafana Dashboard

Import results into Grafana using k6-to-influxdb converter:

```bash
# Setup InfluxDB
docker run -d -p 8086:8086 influxdb:1.8

# Run test with InfluxDB output
k6 run --out influxdb=http://localhost:8086/k6 websocket-load-test.js
```

## Performance Targets

| Metric | Target | Critical |
|--------|--------|----------|
| Concurrent Connections | 50,000 | 60,000 |
| p50 Latency | < 20ms | < 50ms |
| p95 Latency | < 50ms | < 100ms |
| p99 Latency | < 100ms | < 200ms |
| Message Throughput | > 500k msg/s | > 300k msg/s |
| Error Rate | < 0.1% | < 1% |

## Tuning for High Load

If tests fail, consider:

1. **System Limits:**
   ```bash
   # Increase file descriptors
   ulimit -n 100000
   
   # Increase network buffers
   sudo sysctl -w net.core.rmem_max=134217728
   sudo sysctl -w net.core.wmem_max=134217728
   ```

2. **Docker Resources:**
   ```yaml
   # docker-compose.yml
   ws-gateway:
     deploy:
       resources:
         limits:
           cpus: '4'
           memory: 4G
   ```

3. **Application Config:**
   - Increase `MAX_CLIENTS`
   - Increase `CHANNEL_BUFFER`
   - Adjust Redis `maxmemory`
   - Increase Kafka partitions

## CI/CD Integration

```yaml
# .github/workflows/load-test.yml
- name: Run Load Tests
  run: |
    docker-compose up -d
    sleep 30
    k6 run --quiet --no-color websocket-load-test.js > results.txt
    cat results.txt
```


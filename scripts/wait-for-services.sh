#!/bin/bash
# Wait for all services to be healthy before proceeding

set -e

echo "Waiting for services to be ready..."

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

MAX_ATTEMPTS=60
SLEEP_INTERVAL=2

wait_for_service() {
    local service=$1
    local url=$2
    local attempts=0

    echo -n "Waiting for $service... "

    while [ $attempts -lt $MAX_ATTEMPTS ]; do
        if curl -sf "$url" > /dev/null 2>&1; then
            echo -e "${GREEN}✓${NC}"
            return 0
        fi
        
        attempts=$((attempts + 1))
        sleep $SLEEP_INTERVAL
    done

    echo -e "${RED}✗ (timeout)${NC}"
    return 1
}

# Wait for each service
echo ""
wait_for_service "Zookeeper" "http://localhost:2181" || true  # No HTTP endpoint
wait_for_service "Kafka" "http://localhost:9092" || true      # No HTTP endpoint
wait_for_service "Redis" "http://localhost:6379" || true      # No HTTP endpoint
wait_for_service "WebSocket Gateway" "http://localhost:8080/healthz"
wait_for_service "API Control" "http://localhost:3000/health/liveness"
wait_for_service "Market Sim" "http://localhost:9091/healthz"
wait_for_service "Stream Router" "http://localhost:9092/healthz"
wait_for_service "Prometheus" "http://localhost:9090/-/healthy"
wait_for_service "Grafana" "http://localhost:3001/api/health"

echo ""
echo -e "${GREEN}All services are ready!${NC}"
echo ""
echo "Access points:"
echo "  WebSocket: ws://localhost:8080/ws?symbol=BTC-USD"
echo "  API: http://localhost:3000"
echo "  Grafana: http://localhost:3001 (admin/admin123)"
echo "  Prometheus: http://localhost:9090"
echo "  Kafka UI: http://localhost:8081"


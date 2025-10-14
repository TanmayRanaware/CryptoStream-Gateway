#!/bin/bash
# Check health of all services

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

check_health() {
    local service=$1
    local url=$2

    if curl -sf "$url" > /dev/null 2>&1; then
        echo -e "  ${GREEN}✓${NC} $service"
        return 0
    else
        echo -e "  ${RED}✗${NC} $service"
        return 1
    fi
}

echo "Checking service health..."
echo ""

failed=0

check_health "WebSocket Gateway (healthz)" "http://localhost:8080/healthz" || failed=$((failed + 1))
check_health "WebSocket Gateway (readyz)" "http://localhost:8080/readyz" || failed=$((failed + 1))
check_health "API Control (liveness)" "http://localhost:3000/health/liveness" || failed=$((failed + 1))
check_health "API Control (readiness)" "http://localhost:3000/health/readiness" || failed=$((failed + 1))
check_health "Market Sim" "http://localhost:9091/healthz" || failed=$((failed + 1))
check_health "Stream Router" "http://localhost:9092/healthz" || failed=$((failed + 1))
check_health "Prometheus" "http://localhost:9090/-/healthy" || failed=$((failed + 1))
check_health "Grafana" "http://localhost:3001/api/health" || failed=$((failed + 1))

echo ""

if [ $failed -eq 0 ]; then
    echo -e "${GREEN}All services healthy!${NC}"
    exit 0
else
    echo -e "${RED}$failed service(s) unhealthy${NC}"
    exit 1
fi


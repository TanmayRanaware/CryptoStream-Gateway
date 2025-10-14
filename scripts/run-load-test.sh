#!/bin/bash
# Run load tests with k6

set -e

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# Default values
VUS=${VUS:-1000}
DURATION=${DURATION:-1m}
TEST_TYPE=${1:-websocket}

echo -e "${GREEN}Running $TEST_TYPE load test${NC}"
echo "  VUs: $VUS"
echo "  Duration: $DURATION"
echo ""

# Create results directory
mkdir -p results

case $TEST_TYPE in
    websocket)
        k6 run \
            --vus "$VUS" \
            --duration "$DURATION" \
            --out json=results/ws-load-test.json \
            load/websocket-load-test.js
        ;;
    api)
        k6 run \
            --vus "$VUS" \
            --duration "$DURATION" \
            --out json=results/api-test.json \
            load/api-test.js
        ;;
    spike)
        k6 run \
            --out json=results/spike-test.json \
            load/spike-test.js
        ;;
    stress)
        k6 run \
            --out json=results/stress-test.json \
            load/stress-test.js
        ;;
    all)
        echo "Running all tests..."
        $0 websocket
        echo ""
        $0 api
        echo ""
        $0 spike
        ;;
    *)
        echo "Unknown test type: $TEST_TYPE"
        echo "Usage: $0 [websocket|api|spike|stress|all]"
        exit 1
        ;;
esac

echo ""
echo -e "${GREEN}Test complete! Results saved to results/${NC}"


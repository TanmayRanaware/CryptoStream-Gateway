#!/bin/bash
# Setup development environment

set -e

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${GREEN}CryptoStream Gateway - Development Setup${NC}"
echo ""

# Check prerequisites
echo "Checking prerequisites..."

check_command() {
    if command -v $1 &> /dev/null; then
        echo "  ✓ $1"
    else
        echo "  ✗ $1 (not found)"
        return 1
    fi
}

all_good=true
check_command docker || all_good=false
check_command docker-compose || all_good=false
check_command go || all_good=false
check_command node || all_good=false
check_command npm || all_good=false

echo ""

if [ "$all_good" = false ]; then
    echo -e "${YELLOW}Some prerequisites are missing. Please install them first.${NC}"
    exit 1
fi

# Install Go dependencies
echo "Installing Go dependencies..."
for service in ws-gateway market-sim stream-router; do
    echo "  $service..."
    (cd $service && go mod download)
done

# Install Node.js dependencies
echo ""
echo "Installing Node.js dependencies..."
(cd api-control && npm install)
(cd lambda-postprocess && npm install)

# Create results directory
mkdir -p results

echo ""
echo -e "${GREEN}Development setup complete!${NC}"
echo ""
echo "Next steps:"
echo "  1. Start services: docker-compose up -d"
echo "  2. Wait for ready: ./scripts/wait-for-services.sh"
echo "  3. Check health: ./scripts/check-health.sh"
echo "  4. Run tests: ./scripts/run-load-test.sh websocket"


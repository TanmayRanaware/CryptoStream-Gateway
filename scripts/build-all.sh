#!/bin/bash
# Build all Docker images

set -e

# Colors
GREEN='\033[0;32m'
NC='\033[0m'

echo "Building all Docker images..."
echo ""

# Build with docker-compose
docker-compose build --parallel

echo ""
echo -e "${GREEN}All images built successfully!${NC}"
echo ""
echo "Images:"
docker images | grep cryptostream


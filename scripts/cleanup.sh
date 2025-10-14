#!/bin/bash
# Cleanup Docker resources

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${YELLOW}CryptoStream Gateway Cleanup${NC}"
echo ""

# Stop services
echo "Stopping services..."
docker-compose down

# Remove volumes
read -p "Remove volumes (deletes all data)? (y/N): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "Removing volumes..."
    docker-compose down -v
fi

# Remove images
read -p "Remove images? (y/N): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "Removing images..."
    docker-compose down --rmi all
fi

# Prune system
read -p "Prune Docker system? (y/N): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "Pruning Docker system..."
    docker system prune -f
fi

echo ""
echo -e "${GREEN}Cleanup complete!${NC}"


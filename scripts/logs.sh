#!/bin/bash
# View logs for services

SERVICE=${1:-}
FOLLOW=${2:--f}

if [ -z "$SERVICE" ]; then
    echo "Viewing all service logs..."
    docker-compose logs $FOLLOW
else
    echo "Viewing logs for $SERVICE..."
    docker-compose logs $FOLLOW $SERVICE
fi


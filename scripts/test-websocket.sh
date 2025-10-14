#!/bin/bash
# Test WebSocket connection and display messages

set -e

SYMBOL=${1:-BTC-USD}
WS_URL=${WS_URL:-ws://localhost:8080/ws}

echo "Connecting to WebSocket: ${WS_URL}?symbol=${SYMBOL}"
echo "Press Ctrl+C to stop"
echo ""

# Check if websocat is installed
if ! command -v websocat &> /dev/null; then
    echo "websocat not found. Installing..."
    
    if [[ "$OSTYPE" == "darwin"* ]]; then
        brew install websocat
    elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
        echo "Please install websocat manually:"
        echo "  cargo install websocat"
        exit 1
    fi
fi

# Connect and display messages
websocat "${WS_URL}?symbol=${SYMBOL}" | while read -r line; do
    echo "$line" | jq -C '.'
done


#!/bin/bash
# View key metrics from Prometheus

set -e

PROMETHEUS_URL=${PROMETHEUS_URL:-http://localhost:9090}

query_prometheus() {
    local query=$1
    local label=$2
    
    echo "$label:"
    curl -s "${PROMETHEUS_URL}/api/v1/query?query=${query}" | \
        jq -r '.data.result[] | "  \(.metric | to_entries | map("\(.key)=\(.value)") | join(", ")): \(.value[1])"' || \
        echo "  No data"
    echo ""
}

echo "CryptoStream Gateway Metrics"
echo "=============================="
echo ""

# Active connections
query_prometheus "ws_gateway_active_connections" "Active WebSocket Connections"

# Broadcast latency p99
query_prometheus "histogram_quantile(0.99,%20sum(rate(ws_gateway_broadcast_latency_seconds_bucket[1m]))%20by%20(le))" "Broadcast Latency (p99)"

# End-to-end latency p99
query_prometheus "histogram_quantile(0.99,%20sum(rate(stream_router_end_to_end_latency_seconds_bucket[1m]))%20by%20(le,%20symbol))" "End-to-End Latency (p99)"

# Message rate
query_prometheus "sum(rate(stream_router_messages_processed_total[1m]))" "Messages Processed (per sec)"

# Tick generation rate
query_prometheus "sum(rate(market_sim_ticks_generated_total[1m]))" "Ticks Generated (per sec)"

# Trade generation rate
query_prometheus "sum(rate(market_sim_trades_generated_total[1m]))" "Trades Generated (per sec)"

# Error rates
query_prometheus "sum(rate(stream_router_processing_errors_total[1m]))%20by%20(error_type)" "Processing Errors (per sec)"

echo "View full dashboards at: http://localhost:3001"


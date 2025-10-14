package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	ActiveConnections = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "ws_gateway_active_connections",
		Help: "Current number of active WebSocket connections",
	})

	ConnectionsBySymbol = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "ws_gateway_connections_by_symbol",
		Help: "Current number of connections per symbol",
	}, []string{"symbol"})

	MessagesSent = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ws_gateway_messages_sent_total",
		Help: "Total number of messages sent to clients",
	}, []string{"symbol"})

	MessagesReceived = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ws_gateway_messages_received_total",
		Help: "Total number of messages received from clients",
	}, []string{"symbol"})

	DroppedMessages = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ws_gateway_dropped_messages_total",
		Help: "Total number of dropped messages",
	}, []string{"symbol", "reason"})

	RejectedConnections = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ws_gateway_rejected_connections_total",
		Help: "Total number of rejected connections",
	}, []string{"reason"})

	BroadcastLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "ws_gateway_broadcast_latency_seconds",
		Help:    "Latency of broadcasting messages to clients",
		Buckets: prometheus.ExponentialBuckets(0.0001, 2, 15), // 0.1ms to ~3s
	}, []string{"symbol"})

	WriteLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "ws_gateway_write_latency_seconds",
		Help:    "Latency of writing messages to WebSocket",
		Buckets: prometheus.ExponentialBuckets(0.0001, 2, 15),
	}, []string{"symbol"})
)

func Init() {
	// Metrics are auto-registered via promauto
}


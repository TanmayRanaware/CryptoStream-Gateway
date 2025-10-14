package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

var (
	MessagesProcessed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stream_router_messages_processed_total",
		Help: "Total number of messages processed",
	}, []string{"symbol", "type"})

	ProcessingErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stream_router_processing_errors_total",
		Help: "Total number of processing errors",
	}, []string{"error_type", "symbol"})

	PublishErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stream_router_publish_errors_total",
		Help: "Total number of Redis publish errors",
	}, []string{"symbol"})

	CacheErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stream_router_cache_errors_total",
		Help: "Total number of Redis cache errors",
	}, []string{"symbol"})

	ProcessingLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "stream_router_processing_latency_seconds",
		Help:    "Latency of processing messages",
		Buckets: prometheus.ExponentialBuckets(0.0001, 2, 12),
	}, []string{"symbol", "type"})

	EndToEndLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "stream_router_end_to_end_latency_seconds",
		Help:    "End-to-end latency from generation to routing",
		Buckets: prometheus.ExponentialBuckets(0.001, 2, 12),
	}, []string{"symbol", "type"})
)

func InitMetrics() {
	// Metrics are auto-registered via promauto
}

func StartMetricsServer(addr string, logger *zap.Logger) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	logger.Info("Starting metrics server", zap.String("addr", addr))
	if err := http.ListenAndServe(addr, mux); err != nil {
		logger.Error("Metrics server failed", zap.Error(err))
	}
}


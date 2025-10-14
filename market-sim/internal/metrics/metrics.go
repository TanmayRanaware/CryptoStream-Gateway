package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

var (
	TicksGenerated = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "market_sim_ticks_generated_total",
		Help: "Total number of ticks generated",
	}, []string{"symbol"})

	TradesGenerated = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "market_sim_trades_generated_total",
		Help: "Total number of trades generated",
	}, []string{"symbol"})

	ProducerErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "market_sim_producer_errors_total",
		Help: "Total number of producer errors",
	}, []string{"symbol", "type"})

	GenerationLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "market_sim_generation_latency_seconds",
		Help:    "Latency of generating and sending messages",
		Buckets: prometheus.ExponentialBuckets(0.0001, 2, 12),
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


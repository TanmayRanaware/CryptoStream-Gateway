package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cryptostream/ws-gateway/internal/config"
	"github.com/cryptostream/ws-gateway/internal/handlers"
	"github.com/cryptostream/ws-gateway/internal/hub"
	"github.com/cryptostream/ws-gateway/internal/metrics"
	"github.com/cryptostream/ws-gateway/internal/redis"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Load configuration
	cfg := config.Load()
	logger.Info("Starting ws-gateway", zap.Any("config", cfg))

	// Initialize metrics
	metrics.Init()

	// Initialize Redis client
	redisClient, err := redis.NewClient(cfg.RedisAddr, logger)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()

	// Create hub for managing WebSocket connections
	wsHub := hub.NewHub(redisClient, logger, cfg)
	go wsHub.Run()

	// Setup HTTP handlers
	mux := http.NewServeMux()
	
	// WebSocket endpoint
	wsHandler := handlers.NewWebSocketHandler(wsHub, cfg, logger)
	mux.HandleFunc("/ws", wsHandler.ServeWS)
	
	// Health endpoints
	mux.HandleFunc("/healthz", handlers.HealthzHandler)
	mux.HandleFunc("/readyz", handlers.ReadyzHandler(redisClient))
	
	// Metrics endpoint
	mux.Handle("/metrics", promhttp.Handler())

	// Create HTTP server
	srv := &http.Server{
		Addr:         cfg.ServerAddr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info("HTTP server starting", zap.String("addr", cfg.ServerAddr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	wsHub.Shutdown()
	logger.Info("Server exited")
}


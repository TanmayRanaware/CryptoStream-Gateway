package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/cryptostream/stream-router/internal/config"
	"github.com/cryptostream/stream-router/internal/kafka"
	"github.com/cryptostream/stream-router/internal/metrics"
	"github.com/cryptostream/stream-router/internal/redis"
	"github.com/cryptostream/stream-router/internal/router"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Load configuration
	cfg := config.Load()
	logger.Info("Starting stream-router", zap.Any("config", cfg))

	// Initialize metrics
	metrics.InitMetrics()

	// Connect to Redis
	redisClient, err := redis.NewClient(cfg.RedisAddr, logger)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()

	// Create Kafka consumers
	tickConsumer, err := kafka.NewConsumer(cfg.KafkaBrokers, cfg.TickTopic, cfg.ConsumerGroup, logger)
	if err != nil {
		logger.Fatal("Failed to create tick consumer", zap.Error(err))
	}
	defer tickConsumer.Close()

	tradeConsumer, err := kafka.NewConsumer(cfg.KafkaBrokers, cfg.TradeTopic, cfg.ConsumerGroup, logger)
	if err != nil {
		logger.Fatal("Failed to create trade consumer", zap.Error(err))
	}
	defer tradeConsumer.Close()

	// Create DLQ producer
	dlqProducer, err := kafka.NewDLQProducer(cfg.KafkaBrokers, cfg.DLQTopic, logger)
	if err != nil {
		logger.Fatal("Failed to create DLQ producer", zap.Error(err))
	}
	defer dlqProducer.Close()

	// Create stream router
	streamRouter := router.NewStreamRouter(redisClient, dlqProducer, logger, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	// Start tick consumer
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := tickConsumer.Consume(ctx, streamRouter.ProcessMessage); err != nil {
			logger.Error("Tick consumer error", zap.Error(err))
		}
	}()

	// Start trade consumer
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := tradeConsumer.Consume(ctx, streamRouter.ProcessMessage); err != nil {
			logger.Error("Trade consumer error", zap.Error(err))
		}
	}()

	// Start metrics server
	wg.Add(1)
	go func() {
		defer wg.Done()
		metrics.StartMetricsServer(cfg.MetricsAddr, logger)
	}()

	logger.Info("Stream router running")

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down stream router...")
	cancel()

	// Wait with timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		logger.Info("Graceful shutdown completed")
	case <-time.After(10 * time.Second):
		logger.Warn("Shutdown timeout, forcing exit")
	}
}


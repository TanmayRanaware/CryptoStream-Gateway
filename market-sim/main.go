package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/cryptostream/market-sim/internal/config"
	"github.com/cryptostream/market-sim/internal/generator"
	"github.com/cryptostream/market-sim/internal/kafka"
	"github.com/cryptostream/market-sim/internal/metrics"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Load configuration
	cfg := config.Load()
	logger.Info("Starting market-sim", zap.Any("config", cfg))

	// Initialize metrics
	metrics.InitMetrics()

	// Create Kafka producers
	tickProducer, err := kafka.NewProducer(cfg.KafkaBrokers, cfg.TickTopic, logger)
	if err != nil {
		logger.Fatal("Failed to create tick producer", zap.Error(err))
	}
	defer tickProducer.Close()

	tradeProducer, err := kafka.NewProducer(cfg.KafkaBrokers, cfg.TradeTopic, logger)
	if err != nil {
		logger.Fatal("Failed to create trade producer", zap.Error(err))
	}
	defer tradeProducer.Close()

	// Create market generator
	gen := generator.NewMarketGenerator(cfg, tickProducer, tradeProducer, logger)

	// Start generation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	// Start generators for each symbol
	for _, symbol := range cfg.Symbols {
		wg.Add(1)
		go func(sym string) {
			defer wg.Done()
			gen.GenerateForSymbol(ctx, sym)
		}(symbol)
	}

	// Start metrics server
	wg.Add(1)
	go func() {
		defer wg.Done()
		metrics.StartMetricsServer(cfg.MetricsAddr, logger)
	}()

	logger.Info("Market simulator running", zap.Strings("symbols", cfg.Symbols))

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down market simulator...")
	cancel()

	// Wait for goroutines with timeout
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


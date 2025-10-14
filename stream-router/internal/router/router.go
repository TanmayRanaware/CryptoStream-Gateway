package router

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cryptostream/stream-router/internal/config"
	"github.com/cryptostream/stream-router/internal/kafka"
	"github.com/cryptostream/stream-router/internal/metrics"
	"github.com/cryptostream/stream-router/internal/redis"
	"go.uber.org/zap"
)

type MarketData struct {
	Type   string  `json:"type"`
	Symbol string  `json:"symbol"`
	Bid    float64 `json:"bid,omitempty"`
	Ask    float64 `json:"ask,omitempty"`
	Price  float64 `json:"price,omitempty"`
	Size   float64 `json:"size,omitempty"`
	Side   string  `json:"side,omitempty"`
	TS     int64   `json:"ts"`
	V      int     `json:"v"`
	
	// Enriched fields
	ProcessedAt int64  `json:"processed_at,omitempty"`
	RouterID    string `json:"router_id,omitempty"`
}

type StreamRouter struct {
	redis       *redis.Client
	dlqProducer *kafka.DLQProducer
	logger      *zap.Logger
	cfg         *config.Config
	routerID    string
}

func NewStreamRouter(redis *redis.Client, dlqProducer *kafka.DLQProducer, logger *zap.Logger, cfg *config.Config) *StreamRouter {
	return &StreamRouter{
		redis:       redis,
		dlqProducer: dlqProducer,
		logger:      logger,
		cfg:         cfg,
		routerID:    generateRouterID(),
	}
}

func (r *StreamRouter) ProcessMessage(ctx context.Context, key, value []byte) error {
	start := time.Now()

	// Parse message
	var data MarketData
	if err := json.Unmarshal(value, &data); err != nil {
		r.logger.Error("Failed to unmarshal message", zap.Error(err))
		metrics.ProcessingErrors.WithLabelValues("unmarshal", data.Symbol).Inc()
		
		// Send to DLQ
		if err := r.dlqProducer.Send(ctx, string(key), value, err.Error()); err != nil {
			r.logger.Error("Failed to send to DLQ", zap.Error(err))
		}
		return nil // Don't fail the consumer
	}

	// Validate message
	if err := r.validateMessage(&data); err != nil {
		r.logger.Warn("Invalid message", zap.Error(err), zap.String("symbol", data.Symbol))
		metrics.ProcessingErrors.WithLabelValues("validation", data.Symbol).Inc()
		
		if err := r.dlqProducer.Send(ctx, string(key), value, err.Error()); err != nil {
			r.logger.Error("Failed to send to DLQ", zap.Error(err))
		}
		return nil
	}

	// Enrich message
	data.ProcessedAt = time.Now().UnixMilli()
	data.RouterID = r.routerID

	// Marshal enriched message
	enrichedPayload, err := json.Marshal(data)
	if err != nil {
		r.logger.Error("Failed to marshal enriched message", zap.Error(err))
		return nil
	}

	// Cache to Redis if enabled
	if r.cfg.EnableCache {
		cacheKey := fmt.Sprintf("market:%s:latest", data.Symbol)
		if err := r.redis.Set(ctx, cacheKey, enrichedPayload, time.Duration(r.cfg.CacheTTL)*time.Second); err != nil {
			r.logger.Error("Failed to cache message", zap.Error(err), zap.String("symbol", data.Symbol))
			metrics.CacheErrors.WithLabelValues(data.Symbol).Inc()
		}
	}

	// Publish to Redis pub/sub channel
	channel := fmt.Sprintf("stream:%s", data.Symbol)
	if err := r.redis.Publish(ctx, channel, enrichedPayload); err != nil {
		r.logger.Error("Failed to publish message", zap.Error(err), zap.String("symbol", data.Symbol))
		metrics.PublishErrors.WithLabelValues(data.Symbol).Inc()
		return err
	}

	// Update metrics
	latency := time.Since(start).Seconds()
	
	// Calculate end-to-end latency
	if data.TS > 0 {
		e2eLatency := float64(time.Now().UnixMilli()-data.TS) / 1000.0
		metrics.EndToEndLatency.WithLabelValues(data.Symbol, data.Type).Observe(e2eLatency)
	}

	metrics.MessagesProcessed.WithLabelValues(data.Symbol, data.Type).Inc()
	metrics.ProcessingLatency.WithLabelValues(data.Symbol, data.Type).Observe(latency)

	r.logger.Debug("Message processed",
		zap.String("symbol", data.Symbol),
		zap.String("type", data.Type),
		zap.Float64("latency_ms", latency*1000))

	return nil
}

func (r *StreamRouter) validateMessage(data *MarketData) error {
	if data.Symbol == "" {
		return fmt.Errorf("missing symbol")
	}

	if data.Type != "tick" && data.Type != "trade" {
		return fmt.Errorf("invalid type: %s", data.Type)
	}

	if data.V != 1 {
		return fmt.Errorf("unsupported version: %d", data.V)
	}

	if data.Type == "tick" {
		if data.Bid <= 0 || data.Ask <= 0 {
			return fmt.Errorf("invalid tick prices")
		}
		if data.Ask <= data.Bid {
			return fmt.Errorf("ask must be greater than bid")
		}
	}

	if data.Type == "trade" {
		if data.Price <= 0 || data.Size <= 0 {
			return fmt.Errorf("invalid trade data")
		}
		if data.Side != "buy" && data.Side != "sell" {
			return fmt.Errorf("invalid side: %s", data.Side)
		}
	}

	return nil
}

func generateRouterID() string {
	hostname, _ := os.Hostname()
	return fmt.Sprintf("%s-%d", hostname, time.Now().Unix())
}

import "os"


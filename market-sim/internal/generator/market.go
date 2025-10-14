package generator

import (
	"context"
	"encoding/json"
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/cryptostream/market-sim/internal/config"
	"github.com/cryptostream/market-sim/internal/kafka"
	"github.com/cryptostream/market-sim/internal/metrics"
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
}

type MarketGenerator struct {
	cfg           *config.Config
	tickProducer  *kafka.Producer
	tradeProducer *kafka.Producer
	logger        *zap.Logger
	prices        map[string]float64
	mu            sync.RWMutex
}

var basePrices = map[string]float64{
	"BTC-USD":  67890.50,
	"ETH-USD":  3456.78,
	"SOL-USD":  123.45,
	"DOGE-USD": 0.1234,
	"ADA-USD":  0.567,
	"AVAX-USD": 45.67,
}

func NewMarketGenerator(cfg *config.Config, tickProducer, tradeProducer *kafka.Producer, logger *zap.Logger) *MarketGenerator {
	prices := make(map[string]float64)
	for symbol, price := range basePrices {
		prices[symbol] = price
	}

	return &MarketGenerator{
		cfg:           cfg,
		tickProducer:  tickProducer,
		tradeProducer: tradeProducer,
		logger:        logger,
		prices:        prices,
	}
}

func (g *MarketGenerator) GenerateForSymbol(ctx context.Context, symbol string) {
	g.logger.Info("Starting market generation", zap.String("symbol", symbol))

	tickInterval := time.Second / time.Duration(g.cfg.TickRatePerSec)
	tradeInterval := time.Second / time.Duration(g.cfg.TradeRatePerSec)

	tickTicker := time.NewTicker(tickInterval)
	tradeTicker := time.NewTicker(tradeInterval)

	defer tickTicker.Stop()
	defer tradeTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			g.logger.Info("Stopping market generation", zap.String("symbol", symbol))
			return

		case <-tickTicker.C:
			g.generateTick(ctx, symbol)

		case <-tradeTicker.C:
			g.generateTrade(ctx, symbol)
		}
	}
}

func (g *MarketGenerator) generateTick(ctx context.Context, symbol string) {
	start := time.Now()

	// Update price with random walk
	g.mu.Lock()
	price := g.prices[symbol]
	if price == 0 {
		price = basePrices[symbol]
	}

	// Random walk with volatility
	change := (rand.Float64() - 0.5) * g.cfg.PriceVolatility * price
	price += change
	g.prices[symbol] = price
	g.mu.Unlock()

	// Generate bid/ask spread (0.01-0.05%)
	spread := price * (0.0001 + rand.Float64()*0.0004)
	bid := price - spread/2
	ask := price + spread/2

	tick := MarketData{
		Type:   "tick",
		Symbol: symbol,
		Bid:    roundFloat(bid, 2),
		Ask:    roundFloat(ask, 2),
		TS:     time.Now().UnixMilli(),
		V:      1,
	}

	if err := g.sendMessage(ctx, g.tickProducer, symbol, tick); err != nil {
		g.logger.Error("Failed to send tick", zap.String("symbol", symbol), zap.Error(err))
		metrics.ProducerErrors.WithLabelValues(symbol, "tick").Inc()
		return
	}

	metrics.TicksGenerated.WithLabelValues(symbol).Inc()
	metrics.GenerationLatency.WithLabelValues(symbol, "tick").Observe(time.Since(start).Seconds())
}

func (g *MarketGenerator) generateTrade(ctx context.Context, symbol string) {
	start := time.Now()

	g.mu.RLock()
	price := g.prices[symbol]
	g.mu.RUnlock()

	if price == 0 {
		return
	}

	// Random price variation for trade
	tradePrice := price * (1 + (rand.Float64()-0.5)*0.0002)

	// Random size based on symbol
	var size float64
	switch {
	case price > 10000: // BTC
		size = rand.Float64() * 0.1
	case price > 1000: // ETH
		size = rand.Float64() * 1.0
	case price > 10: // SOL, AVAX
		size = rand.Float64() * 100
	default: // DOGE, ADA
		size = rand.Float64() * 10000
	}

	side := "buy"
	if rand.Float64() > 0.5 {
		side = "sell"
	}

	trade := MarketData{
		Type:   "trade",
		Symbol: symbol,
		Price:  roundFloat(tradePrice, 2),
		Size:   roundFloat(size, 4),
		Side:   side,
		TS:     time.Now().UnixMilli(),
		V:      1,
	}

	if err := g.sendMessage(ctx, g.tradeProducer, symbol, trade); err != nil {
		g.logger.Error("Failed to send trade", zap.String("symbol", symbol), zap.Error(err))
		metrics.ProducerErrors.WithLabelValues(symbol, "trade").Inc()
		return
	}

	metrics.TradesGenerated.WithLabelValues(symbol).Inc()
	metrics.GenerationLatency.WithLabelValues(symbol, "trade").Observe(time.Since(start).Seconds())
}

func (g *MarketGenerator) sendMessage(ctx context.Context, producer *kafka.Producer, key string, data MarketData) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return producer.Send(ctx, key, payload)
}

func roundFloat(val float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}


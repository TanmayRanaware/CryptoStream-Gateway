package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	KafkaBrokers    []string
	TickTopic       string
	TradeTopic      string
	Symbols         []string
	TickRatePerSec  int
	TradeRatePerSec int
	MetricsAddr     string
	PriceVolatility float64
}

func Load() *Config {
	return &Config{
		KafkaBrokers:    getEnvSlice("KAFKA_BROKERS", []string{"localhost:9092"}),
		TickTopic:       getEnv("TICK_TOPIC", "ticks"),
		TradeTopic:      getEnv("TRADE_TOPIC", "trades"),
		Symbols:         getEnvSlice("SYMBOLS", []string{"BTC-USD", "ETH-USD", "SOL-USD", "DOGE-USD"}),
		TickRatePerSec:  getEnvInt("TICK_RATE_PER_SEC", 100),
		TradeRatePerSec: getEnvInt("TRADE_RATE_PER_SEC", 50),
		MetricsAddr:     getEnv("METRICS_ADDR", ":9091"),
		PriceVolatility: getEnvFloat("PRICE_VOLATILITY", 0.001),
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvFloat(key string, defaultVal float64) float64 {
	if val := os.Getenv(key); val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
	}
	return defaultVal
}

func getEnvSlice(key string, defaultVal []string) []string {
	if val := os.Getenv(key); val != "" {
		return strings.Split(val, ",")
	}
	return defaultVal
}


package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	KafkaBrokers  []string
	TickTopic     string
	TradeTopic    string
	DLQTopic      string
	ConsumerGroup string
	RedisAddr     string
	CacheTTL      int
	MetricsAddr   string
	BatchSize     int
	EnableCache   bool
}

func Load() *Config {
	return &Config{
		KafkaBrokers:  getEnvSlice("KAFKA_BROKERS", []string{"localhost:9092"}),
		TickTopic:     getEnv("TICK_TOPIC", "ticks"),
		TradeTopic:    getEnv("TRADE_TOPIC", "trades"),
		DLQTopic:      getEnv("DLQ_TOPIC", "dlq"),
		ConsumerGroup: getEnv("CONSUMER_GROUP", "stream-router-group"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		CacheTTL:      getEnvInt("CACHE_TTL_SEC", 300),
		MetricsAddr:   getEnv("METRICS_ADDR", ":9092"),
		BatchSize:     getEnvInt("BATCH_SIZE", 100),
		EnableCache:   getEnvBool("ENABLE_CACHE", true),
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

func getEnvBool(key string, defaultVal bool) bool {
	if val := os.Getenv(key); val != "" {
		if b, err := strconv.ParseBool(val); err == nil {
			return b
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


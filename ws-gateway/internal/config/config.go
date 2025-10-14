package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerAddr       string
	RedisAddr        string
	JWTSecret        string
	RequireAuth      bool
	WriteBufferSize  int
	ReadBufferSize   int
	MaxMessageSize   int64
	WriteWait        int
	PongWait         int
	PingPeriod       int
	MaxClients       int
	ChannelBuffer    int
}

func Load() *Config {
	return &Config{
		ServerAddr:      getEnv("SERVER_ADDR", ":8080"),
		RedisAddr:       getEnv("REDIS_ADDR", "localhost:6379"),
		JWTSecret:       getEnv("JWT_SECRET", "your-secret-key"),
		RequireAuth:     getEnvBool("REQUIRE_AUTH", false),
		WriteBufferSize: getEnvInt("WRITE_BUFFER_SIZE", 4096),
		ReadBufferSize:  getEnvInt("READ_BUFFER_SIZE", 4096),
		MaxMessageSize:  int64(getEnvInt("MAX_MESSAGE_SIZE", 8192)),
		WriteWait:       getEnvInt("WRITE_WAIT_SEC", 10),
		PongWait:        getEnvInt("PONG_WAIT_SEC", 60),
		PingPeriod:      getEnvInt("PING_PERIOD_SEC", 54),
		MaxClients:      getEnvInt("MAX_CLIENTS", 60000),
		ChannelBuffer:   getEnvInt("CHANNEL_BUFFER", 256),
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


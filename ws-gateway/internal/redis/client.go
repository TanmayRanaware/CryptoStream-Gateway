package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Client struct {
	client *redis.Client
	logger *zap.Logger
}

func NewClient(addr string, logger *zap.Logger) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     "",
		DB:           0,
		PoolSize:     100,
		MinIdleConns: 10,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	logger.Info("Connected to Redis", zap.String("addr", addr))

	return &Client{
		client: rdb,
		logger: logger,
	}, nil
}

func (c *Client) Subscribe(ctx context.Context, channel string, handler func([]byte)) error {
	pubsub := c.client.Subscribe(ctx, channel)
	defer pubsub.Close()

	// Wait for confirmation
	_, err := pubsub.Receive(ctx)
	if err != nil {
		return err
	}

	c.logger.Info("Subscribed to channel", zap.String("channel", channel))

	ch := pubsub.Channel()
	for {
		select {
		case msg := <-ch:
			if msg != nil {
				handler([]byte(msg.Payload))
			}
		case <-ctx.Done():
			c.logger.Info("Unsubscribing from channel", zap.String("channel", channel))
			return ctx.Err()
		}
	}
}

func (c *Client) Publish(ctx context.Context, channel string, message []byte) error {
	return c.client.Publish(ctx, channel, message).Err()
}

func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.client.Set(ctx, key, value, expiration).Err()
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

func (c *Client) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *Client) Close() error {
	return c.client.Close()
}


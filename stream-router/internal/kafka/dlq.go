package kafka

import (
	"context"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type DLQMessage struct {
	OriginalKey   string `json:"original_key"`
	OriginalValue string `json:"original_value"`
	Error         string `json:"error"`
	Timestamp     int64  `json:"timestamp"`
}

type DLQProducer struct {
	writer *kafka.Writer
	logger *zap.Logger
}

func NewDLQProducer(brokers []string, topic string, logger *zap.Logger) (*DLQProducer, error) {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		BatchSize:    10,
		BatchTimeout: 100 * time.Millisecond,
		MaxAttempts:  3,
		WriteTimeout: 5 * time.Second,
		Compression:  kafka.Snappy,
	}

	logger.Info("DLQ producer created",
		zap.Strings("brokers", brokers),
		zap.String("topic", topic))

	return &DLQProducer{
		writer: writer,
		logger: logger,
	}, nil
}

func (p *DLQProducer) Send(ctx context.Context, key string, value []byte, errMsg string) error {
	dlqMsg := DLQMessage{
		OriginalKey:   key,
		OriginalValue: string(value),
		Error:         errMsg,
		Timestamp:     time.Now().UnixMilli(),
	}

	payload, err := json.Marshal(dlqMsg)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Key:   []byte(key),
		Value: payload,
		Time:  time.Now(),
	}

	return p.writer.WriteMessages(ctx, msg)
}

func (p *DLQProducer) Close() error {
	return p.writer.Close()
}


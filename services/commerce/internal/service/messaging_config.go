package service

import (
	"context"
	"time"
)

// KafkaConfig holds Kafka connection settings.
type KafkaConfig struct {
	Brokers []string
	Topic   string
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

// EventPublisher is the interface for publishing domain events.
type EventPublisher interface {
	Publish(ctx context.Context, topic string, key []byte, payload []byte) error
}

// LogEventPublisher is a default EventPublisher that logs (no Kafka).
type LogEventPublisher struct{}

// Publish logs the event (default; replace with Kafka in production).
func (p *LogEventPublisher) Publish(ctx context.Context, topic string, key []byte, payload []byte) error {
	return nil
}

// IdempotencyBackend is the interface for idempotency storage.
type IdempotencyBackend interface {
	Get(ctx context.Context, key string) (interface{}, bool)
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration)
	Delete(ctx context.Context, key string)
}

// NewKafkaConfigFromEnv creates a KafkaConfig from environment variables.
func NewKafkaConfigFromEnv(brokers, topic string) *KafkaConfig {
	return &KafkaConfig{Brokers: []string{brokers}, Topic: topic}
}

// NewRedisConfigFromEnv creates a RedisConfig from environment variables.
func NewRedisConfigFromEnv(addr, password string, db int) *RedisConfig {
	return &RedisConfig{Addr: addr, Password: password, DB: db}
}
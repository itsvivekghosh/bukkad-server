package messaging

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/tenant/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKafkaProducerConsumerDeadBroker(t *testing.T) {
	cfg := config.KafkaConfig{Brokers: []string{"127.0.0.1:1"}, Topic: "t", GroupID: "g"}
	p, err := NewKafkaProducer(cfg)
	require.NoError(t, err)
	require.NotNil(t, p)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	assert.Error(t, p.Publish(ctx, []byte("k"), []byte("v")))
	assert.NoError(t, p.Close())

	c := NewKafkaConsumer(cfg)
	require.NotNil(t, c)
	ctx2, cancel2 := context.WithTimeout(context.Background(), time.Second)
	defer cancel2()
	_, _, err = c.ReadMessage(ctx2)
	assert.Error(t, err)
	assert.NoError(t, c.Close())
}

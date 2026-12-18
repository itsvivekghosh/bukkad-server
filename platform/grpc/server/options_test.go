package server

import (
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultServerConfig(t *testing.T) {
	cfg := DefaultServerConfig()

	assert.Equal(t, 1024*1024*10, cfg.MaxRecvMsgSize)
	assert.Equal(t, 1024*1024*10, cfg.MaxSendMsgSize)
	assert.Equal(t, uint32(1000), cfg.MaxConcurrentStreams)
	assert.Equal(t, 30*time.Second, cfg.ConnectionTimeout)

	// Check keepalive params
	assert.Equal(t, 10*time.Second, cfg.KeepaliveParams.Time)
	assert.Equal(t, 3*time.Second, cfg.KeepaliveParams.Timeout)

	// Check keepalive policy
	assert.Equal(t, 5*time.Second, cfg.KeepalivePolicy.MinTime)
	assert.True(t, cfg.KeepalivePolicy.PermitWithoutStream)
}

func TestWithMaxRecvMsgSize(t *testing.T) {
	cfg := DefaultServerConfig()
	WithMaxRecvMsgSize(2048*1024)(&cfg)
	assert.Equal(t, 2048*1024, cfg.MaxRecvMsgSize)
}

func TestWithMaxSendMsgSize(t *testing.T) {
	cfg := DefaultServerConfig()
	WithMaxSendMsgSize(2048*1024)(&cfg)
	assert.Equal(t, 2048*1024, cfg.MaxSendMsgSize)
}

func TestWithMaxConcurrentStreams(t *testing.T) {
	cfg := DefaultServerConfig()
	WithMaxConcurrentStreams(2000)(&cfg)
	assert.Equal(t, uint32(2000), cfg.MaxConcurrentStreams)
}

func TestWithConnectionTimeout(t *testing.T) {
	cfg := DefaultServerConfig()
	WithConnectionTimeout(60*time.Second)(&cfg)
	assert.Equal(t, 60*time.Second, cfg.ConnectionTimeout)
}

func TestWithKeepaliveParams(t *testing.T) {
	cfg := DefaultServerConfig()
	params := keepalive.ServerParameters{
		Time:    20 * time.Second,
		Timeout: 5 * time.Second,
	}
	WithKeepaliveParams(params)(&cfg)
	assert.Equal(t, 20*time.Second, cfg.KeepaliveParams.Time)
	assert.Equal(t, 5*time.Second, cfg.KeepaliveParams.Timeout)
}

func TestWithKeepalivePolicy(t *testing.T) {
	cfg := DefaultServerConfig()
	policy := keepalive.EnforcementPolicy{
		MinTime:             10 * time.Second,
		PermitWithoutStream: false,
	}
	WithKeepalivePolicy(policy)(&cfg)
	assert.Equal(t, 10*time.Second, cfg.KeepalivePolicy.MinTime)
	assert.False(t, cfg.KeepalivePolicy.PermitWithoutStream)
}

func TestNewServer_Default(t *testing.T) {
	srv := NewServer()
	require.NotNil(t, srv)
	assert.IsType(t, &grpc.Server{}, srv)
}

func TestNewServer_WithOptions(t *testing.T) {
	srv := NewServer(
		WithMaxRecvMsgSize(2048*1024),
		WithMaxSendMsgSize(2048*1024),
		WithMaxConcurrentStreams(2000),
		WithConnectionTimeout(60*time.Second),
	)
	require.NotNil(t, srv)
	assert.IsType(t, &grpc.Server{}, srv)
}

func TestNewServer_WithKeepaliveOptions(t *testing.T) {
	srv := NewServer(
		WithKeepaliveParams(keepalive.ServerParameters{
			Time:    20 * time.Second,
			Timeout: 5 * time.Second,
		}),
		WithKeepalivePolicy(keepalive.EnforcementPolicy{
			MinTime:             10 * time.Second,
			PermitWithoutStream: false,
		}),
	)
	require.NotNil(t, srv)
	assert.IsType(t, &grpc.Server{}, srv)
}
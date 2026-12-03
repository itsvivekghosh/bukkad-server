package server

import (
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

type ServerConfig struct {
	MaxRecvMsgSize       int
	MaxSendMsgSize       int
	MaxConcurrentStreams uint32
	ConnectionTimeout    time.Duration
	KeepaliveParams      keepalive.ServerParameters
	KeepalivePolicy      keepalive.EnforcementPolicy
}

func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		MaxRecvMsgSize:       1024 * 1024 * 10, // 10MB
		MaxSendMsgSize:       1024 * 1024 * 10, // 10MB
		MaxConcurrentStreams: 1000,
		ConnectionTimeout:    30 * time.Second,
		KeepaliveParams: keepalive.ServerParameters{
			Time:    10 * time.Second,
			Timeout: 3 * time.Second,
		},
		KeepalivePolicy: keepalive.EnforcementPolicy{
			MinTime:             5 * time.Second,
			PermitWithoutStream: true,
		},
	}
}

type ServerOption func(*ServerConfig)

func WithMaxRecvMsgSize(size int) ServerOption {
	return func(c *ServerConfig) {
		c.MaxRecvMsgSize = size
	}
}

func WithMaxSendMsgSize(size int) ServerOption {
	return func(c *ServerConfig) {
		c.MaxSendMsgSize = size
	}
}

func WithMaxConcurrentStreams(n uint32) ServerOption {
	return func(c *ServerConfig) {
		c.MaxConcurrentStreams = n
	}
}

func WithConnectionTimeout(timeout time.Duration) ServerOption {
	return func(c *ServerConfig) {
		c.ConnectionTimeout = timeout
	}
}

func WithKeepaliveParams(params keepalive.ServerParameters) ServerOption {
	return func(c *ServerConfig) {
		c.KeepaliveParams = params
	}
}

func WithKeepalivePolicy(policy keepalive.EnforcementPolicy) ServerOption {
	return func(c *ServerConfig) {
		c.KeepalivePolicy = policy
	}
}

func NewServer(opts ...ServerOption) *grpc.Server {
	cfg := DefaultServerConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	grpcOpts := []grpc.ServerOption{
		grpc.MaxRecvMsgSize(cfg.MaxRecvMsgSize),
		grpc.MaxSendMsgSize(cfg.MaxSendMsgSize),
		grpc.MaxConcurrentStreams(cfg.MaxConcurrentStreams),
		grpc.KeepaliveParams(cfg.KeepaliveParams),
		grpc.KeepaliveEnforcementPolicy(cfg.KeepalivePolicy),
		grpc.ConnectionTimeout(cfg.ConnectionTimeout),
	}

	return grpc.NewServer(grpcOpts...)
}
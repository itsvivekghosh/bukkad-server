package proxy

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsGRPC(t *testing.T) {
	tests := []struct {
		contentType string
		want        bool
	}{
		{"application/grpc", true},
		{"application/grpc+proto", true},
		{"application/grpc; charset=utf-8", true},
		{"application/grpc-web", true},
		{"application/grpc-web+proto", true},
		{"application/grpc-web-text", true},
		{"APPLICATION/GRPC", true},
		{"application/json", false},
		{"text/plain", false},
		{"", false},
		{"application/grpcfoo", false},
	}
	for _, tc := range tests {
		t.Run(tc.contentType, func(t *testing.T) {
			assert.Equal(t, tc.want, IsGRPC(tc.contentType))
		})
	}
}
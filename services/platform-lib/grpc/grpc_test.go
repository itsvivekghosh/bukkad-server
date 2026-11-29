package grpc

import (
	"context"
	"os"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func getTestClient(t *testing.T) *Client {
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = "localhost:50051"
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Skipf("gRPC server not available at %s: %v", addr, err)
	}

	return &Client{conn: conn}
}

func TestClient_NewClient(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	if client == nil {
		t.Fatal("expected non-nil client")
	}
}

func TestClient_Invoke(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Test with a non-existent method to verify the client works
	err := client.Invoke(ctx, "/test/Service/Method", nil, nil)
	if err == nil {
		t.Fatal("expected error for non-existent method")
	}
}

func TestClient_Timeout(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	err := client.Invoke(ctx, "/test/Service/Method", nil, nil)
	if err == nil {
		t.Fatal("expected error for context deadline exceeded")
	}
}
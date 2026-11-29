//go:build integration

package service

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"

	"com.bhukkad/identity/internal/repository"
)

func TestAuthService_Integration_RegisterAndAuthenticate(t *testing.T) {
	dbURL := os.Getenv("INTEGRATION_DATABASE_URL")
	if dbURL == "" {
		t.Skip("INTEGRATION_DATABASE_URL not set, skipping integration test")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	db.ExecContext(context.Background(), "DELETE FROM users WHERE email = $1", "integration@example.com")

	userRepo := repository.NewUserRepository(db)
	authService := NewSimpleAuthService(
		userRepo,
		"test-secret-key-at-least-32-bytes-long",
		"bhukkad-identity",
		"bhukkad-api",
		24*3600*time.Second,
	)

	resp, err := authService.Register(context.Background(), RegisterRequest{
		Email:    "integration@example.com",
		Password: "Test@123456",
		FullName: "Integration Test",
		Role:     "CUSTOMER",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if resp.UserID == 0 {
		t.Fatal("expected non-zero user ID")
	}

	authResp, err := authService.Authenticate(context.Background(), AuthenticateRequest{
		Email:    "integration@example.com",
		Password: "Test@123456",
	})
	if err != nil {
		t.Fatalf("authenticate failed: %v", err)
	}
	if authResp.Token == "" {
		t.Fatal("expected non-empty token")
	}

	db.ExecContext(context.Background(), "DELETE FROM users WHERE email = $1", "integration@example.com")
}

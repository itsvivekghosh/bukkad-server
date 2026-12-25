package identity

import (
	"context"
	"testing"

	"github.com/bhukkad/identity/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// TestLogin verifies the login password-verification path against a
// self-contained fixture so the test does not depend on pre-seeded data.
func TestLogin(t *testing.T) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, "postgres://bhukkad:bhukkad@localhost:5432/bhukkad?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	userID := uuid.New()
	email := "login-fixture-" + userID.String() + "@example.com"
	password := "TestPass123!"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}

	// Insert a fresh fixture user (id_uuid is generated as id).
	_, err = pool.Exec(ctx,
		`INSERT INTO users (id, email, password_hash, first_name, last_name, is_verified, is_active, roles, permissions, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, true, true, $6, $7, NOW(), NOW())
		 ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash`,
		userID, email, string(hash), "Login", "Fixture", []string{"customer"}, []string{})
	if err != nil {
		t.Fatal(err)
	}

	userRepo := repository.NewUserRepository(pool)

	user, err := userRepo.GetUserByEmail(context.Background(), email)
	if err != nil {
		t.Fatalf("GetUserByEmail: %v", err)
	}
	if user.ID.String() != userID.String() {
		t.Fatalf("expected user id %s, got %s", userID, user.ID)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		t.Errorf("password mismatch: %v", err)
	} else {
		t.Log("login password verified")
	}
}

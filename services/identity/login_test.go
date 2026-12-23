package identity

import (
	"context"
	"testing"

	"github.com/bhukkad/identity/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func TestLogin(t *testing.T) {
	ctx := context.Background()
	
	pool, err := pgxpool.New(ctx, "postgres://bhukkad:bhukkad@localhost:5432/bhukkad?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	userRepo := repository.NewUserRepository(pool)
	
	user, err := userRepo.GetUserByEmail(context.Background(), "newuser2@example.com")
	if err != nil {
		t.Fatal(err)
	}
	
	t.Logf("User: %+v", user)
	t.Logf("PasswordHash: %s", user.PasswordHash)
	
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("TestPass123!"))
	if err != nil {
		t.Errorf("Error: %v", err)
	} else {
		t.Log("Success")
	}
}

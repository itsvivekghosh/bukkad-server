package repository

import (
	"testing"

	"github.com/bhukkad/auth/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestSession_Entity(t *testing.T) {
	userID := uuid.New()
	session := entity.Session{
		UserID:    userID,
	}
	assert.NotNil(t, session.UserID)
}

func TestUser_Entity(t *testing.T) {
	user := entity.User{
		Email:     "test@example.com",
		FirstName: "John",
		LastName:  "Doe",
	}
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "John", user.FirstName)
	assert.Equal(t, "Doe", user.LastName)
}

func TestUUID_Generation(t *testing.T) {
	id := uuid.New()
	assert.NotNil(t, id)
	assert.NotEqual(t, uuid.Nil, id)
}
package session

import (
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateToken(t *testing.T) {
	token1, err := generateToken()
	require.NoError(t, err)
	assert.NotEmpty(t, token1)
}

func TestSession_TableName(t *testing.T) {
	var s Session
	assert.Equal(t, "sessions", s.TableName())
}

func TestErrors(t *testing.T) {
	assert.Equal(t, "session not found", ErrSessionNotFound.Error())
	assert.Equal(t, "session expired", ErrSessionExpired.Error())
	assert.Equal(t, "invalid session token", ErrInvalidToken.Error())
}

func TestSessionManager_Interface(t *testing.T) {
	var _ SessionManager = (*sessionManager)(nil)
}

func TestNewSessionManager_NilDB(t *testing.T) {
	sm := NewSessionManager(nil, &redis.Client{}, 15*time.Minute, 7*24*time.Hour)
	require.NotNil(t, sm)
	assert.Implements(t, (*SessionManager)(nil), sm)
}

func TestGenerateToken_Uniqueness(t *testing.T) {
	tokens := make(map[string]bool)
	for i := 0; i < 100; i++ {
		token, err := generateToken()
		require.NoError(t, err)
		assert.False(t, tokens[token], "Token should be unique")
		tokens[token] = true
	}
	assert.Equal(t, 100, len(tokens))
}

func TestGenerateToken_Length(t *testing.T) {
	token, err := generateToken()
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(token), 43)
	assert.LessOrEqual(t, len(token), 44)
}
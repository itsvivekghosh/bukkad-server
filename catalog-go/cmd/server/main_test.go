package main

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserStoreAdapter(t *testing.T) {
	t.Parallel()

	adapter := &userStoreAdapter{}
	ctx := context.Background()

	require.NoError(t, adapter.CreateUser(ctx, &auth.User{}))
	require.NoError(t, adapter.UpdateUser(ctx, &auth.User{}))
	require.NoError(t, adapter.DeleteUser(ctx, "id"))

	user, err := adapter.GetUserByID(ctx, "id")
	require.NoError(t, err)
	assert.Nil(t, user)

	user, err = adapter.GetUserByEmail(ctx, "a@example.com")
	require.NoError(t, err)
	assert.Nil(t, user)

	user, err = adapter.GetUserByPhone(ctx, "123")
	require.NoError(t, err)
	assert.Nil(t, user)

	users, total, err := adapter.ListUsers(ctx, auth.UserFilter{})
	require.NoError(t, err)
	assert.Nil(t, users)
	assert.Zero(t, total)
}

func TestTokenStoreAdapter(t *testing.T) {
	t.Parallel()

	adapter := &tokenStoreAdapter{}
	ctx := context.Background()

	require.NoError(t, adapter.StoreRefreshToken(ctx, "user", "token", "session", time.Hour))
	require.NoError(t, adapter.RevokeRefreshToken(ctx, "token"))
	require.NoError(t, adapter.RevokeUserTokens(ctx, "user"))
	require.NoError(t, adapter.StoreAccessToken(ctx, "token", &auth.Claims{}, time.Hour))

	refresh, err := adapter.GetRefreshToken(ctx, "token")
	require.NoError(t, err)
	assert.Nil(t, refresh)

	revoked, err := adapter.IsTokenRevoked(ctx, "token")
	require.NoError(t, err)
	assert.True(t, revoked)

	claims, err := adapter.GetAccessToken(ctx, "token")
	require.NoError(t, err)
	assert.Nil(t, claims)
}

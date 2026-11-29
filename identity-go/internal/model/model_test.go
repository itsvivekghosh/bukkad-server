package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJSONMapValueAndScan(t *testing.T) {
	t.Parallel()

	t.Run("value_nil", func(t *testing.T) {
		t.Parallel()
		var m JSONMap
		v, err := m.Value()
		require.NoError(t, err)
		assert.Equal(t, "{}", v)
	})

	t.Run("value_roundtrip", func(t *testing.T) {
		t.Parallel()
		m := JSONMap{"a": "b", "n": float64(1)}
		v, err := m.Value()
		require.NoError(t, err)
		s, ok := v.(string)
		require.True(t, ok)

		var out JSONMap
		require.NoError(t, out.Scan(s))
		assert.Equal(t, "b", out["a"])
	})

	t.Run("scan_nil", func(t *testing.T) {
		t.Parallel()
		m := JSONMap{"old": "value"}
		require.NoError(t, m.Scan(nil))
		assert.Equal(t, JSONMap{}, m)
	})

	t.Run("scan_bytes", func(t *testing.T) {
		t.Parallel()
		var m JSONMap
		require.NoError(t, m.Scan([]byte(`{"x":1}`)))
		assert.Equal(t, float64(1), m["x"])
	})

	t.Run("scan_empty", func(t *testing.T) {
		t.Parallel()
		m := JSONMap{"old": "value"}
		require.NoError(t, m.Scan([]byte(``)))
		assert.Equal(t, JSONMap{}, m)
	})

	t.Run("scan_unsupported", func(t *testing.T) {
		t.Parallel()
		var m JSONMap
		err := m.Scan(12345)
		assert.Error(t, err)
	})

	t.Run("marshal_nil", func(t *testing.T) {
		t.Parallel()
		var m JSONMap
		b, err := json.Marshal(m)
		require.NoError(t, err)
		assert.Equal(t, "{}", string(b))
	})

	t.Run("marshal_roundtrip", func(t *testing.T) {
		t.Parallel()
		m := JSONMap{"k": "v"}
		b, err := json.Marshal(m)
		require.NoError(t, err)
		assert.JSONEq(t, `{"k":"v"}`, string(b))
	})
}

func TestJSONSliceValueAndScan(t *testing.T) {
	t.Parallel()

	t.Run("value_nil", func(t *testing.T) {
		t.Parallel()
		var s JSONSlice
		v, err := s.Value()
		require.NoError(t, err)
		assert.Equal(t, "[]", v)
	})

	t.Run("value_roundtrip", func(t *testing.T) {
		t.Parallel()
		s := JSONSlice{"a", "b"}
		v, err := s.Value()
		require.NoError(t, err)
		str, ok := v.(string)
		require.True(t, ok)

		var out JSONSlice
		require.NoError(t, out.Scan(str))
		assert.Equal(t, JSONSlice{"a", "b"}, out)
	})

	t.Run("scan_nil", func(t *testing.T) {
		t.Parallel()
		s := JSONSlice{"old"}
		require.NoError(t, s.Scan(nil))
		assert.Equal(t, JSONSlice{}, s)
	})

	t.Run("scan_empty", func(t *testing.T) {
		t.Parallel()
		s := JSONSlice{"old"}
		require.NoError(t, s.Scan([]byte(``)))
		assert.Equal(t, JSONSlice{}, s)
	})

	t.Run("scan_unsupported", func(t *testing.T) {
		t.Parallel()
		var s JSONSlice
		err := s.Scan(3.14)
		assert.Error(t, err)
	})

	t.Run("marshal_nil", func(t *testing.T) {
		t.Parallel()
		var s JSONSlice
		b, err := json.Marshal(s)
		require.NoError(t, err)
		assert.Equal(t, "[]", string(b))
	})
}

func TestStringSliceValueAndScan(t *testing.T) {
	t.Parallel()

	t.Run("value_nil", func(t *testing.T) {
		t.Parallel()
		var s StringSlice
		v, err := s.Value()
		require.NoError(t, err)
		assert.Equal(t, "{}", v)
	})

	t.Run("value_roundtrip", func(t *testing.T) {
		t.Parallel()
		s := StringSlice{"a", "b"}
		v, err := s.Value()
		require.NoError(t, err)
		str, ok := v.(string)
		require.True(t, ok)

		var out StringSlice
		require.NoError(t, out.Scan(str))
		assert.Equal(t, StringSlice{"a", "b"}, out)
	})

	t.Run("scan_nil", func(t *testing.T) {
		t.Parallel()
		s := StringSlice{"old"}
		require.NoError(t, s.Scan(nil))
		assert.Equal(t, StringSlice{}, s)
	})

	t.Run("scan_empty", func(t *testing.T) {
		t.Parallel()
		s := StringSlice{"old"}
		require.NoError(t, s.Scan([]byte(``)))
		assert.Equal(t, StringSlice{}, s)
	})

	t.Run("scan_unsupported", func(t *testing.T) {
		t.Parallel()
		var s StringSlice
		err := s.Scan(3.14)
		assert.Error(t, err)
	})

	t.Run("scan_json_array", func(t *testing.T) {
		t.Parallel()
		var s StringSlice
		require.NoError(t, s.Scan([]byte(`["x","y"]`)))
		assert.Equal(t, StringSlice{"x", "y"}, s)
	})

	t.Run("scan_pg_array_ignored", func(t *testing.T) {
		t.Parallel()
		s := StringSlice{"old"}
		require.NoError(t, s.Scan([]byte(`{a,b}`)))
		// PostgreSQL text[] literal is not JSON; value is left unchanged.
		assert.Equal(t, StringSlice{"old"}, s)
	})
}

func TestUserToAuthUser(t *testing.T) {
	t.Parallel()

	uid := uuid.New()
	tid := uuid.New()
	now := time.Now().UTC()
	u := &User{
		ID:            uid,
		Email:         "a@example.com",
		Phone:         "+1",
		PasswordHash:  "hash",
		FirstName:     "A",
		LastName:      "B",
		Roles:         []string{"user"},
		Scopes:        []string{"read"},
		TenantID:      tid,
		IsActive:      true,
		EmailVerified: true,
		PhoneVerified: true,
		CreatedAt:     now,
		UpdatedAt:     now,
		LastLoginAt:   &now,
	}

	au := u.ToAuthUser()
	require.NotNil(t, au)
	assert.Equal(t, uid.String(), au.ID)
	assert.Equal(t, tid.String(), au.TenantID)
	assert.Equal(t, "a@example.com", au.Email)
	assert.Equal(t, "hash", au.PasswordHash)
	assert.Equal(t, []string{"user"}, au.Roles)
	assert.True(t, au.IsActive)
}

func TestFromAuthUser(t *testing.T) {
	t.Parallel()

	uid := uuid.New()
	tid := uuid.New()
	now := time.Now().UTC()
	au := &auth.User{
		ID:            uid.String(),
		Email:         "b@example.com",
		Phone:         "+2",
		PasswordHash:  "hash",
		FirstName:     "C",
		LastName:      "D",
		Roles:         []string{"admin"},
		Scopes:        []string{"write"},
		TenantID:      tid.String(),
		IsActive:      true,
		EmailVerified: true,
		PhoneVerified: true,
		CreatedAt:     now,
		UpdatedAt:     now,
		LastLoginAt:   &now,
	}

	u := FromAuthUser(au)
	require.NotNil(t, u)
	assert.Equal(t, uid, u.ID)
	assert.Equal(t, tid, u.TenantID)
	assert.Equal(t, "b@example.com", u.Email)
	assert.Equal(t, []string{"admin"}, u.Roles)
	assert.True(t, u.EmailVerified)
}

func TestFromAuthUserInvalidIDs(t *testing.T) {
	t.Parallel()

	au := &auth.User{ID: "not-a-uuid", TenantID: "also-bad"}
	u := FromAuthUser(au)
	require.NotNil(t, u)
	assert.Equal(t, uuid.Nil, u.ID)
	assert.Equal(t, uuid.Nil, u.TenantID)
}
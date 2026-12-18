package entity

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTableNames(t *testing.T) {
	assert.Equal(t, "tenants", Tenant{}.TableName())
	assert.Equal(t, "users", User{}.TableName())
	assert.Equal(t, "sessions", Session{}.TableName())
	assert.Equal(t, "mfa_devices", MFADevice{}.TableName())
	assert.Equal(t, "domain_verifications", DomainVerification{}.TableName())
	assert.Equal(t, "feature_flags", FeatureFlag{}.TableName())
	assert.Equal(t, "usage_metrics", UsageMetric{}.TableName())
	assert.Equal(t, "onboarding_sessions", OnboardingSession{}.TableName())
	assert.Equal(t, "onboarding_steps", OnboardingStep{}.TableName())
}

func TestBeforeCreateSetsIDAndDefaults(t *testing.T) {
	tn := &Tenant{}
	require.NoError(t, tn.BeforeCreate(nil))
	assert.NotEqual(t, uuid.Nil, tn.ID)
	id := tn.ID
	require.NoError(t, tn.BeforeCreate(nil))
	assert.Equal(t, id, tn.ID) // preserved

	u := &User{}
	require.NoError(t, u.BeforeCreate(nil))
	assert.NotEqual(t, uuid.Nil, u.ID)

	s := &Session{}
	require.NoError(t, s.BeforeCreate(nil))
	assert.NotEqual(t, uuid.Nil, s.ID)

	m := &MFADevice{}
	require.NoError(t, m.BeforeCreate(nil))
	assert.NotEqual(t, uuid.Nil, m.ID)

	f := &FeatureFlag{}
	require.NoError(t, f.BeforeCreate(nil))
	assert.NotEqual(t, uuid.Nil, f.ID)

	um := &UsageMetric{}
	require.NoError(t, um.BeforeCreate(nil))
	assert.NotEqual(t, uuid.Nil, um.ID)

	os := &OnboardingSession{}
	require.NoError(t, os.BeforeCreate(nil))
	assert.NotEqual(t, uuid.Nil, os.ID)
	assert.NotEmpty(t, os.SessionID)
	sid := os.SessionID
	require.NoError(t, os.BeforeCreate(nil))
	assert.Equal(t, sid, os.SessionID)

	st := &OnboardingStep{}
	require.NoError(t, st.BeforeCreate(nil))
	assert.NotEqual(t, uuid.Nil, st.ID)

	dv := &DomainVerification{}
	require.NoError(t, dv.BeforeCreate(nil))
	assert.NotEqual(t, uuid.Nil, dv.ID)
	assert.NotEmpty(t, dv.VerificationToken)
	assert.False(t, dv.ExpiresAt.IsZero())
	assert.Equal(t, VerificationStatusPending, dv.Status)
	// second call preserves token/expiry/status
	tok, exp := dv.VerificationToken, dv.ExpiresAt
	require.NoError(t, dv.BeforeCreate(nil))
	assert.Equal(t, tok, dv.VerificationToken)
	assert.Equal(t, exp, dv.ExpiresAt)
}

func TestStringMapScanErrors(t *testing.T) {
	var m StringMap
	assert.Error(t, m.Scan(123))
	assert.Error(t, m.Scan([]byte(`{not-json`)))
	assert.Error(t, m.Scan(`{"a":}`))
	require.NoError(t, m.Scan([]byte(`null`)))
	assert.Equal(t, StringMap{}, m)
}

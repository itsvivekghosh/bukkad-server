package secrets

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRotateSecret(t *testing.T) {
	mgr := NewSecretsManager(nil)
	backend, err := NewFileSecretsBackend(t.TempDir()+"/secrets.json", nil)
	require.NoError(t, err)
	mgr.RegisterBackend("env", backend)
	require.NoError(t, mgr.SetSecret(context.Background(), "api_key", "old-value"))

	newVal, err := mgr.RotateSecret(context.Background(), "api_key", nil)
	require.NoError(t, err)
	assert.NotEmpty(t, newVal)
	assert.NotEqual(t, "old-value", newVal)

	got, err := mgr.GetSecret(context.Background(), "api_key")
	require.NoError(t, err)
	assert.Equal(t, newVal, got)
}

func TestGenerateRandomSecret(t *testing.T) {
	a, err := GenerateRandomSecret()
	require.NoError(t, err)
	b, err := GenerateRandomSecret()
	require.NoError(t, err)
	assert.Len(t, a, 64)
	assert.NotEqual(t, a, b)
}

func TestRotationLoopRotates(t *testing.T) {
	mgr := NewSecretsManager(nil)
	backend, err := NewFileSecretsBackend(t.TempDir()+"/secrets.json", nil)
	require.NoError(t, err)
	mgr.RegisterBackend("file", backend)
	require.NoError(t, mgr.SetSecret(context.Background(), "rot_key", "initial"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mgr.StartRotationLoop(ctx, []string{"rot_key"}, 20*time.Millisecond)

	require.Eventually(t, func() bool {
		v, err := mgr.GetSecret(context.Background(), "rot_key")
		return err == nil && v != "initial" && v != ""
	}, 3*time.Second, 20*time.Millisecond, "rotation loop should replace the secret")
}

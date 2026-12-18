package secrets

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestVaultBackendIntegration starts a real Vault dev server (requires the
// `vault` binary) and exercises Set/Get/Rotate through SecretsManager with
// token auth. Gated behind BHUKKAD_VAULT_TEST=1.
func TestVaultBackendIntegration(t *testing.T) {
	if os.Getenv("BHUKKAD_VAULT_TEST") == "" {
		t.Skip("set BHUKKAD_VAULT_TEST=1 to run (requires vault binary)")
	}
	vaultPath, err := exec.LookPath("vault")
	require.NoError(t, err, "vault binary not found")

	addr := "http://127.0.0.1:18200"
	cmd := exec.Command(vaultPath, "server", "-dev",
		"-dev-root-token-id=root-token",
		"-dev-listen-address=127.0.0.1:18200")
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	require.NoError(t, cmd.Start())
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()

	// Wait for Vault health.
	require.Eventually(t, func() bool {
		resp, err := http.Get(addr + "/v1/sys/health") //nolint:bodyclose // closed below
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		return resp.StatusCode == 200 || resp.StatusCode == 429 || resp.StatusCode == 501 || resp.StatusCode == 503
	}, 30*time.Second, 500*time.Millisecond, "vault dev server should become healthy")

	ctx := context.Background()
	backend, err := NewVaultBackend(ctx, VaultConfig{
		Address:    addr,
		Token:      "root-token",
		AuthMethod: "token",
		MountPath:  "secret",
		CacheTTL:   time.Minute,
	})
	require.NoError(t, err)

	mgr := NewSecretsManager(nil)
	mgr.RegisterBackend("vault", backend)

	require.NoError(t, mgr.SetSecret(ctx, "bhukkad/order-api-key", "v1-secret"))
	got, err := mgr.GetSecret(ctx, "bhukkad/order-api-key")
	require.NoError(t, err)
	assert.Equal(t, "v1-secret", got)

	rotated, err := mgr.RotateSecret(ctx, "bhukkad/order-api-key", nil)
	require.NoError(t, err)
	assert.NotEqual(t, "v1-secret", rotated)

	got, err = mgr.GetSecret(ctx, "bhukkad/order-api-key")
	require.NoError(t, err)
	assert.Equal(t, rotated, got, "rotated value must be readable back from Vault")
	fmt.Println("vault integration ok")
}

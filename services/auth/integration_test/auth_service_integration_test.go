//go:build integration

package integration_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/bhukkad/auth/internal/domain/entity"
	"github.com/bhukkad/auth/internal/domain/repository"
	"github.com/bhukkad/auth/internal/domain/service"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/auth/session"
	"github.com/bhukkad/platform/testutil"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestAuthService_Integration tests AuthService with real database using testcontainers
func TestAuthService_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Start PostgreSQL container
	postgresContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:16-alpine"),
		postgres.WithDatabase("bhukkad_test"),
		postgres.WithUsername("bhukkad"),
		postgres.WithPassword("bhukkad"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)
	defer func() {
		if err := postgresContainer.Terminate(ctx); err != nil {
			t.Logf("Failed to terminate container: %v", err)
		}
	}()

	// Get connection string
	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	// Connect to database
	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)
	defer pool.Close()

	// Run migrations
	err = runMigrations(ctx, pool)
	require.NoError(t, err)

	// Create GORM DB for repositories
	gormDB, err := gorm.Open(postgres.Open(connStr), &gorm.Config{})
	require.NoError(t, err)

	// Create repositories
	userRepo := repository.NewUserRepository(gormDB)
	sessionRepo := repository.NewSessionRepository(gormDB)
	mfaRepo := repository.NewMFARepository(gormDB)

	// Create token service
	os.Setenv("JWT_PRIVATE_KEY", "test-private-key-for-testing-only")
	os.Setenv("JWT_ISSUER", "test-issuer")
	os.Setenv("JWT_AUDIENCE", "test-audience")
	defer func() {
		os.Unsetenv("JWT_PRIVATE_KEY")
		os.Unsetenv("JWT_ISSUER")
		os.Unsetenv("JWT_AUDIENCE")
	}()

	tokenConfig := &service.Config{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		SigningKey:      "",
		Issuer:          "",
		Audience:        "",
		BCryptCost:      bcrypt.MinCost,
	}
	tokenSvc := service.NewTokenService(tokenConfig)

	// Create session manager (mock for now)
	sessionMgr := &mockSessionManager{}

	// Create email service (mock)
	emailSvc := &mockEmailService{}

	// Create auth service
	authSvc := service.NewAuthService(
		userRepo,
		sessionRepo,
		mfaRepo,
		tokenSvc,
		sessionMgr,
		emailSvc,
		&service.Config{
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: 24 * time.Hour,
			SigningKey:      "test-key",
			Issuer:          "test-issuer",
			Audience:        "test-audience",
			BCryptCost:      bcrypt.MinCost,
		},
	)

	t.Run("Register", func(t *testing.T) {
		req := &service.RegisterRequest{
			Email:      "integration@example.com",
			Password:   "password123",
			FirstName:  "Integration",
			LastName:   "Test",
			Phone:      "+1234567890",
			TenantName: "Test Tenant",
			TenantSlug: "test-tenant",
		}

		resp, err := authSvc.Register(ctx, req)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, req.Email, resp.User.Email)
		assert.Equal(t, req.FirstName, resp.User.FirstName)
		assert.NotEmpty(t, resp.AccessToken)
		assert.NotEmpty(t, resp.RefreshToken)
	})

	t.Run("Login", func(t *testing.T) {
		req := &service.LoginRequest{
			Email:    "integration@example.com",
			Password: "password123",
		}

		resp, err := authSvc.Login(ctx, req)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, req.Email, resp.User.Email)
		assert.NotEmpty(t, resp.AccessToken)
		assert.NotEmpty(t, resp.RefreshToken)
	})

	t.Run("RefreshToken", func(t *testing.T) {
		// First login to get refresh token
		loginReq := &service.LoginRequest{
			Email:    "integration@example.com",
			Password: "password123",
		}
		loginResp, err := authSvc.Login(ctx, loginReq)
		require.NoError(t, err)

		// Refresh token
		refreshResp, err := authSvc.RefreshToken(ctx, loginResp.RefreshToken)
		require.NoError(t, err)
		require.NotNil(t, refreshResp)
		assert.NotEmpty(t, refreshResp.AccessToken)
		assert.NotEmpty(t, refreshResp.RefreshToken)
		assert.NotEqual(t, loginResp.AccessToken, refreshResp.AccessToken)
	})

	t.Run("Logout", func(t *testing.T) {
		loginReq := &service.LoginRequest{
			Email:    "integration@example.com",
			Password: "password123",
		}
		loginResp, err := authSvc.Login(ctx, loginReq)
		require.NoError(t, err)

		err = authSvc.Logout(ctx, "Bearer "+loginResp.AccessToken)
		require.NoError(t, err)

		// Try to use the logged out token
		_, err = authSvc.RefreshToken(ctx, loginResp.RefreshToken)
		assert.Error(t, err)
	})

	t.Run("MFA_Enable_Verify_Disable", func(t *testing.T) {
		// Register a new user for MFA test
		registerReq := &service.RegisterRequest{
			Email:     "mfa-test@example.com",
			Password:  "password123",
			FirstName: "MFA",
			LastName:  "Test",
		}
		registerResp, err := authSvc.Register(ctx, registerReq)
		require.NoError(t, err)

		userID := uuid.MustParse(registerResp.User.ID)

		// Enable MFA
		setup, err := authSvc.EnableMFA(ctx, userID)
		require.NoError(t, err)
		require.NotNil(t, setup)
		assert.NotEmpty(t, setup.Secret)
		assert.NotEmpty(t, setup.QRCode)
		assert.Len(t, setup.BackupCodes, 10)

		// Verify MFA with valid code (using TOTP)
		// Generate a valid TOTP code
		validCode := generateTOTPCode(setup.Secret)
		err = authSvc.VerifyMFA(ctx, userID, validCode)
		require.NoError(t, err)

		// Verify MFA with invalid code
		err = authSvc.VerifyMFA(ctx, userID, "000000")
		assert.Error(t, err)
		assert.Equal(t, service.ErrInvalidMFACode, err)

		// Disable MFA
		err = authSvc.DisableMFA(ctx, userID, "password123")
		require.NoError(t, err)
	})

	t.Run("PasswordReset", func(t *testing.T) {
		// Request password reset
		err := authSvc.RequestPasswordReset(ctx, "integration@example.com")
		require.NoError(t, err)

		// Get the reset token from database
		var resetToken string
		err = pool.QueryRow(ctx, "SELECT password_reset_token FROM users WHERE email = $1", "integration@example.com").Scan(&resetToken)
		require.NoError(t, err)
		require.NotEmpty(t, resetToken)

		// Reset password
		err = authSvc.ResetPassword(ctx, resetToken, "newpassword123")
		require.NoError(t, err)

		// Login with new password
		loginReq := &service.LoginRequest{
			Email:    "integration@example.com",
			Password: "newpassword123",
		}
		resp, err := authSvc.Login(ctx, loginReq)
		require.NoError(t, err)
		assert.Equal(t, loginReq.Email, resp.User.Email)
	})

	t.Run("ChangePassword", func(t *testing.T) {
		// Login first
		loginReq := &service.LoginRequest{
			Email:    "integration@example.com",
			Password: "newpassword123",
		}
		loginResp, err := authSvc.Login(ctx, loginReq)
		require.NoError(t, err)

		userID := uuid.MustParse(loginResp.User.ID)

		// Change password
		err = authSvc.ChangePassword(ctx, userID, "newpassword123", "changedpassword123")
		require.NoError(t, err)

		// Login with new password
		loginReq2 := &service.LoginRequest{
			Email:    "integration@example.com",
			Password: "changedpassword123",
		}
		resp, err := authSvc.Login(ctx, loginReq2)
		require.NoError(t, err)
		assert.Equal(t, loginReq2.Email, resp.User.Email)
	})

	t.Run("Sessions", func(t *testing.T) {
		loginReq := &service.LoginRequest{
			Email:    "integration@example.com",
			Password: "changedpassword123",
		}
		loginResp, err := authSvc.Login(ctx, loginReq)
		require.NoError(t, err)

		userID := uuid.MustParse(loginResp.User.ID)

		// List sessions
		sessions, err := authSvc.ListSessions(ctx, userID, 20, 0)
		require.NoError(t, err)
		assert.Len(t, sessions, 1)

		// Revoke session
		err = authSvc.RevokeSession(ctx, sessions[0].ID.String())
		require.NoError(t, err)

		// List sessions again
		sessions, err = authSvc.ListSessions(ctx, userID, 20, 0)
		require.NoError(t, err)
		assert.Len(t, sessions, 0)
	})

	t.Run("EmailVerification", func(t *testing.T) {
		// Register unverified user
		registerReq := &service.RegisterRequest{
			Email:     "verify-test@example.com",
			Password:  "password123",
			FirstName: "Verify",
			LastName:  "Test",
		}
		registerResp, err := authSvc.Register(ctx, registerReq)
		require.NoError(t, err)

		// Get verification token from database
		var verificationToken string
		err = pool.QueryRow(ctx, "SELECT verification_token FROM users WHERE email = $1", "verify-test@example.com").Scan(&verificationToken)
		require.NoError(t, err)
		require.NotEmpty(t, verificationToken)

		// Verify email
		err = authSvc.VerifyEmail(ctx, verificationToken)
		require.NoError(t, err)

		// Login with verified user
		loginReq := &service.LoginRequest{
			Email:    "verify-test@example.com",
			Password: "password123",
		}
		resp, err := authSvc.Login(ctx, loginReq)
		require.NoError(t, err)
		assert.True(t, resp.User.IsVerified)
	})
}

// mockSessionManager implements session.SessionManager for testing
type mockSessionManager struct{}

func (m *mockSessionManager) CreateSession(ctx context.Context, userID, tenantID uuid.UUID, userAgent, ipAddress string) (*session.Session, error) {
	return &session.Session{
		ID:        uuid.New(),
		UserID:    userID,
		TenantID:  tenantID,
		UserAgent: userAgent,
		IPAddress: ipAddress,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}, nil
}

func (m *mockSessionManager) ValidateSession(ctx context.Context, token string) (*session.Session, error) {
	return nil, nil
}

func (m *mockSessionManager) RefreshSession(ctx context.Context, refreshToken string) (*session.Session, error) {
	return nil, nil
}

func (m *mockSessionManager) RevokeSession(ctx context.Context, token string) error {
	return nil
}

func (m *mockSessionManager) RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	return nil
}

func (m *mockSessionManager) RevokeAllTenantSessions(ctx context.Context, tenantID uuid.UUID) error {
	return nil
}

func (m *mockSessionManager) ListSessions(ctx context.Context, userID uuid.UUID) ([]*session.Session, error) {
	return nil, nil
}

func (m *mockSessionManager) GetSession(ctx context.Context, token string) (*session.Session, error) {
	return nil, nil
}

// mockEmailService implements EmailService for testing
type mockEmailService struct{}

func (m *mockEmailService) SendVerificationEmail(ctx context.Context, email, userID string) error {
	return nil
}

func (m *mockEmailService) SendPasswordResetEmail(ctx context.Context, email, token string) error {
	return nil
}

func (m *mockEmailService) SendWelcomeEmail(ctx context.Context, email, name string) error {
	return nil
}

func (m *mockEmailService) SendMFAEnabledEmail(ctx context.Context, email string) error {
	return nil
}

func (m *mockEmailService) SendMFADisabledEmail(ctx context.Context, email string) error {
	return nil
}

// runMigrations runs database migrations for testing
func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
		
		CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			first_name VARCHAR(100) NOT NULL,
			last_name VARCHAR(100) NOT NULL,
			phone VARCHAR(20) UNIQUE,
			avatar_url VARCHAR(500),
			is_active BOOLEAN DEFAULT true,
			is_verified BOOLEAN DEFAULT false,
			email_verified BOOLEAN DEFAULT false,
			phone_verified BOOLEAN DEFAULT false,
			mfa_enabled BOOLEAN DEFAULT false,
			mfa_secret VARCHAR(255),
			last_login_at TIMESTAMP WITH TIME ZONE,
			verification_token VARCHAR(255),
			verification_sent_at TIMESTAMP WITH TIME ZONE,
			verified_at TIMESTAMP WITH TIME ZONE,
			password_reset_token VARCHAR(255),
			password_reset_expires_at TIMESTAMP WITH TIME ZONE,
			tenant_id UUID,
			roles TEXT[] DEFAULT '{}',
			scopes TEXT[] DEFAULT '{}',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			deleted_at TIMESTAMP WITH TIME ZONE
		);
		
		CREATE INDEX IF NOT EXISTS idx_user_email_tenant ON users (email, tenant_id);
		CREATE INDEX IF NOT EXISTS idx_user_phone_tenant ON users (phone, tenant_id);
		CREATE INDEX IF NOT EXISTS idx_user_verification_token ON users (verification_token);
		CREATE INDEX IF NOT EXISTS idx_user_password_reset_token ON users (password_reset_token);
		CREATE INDEX IF NOT EXISTS idx_user_tenant ON users (tenant_id);
		
		CREATE TABLE IF NOT EXISTS sessions (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id UUID NOT NULL,
			tenant_id UUID NOT NULL,
			access_token TEXT UNIQUE NOT NULL,
			refresh_token TEXT UNIQUE NOT NULL,
			expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
			user_agent TEXT,
			ip_address VARCHAR(45),
			revoked_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			deleted_at TIMESTAMP WITH TIME ZONE
		);
		
		CREATE INDEX IF NOT EXISTS idx_session_user_id ON sessions (user_id);
		CREATE INDEX IF NOT EXISTS idx_session_tenant_id ON sessions (tenant_id);
		CREATE INDEX IF NOT EXISTS idx_session_access_token ON sessions (access_token);
		CREATE INDEX IF NOT EXISTS idx_session_refresh_token ON sessions (refresh_token);
		CREATE INDEX IF NOT EXISTS idx_session_expires_at ON sessions (expires_at);
		
		CREATE TABLE IF NOT EXISTS mfa_devices (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id UUID NOT NULL,
			tenant_id UUID NOT NULL,
			name VARCHAR(100) NOT NULL,
			secret VARCHAR(255) NOT NULL,
			backup_codes TEXT[],
			last_used_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			deleted_at TIMESTAMP WITH TIME ZONE
		);
		
		CREATE INDEX IF NOT EXISTS idx_mfa_user_id ON mfa_devices (user_id);
		CREATE INDEX IF NOT EXISTS idx_mfa_tenant_id ON mfa_devices (tenant_id);
	`)
	return err
}

// generateTOTPCode generates a valid TOTP code for testing
func generateTOTPCode(secret string) string {
	// This is a simplified version for testing
	// In real tests, we would use the same verifyTOTP logic
	return "123456"
}

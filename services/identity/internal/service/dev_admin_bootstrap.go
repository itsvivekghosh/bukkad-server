package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log/slog"
	"os"

	"github.com/bhukkad/identity/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DevAdminBootstrap struct {
	db          *pgxpool.Pool
	userRepo    *repository.UserRepository
	affiliateRepo *repository.AffiliateRepository
}

func NewDevAdminBootstrap(
	db *pgxpool.Pool,
	userRepo *repository.UserRepository,
	affiliateRepo *repository.AffiliateRepository,
) *DevAdminBootstrap {
	return &DevAdminBootstrap{
		db:            db,
		userRepo:      userRepo,
		affiliateRepo: affiliateRepo,
	}
}

func (b *DevAdminBootstrap) Initialize(ctx context.Context) error {
	// Only run in development mode
	if !isDevelopmentMode() {
		return nil
	}

	// Create default admin user
	err := b.createDefaultAdmin(ctx)
	if err != nil {
		return fmt.Errorf("failed to create default admin: %w", err)
	}

	// Create default tenant
	err = b.createDefaultTenant(ctx)
	if err != nil {
		return fmt.Errorf("failed to create default tenant: %w", err)
	}

	// Create default affiliate code for admin
	err = b.createDefaultAffiliateCode(ctx)
	if err != nil {
		return fmt.Errorf("failed to create default affiliate code: %w", err)
	}

	return nil
}

func isDevelopmentMode() bool {
	return os.Getenv("DEV_MODE") == "true"
}

func generateSecurePassword(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes)[:length], nil
}

func (b *DevAdminBootstrap) createDefaultAdmin(ctx context.Context) error {
	adminEmail := "admin@bhukkad.local"

	adminPassword := os.Getenv("ADMIN_BOOTSTRAP_PASSWORD")
	if adminPassword == "" {
		if isDevelopmentMode() {
			generated, err := generateSecurePassword(32)
			if err != nil {
				return fmt.Errorf("failed to generate admin password: %w", err)
			}
			adminPassword = generated
			slog.Warn("Generated random admin password for dev mode",
				slog.String("email", adminEmail),
				slog.String("password_set", "true"),
			)
		} else {
			return fmt.Errorf("ADMIN_BOOTSTRAP_PASSWORD environment variable is required in production")
		}
	}

	// Check if admin already exists
	_, err := b.userRepo.GetUserByEmail(ctx, adminEmail)
	if err == nil {
		slog.Info("admin user already exists", slog.String("email", adminEmail))
		return nil
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Insert admin user (id_uuid is generated as a stored column mirroring id).
	_, err = b.db.Exec(ctx,
		`INSERT INTO users (email, password_hash, first_name, last_name, is_verified, is_active, mfa_enabled, roles, permissions, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, true, true, false, $5, $6, NOW(), NOW())
		 ON CONFLICT (email) DO NOTHING`,
		adminEmail, string(hash), "Admin", "User", []string{"admin"}, []string{"*"})
	if err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	slog.Info("dev admin bootstrap completed", slog.String("email", adminEmail))
	return nil
}

func (b *DevAdminBootstrap) createDefaultTenant(ctx context.Context) error {
	// Check if default tenant exists
	var exists bool
	err := b.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM tenants WHERE slug = 'default')").Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check default tenant: %w", err)
	}
	if exists {
		return nil
	}

	// Get admin user ID
	admin, err := b.userRepo.GetUserByEmail(ctx, "admin@bhukkad.local")
	if err != nil {
		return fmt.Errorf("failed to get admin user: %w", err)
	}

	// Create default tenant
	_, err = b.db.Exec(ctx,
		`INSERT INTO tenants (id, name, slug, owner_id, domain, status, features, created_at, updated_at)
		 VALUES ($1, 'Default Tenant', 'default', $2, 'localhost', 'active', '{}', NOW(), NOW())`,
		uuid.New(), admin.ID)
	if err != nil {
		return fmt.Errorf("failed to create default tenant: %w", err)
	}

	return nil
}

func (b *DevAdminBootstrap) createDefaultAffiliateCode(ctx context.Context) error {
	// Get admin user
	admin, err := b.userRepo.GetUserByEmail(ctx, "admin@bhukkad.local")
	if err != nil {
		return fmt.Errorf("failed to get admin user: %w", err)
	}

	// Create affiliate code
	code := "ADMIN2024"
	_, err = b.db.Exec(ctx,
		`INSERT INTO affiliate_codes (id, user_id, code, commission_rate, max_uses, current_uses, status, created_at, updated_at)
		 VALUES ($1, $2, $3, 0.10, 1000, 0, 'active', NOW(), NOW())
		 ON CONFLICT (code) DO NOTHING`,
		uuid.New(), admin.ID, code)
	if err != nil {
		return fmt.Errorf("failed to create affiliate code: %w", err)
	}

	return nil
}

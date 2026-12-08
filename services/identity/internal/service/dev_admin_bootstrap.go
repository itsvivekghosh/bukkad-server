package service

import (
	"context"
	"fmt"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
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

func (b *DevAdminBootstrap) createDefaultAdmin(ctx context.Context) error {
	adminEmail := "admin@bhukkad.local"
	adminPassword := "admin123"

	// Check if admin already exists
	_, err := b.userRepo.GetUserByEmail(ctx, adminEmail)
	if err == nil {
		// Admin already exists
		return nil
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Insert admin user
	_, err = b.db.Exec(ctx,
		`INSERT INTO users (id, email, password_hash, first_name, last_name, is_verified, is_active, mfa_enabled, roles, permissions, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, true, true, false, $6, $7, NOW(), NOW())
		 ON CONFLICT (email) DO NOTHING`,
		uuid.New(), adminEmail, string(hash), "Admin", "User", []string{"admin"}, []string{"*"})
	if err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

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
	// Get admin user ID
	admin, err := b.userRepo.GetUserByEmail(ctx, "admin@bhukkad.local")
	if err != nil {
		return fmt.Errorf("failed to get admin user: %w", err)
	}

	// Check if affiliate code already exists
	var exists bool
	err = b.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM affiliate_codes WHERE user_id = $1 AND code = 'ADMIN')", admin.ID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check affiliate code: %w", err)
	}
	if exists {
		return nil
	}

	// Create default affiliate code for admin
	_, err = b.affiliateRepo.CreateAffiliateCode(ctx, &model.AffiliateCode{
		UserID:         admin.ID,
		Code:           "ADMIN",
		Name:           "Admin Referral",
		CommissionRate: 0.10,
		IsActive:       true,
	})
	if err != nil {
		return fmt.Errorf("failed to create admin affiliate code: %w", err)
	}

	return nil
}

func isDevelopmentMode() bool {
	// Check environment variable
	return true // For now, always run in development
}

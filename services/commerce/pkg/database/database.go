package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Pool struct {
	*pgxpool.Pool
}

type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MigrationPath   string
}

func New(cfg DatabaseConfig) (*Pool, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name, cfg.SSLMode,
	)

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	config.MaxConns = cfg.MaxConns
	config.MinConns = cfg.MinConns
	config.MaxConnLifetime = cfg.MaxConnLifetime
	config.HealthCheckPeriod = 1 * time.Minute
	config.MaxConnIdleTime = 5 * time.Minute
	if config.ConnConfig.RuntimeParams == nil {
		config.ConnConfig.RuntimeParams = map[string]string{}
	}
	if _, ok := config.ConnConfig.RuntimeParams["statement_timeout"]; !ok {
		config.ConnConfig.RuntimeParams["statement_timeout"] = "5000"
	}
	if _, ok := config.ConnConfig.RuntimeParams["lock_timeout"]; !ok {
		config.ConnConfig.RuntimeParams["lock_timeout"] = "2000"
	}
	if os.Getenv("PGBOUNCER_TRANSACTION_MODE") == "true" {
		config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// Test connection. A single 5s ping is too tight for cold starts
	// under load (many services connecting at once); retry with a
	// generous deadline instead of failing the process immediately.
	var pingErr error
	for attempt := 0; attempt < 6; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		pingErr = pool.Ping(ctx)
		cancel()
		if pingErr == nil {
			break
		}
		if attempt < 5 {
			time.Sleep(time.Duration(attempt+1) * time.Second)
		}
	}
	if pingErr != nil {
		return nil, fmt.Errorf("ping: %w", pingErr)
	}

	return &Pool{pool}, nil
}

func (p *Pool) Close() {
	p.Pool.Close()
}

func Migrate(p *Pool, migrationPath string) error {
	ctx := context.Background()

	migrations := []string{
		// Users table
		`CREATE TABLE IF NOT EXISTS users (
			id BIGSERIAL PRIMARY KEY,
			email VARCHAR(255) UNIQUE NOT NULL,
			phone VARCHAR(20) UNIQUE,
			password_hash VARCHAR(255) NOT NULL,
			first_name VARCHAR(100),
			last_name VARCHAR(100),
			avatar_url VARCHAR(500),
			date_of_birth TIMESTAMP,
			gender VARCHAR(20),
			is_active BOOLEAN DEFAULT TRUE,
			is_verified BOOLEAN DEFAULT FALSE,
			last_login_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW(),
			deleted_at TIMESTAMP
		)`,
		// User profiles table
		`CREATE TABLE IF NOT EXISTS user_profiles (
			user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
			bio TEXT,
			address VARCHAR(500),
			city VARCHAR(100),
			state VARCHAR(100),
			country VARCHAR(100),
			postal_code VARCHAR(20),
			latitude DOUBLE PRECISION,
			longitude DOUBLE PRECISION,
			preferences JSONB,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,
		// User addresses table
		`CREATE TABLE IF NOT EXISTS user_addresses (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			type VARCHAR(20) NOT NULL,
			label VARCHAR(50),
			address_line1 VARCHAR(255) NOT NULL,
			address_line2 VARCHAR(255),
			city VARCHAR(100) NOT NULL,
			state VARCHAR(100) NOT NULL,
			country VARCHAR(100) NOT NULL,
			postal_code VARCHAR(20) NOT NULL,
			latitude DOUBLE PRECISION,
			longitude DOUBLE PRECISION,
			is_default BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,
		// Orders table
		`CREATE TABLE IF NOT EXISTS orders (
			id BIGSERIAL PRIMARY KEY,
			order_number VARCHAR(100) UNIQUE,
			customer_id BIGINT NOT NULL REFERENCES users(id),
			restaurant_id BIGINT NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'PLACED',
			subtotal DECIMAL(10,2) DEFAULT 0,
			delivery_fee DECIMAL(10,2) DEFAULT 0,
			tax_amount DECIMAL(10,2) DEFAULT 0,
			discount_amount DECIMAL(10,2) DEFAULT 0,
			total_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
			currency VARCHAR(3) DEFAULT 'USD',
			loyalty_points_redeemed INTEGER DEFAULT 0,
			tip_amount DECIMAL(10,2) DEFAULT 0,
			delivery_address_id BIGINT,
			special_instructions TEXT,
			estimated_delivery_time INTEGER,
			scheduled_at TIMESTAMP,
			live_eta_minutes INTEGER,
			live_eta_at TIMESTAMP,
			wallet_amount_used DECIMAL(10,2) DEFAULT 0,
			fulfillment_type VARCHAR(50),
			device_id VARCHAR(100),
			guest_phone VARCHAR(20),
			gift_message TEXT,
			recipient_name VARCHAR(255),
			recipient_phone VARCHAR(20),
			cancellation_reason TEXT,
			cancelled_by BIGINT,
			coupon_id BIGINT,
			version INTEGER DEFAULT 1,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,
		// Order items table
		`CREATE TABLE IF NOT EXISTS order_items (
			id BIGSERIAL PRIMARY KEY,
			order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
			menu_item_id BIGINT NOT NULL,
			item_name VARCHAR(255) NOT NULL,
			unit_price DECIMAL(10,2) NOT NULL,
			quantity INTEGER NOT NULL DEFAULT 1,
			special_instructions TEXT,
			modifiers JSONB,
			total_price DECIMAL(10,2),
			created_at TIMESTAMP DEFAULT NOW()
		)`,
		// Payments table
		`CREATE TABLE IF NOT EXISTS payments (
			id BIGSERIAL PRIMARY KEY,
			order_id BIGINT NOT NULL REFERENCES orders(id),
			customer_id BIGINT NOT NULL REFERENCES users(id),
			amount DECIMAL(10,2) NOT NULL,
			currency VARCHAR(3) DEFAULT 'USD',
			payment_method VARCHAR(50),
			status VARCHAR(50) DEFAULT 'PENDING',
			idempotency_key VARCHAR(255) UNIQUE,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,
		// Cart table
		`CREATE TABLE IF NOT EXISTS carts (
			id BIGSERIAL PRIMARY KEY,
			customer_id BIGINT NOT NULL REFERENCES users(id) UNIQUE,
			status VARCHAR(50) DEFAULT 'ACTIVE',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,
		// Cart items table
		`CREATE TABLE IF NOT EXISTS cart_items (
			id BIGSERIAL PRIMARY KEY,
			cart_id BIGINT NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
			menu_item_id BIGINT NOT NULL,
			quantity INTEGER NOT NULL DEFAULT 1,
			created_at TIMESTAMP DEFAULT NOW()
		)`,
		// Coupons table
		`CREATE TABLE IF NOT EXISTS coupons (
			id BIGSERIAL PRIMARY KEY,
			code VARCHAR(100) UNIQUE NOT NULL,
			discount_type VARCHAR(20) NOT NULL,
			discount_value DECIMAL(10,2) NOT NULL,
			min_order_amount DECIMAL(10,2),
			max_discount_amount DECIMAL(10,2),
			is_active BOOLEAN DEFAULT TRUE,
			expires_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW()
		)`,
		// Create indexes
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_customer_id ON orders(customer_id)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_order_number ON orders(order_number)`,
		`CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id)`,
		`CREATE INDEX IF NOT EXISTS idx_payments_idempotency ON payments(idempotency_key)`,
		`CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id)`,
		`CREATE INDEX IF NOT EXISTS idx_order_items_menu_item_id ON order_items(menu_item_id)`,
		`CREATE TABLE IF NOT EXISTS restaurant_settlements (
			id BIGSERIAL PRIMARY KEY,
			settlement_run_id BIGINT NOT NULL,
			restaurant_id BIGINT NOT NULL,
			restaurant_uuid UUID,
			order_count INT NOT NULL DEFAULT 0,
			gross_amount DECIMAL(15,2) NOT NULL DEFAULT 0,
			commission DECIMAL(15,2) NOT NULL DEFAULT 0,
			net_amount DECIMAL(15,2) NOT NULL DEFAULT 0,
			status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE gift_cards ADD COLUMN IF NOT EXISTS redeemed_at TIMESTAMP WITH TIME ZONE`,
		`ALTER TABLE gift_cards ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()`,
		`CREATE TABLE IF NOT EXISTS disputes (
			id BIGSERIAL PRIMARY KEY,
			payment_id BIGINT, customer_id BIGINT, order_id BIGINT,
			reason TEXT, status VARCHAR(50), amount DECIMAL(15,2),
			resolution TEXT,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE delivery_zones ADD COLUMN IF NOT EXISTS created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()`,
		`ALTER TABLE delivery_zones ADD COLUMN IF NOT EXISTS center_lat DOUBLE PRECISION`,
		`ALTER TABLE delivery_zones ADD COLUMN IF NOT EXISTS center_lng DOUBLE PRECISION`,
		`ALTER TABLE delivery_zones ADD COLUMN IF NOT EXISTS radius_km DOUBLE PRECISION`,
		`ALTER TABLE group_orders ADD COLUMN IF NOT EXISTS host_user_id BIGINT`,
		`ALTER TABLE group_orders ADD COLUMN IF NOT EXISTS title TEXT`,
		`ALTER TABLE group_orders ADD COLUMN IF NOT EXISTS placed_at TIMESTAMPTZ`,
		`ALTER TABLE group_orders ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ DEFAULT NOW()`,
		`CREATE TABLE IF NOT EXISTS zone_surge_rules (id BIGSERIAL PRIMARY KEY, zone_id BIGINT, day_of_week INT, start_time TIME, end_time TIME, multiplier NUMERIC(5,2), active BOOLEAN DEFAULT TRUE, created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW())`,
		`CREATE TABLE IF NOT EXISTS order_delivery_proofs (id BIGSERIAL PRIMARY KEY, order_id BIGINT, agent_id BIGINT, proof_type TEXT, status TEXT, otp_code_hash TEXT, otp_issued_at TIMESTAMP WITH TIME ZONE, otp_expires_at TIMESTAMP WITH TIME ZONE, otp_attempts INT DEFAULT 0, verified_at TIMESTAMP WITH TIME ZONE, photo_storage_key TEXT, photo_uploaded_at TIMESTAMP WITH TIME ZONE, recipient_name TEXT, capture_latitude DOUBLE PRECISION, capture_longitude DOUBLE PRECISION, notes TEXT, created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(), updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW())`,
		`CREATE TABLE IF NOT EXISTS agent_cod_wallets (
			id BIGSERIAL PRIMARY KEY,
			agent_id BIGINT NOT NULL,
			total_cash_collected DECIMAL(15,2) NOT NULL DEFAULT 0,
			total_cash_deposited DECIMAL(15,2) NOT NULL DEFAULT 0,
			last_reconciled_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
	}

	for i, migration := range migrations {
		if _, err := p.Exec(ctx, migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i, err)
		}
	}

	return nil
}
